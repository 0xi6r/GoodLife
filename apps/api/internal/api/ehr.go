package api

import (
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
	"github.com/jackc/pgx/v5"
)

func (s *Server) registerEHRRoutes(r chi.Router) {
	r.Get("/patients", s.require(authz.PatientRead, s.searchPatients))
	r.Post("/patients", s.require(authz.PatientWrite, s.createPatient))
	r.Get("/patients/{id}", s.requirePatientRead(s.getPatient))
	r.Patch("/patients/{id}", s.require(authz.PatientWrite, s.updatePatient))
	r.Post("/patients/{id}/link-account", s.require(authz.PatientLink, s.linkPatientAccount))
	r.Get("/patients/{id}/allergies", s.requirePatientRead(s.listAllergies))
	r.Post("/patients/{id}/allergies", s.require(authz.PatientWrite, s.addAllergy))
	r.Get("/patients/{id}/visits", s.requirePatientRead(s.listPatientVisits))
	r.Get("/visits", s.require(authz.VisitRead, s.listOpenVisits))
	r.Post("/visits", s.require(authz.VisitWrite, s.openVisit))
	r.Get("/visits/{id}", s.require(authz.VisitRead, s.getVisit))
	r.Put("/visits/{id}/notes/draft", s.require(authz.VisitWrite, s.saveDraftNote))
	r.Post("/visits/{id}/notes", s.require(authz.VisitWrite, s.addNote))
	r.Post("/visits/{id}/diagnoses", s.require(authz.VisitWrite, s.addDiagnosis))
	r.Post("/visits/{id}/close", s.require(authz.VisitWrite, s.closeVisit))
	r.Post("/notes/{id}/amend", s.require(authz.VisitWrite, s.amendNote))
}

func (s *Server) canAccessPatient(r *http.Request, id identity.Identity, patient uuid.UUID) bool {
	if id.Role == identity.Patient {
		return id.PatientID != uuid.Nil && id.PatientID == patient
	}
	if id.ActiveBranch == uuid.Nil {
		return false
	}
	var related bool
	err := s.DB.QueryRow(r.Context(), `select exists(select 1 from ehr.patients p where p.id=$1 and p.registered_branch_id=$2) or exists(select 1 from ehr.visits v where v.patient_id=$1 and v.branch_id=$2 and v.started_at>now()-interval '12 months') or exists(select 1 from appointments.appointments a where a.patient_id=$1 and a.branch_id=$2 and a.starts_at>now()-interval '12 months')`, patient, id.ActiveBranch).Scan(&related)
	if err != nil {
		return false
	}
	if related {
		return true
	}
	reason := strings.TrimSpace(r.Header.Get("X-Access-Reason"))
	if len(reason) < 10 {
		return false
	}
	_, err = s.DB.Exec(r.Context(), `insert into ehr.access_grants(id,staff_user_id,patient_id,reason,expires_at) values($1,$2,$3,$4,now()+interval '15 minutes')`, uuid.New(), id.UserID, patient, reason)
	if err != nil {
		return false
	}
	_ = s.audit(r.Context(), id, "patient.access_override", "patient", patient, "reason_override")
	return true
}

func (s *Server) searchPatients(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < 3 {
		httpx.WriteProblem(w, 400, "query_too_short", "Search query too short", "Provide at least three characters")
		return
	}
	id, _ := identity.From(r.Context())
	rows, err := s.DB.Query(r.Context(), `select p.id,p.mrn,p.first_name,p.last_name,p.dob,p.sex,p.phone from ehr.patients p where p.active and p.registered_branch_id=$1 and (concat_ws(' ',p.first_name,p.last_name) ilike '%'||$2||'%' or p.mrn ilike '%'||$2||'%' or coalesce(p.phone,'') ilike '%'||$2||'%') order by p.last_name,p.first_name limit 50`, id.ActiveBranch, q)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var pid uuid.UUID
		var mrn, first, last, sex string
		var dob time.Time
		var phone *string
		if err = rows.Scan(&pid, &mrn, &first, &last, &dob, &sex, &phone); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": pid, "mrn": mrn, "first_name": first, "last_name": last, "date_of_birth": dob.Format("2006-01-02"), "sex": sex, "phone": phone})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

type patientInput struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DateOfBirth string `json:"dob"`
	Sex         string `json:"sex"`
	Phone       string `json:"phone"`
	Address     string `json:"address"`
}

func (s *Server) createPatient(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	var in patientInput
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.FirstName) == "" || strings.TrimSpace(in.LastName) == "" || (in.Sex != "F" && in.Sex != "M" && in.Sex != "O") {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid patient", "First name, last name, date of birth, and valid sex are required")
		return
	}
	dob, err := time.Parse("2006-01-02", in.DateOfBirth)
	if err != nil || dob.After(time.Now()) {
		httpx.WriteProblem(w, 400, "invalid_date", "Invalid patient", "Date of birth must be a valid date in the past")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var code string
	if err = tx.QueryRow(r.Context(), `select code from admin.branches where id=$1 and active`, id.ActiveBranch).Scan(&code); err != nil {
		httpx.WriteProblem(w, 400, "invalid_branch", "Invalid facility", "Select an active facility")
		return
	}
	year := time.Now().UTC().Year()
	var sequence int64
	err = tx.QueryRow(r.Context(), `insert into ehr.mrn_sequences(branch_id,year,last_value) values($1,$2,1) on conflict(branch_id,year) do update set last_value=ehr.mrn_sequences.last_value+1 returning last_value`, id.ActiveBranch, year).Scan(&sequence)
	if err != nil {
		writeDBError(w, err)
		return
	}
	patientID := uuid.New()
	mrn := strings.ToUpper(code) + "-" + strconv.Itoa(year) + "-" + fmt.Sprintf("%06d", sequence)
	_, err = tx.Exec(r.Context(), `insert into ehr.patients(id,mrn,first_name,last_name,dob,sex,phone,address,registered_branch_id,created_by) values($1,$2,$3,$4,$5,$6,nullif($7,''),nullif($8,''),$9,$10)`, patientID, mrn, strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName), dob, in.Sex, strings.TrimSpace(in.Phone), strings.TrimSpace(in.Address), id.ActiveBranch, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'patient.created','patient',$4,$4,$5,'success')`, uuid.New(), id.UserID, string(id.Role), patientID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": patientID, "mrn": mrn, "first_name": in.FirstName, "last_name": in.LastName, "dob": in.DateOfBirth, "sex": in.Sex, "phone": in.Phone, "address": in.Address, "version": 1})
}
func (s *Server) getPatient(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	var mrn, first, last, sex string
	var dob time.Time
	var phone, address *string
	var version int
	err := s.DB.QueryRow(r.Context(), `select mrn,first_name,last_name,dob,sex,phone,address,version from ehr.patients where id=$1 and active`, patientID).Scan(&mrn, &first, &last, &dob, &sex, &phone, &address, &version)
	if err != nil {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	_ = s.audit(r.Context(), id, "patient.read", "patient", patientID, "success")
	httpx.WriteJSON(w, 200, map[string]any{"id": patientID, "mrn": mrn, "first_name": first, "last_name": last, "dob": dob.Format("2006-01-02"), "sex": sex, "phone": phone, "address": address, "version": version})
}
func (s *Server) updatePatient(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	var in patientInput
	if httpx.Decode(r, &in) != nil {
		httpx.WriteProblem(w, 400, "invalid_json", "Invalid request", "Request body is invalid")
		return
	}
	version, err := strconv.Atoi(strings.Trim(r.Header.Get("If-Match"), `"`))
	if err != nil || version < 1 {
		httpx.WriteProblem(w, 428, "precondition_required", "Version required", "Provide the current version using If-Match")
		return
	}
	dob, err := time.Parse("2006-01-02", in.DateOfBirth)
	if err != nil {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid patient", "Date of birth is invalid")
		return
	}
	tag, err := s.DB.Exec(r.Context(), `update ehr.patients set first_name=$3,last_name=$4,dob=$5,sex=$6,phone=nullif($7,''),address=nullif($8,''),version=version+1,updated_at=now() where id=$1 and version=$2 and active`, patientID, version, strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName), dob, in.Sex, strings.TrimSpace(in.Phone), strings.TrimSpace(in.Address))
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 412, "version_conflict", "Record changed", "Reload the patient record and try again")
		return
	}
	w.WriteHeader(204)
}
func (s *Server) linkPatientAccount(w http.ResponseWriter, r *http.Request) {
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		UserID uuid.UUID `json:"user_id"`
	}
	if httpx.Decode(r, &in) != nil || in.UserID == uuid.Nil {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid request", "user_id is required")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var role string
	if err = tx.QueryRow(r.Context(), `select role from auth.users where id=$1 and status='active' for update`, in.UserID).Scan(&role); err != nil || role != "patient" {
		httpx.WriteProblem(w, 404, "patient_account_not_found", "Not found", "Patient account was not found")
		return
	}
	tag, err := tx.Exec(r.Context(), `update ehr.patients set user_id=$2,version=version+1,updated_at=now() where id=$1 and user_id is null`, patientID, in.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 409, "account_already_linked", "Conflict", "Patient record is already linked")
		return
	}
	actor, _ := identity.From(r.Context())
	_, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'patient.account_linked','patient',$4,$4,$5,'success')`, uuid.New(), actor.UserID, string(actor.Role), patientID, actor.ActiveBranch)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}

type allergyInput struct {
	Substance string `json:"substance"`
	Reaction  string `json:"reaction"`
	Severity  string `json:"severity"`
}

func (s *Server) listAllergies(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select id,substance,reaction,severity,status,created_at from ehr.allergies where patient_id=$1 order by created_at`, patientID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var substance, severity, status string
		var reaction *string
		var created time.Time
		if err = rows.Scan(&id, &substance, &reaction, &severity, &status, &created); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": id, "substance": substance, "reaction": reaction, "severity": severity, "status": status, "created_at": created})
	}
	_ = s.audit(r.Context(), id, "patient.allergies.read", "allergies", patientID, "success")
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func (s *Server) addAllergy(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	var in allergyInput
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Substance) == "" || (in.Severity != "mild" && in.Severity != "moderate" && in.Severity != "severe") {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid allergy", "Substance and valid severity are required")
		return
	}
	allergyID := uuid.New()
	_, err := s.DB.Exec(r.Context(), `insert into ehr.allergies(id,patient_id,substance,reaction,severity,recorded_by) values($1,$2,$3,nullif($4,''),$5,$6)`, allergyID, patientID, strings.TrimSpace(in.Substance), strings.TrimSpace(in.Reaction), in.Severity, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = s.audit(r.Context(), id, "allergy.created", "allergy", patientID, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": allergyID, "patient_id": patientID, "substance": in.Substance, "reaction": in.Reaction, "severity": in.Severity, "status": "active"})
}

func (s *Server) listPatientVisits(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select id,branch_id,provider_id,status,started_at,closed_at from ehr.visits where patient_id=$1 order by started_at desc limit 100`, patientID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var visitID, branchID, providerID uuid.UUID
		var status string
		var started time.Time
		var closed *time.Time
		if err = rows.Scan(&visitID, &branchID, &providerID, &status, &started, &closed); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": visitID, "branch_id": branchID, "provider_id": providerID, "status": status, "started_at": started, "closed_at": closed})
	}
	_ = s.audit(r.Context(), id, "patient.visits.read", "visits", patientID, "success")
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) listOpenVisits(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	if id.Role != identity.Doctor {
		httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Only doctors can view their open visits")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select v.id,v.patient_id,p.mrn,p.first_name,p.last_name,v.started_at from ehr.visits v join ehr.patients p on p.id=v.patient_id where v.provider_id=$1 and v.branch_id=$2 and v.status='open' order by v.started_at desc limit 200`, id.UserID, id.ActiveBranch)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var visitID, patientID uuid.UUID
		var mrn, firstName, lastName string
		var startedAt time.Time
		if err = rows.Scan(&visitID, &patientID, &mrn, &firstName, &lastName, &startedAt); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": visitID, "patient_id": patientID, "mrn": mrn, "patient_name": strings.TrimSpace(firstName + " " + lastName), "started_at": startedAt})
	}
	if err = rows.Err(); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) openVisit(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	var in struct {
		PatientID     uuid.UUID `json:"patient_id"`
		AppointmentID uuid.UUID `json:"appointment_id"`
	}
	if httpx.Decode(r, &in) != nil || (in.PatientID == uuid.Nil && in.AppointmentID == uuid.Nil) {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid visit", "patient_id or appointment_id is required")
		return
	}
	patientID := in.PatientID
	if in.AppointmentID != uuid.Nil {
		err := s.DB.QueryRow(r.Context(), `select patient_id from appointments.appointments where id=$1 and branch_id=$2 and status='checked_in'`, in.AppointmentID, id.ActiveBranch).Scan(&patientID)
		if err != nil {
			httpx.WriteProblem(w, 409, "appointment_not_ready", "Visit unavailable", "Appointment must be checked in at this facility")
			return
		}
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	lockKey := patientID.String() + ":" + in.AppointmentID.String() + ":" + id.UserID.String() + ":" + id.ActiveBranch.String()
	if _, err = tx.Exec(r.Context(), `select pg_advisory_xact_lock(hashtextextended($1,0))`, lockKey); err != nil {
		writeDBError(w, err)
		return
	}
	var visitID uuid.UUID
	var startedAt time.Time
	err = tx.QueryRow(r.Context(), `select id,started_at from ehr.visits where patient_id=$1 and provider_id=$2 and branch_id=$3 and status='open' and appointment_id is not distinct from nullif($4::uuid,'00000000-0000-0000-0000-000000000000') order by started_at desc limit 1`, patientID, id.UserID, id.ActiveBranch, in.AppointmentID).Scan(&visitID, &startedAt)
	if err == nil {
		if err = tx.Commit(r.Context()); err != nil {
			writeDBError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"id": visitID, "patient_id": patientID, "branch_id": id.ActiveBranch, "provider_id": id.UserID, "status": "open", "started_at": startedAt})
		return
	}
	if err != pgx.ErrNoRows {
		writeDBError(w, err)
		return
	}
	visitID = uuid.New()
	err = tx.QueryRow(r.Context(), `insert into ehr.visits(id,patient_id,branch_id,provider_id,appointment_id) values($1,$2,$3,$4,nullif($5,'00000000-0000-0000-0000-000000000000')) returning started_at`, visitID, patientID, id.ActiveBranch, id.UserID, in.AppointmentID).Scan(&startedAt)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'visit.opened','visit',$4,$5,$6,'success')`, uuid.New(), id.UserID, string(id.Role), visitID, patientID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": visitID, "patient_id": patientID, "branch_id": id.ActiveBranch, "provider_id": id.UserID, "status": "open", "started_at": startedAt})
}
func (s *Server) getVisit(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	var patientID, branchID, providerID uuid.UUID
	var status string
	var started time.Time
	var closed *time.Time
	err := s.DB.QueryRow(r.Context(), `select patient_id,branch_id,provider_id,status,started_at,closed_at from ehr.visits where id=$1`, visitID).Scan(&patientID, &branchID, &providerID, &status, &started, &closed)
	if err != nil || !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "visit_not_found", "Not found", "Visit was not found")
		return
	}
	notes := []map[string]any{}
	rows, err := s.DB.Query(r.Context(), `select id,author_id,kind,body,created_at from ehr.clinical_notes where visit_id=$1 and kind<>'draft' order by created_at`, visitID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	for rows.Next() {
		var nid, author uuid.UUID
		var kind, body string
		var created time.Time
		if err = rows.Scan(&nid, &author, &kind, &body, &created); err != nil {
			rows.Close()
			writeDBError(w, err)
			return
		}
		notes = append(notes, map[string]any{"id": nid, "author_id": author, "kind": kind, "body": body, "created_at": created})
	}
	rows.Close()
	diagnoses := []map[string]any{}
	rows, err = s.DB.Query(r.Context(), `select id,code,description,type,created_at from ehr.diagnoses where visit_id=$1 order by created_at`, visitID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var did uuid.UUID
		var code *string
		var description, kind string
		var created time.Time
		if err = rows.Scan(&did, &code, &description, &kind, &created); err != nil {
			writeDBError(w, err)
			return
		}
		diagnoses = append(diagnoses, map[string]any{"id": did, "code": code, "description": description, "type": kind, "created_at": created})
	}
	_ = s.audit(r.Context(), id, "visit.read", "visit", patientID, "success")
	httpx.WriteJSON(w, 200, map[string]any{"id": visitID, "patient_id": patientID, "branch_id": branchID, "provider_id": providerID, "status": status, "started_at": started, "closed_at": closed, "notes": notes, "diagnoses": diagnoses})
}
func (s *Server) saveDraftNote(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if httpx.Decode(r, &in) != nil {
		httpx.WriteProblem(w, 400, "invalid_json", "Invalid request", "Request body is invalid")
		return
	}
	var patientID uuid.UUID
	var status string
	var author uuid.UUID
	if err := s.DB.QueryRow(r.Context(), `select patient_id,status,provider_id from ehr.visits where id=$1 and branch_id=$2`, visitID, id.ActiveBranch).Scan(&patientID, &status, &author); err != nil || author != id.UserID {
		httpx.WriteProblem(w, 404, "visit_not_found", "Not found", "Visit was not found")
		return
	}
	if status != "open" {
		httpx.WriteProblem(w, 409, "visit_closed", "Visit closed", "Closed visits cannot be changed")
		return
	}
	_, err := s.DB.Exec(r.Context(), `insert into ehr.clinical_notes(id,visit_id,author_id,kind,body) values($1,$2,$3,'draft',$4) on conflict(visit_id,author_id) where kind='draft' do update set body=excluded.body`, uuid.New(), visitID, id.UserID, in.Body)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = s.audit(r.Context(), id, "visit.note_draft_saved", "visit", patientID, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) addNote(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Body) == "" {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid note", "Note body is required")
		return
	}
	var patientID uuid.UUID
	var status string
	var author uuid.UUID
	if err := s.DB.QueryRow(r.Context(), `select patient_id,status,provider_id from ehr.visits where id=$1 and branch_id=$2`, visitID, id.ActiveBranch).Scan(&patientID, &status, &author); err != nil || author != id.UserID {
		httpx.WriteProblem(w, 404, "visit_not_found", "Not found", "Visit was not found")
		return
	}
	if status != "open" {
		httpx.WriteProblem(w, 409, "visit_closed", "Visit closed", "Closed visits cannot be changed")
		return
	}
	noteID := uuid.New()
	_, err := s.DB.Exec(r.Context(), `insert into ehr.clinical_notes(id,visit_id,author_id,kind,body) values($1,$2,$3,'note',$4)`, noteID, visitID, id.UserID, strings.TrimSpace(in.Body))
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = s.audit(r.Context(), id, "visit.note_created", "visit", patientID, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": noteID, "visit_id": visitID, "author_id": id.UserID, "kind": "note", "body": in.Body})
}
func (s *Server) addDiagnosis(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Code        string `json:"code"`
		Description string `json:"description"`
		Type        string `json:"type"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Description) == "" {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid diagnosis", "Description is required")
		return
	}
	if in.Type == "" {
		in.Type = "primary"
	}
	if in.Type != "primary" && in.Type != "secondary" {
		httpx.WriteProblem(w, 400, "invalid_type", "Invalid diagnosis", "Type must be primary or secondary")
		return
	}
	var patientID uuid.UUID
	var status string
	var author uuid.UUID
	if err := s.DB.QueryRow(r.Context(), `select patient_id,status,provider_id from ehr.visits where id=$1 and branch_id=$2`, visitID, id.ActiveBranch).Scan(&patientID, &status, &author); err != nil || author != id.UserID {
		httpx.WriteProblem(w, 404, "visit_not_found", "Not found", "Visit was not found")
		return
	}
	if status != "open" {
		httpx.WriteProblem(w, 409, "visit_closed", "Visit closed", "Closed visits cannot be changed")
		return
	}
	diagnosisID := uuid.New()
	_, err := s.DB.Exec(r.Context(), `insert into ehr.diagnoses(id,visit_id,code,description,type,created_by) values($1,$2,nullif($3,''),$4,$5,$6)`, diagnosisID, visitID, strings.TrimSpace(in.Code), strings.TrimSpace(in.Description), in.Type, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = s.audit(r.Context(), id, "visit.diagnosis_created", "visit", patientID, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": diagnosisID, "visit_id": visitID, "code": in.Code, "description": in.Description, "type": in.Type})
}
func (s *Server) closeVisit(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var patientID uuid.UUID
	var status string
	var provider uuid.UUID
	err = tx.QueryRow(r.Context(), `select patient_id,status,provider_id from ehr.visits where id=$1 and branch_id=$2 for update`, visitID, id.ActiveBranch).Scan(&patientID, &status, &provider)
	if err != nil || provider != id.UserID {
		httpx.WriteProblem(w, 404, "visit_not_found", "Not found", "Visit was not found")
		return
	}
	if status == "closed" {
		w.WriteHeader(204)
		return
	}
	var notes, diagnoses int
	if err = tx.QueryRow(r.Context(), `select count(*) filter(where kind='note'),(select count(*) from ehr.diagnoses where visit_id=$1) from ehr.clinical_notes where visit_id=$1`, visitID).Scan(&notes, &diagnoses); err != nil {
		writeDBError(w, err)
		return
	}
	if notes == 0 || diagnoses == 0 {
		httpx.WriteProblem(w, 409, "visit_incomplete", "Visit incomplete", "At least one clinical note and diagnosis are required to close the visit")
		return
	}
	_, err = tx.Exec(r.Context(), `update ehr.visits set status='closed',closed_at=now(),version=version+1,updated_at=now() where id=$1`, visitID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `update appointments.appointments set status='completed',version=version+1,updated_at=now() where id=(select appointment_id from ehr.visits where id=$1) and status='checked_in'`, visitID); err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'visit.closed','visit',$4,$5,$6,'success')`, uuid.New(), id.UserID, string(id.Role), visitID, patientID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{"id": visitID, "status": "closed", "closed_at": time.Now().UTC()})
}
func (s *Server) amendNote(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	noteID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Body   string `json:"body"`
		Reason string `json:"reason"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Body) == "" || len(strings.TrimSpace(in.Reason)) < 10 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid amendment", "Amended note and a reason of at least ten characters are required")
		return
	}
	var visitID, patientID, author uuid.UUID
	var branch uuid.UUID
	var kind string
	err := s.DB.QueryRow(r.Context(), `select n.visit_id,v.patient_id,v.branch_id,n.author_id,n.kind from ehr.clinical_notes n join ehr.visits v on v.id=n.visit_id where n.id=$1`, noteID).Scan(&visitID, &patientID, &branch, &author, &kind)
	if err != nil || branch != id.ActiveBranch || kind == "draft" {
		httpx.WriteProblem(w, 404, "note_not_found", "Not found", "Clinical note was not found")
		return
	}
	if id.Role != identity.Doctor || author != id.UserID {
		httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Only the note author may amend this note")
		return
	}
	amendmentID := uuid.New()
	_, err = s.DB.Exec(r.Context(), `insert into ehr.clinical_notes(id,visit_id,author_id,kind,body,amends_note_id,amendment_reason) values($1,$2,$3,'amendment',$4,$5,$6)`, amendmentID, visitID, id.UserID, strings.TrimSpace(in.Body), noteID, strings.TrimSpace(in.Reason))
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = s.audit(r.Context(), id, "visit.note_amended", "clinical_note", patientID, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": amendmentID, "visit_id": visitID, "amends_note_id": noteID, "kind": "amendment", "body": strings.TrimSpace(in.Body), "reason": strings.TrimSpace(in.Reason)})
}

var _ = pgx.ErrNoRows
