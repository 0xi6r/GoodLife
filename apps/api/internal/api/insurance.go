package api

import (
	"net/http"
	"strings"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (s *Server) registerInsuranceRoutes(r chi.Router) {
	r.Get("/claims", s.requireClaimRead(s.listClaims))
	r.Get("/claims/{id}", s.requireClaimRead(s.getClaim))
	r.Post("/claims/{id}/submit", s.require(authz.ClaimManage, s.submitClaim))
	r.Post("/claims/{id}/decide", s.require(authz.ClaimManage, s.decideClaim))
	r.Post("/claims/{id}/mark-paid", s.require(authz.ClaimManage, s.markClaimPaid))
}

func (s *Server) listClaims(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientFilter := any(nil)
	if id.Role == identity.Patient {
		patientFilter = id.PatientID
	} else if value := r.URL.Query().Get("patient"); value != "" && value != "me" {
		patient, err := uuid.Parse(value)
		if err != nil {
			httpx.WriteProblem(w, 400, "invalid_patient_id", "Invalid patient", "Provide a valid patient UUID")
			return
		}
		patientFilter = patient
	}
	rows, err := s.DB.Query(r.Context(), `select c.id,c.visit_id,c.patient_id,c.policy_id,c.status,c.total_minor,c.currency,c.rejection_reason,c.submitted_at,c.decided_at,c.paid_at,c.version,c.created_at from insurance.claims c where ($1::uuid is null or c.patient_id=$1) and ($2='' or c.status=$2) order by c.created_at desc limit 200`, patientFilter, r.URL.Query().Get("status"))
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var claim, visit, patient, policy uuid.UUID
		var status, currency string
		var amount int64
		var reason *string
		var submitted, decided, paid any
		var version int
		var created any
		if err = rows.Scan(&claim, &visit, &patient, &policy, &status, &amount, &currency, &reason, &submitted, &decided, &paid, &version, &created); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": claim, "visit_id": visit, "patient_id": patient, "policy_id": policy, "status": status, "total_minor": amount, "currency": strings.TrimSpace(currency), "version": version, "created_at": created, "rejection_reason": nil})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) getClaim(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	claimID, ok := parseID(w, r)
	if !ok {
		return
	}
	var visit, patient, policy uuid.UUID
	var status, currency string
	var amount int64
	var reason *string
	var version int
	err := s.DB.QueryRow(r.Context(), `select visit_id,patient_id,policy_id,status,total_minor,currency,rejection_reason,version from insurance.claims where id=$1 and ($2::uuid is null or patient_id=$2)`, claimID, patientFilter(id)).Scan(&visit, &patient, &policy, &status, &amount, &currency, &reason, &version)
	if err != nil {
		httpx.WriteProblem(w, 404, "claim_not_found", "Not found", "Claim was not found")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select id,source_type,source_id,description,quantity,amount_minor from insurance.claim_items where claim_id=$1 order by id`, claimID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var item, source uuid.UUID
		var kind, description string
		var quantity int
		var total int64
		if err = rows.Scan(&item, &kind, &source, &description, &quantity, &total); err != nil {
			writeDBError(w, err)
			return
		}
		items = append(items, map[string]any{"id": item, "source_type": kind, "source_id": source, "description": description, "quantity": quantity, "amount_minor": total})
	}
	httpx.WriteJSON(w, 200, map[string]any{"id": claimID, "visit_id": visit, "patient_id": patient, "policy_id": policy, "status": status, "total_minor": amount, "currency": strings.TrimSpace(currency), "rejection_reason": reason, "version": version, "items": items})
}
func patientFilter(id identity.Identity) any {
	if id.Role == identity.Patient {
		return id.PatientID
	}
	return nil
}

func (s *Server) submitClaim(w http.ResponseWriter, r *http.Request) {
	s.transitionClaim(w, r, "submitted")
}
func (s *Server) decideClaim(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if httpx.Decode(r, &in) != nil || (in.Decision != "approved" && in.Decision != "rejected") || (in.Decision == "rejected" && len(strings.TrimSpace(in.Reason)) < 5) {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid decision", "Decision must be approved or rejected with a reason for rejection")
		return
	}
	s.transitionClaimWithReason(w, r, in.Decision, strings.TrimSpace(in.Reason))
}
func (s *Server) markClaimPaid(w http.ResponseWriter, r *http.Request) {
	s.transitionClaim(w, r, "paid")
}
func (s *Server) transitionClaim(w http.ResponseWriter, r *http.Request, next string) {
	s.transitionClaimWithReason(w, r, next, "")
}
func (s *Server) transitionClaimWithReason(w http.ResponseWriter, r *http.Request, next, reason string) {
	id, _ := identity.From(r.Context())
	claimID, ok := parseID(w, r)
	if !ok {
		return
	}
	query := `update insurance.claims set status=$2,rejection_reason=nullif($3,''),submitted_at=case when $2='submitted' then now() else submitted_at end,decided_at=case when $2 in ('approved','rejected') then now() else decided_at end,paid_at=case when $2='paid' then now() else paid_at end,version=version+1,updated_at=now() where id=$1 and status=$4 returning version`
	expected := map[string]string{"submitted": "draft", "approved": "submitted", "rejected": "submitted", "paid": "approved"}[next]
	var version int
	err := s.DB.QueryRow(r.Context(), query, claimID, next, reason, expected).Scan(&version)
	if err != nil {
		httpx.WriteProblem(w, 409, "invalid_claim_transition", "Conflict", "Claim is not in a state that permits this action")
		return
	}
	_, _ = s.DB.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,outcome) values($1,$2,$3,$4,'claim',$5,'success')`, uuid.New(), id.UserID, string(id.Role), "claim."+next, claimID)
	httpx.WriteJSON(w, 200, map[string]any{"id": claimID, "status": next, "version": version})
}
