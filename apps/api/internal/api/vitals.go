package api

import (
	"net/http"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type vitalInput struct {
	Systolic     *int     `json:"systolic"`
	Diastolic    *int     `json:"diastolic"`
	HeartRate    *int     `json:"heart_rate"`
	TemperatureC *float64 `json:"temperature_c"`
	SpO2         *int     `json:"spo2"`
	WeightKg     *float64 `json:"weight_kg"`
	HeightCm     *float64 `json:"height_cm"`
}

func (s *Server) registerVitalsRoutes(r chi.Router) {
	r.Post("/visits/{id}/vitals", s.require(authz.VitalsWrite, s.recordVitals))
	r.Get("/patients/{id}/vitals", s.listVitals)
}
func (s *Server) recordVitals(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in vitalInput
	if httpx.Decode(r, &in) != nil {
		httpx.WriteProblem(w, 400, "invalid_json", "Invalid request", "Request body is invalid")
		return
	}
	if in.Systolic == nil && in.Diastolic == nil && in.HeartRate == nil && in.TemperatureC == nil && in.SpO2 == nil && in.WeightKg == nil && in.HeightCm == nil {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid observations", "At least one observation is required")
		return
	}
	var patientID uuid.UUID
	var status string
	var provider uuid.UUID
	err := s.DB.QueryRow(r.Context(), `select patient_id,status,provider_id from ehr.visits where id=$1 and branch_id=$2`, visitID, id.ActiveBranch).Scan(&patientID, &status, &provider)
	if err != nil || status != "open" {
		httpx.WriteProblem(w, 404, "visit_unavailable", "Not found", "Open visit was not found")
		return
	}
	if id.Role == identity.Doctor && provider != id.UserID {
		httpx.WriteProblem(w, 404, "visit_unavailable", "Not found", "Open visit was not found")
		return
	}
	vitalID := uuid.New()
	_, err = s.DB.Exec(r.Context(), `insert into vitals.vitals(id,patient_id,visit_id,recorded_by,systolic,diastolic,heart_rate,temperature_c,spo2,weight_kg,height_cm) values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, vitalID, patientID, visitID, id.UserID, in.Systolic, in.Diastolic, in.HeartRate, in.TemperatureC, in.SpO2, in.WeightKg, in.HeightCm)
	if err != nil {
		httpx.WriteProblem(w, 400, "invalid_vitals", "Invalid observations", "One or more values are outside the permitted range")
		return
	}
	if err = s.audit(r.Context(), id, "vitals.recorded", "visit", patientID, "success"); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": vitalID, "patient_id": patientID, "visit_id": visitID, "recorded_by": id.UserID, "recorded_at": time.Now().UTC(), "systolic": in.Systolic, "diastolic": in.Diastolic, "heart_rate": in.HeartRate, "temperature_c": in.TemperatureC, "spo2": in.SpO2, "weight_kg": in.WeightKg, "height_cm": in.HeightCm})
}
func (s *Server) listVitals(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	patientID, ok := parseID(w, r)
	if !ok {
		return
	}
	if !s.canAccessPatient(r, id, patientID) {
		httpx.WriteProblem(w, 404, "patient_not_found", "Not found", "Patient was not found")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select id,visit_id,recorded_by,recorded_at,systolic,diastolic,heart_rate,temperature_c,spo2,weight_kg,height_cm from vitals.vitals where patient_id=$1 order by recorded_at desc limit 200`, patientID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var vid, visitID, actor uuid.UUID
		var at time.Time
		var sys, dia, hr, spo2 *int
		var temp, weight, height *float64
		if err = rows.Scan(&vid, &visitID, &actor, &at, &sys, &dia, &hr, &temp, &spo2, &weight, &height); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": vid, "visit_id": visitID, "recorded_by": actor, "recorded_at": at, "systolic": sys, "diastolic": dia, "heart_rate": hr, "temperature_c": temp, "spo2": spo2, "weight_kg": weight, "height_cm": height})
	}
	_ = s.audit(r.Context(), id, "patient.vitals.read", "vitals", patientID, "success")
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
