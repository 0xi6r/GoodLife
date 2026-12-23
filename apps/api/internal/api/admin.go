package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) registerAdminRoutes(r chi.Router) {
	r.Get("/users", s.require(authz.UserManage, s.listUsers))
	r.Post("/users", s.require(authz.UserManage, s.createStaff))
	r.Patch("/users/{id}", s.require(authz.UserManage, s.updateUser))
	r.Get("/users/{id}/photo", s.require(authz.UserManage, s.getUserPhoto))
	r.Put("/users/{id}/photo", s.require(authz.UserManage, s.putUserPhoto))
	r.Delete("/users/{id}/photo", s.require(authz.UserManage, s.deleteUserPhoto))
	r.Post("/users/{id}/unlock", s.require(authz.UserManage, s.unlockUser))
	r.Get("/provider-schedules", s.require(authz.BranchManage, s.listProviderSchedules))
	r.Post("/provider-schedules", s.require(authz.BranchManage, s.createProviderSchedules))
	r.Delete("/provider-schedules/{id}", s.require(authz.BranchManage, s.deleteProviderSchedule))
	r.Get("/branches", s.require(authz.BranchManage, s.listBranches))
	r.Post("/branches", s.require(authz.BranchManage, s.createBranch))
	r.Patch("/branches/{id}", s.require(authz.BranchManage, s.updateBranch))
	r.Get("/tariffs", s.require(authz.TariffManage, s.listTariffs))
	r.Post("/tariffs", s.require(authz.TariffManage, s.createTariff))
	r.Get("/audit-logs", s.require(authz.AuditRead, s.listAudit))
}

type createStaffRequest struct {
	FullName          string        `json:"full_name"`
	Email             string        `json:"email"`
	Phone             string        `json:"phone"`
	Role              identity.Role `json:"role"`
	BranchIDs         []uuid.UUID   `json:"branch_ids"`
	TemporaryPassword string        `json:"temporary_password"`
}

func (s *Server) createStaff(w http.ResponseWriter, r *http.Request) {
	var in createStaffRequest
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.FullName) == "" || !strings.Contains(in.Email, "@") || len(in.TemporaryPassword) < 10 || !validStaffRole(in.Role) || len(in.BranchIDs) == 0 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid staff account", "Provide a name, valid email, temporary password, staff role, and at least one facility")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.TemporaryPassword), 12)
	if err != nil {
		writeDBError(w, err)
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	id := uuid.New()
	_, err = tx.Exec(r.Context(), `insert into auth.users(id,email,phone,password_hash,role,full_name,must_change_password) values($1,lower($2),nullif($3,''),$4,$5,$6,true)`, id, in.Email, strings.TrimSpace(in.Phone), string(hash), string(in.Role), strings.TrimSpace(in.FullName))
	if err != nil {
		httpx.WriteProblem(w, 409, "account_exists", "Account unavailable", "The account could not be created with those details")
		return
	}
	for _, branchID := range uniqueUUIDs(in.BranchIDs) {
		var active bool
		if err = tx.QueryRow(r.Context(), `select active from admin.branches where id=$1`, branchID).Scan(&active); err != nil || !active {
			httpx.WriteProblem(w, 400, "invalid_branch", "Invalid facility", "Each assigned facility must exist and be active")
			return
		}
		if _, err = tx.Exec(r.Context(), `insert into auth.user_branches(user_id,branch_id) values($1,$2)`, id, branchID); err != nil {
			writeDBError(w, err)
			return
		}
	}
	actor, _ := identity.From(r.Context())
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,outcome) values($1,$2,$3,'user.created','user',$4,'success')`, uuid.New(), actor.UserID, string(actor.Role), id); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": id, "full_name": in.FullName, "email": strings.ToLower(in.Email), "role": in.Role, "status": "active", "branch_ids": uniqueUUIDs(in.BranchIDs), "must_change_password": true})
}
func validStaffRole(role identity.Role) bool {
	return role == identity.Doctor || role == identity.Nurse || role == identity.Pharmacist || role == identity.Lab || role == identity.Insurance || role == identity.Admin
}
func uniqueUUIDs(input []uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	out := []uuid.UUID{}
	for _, id := range input {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `select u.id,u.full_name,u.email,u.phone,u.role,u.status,u.must_change_password,u.created_at,coalesce(array_agg(ub.branch_id) filter(where ub.branch_id is not null),'{}'),p.updated_at from auth.users u left join auth.user_branches ub on ub.user_id=u.id left join auth.user_profile_photos p on p.user_id=u.id group by u.id,p.updated_at order by u.created_at desc limit 200`)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var name, email string
		var phone *string
		var role, status string
		var mustChange bool
		var created time.Time
		var branches []uuid.UUID
		var photoUpdatedAt *time.Time
		if err = rows.Scan(&id, &name, &email, &phone, &role, &status, &mustChange, &created, &branches, &photoUpdatedAt); err != nil {
			writeDBError(w, err)
			return
		}
		var photoURL any
		if photoUpdatedAt != nil { photoURL = "/api/v1/users/" + id.String() + "/photo" }
		data = append(data, map[string]any{"id": id, "full_name": name, "email": email, "phone": phone, "role": role, "status": status, "must_change_password": mustChange, "branch_ids": branches, "created_at": created, "photo_url": photoURL, "photo_updated_at": photoUpdatedAt})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

type updateUserRequest struct {
	Email     *string        `json:"email"`
	Role      *identity.Role `json:"role"`
	Status    *string        `json:"status"`
	BranchIDs *[]uuid.UUID   `json:"branch_ids"`
	FullName  *string        `json:"full_name"`
	Phone     *string        `json:"phone"`
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in updateUserRequest
	if httpx.Decode(r, &in) != nil {
		httpx.WriteProblem(w, 400, "invalid_json", "Invalid request", "Request body is invalid")
		return
	}
	if in.Role != nil && !validStaffRole(*in.Role) && *in.Role != identity.Patient {
		httpx.WriteProblem(w, 400, "invalid_role", "Invalid role", "Role cannot be assigned")
		return
	}
	if in.Email != nil && (!strings.Contains(strings.TrimSpace(*in.Email), "@") || len(strings.TrimSpace(*in.Email)) > 254) {
		httpx.WriteProblem(w, 400, "invalid_email", "Invalid email", "Provide a valid email address")
		return
	}
	if in.FullName != nil && strings.TrimSpace(*in.FullName) == "" {
		httpx.WriteProblem(w, 400, "invalid_name", "Invalid name", "Name cannot be empty")
		return
	}
	if in.Status != nil && *in.Status != "active" && *in.Status != "disabled" {
		httpx.WriteProblem(w, 400, "invalid_status", "Invalid status", "Status must be active or disabled")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	tag, err := tx.Exec(r.Context(), `update auth.users set email=coalesce(lower(nullif($2,'')),email),role=coalesce($3,role),status=coalesce($4,status),full_name=coalesce(nullif(btrim($5),''),full_name),phone=case when $6::boolean then nullif(btrim($7),'') else phone end,locked_until=case when $4='disabled' then locked_until else null end,updated_at=now() where id=$1`, id, stringValue(in.Email), roleString(in.Role), in.Status, stringValue(in.FullName), in.Phone != nil, stringValue(in.Phone))
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 404, "user_not_found", "Not found", "User was not found")
		return
	}
	if in.BranchIDs != nil {
		if _, err = tx.Exec(r.Context(), `delete from auth.user_branches where user_id=$1`, id); err != nil {
			writeDBError(w, err)
			return
		}
		for _, branchID := range uniqueUUIDs(*in.BranchIDs) {
			var active bool
			if err = tx.QueryRow(r.Context(), `select active from admin.branches where id=$1`, branchID).Scan(&active); err != nil || !active {
				httpx.WriteProblem(w, 400, "invalid_branch", "Invalid facility", "Each assigned facility must exist and be active")
				return
			}
			_, err = tx.Exec(r.Context(), `insert into auth.user_branches(user_id,branch_id) values($1,$2)`, id, branchID)
			if err != nil {
				writeDBError(w, err)
				return
			}
		}
	}
	if in.Status != nil && *in.Status == "disabled" {
		_, err = tx.Exec(r.Context(), `update auth.refresh_tokens set revoked_at=coalesce(revoked_at,now()) where user_id=$1`, id)
		if err != nil {
			writeDBError(w, err)
			return
		}
	}
	actor, _ := identity.From(r.Context())
	_, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,outcome) values($1,$2,$3,'user.updated','user',$4,'success')`, uuid.New(), actor.UserID, string(actor.Role), id)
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
func stringValue(value *string) any { if value == nil { return nil }; return *value }
func roleString(role *identity.Role) any {
	if role == nil {
		return nil
	}
	return string(*role)
}
func (s *Server) unlockUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	tag, err := s.DB.Exec(r.Context(), `update auth.users set status='active',failed_logins=0,locked_until=null,updated_at=now() where id=$1`, id)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 404, "user_not_found", "Not found", "User was not found")
		return
	}
	w.WriteHeader(204)
}

type branchInput struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Timezone string `json:"timezone"`
	Code     string `json:"code"`
	Active   *bool  `json:"active"`
}

func (s *Server) listBranches(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `select id,name,address,timezone,code,active,created_at from admin.branches order by name`)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var name, tz, code string
		var address *string
		var active bool
		var created time.Time
		if err = rows.Scan(&id, &name, &address, &tz, &code, &active, &created); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": id, "name": name, "address": address, "timezone": tz, "code": code, "active": active, "created_at": created})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func (s *Server) createBranch(w http.ResponseWriter, r *http.Request) {
	var in branchInput
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Name) == "" || len(in.Code) < 2 || len(in.Code) > 12 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid facility", "Name and a 2–12 character facility code are required")
		return
	}
	tz := in.Timezone
	if tz == "" {
		tz = "UTC"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		httpx.WriteProblem(w, 400, "invalid_timezone", "Invalid timezone", "Provide a valid IANA time zone")
		return
	}
	id := uuid.New()
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	_, err := s.DB.Exec(r.Context(), `insert into admin.branches(id,name,address,timezone,code,active) values($1,$2,nullif($3,''),$4,upper($5),$6)`, id, strings.TrimSpace(in.Name), in.Address, tz, strings.TrimSpace(in.Code), active)
	if err != nil {
		httpx.WriteProblem(w, 409, "branch_conflict", "Facility unavailable", "The facility could not be created with those details")
		return
	}
	w.Header().Set("Location", "/api/v1/branches/"+id.String())
	httpx.WriteJSON(w, 201, map[string]any{"id": id, "name": in.Name, "address": in.Address, "timezone": tz, "code": strings.ToUpper(in.Code), "active": active})
}
func (s *Server) updateBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in branchInput
	if httpx.Decode(r, &in) != nil {
		httpx.WriteProblem(w, 400, "invalid_json", "Invalid request", "Request body is invalid")
		return
	}
	if in.Timezone != "" {
		if _, err := time.LoadLocation(in.Timezone); err != nil {
			httpx.WriteProblem(w, 400, "invalid_timezone", "Invalid timezone", "Provide a valid IANA time zone")
			return
		}
	}
	tag, err := s.DB.Exec(r.Context(), `update admin.branches set name=coalesce(nullif($2,''),name),address=coalesce(nullif($3,''),address),timezone=coalesce(nullif($4,''),timezone),active=coalesce($5,active),updated_at=now() where id=$1`, id, in.Name, in.Address, in.Timezone, in.Active)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 404, "branch_not_found", "Not found", "Facility was not found")
		return
	}
	w.WriteHeader(204)
}

type tariffInput struct {
	ItemType    string     `json:"item_type"`
	ItemRef     *uuid.UUID `json:"item_ref"`
	AmountMinor int64      `json:"amount_minor"`
	Currency    string     `json:"currency"`
	ValidFrom   string     `json:"valid_from"`
	BranchID    *uuid.UUID `json:"branch_id"`
}

func (s *Server) listTariffs(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `select id,item_type,item_ref,branch_id,amount_minor,currency,valid_from,valid_to from admin.tariffs where valid_to is null or valid_to>=current_date order by item_type,valid_from desc`)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var typ, currency string
		var item, branch *uuid.UUID
		var amount int64
		var from time.Time
		var to *time.Time
		if err = rows.Scan(&id, &typ, &item, &branch, &amount, &currency, &from, &to); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": id, "item_type": typ, "item_ref": item, "branch_id": branch, "amount_minor": amount, "currency": strings.TrimSpace(currency), "valid_from": from, "valid_to": to})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func (s *Server) createTariff(w http.ResponseWriter, r *http.Request) {
	var in tariffInput
	if httpx.Decode(r, &in) != nil || (in.ItemType != "consultation" && in.ItemType != "lab_test" && in.ItemType != "drug") || in.AmountMinor < 0 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid tariff", "Provide a valid item type and non-negative amount")
		return
	}
	currency := strings.ToUpper(in.Currency)
	if currency == "" {
		currency = "USD"
	}
	from := in.ValidFrom
	if from == "" {
		from = time.Now().UTC().Format("2006-01-02")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	_, err = tx.Exec(r.Context(), `update admin.tariffs set valid_to=$1,updated_at=now() where item_type=$2 and item_ref is not distinct from $3 and branch_id is not distinct from $4 and valid_to is null`, time.Now().UTC().Format("2006-01-02"), in.ItemType, in.ItemRef, in.BranchID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	id := uuid.New()
	_, err = tx.Exec(r.Context(), `insert into admin.tariffs(id,item_type,item_ref,branch_id,amount_minor,currency,valid_from) values($1,$2,$3,$4,$5,$6,$7)`, id, in.ItemType, in.ItemRef, in.BranchID, in.AmountMinor, currency, from)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": id, "item_type": in.ItemType, "item_ref": in.ItemRef, "branch_id": in.BranchID, "amount_minor": in.AmountMinor, "currency": currency, "valid_from": from})
}

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	rows, err := s.DB.Query(r.Context(), `select id,at,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome from audit.audit_log where ($1='' or actor_id::text=$1) and ($2='' or action=$2) order by at desc limit 200`, r.URL.Query().Get("actor"), r.URL.Query().Get("action"))
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var eventID, actor uuid.UUID
		var at time.Time
		var role, action, resourceType, outcome string
		var resourceID, patientID, branchID *uuid.UUID
		if err = rows.Scan(&eventID, &at, &actor, &role, &action, &resourceType, &resourceID, &patientID, &branchID, &outcome); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": eventID, "at": at, "actor_id": actor, "actor_role": role, "action": action, "resource_type": resourceType, "resource_id": resourceID, "patient_id": patientID, "branch_id": branchID, "outcome": outcome})
	}
	_ = s.audit(r.Context(), id, "audit.read", "audit_log", uuid.Nil, "success")
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) listProviderSchedules(w http.ResponseWriter, r *http.Request) {
	branchID, err := uuid.Parse(r.URL.Query().Get("branch_id"))
	if err != nil { httpx.WriteProblem(w, 400, "invalid_branch", "Invalid facility", "Choose a valid facility"); return }
	rows, err := s.DB.Query(r.Context(), `select ps.id,ps.provider_id,u.full_name,ps.branch_id,b.name,ps.weekday,ps.start_time,ps.end_time,ps.slot_minutes from appointments.provider_schedules ps join auth.users u on u.id=ps.provider_id join admin.branches b on b.id=ps.branch_id where ps.branch_id=$1 and ps.active order by ps.weekday,ps.start_time,u.full_name`, branchID)
	if err != nil { writeDBError(w, err); return }
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, provider, branch uuid.UUID
		var doctor, facility string
		var weekday, minutes int
		var start, end time.Time
		if err = rows.Scan(&id,&provider,&doctor,&branch,&facility,&weekday,&start,&end,&minutes); err != nil { writeDBError(w, err); return }
		data = append(data, map[string]any{"id":id,"provider_id":provider,"provider_name":doctor,"branch_id":branch,"branch_name":facility,"weekday":weekday,"start_time":start.Format("15:04"),"end_time":end.Format("15:04"),"slot_minutes":minutes})
	}
	httpx.WriteJSON(w,200,map[string]any{"data":data,"next_cursor":nil})
}

func (s *Server) createProviderSchedules(w http.ResponseWriter, r *http.Request) {
	var in struct { ProviderID uuid.UUID `json:"provider_id"`; BranchID uuid.UUID `json:"branch_id"`; Weekdays []int `json:"weekdays"`; StartTime string `json:"start_time"`; EndTime string `json:"end_time"`; SlotMinutes int `json:"slot_minutes"` }
	if httpx.Decode(r,&in)!=nil || in.ProviderID==uuid.Nil || in.BranchID==uuid.Nil || len(in.Weekdays)==0 || in.SlotMinutes<5 || in.SlotMinutes>120 {
		httpx.WriteProblem(w,400,"validation_failed","Invalid appointment hours","Choose a doctor, facility, weekday, and slot length between 5 and 120 minutes");return
	}
	start, startErr := time.Parse("15:04",in.StartTime); end,endErr:=time.Parse("15:04",in.EndTime)
	if startErr!=nil || endErr!=nil || !end.After(start) { httpx.WriteProblem(w,400,"invalid_hours","Invalid appointment hours","End time must be later than start time");return }
	var assigned bool
	if err:=s.DB.QueryRow(r.Context(),`select exists(select 1 from auth.users u join auth.user_branches ub on ub.user_id=u.id join admin.branches b on b.id=ub.branch_id where u.id=$1 and ub.branch_id=$2 and u.role='doctor' and u.status='active' and b.active)`,in.ProviderID,in.BranchID).Scan(&assigned);err!=nil || !assigned { httpx.WriteProblem(w,400,"invalid_doctor","Doctor unavailable","Choose an active doctor assigned to this facility");return }
	weekdays:=map[int]bool{}
	for _, day:=range in.Weekdays { if day<0 || day>6 { httpx.WriteProblem(w,400,"invalid_weekday","Invalid weekday","Weekdays range from Sunday (0) to Saturday (6)");return }; weekdays[day]=true }
	tx,err:=s.DB.Begin(r.Context());if err!=nil{writeDBError(w,err);return};defer tx.Rollback(r.Context())
	created:=0
	for day:=range weekdays { tag,insertErr:=tx.Exec(r.Context(),`insert into appointments.provider_schedules(id,provider_id,branch_id,weekday,start_time,end_time,slot_minutes) select $1,$2,$3,$4,$5,$6,$7 where not exists(select 1 from appointments.provider_schedules where provider_id=$2 and branch_id=$3 and weekday=$4 and start_time=$5 and end_time=$6 and active)`,uuid.New(),in.ProviderID,in.BranchID,day,start,end,in.SlotMinutes);if insertErr!=nil{writeDBError(w,insertErr);return};created+=int(tag.RowsAffected()) }
	actor,_:=identity.From(r.Context());if _,err=tx.Exec(r.Context(),`insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,branch_id,outcome) values($1,$2,$3,'appointment.schedule_updated','provider_schedule',$4,'success')`,uuid.New(),actor.UserID,string(actor.Role),in.BranchID);err!=nil{writeDBError(w,err);return}
	if err=tx.Commit(r.Context());err!=nil{writeDBError(w,err);return}
	httpx.WriteJSON(w,201,map[string]any{"created":created})
}

func (s *Server) deleteProviderSchedule(w http.ResponseWriter, r *http.Request) {
	id,ok:=parseID(w,r);if !ok{return}
	tag,err:=s.DB.Exec(r.Context(),`delete from appointments.provider_schedules where id=$1`,id);if err!=nil{writeDBError(w,err);return};if tag.RowsAffected()==0{httpx.WriteProblem(w,404,"schedule_not_found","Schedule not found","Appointment hours were not found");return};w.WriteHeader(http.StatusNoContent)
}

var _ = pgx.ErrNoRows
