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
)

func (s *Server) registerLabRoutes(r chi.Router) {
	r.Get("/lab/tests", s.require(authz.LabRead, s.listLabTests))
	r.Get("/lab/orders", s.require(authz.LabRead, s.listLabOrders))
	r.Post("/visits/{id}/lab-orders", s.require(authz.LabOrder, s.createLabOrder))
	r.Get("/lab/orders/{id}", s.requireLabRead(s.getLabOrder))
	r.Post("/lab/orders/{id}/results", s.require(authz.LabResultWrite, s.recordLabResults))
	r.Post("/lab/orders/{id}/release", s.require(authz.LabResultRelease, s.releaseLabResults))
}

func (s *Server) listLabTests(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `select id,code,name,specimen,unit,ref_low,ref_high,ref_text from lab.lab_tests where active order by name`)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var code, name string
		var specimen, unit, refText *string
		var low, high *float64
		if err = rows.Scan(&id, &code, &name, &specimen, &unit, &low, &high, &refText); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": id, "code": code, "name": name, "specimen": specimen, "unit": unit, "reference_low": low, "reference_high": high, "reference_text": refText})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) listLabOrders(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	rows, err := s.DB.Query(r.Context(), `select id,visit_id,patient_id,ordered_by,branch_id,priority,status,clinical_info,created_at,version from lab.lab_orders where branch_id=$1 order by created_at desc limit 200`, id.ActiveBranch)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var order, visit, patient, actor, branch uuid.UUID
		var priority, status string
		var info *string
		var created time.Time
		var version int
		if err = rows.Scan(&order, &visit, &patient, &actor, &branch, &priority, &status, &info, &created, &version); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": order, "visit_id": visit, "patient_id": patient, "ordered_by": actor, "branch_id": branch, "priority": priority, "status": status, "clinical_info": info, "created_at": created, "version": version})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) createLabOrder(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Priority     string      `json:"priority"`
		ClinicalInfo string      `json:"clinical_info"`
		TestIDs      []uuid.UUID `json:"test_ids"`
	}
	if httpx.Decode(r, &in) != nil || len(in.TestIDs) == 0 || len(in.TestIDs) > 50 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid lab order", "Select one or more tests")
		return
	}
	if in.Priority == "" {
		in.Priority = "routine"
	}
	if in.Priority != "routine" && in.Priority != "urgent" {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid lab order", "Priority must be routine or urgent")
		return
	}
	var patientID, provider uuid.UUID
	var status string
	err := s.DB.QueryRow(r.Context(), `select patient_id,provider_id,status from ehr.visits where id=$1 and branch_id=$2`, visitID, id.ActiveBranch).Scan(&patientID, &provider, &status)
	if err != nil || status != "open" || provider != id.UserID {
		httpx.WriteProblem(w, 404, "visit_not_found", "Not found", "Open visit was not found")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	orderID := uuid.New()
	_, err = tx.Exec(r.Context(), `insert into lab.lab_orders(id,visit_id,patient_id,ordered_by,branch_id,priority,clinical_info) values($1,$2,$3,$4,$5,$6,nullif($7,''))`, orderID, visitID, patientID, id.UserID, id.ActiveBranch, in.Priority, strings.TrimSpace(in.ClinicalInfo))
	if err != nil {
		writeDBError(w, err)
		return
	}
	for _, testID := range in.TestIDs {
		if _, err = tx.Exec(r.Context(), `insert into lab.lab_order_items(id,order_id,test_id,status) select $1,$2,id,'ordered' from lab.lab_tests where id=$3 and active`, uuid.New(), orderID, testID); err != nil {
			writeDBError(w, err)
			return
		}
	}
	var count int
	if err = tx.QueryRow(r.Context(), `select count(*) from lab.lab_order_items where order_id=$1`, orderID).Scan(&count); err != nil || count != len(in.TestIDs) {
		httpx.WriteProblem(w, 400, "invalid_test", "Invalid lab order", "One or more selected tests are unavailable")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": orderID, "visit_id": visitID, "patient_id": patientID, "status": "ordered", "priority": in.Priority, "version": 1})
}

func (s *Server) getLabOrder(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	orderID, ok := parseID(w, r)
	if !ok {
		return
	}
	var patientID, branch uuid.UUID
	var status string
	var info *string
	var created time.Time
	var version int
	err := s.DB.QueryRow(r.Context(), `select patient_id,branch_id,status,clinical_info,created_at,version from lab.lab_orders where id=$1`, orderID).Scan(&patientID, &branch, &status, &info, &created, &version)
	if err != nil || (id.Role == identity.Patient && patientID != id.PatientID) || (id.Role != identity.Patient && branch != id.ActiveBranch) {
		httpx.WriteProblem(w, 404, "lab_order_not_found", "Not found", "Lab order was not found")
		return
	}
	items := []map[string]any{}
	query := `select i.id,i.test_id,t.code,t.name,t.unit,i.status,i.result_value,i.result_text,i.flag,i.reference_range,i.released_at from lab.lab_order_items i join lab.lab_tests t on t.id=i.test_id where i.order_id=$1 order by t.name`
	rows, err := s.DB.Query(r.Context(), query, orderID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var item, test uuid.UUID
		var code, name, status string
		var unit, value, textValue, flag, reference *string
		var released *time.Time
		if err = rows.Scan(&item, &test, &code, &name, &unit, &status, &value, &textValue, &flag, &reference, &released); err != nil {
			writeDBError(w, err)
			return
		}
		entry := map[string]any{"id": item, "test_id": test, "code": code, "name": name, "unit": unit, "status": status}
		if id.Role != identity.Patient || released != nil {
			entry["result_value"] = value
			entry["result_text"] = textValue
			entry["flag"] = flag
			entry["reference_range"] = reference
			entry["released_at"] = released
		}
		items = append(items, entry)
	}
	httpx.WriteJSON(w, 200, map[string]any{"id": orderID, "patient_id": patientID, "branch_id": branch, "status": status, "clinical_info": info, "created_at": created, "version": version, "items": items})
}

func (s *Server) recordLabResults(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	orderID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Items []struct {
			ItemID    uuid.UUID `json:"item_id"`
			Value     *string   `json:"result_value"`
			Text      *string   `json:"result_text"`
			Flag      string    `json:"flag"`
			Reference string    `json:"reference_range"`
		} `json:"items"`
	}
	if httpx.Decode(r, &in) != nil || len(in.Items) == 0 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid results", "Provide one or more result items")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var branch uuid.UUID
	var current string
	if err = tx.QueryRow(r.Context(), `select branch_id,status from lab.lab_orders where id=$1 for update`, orderID).Scan(&branch, &current); err != nil || branch != id.ActiveBranch || current == "cancelled" {
		httpx.WriteProblem(w, 404, "lab_order_not_found", "Not found", "Lab order was not found")
		return
	}
	for _, item := range in.Items {
		if item.ItemID == uuid.Nil || (item.Value == nil && item.Text == nil) {
			httpx.WriteProblem(w, 400, "validation_failed", "Invalid result", "Each result needs an item and value or text")
			return
		}
		tag, execErr := tx.Exec(r.Context(), `update lab.lab_order_items set result_value=$3,result_text=$4,flag=nullif($5,''),reference_range=nullif($6,''),status='resulted',resulted_by=$2,resulted_at=now() where id=$1 and order_id=$7`, item.ItemID, id.UserID, item.Value, item.Text, item.Flag, item.Reference, orderID)
		if execErr != nil || tag.RowsAffected() != 1 {
			httpx.WriteProblem(w, 404, "lab_item_not_found", "Not found", "A selected test item was not found")
			return
		}
	}
	_, err = tx.Exec(r.Context(), `update lab.lab_orders set status='resulted',version=version+1,updated_at=now() where id=$1`, orderID)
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

func (s *Server) releaseLabResults(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	orderID, ok := parseID(w, r)
	if !ok {
		return
	}
	tag, err := s.DB.Exec(r.Context(), `update lab.lab_order_items set released_at=now(),released_by=$2 where order_id=$1 and status='resulted' and released_at is null`, orderID, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 409, "no_results_to_release", "Conflict", "No unreleased results are available")
		return
	}
	_, err = s.DB.Exec(r.Context(), `update lab.lab_orders set version=version+1,updated_at=now() where id=$1`, orderID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}
