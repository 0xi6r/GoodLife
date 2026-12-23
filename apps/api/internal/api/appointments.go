package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Server) registerAppointmentRoutes(r chi.Router) {
	r.Get("/facilities", s.listFacilities)
	r.Get("/providers", s.listProviders)
	r.Get("/providers/{id}/availability", s.availability)
	r.Get("/appointments", s.listAppointments)
	r.Post("/appointments", s.bookAppointment)
	r.Get("/appointments/{id}", s.getAppointment)
	r.Post("/appointments/{id}/confirm", s.require(authz.AppointmentManage, s.changeAppointment("confirmed")))
	r.Post("/appointments/{id}/check-in", s.require(authz.AppointmentManage, s.changeAppointment("checked_in")))
	r.Post("/appointments/{id}/no-show", s.require(authz.AppointmentManage, s.changeAppointment("no_show")))
	r.Post("/appointments/{id}/cancel", s.cancelAppointment)
}

func (s *Server) listFacilities(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `select id,name,timezone from admin.branches where active order by name`)
	if err != nil { writeDBError(w, err); return }
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() { var id uuid.UUID; var name, timezone string; if err = rows.Scan(&id,&name,&timezone); err != nil { writeDBError(w,err); return }; data=append(data,map[string]any{"id":id,"name":name,"timezone":timezone}) }
	httpx.WriteJSON(w,200,map[string]any{"data":data,"next_cursor":nil})
}

func (s *Server) listProviders(w http.ResponseWriter, r *http.Request) {
	branchID, err := uuid.Parse(r.URL.Query().Get("branch_id"))
	if err != nil { httpx.WriteProblem(w,400,"invalid_branch","Invalid facility","Provide a valid branch_id"); return }
	identityValue,_ := identity.From(r.Context())
	if identityValue.Role != identity.Patient && branchID != identityValue.ActiveBranch { httpx.WriteProblem(w,403,"invalid_branch","Forbidden","Choose your active facility"); return }
	rows,err:=s.DB.Query(r.Context(),`select distinct u.id,u.full_name,b.id,b.name from appointments.provider_schedules ps join auth.users u on u.id=ps.provider_id join auth.user_branches ub on ub.user_id=u.id and ub.branch_id=ps.branch_id join admin.branches b on b.id=ps.branch_id where ps.branch_id=$1 and ps.active and u.role='doctor' and u.status='active' and b.active order by u.full_name`,branchID)
	if err!=nil { writeDBError(w,err); return }; defer rows.Close(); data:=[]map[string]any{}
	for rows.Next(){var provider,branch uuid.UUID;var name,branchName string;if err=rows.Scan(&provider,&name,&branch,&branchName);err!=nil{writeDBError(w,err);return};data=append(data,map[string]any{"id":provider,"full_name":name,"branch_id":branch,"branch_name":branchName})}
	httpx.WriteJSON(w,200,map[string]any{"data":data,"next_cursor":nil})
}

func (s *Server) availability(w http.ResponseWriter, r *http.Request) {
	providerID, err := uuid.Parse(chi.URLParam(r, "id"))
	branchID, branchErr := uuid.Parse(r.URL.Query().Get("branch_id"))
	from, fromErr := time.Parse("2006-01-02", r.URL.Query().Get("from"))
	to, toErr := time.Parse("2006-01-02", r.URL.Query().Get("to"))
	if err != nil || branchErr != nil || fromErr != nil || toErr != nil || to.Before(from) || to.Sub(from) > 14*24*time.Hour {
		httpx.WriteProblem(w, 400, "invalid_range", "Invalid date range", "Provide a provider, facility, and date range of at most 14 days")
		return
	}
	id, _ := identity.From(r.Context())
	if id.Role != identity.Patient && !containsUUID(id.BranchIDs, branchID) {
		httpx.WriteProblem(w, 403, "invalid_branch", "Forbidden", "Facility is not assigned to your account")
		return
	}
	var timezone string
	if err = s.DB.QueryRow(r.Context(), `select timezone from admin.branches where id=$1 and active`, branchID).Scan(&timezone); err != nil {
		httpx.WriteProblem(w, 404, "branch_not_found", "Not found", "Facility was not found")
		return
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		httpx.WriteProblem(w, 500, "invalid_facility_timezone", "Request failed", "Facility time zone is not configured")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select weekday,start_time,end_time,slot_minutes from appointments.provider_schedules where provider_id=$1 and branch_id=$2 and active`, providerID, branchID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	type schedule struct {
		weekday    int
		start, end time.Time
		minutes    int
	}
	schedules := []schedule{}
	for rows.Next() {
		var item schedule
		if err = rows.Scan(&item.weekday, &item.start, &item.end, &item.minutes); err != nil {
			rows.Close()
			writeDBError(w, err)
			return
		}
		schedules = append(schedules, item)
	}
	rows.Close()
	slots := []map[string]any{}
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		localDay := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
		for _, schedule := range schedules {
			if schedule.weekday != int(localDay.Weekday()) {
				continue
			}
			var exception bool
			_ = s.DB.QueryRow(r.Context(), `select exists(select 1 from appointments.schedule_exceptions where provider_id=$1 and branch_id=$2 and on_date=$3)`, providerID, branchID, localDay.Format("2006-01-02")).Scan(&exception)
			if exception {
				continue
			}
			start := time.Date(localDay.Year(), localDay.Month(), localDay.Day(), schedule.start.Hour(), schedule.start.Minute(), 0, 0, loc)
			endOfDay := time.Date(localDay.Year(), localDay.Month(), localDay.Day(), schedule.end.Hour(), schedule.end.Minute(), 0, 0, loc)
			duration := time.Duration(schedule.minutes) * time.Minute
			for slot := start; !slot.Add(duration).After(endOfDay); slot = slot.Add(duration) {
				if !slot.After(time.Now()) {
					continue
				}
				ends := slot.Add(duration)
				var busy bool
				if err = s.DB.QueryRow(r.Context(), `select exists(select 1 from appointments.appointments where provider_id=$1 and tstzrange(starts_at,ends_at,'[)') && tstzrange($2,$3,'[)') and status in ('requested','confirmed','checked_in'))`, providerID, slot.UTC(), ends.UTC()).Scan(&busy); err != nil {
					httpx.WriteProblem(w, 500, "database_error", "Request failed", "Availability could not be loaded")
					return
				}
				if !busy {
					slots = append(slots, map[string]any{"starts_at": slot.UTC().Format(time.RFC3339), "ends_at": ends.UTC().Format(time.RFC3339)})
				}
			}
		}
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": slots, "next_cursor": nil})
}

type bookingInput struct {
	PatientID  uuid.UUID `json:"patient_id"`
	ProviderID uuid.UUID `json:"provider_id"`
	BranchID   uuid.UUID `json:"branch_id"`
	StartsAt   time.Time `json:"starts_at"`
	Reason     string    `json:"reason"`
	PatientProfile *struct {
		FirstName string `json:"first_name"`
		LastName string `json:"last_name"`
		DateOfBirth string `json:"dob"`
		Sex string `json:"sex"`
		Phone string `json:"phone"`
	} `json:"patient_profile"`
}

func (s *Server) bookAppointment(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	if id.Role != identity.Patient && !authz.Allows(id.Role, authz.AppointmentManage) {
		httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role cannot book appointments")
		return
	}
	var in bookingInput
	if httpx.Decode(r, &in) != nil || in.ProviderID == uuid.Nil || in.BranchID == uuid.Nil || in.StartsAt.IsZero() {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid appointment", "Provider, facility, and start time are required")
		return
	}
	patientID := id.PatientID
	newPatient := id.Role == identity.Patient && patientID == uuid.Nil
	if id.Role != identity.Patient {
		patientID = in.PatientID
	}
	var dob time.Time
	if newPatient {
		if in.PatientProfile == nil || strings.TrimSpace(in.PatientProfile.FirstName) == "" || strings.TrimSpace(in.PatientProfile.LastName) == "" || (in.PatientProfile.Sex != "F" && in.PatientProfile.Sex != "M" && in.PatientProfile.Sex != "O") {
			httpx.WriteProblem(w, 400, "patient_profile_required", "Complete patient details", "Enter your name, date of birth, and sex to create your patient record and book")
			return
		}
		var dateErr error
		dob, dateErr = time.Parse("2006-01-02", in.PatientProfile.DateOfBirth)
		if dateErr != nil || dob.After(time.Now()) { httpx.WriteProblem(w,400,"invalid_date","Invalid date of birth","Enter a valid date in the past");return }
	}
	if !newPatient && (patientID == uuid.Nil || !s.canAccessPatient(r, id, patientID)) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	branchID := in.BranchID
	if id.Role != identity.Patient && branchID != id.ActiveBranch {
		httpx.WriteProblem(w, 403, "invalid_branch", "Forbidden", "Select the active facility")
		return
	}
	if in.StartsAt.Before(time.Now().Add(time.Minute)) {
		httpx.WriteProblem(w, 400, "invalid_start_time", "Invalid appointment", "Appointment must be in the future")
		return
	}
	var duration int
	var valid bool
	err := s.DB.QueryRow(r.Context(), `select slot_minutes,true from appointments.provider_schedules where provider_id=$1 and branch_id=$2 and weekday=extract(dow from ($3::timestamptz at time zone (select timezone from admin.branches where id=$2)))::int and active and ($3::timestamptz at time zone (select timezone from admin.branches where id=$2))::time>=start_time and ($3::timestamptz at time zone (select timezone from admin.branches where id=$2))::time<end_time order by start_time limit 1`, in.ProviderID, branchID, in.StartsAt).Scan(&duration, &valid)
	if err != nil || !valid {
		httpx.WriteProblem(w, 409, "slot_unavailable", "Time unavailable", "Selected time is not in the provider schedule")
		return
	}
	ends := in.StartsAt.Add(time.Duration(duration) * time.Minute)
	apptID := uuid.New()
	tx, err := s.DB.Begin(r.Context())
	if err != nil { writeDBError(w,err);return }
	defer tx.Rollback(r.Context())
	if newPatient {
		var ignored uuid.UUID
		if err=tx.QueryRow(r.Context(),`select id from auth.users where id=$1 for update`,id.UserID).Scan(&ignored);err!=nil{writeDBError(w,err);return}
		if err=tx.QueryRow(r.Context(),`select coalesce((select id from ehr.patients where user_id=$1),$2::uuid)`,id.UserID,uuid.Nil).Scan(&patientID);err!=nil{writeDBError(w,err);return}
		if patientID==uuid.Nil {
			var facilityCode string
			if err=tx.QueryRow(r.Context(),`select code from admin.branches where id=$1 and active`,branchID).Scan(&facilityCode);err!=nil{httpx.WriteProblem(w,400,"invalid_branch","Invalid facility","Choose an active facility");return}
			var sequence int64
			year:=time.Now().UTC().Year()
			if err=tx.QueryRow(r.Context(),`insert into ehr.mrn_sequences(branch_id,year,last_value) values($1,$2,1) on conflict(branch_id,year) do update set last_value=ehr.mrn_sequences.last_value+1 returning last_value`,branchID,year).Scan(&sequence);err!=nil{writeDBError(w,err);return}
			patientID=uuid.New();mrn:=strings.ToUpper(facilityCode)+"-"+strconv.Itoa(year)+"-"+fmt.Sprintf("%06d",sequence);name:=strings.TrimSpace(in.PatientProfile.FirstName)+" "+strings.TrimSpace(in.PatientProfile.LastName)
			if _,err=tx.Exec(r.Context(),`insert into ehr.patients(id,user_id,mrn,first_name,last_name,dob,sex,phone,registered_branch_id,created_by) values($1,$2,$3,$4,$5,$6,$7,coalesce(nullif($8,''),(select phone from auth.users where id=$2)),$9,$2)`,patientID,id.UserID,mrn,strings.TrimSpace(in.PatientProfile.FirstName),strings.TrimSpace(in.PatientProfile.LastName),dob,in.PatientProfile.Sex,strings.TrimSpace(in.PatientProfile.Phone),branchID);err!=nil{writeDBError(w,err);return}
			if _,err=tx.Exec(r.Context(),`update auth.users set full_name=$2,phone=coalesce(nullif($3,''),phone),date_of_birth=$4,sex=$5,updated_at=now() where id=$1`,id.UserID,name,strings.TrimSpace(in.PatientProfile.Phone),dob,in.PatientProfile.Sex);err!=nil{writeDBError(w,err);return}
			if _,err=tx.Exec(r.Context(),`insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'patient.self_registered','patient',$4,$4,$5,'success')`,uuid.New(),id.UserID,string(id.Role),patientID,branchID);err!=nil{writeDBError(w,err);return}
		}
	}
	_, err = tx.Exec(r.Context(), `insert into appointments.appointments(id,patient_id,provider_id,branch_id,starts_at,ends_at,status,reason,created_by) values($1,$2,$3,$4,$5,$6,'requested',nullif($7,''),$8)`, apptID, patientID, in.ProviderID, branchID, in.StartsAt.UTC(), ends.UTC(), strings.TrimSpace(in.Reason), id.UserID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			httpx.WriteProblem(w, 409, "slot_unavailable", "Time unavailable", "That time is no longer available")
			return
		}
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'appointment.created','appointment',$4,$5,$6,'success')`, uuid.New(), id.UserID, string(id.Role), apptID, patientID, branchID); err != nil {
		writeDBError(w,err)
		return
	}
	if err=tx.Commit(r.Context());err!=nil{
		writeDBError(w,err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": apptID, "patient_id": patientID, "provider_id": in.ProviderID, "branch_id": branchID, "status": "requested", "starts_at": in.StartsAt.UTC(), "ends_at": ends.UTC(), "version": 1})
}

func (s *Server) listAppointments(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	query := `select a.id,a.patient_id,p.first_name,p.last_name,p.mrn,a.provider_id,a.branch_id,a.starts_at,a.ends_at,a.status,a.reason,a.version from appointments.appointments a join ehr.patients p on p.id=a.patient_id where ($1::uuid is null or a.patient_id=$1) and ($2::uuid is null or a.branch_id=$2) and ($3='' or a.status=$3) and ($4::date is null or a.starts_at::date=$4::date) and ($5::boolean=false or a.starts_at>=now()) order by a.starts_at limit 200`
	var patient, branch any
	if id.Role == identity.Patient {
		patient = id.PatientID
	} else {
		branch = id.ActiveBranch
	}
	rows, err := s.DB.Query(r.Context(), query, patient, branch, r.URL.Query().Get("status"), nullIfEmpty(r.URL.Query().Get("date")), r.URL.Query().Get("upcoming") == "true")
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var aid, pid, provider, bid uuid.UUID
		var firstName, lastName, mrn string
		var starts, ends time.Time
		var status string
		var reason *string
		var version int
		if err = rows.Scan(&aid, &pid, &firstName, &lastName, &mrn, &provider, &bid, &starts, &ends, &status, &reason, &version); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": aid, "patient_id": pid, "patient_name": strings.TrimSpace(firstName + " " + lastName), "patient_mrn": mrn, "provider_id": provider, "branch_id": bid, "starts_at": starts, "ends_at": ends, "status": status, "reason": reason, "version": version})
	}
	_ = s.audit(r.Context(), id, "appointments.read", "appointments", uuid.Nil, "success")
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
func (s *Server) getAppointment(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	appointmentID, ok := parseID(w, r)
	if !ok {
		return
	}
	var patient, provider, branch uuid.UUID
	var starts, ends time.Time
	var status string
	var reason *string
	var version int
	err := s.DB.QueryRow(r.Context(), `select patient_id,provider_id,branch_id,starts_at,ends_at,status,reason,version from appointments.appointments where id=$1`, appointmentID).Scan(&patient, &provider, &branch, &starts, &ends, &status, &reason, &version)
	if err != nil || (id.Role == identity.Patient && patient != id.PatientID) || (id.Role != identity.Patient && branch != id.ActiveBranch) {
		httpx.WriteProblem(w, 404, "appointment_not_found", "Not found", "Appointment was not found")
		return
	}
	_ = s.audit(r.Context(), id, "appointment.read", "appointment", patient, "success")
	httpx.WriteJSON(w, 200, map[string]any{"id": appointmentID, "patient_id": patient, "provider_id": provider, "branch_id": branch, "starts_at": starts, "ends_at": ends, "status": status, "reason": reason, "version": version})
}
func (s *Server) changeAppointment(next string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := identity.From(r.Context())
		appointmentID, ok := parseID(w, r)
		if !ok {
			return
		}
		tx, err := s.DB.Begin(r.Context())
		if err != nil {
			writeDBError(w, err)
			return
		}
		defer tx.Rollback(r.Context())
		var patient uuid.UUID
		var status string
		var branch uuid.UUID
		if err = tx.QueryRow(r.Context(), `select patient_id,status,branch_id from appointments.appointments where id=$1 for update`, appointmentID).Scan(&patient, &status, &branch); err != nil || branch != id.ActiveBranch {
			httpx.WriteProblem(w, 404, "appointment_not_found", "Not found", "Appointment was not found")
			return
		}
		allowed := status == "requested" && next == "confirmed" || status == "confirmed" && next == "checked_in" || status == "confirmed" && next == "no_show"
		if !allowed {
			httpx.WriteProblem(w, 409, "invalid_transition", "Conflict", "Appointment cannot move to the requested status")
			return
		}
		_, err = tx.Exec(r.Context(), `update appointments.appointments set status=$2,version=version+1,updated_at=now() where id=$1`, appointmentID, next)
		if err != nil {
			writeDBError(w, err)
			return
		}
		if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,$4,'appointment',$5,$6,$7,'success')`, uuid.New(), id.UserID, string(id.Role), "appointment."+next, appointmentID, patient, id.ActiveBranch); err != nil {
			writeDBError(w, err)
			return
		}
		if err = tx.Commit(r.Context()); err != nil {
			writeDBError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"id": appointmentID, "status": next})
	}
}
func (s *Server) cancelAppointment(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	appointmentID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength > 0 && httpx.Decode(r, &in) != nil {
		httpx.WriteProblem(w, 400, "invalid_json", "Invalid request", "Request body is invalid")
		return
	}
	var patient, branch uuid.UUID
	var status string
	err := s.DB.QueryRow(r.Context(), `select patient_id,branch_id,status from appointments.appointments where id=$1`, appointmentID).Scan(&patient, &branch, &status)
	if err != nil || (id.Role == identity.Patient && patient != id.PatientID) || (id.Role != identity.Patient && (!authz.Allows(id.Role, authz.AppointmentManage) || branch != id.ActiveBranch)) {
		httpx.WriteProblem(w, 404, "appointment_not_found", "Not found", "Appointment was not found")
		return
	}
	if status != "requested" && status != "confirmed" {
		httpx.WriteProblem(w, 409, "invalid_transition", "Conflict", "Appointment cannot be cancelled in its current status")
		return
	}
	tag, err := s.DB.Exec(r.Context(), `update appointments.appointments set status='cancelled',cancel_reason=nullif($2,''),version=version+1,updated_at=now() where id=$1 and status in ('requested','confirmed')`, appointmentID, strings.TrimSpace(in.Reason))
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 409, "invalid_transition", "Conflict", "Appointment status changed")
		return
	}
	if err = s.audit(r.Context(), id, "appointment.cancelled", "appointment", patient, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}
