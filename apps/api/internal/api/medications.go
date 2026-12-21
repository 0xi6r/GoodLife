package api

import (
	"encoding/json"
	"errors"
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

func (s *Server) registerMedicationRoutes(r chi.Router) {
	r.Get("/drugs", s.requireDrugRead(s.listDrugs))
	r.Post("/drugs/import", s.require(authz.BranchManage, s.importDrugCatalog))
	r.Get("/inventory", s.require(authz.InventoryRead, s.listInventory))
	r.Get("/inventory/alerts", s.require(authz.InventoryRead, s.inventoryAlerts))
	r.Post("/inventory/receive", s.require(authz.InventoryManage, s.receiveStock))
	r.Post("/inventory/{id}/adjust", s.require(authz.InventoryManage, s.adjustStock))
	r.Get("/inventory/restock-requests", s.listRestockRequests)
	r.Post("/inventory/restock-requests", s.createRestockRequest)
	r.Patch("/inventory/restock-requests/{id}", s.require(authz.BranchManage, s.updateRestockRequest))
	r.Get("/prescriptions", s.requirePrescriptionRead(s.listPrescriptions))
	r.Get("/prescriptions/{id}", s.requirePrescriptionRead(s.getPrescription))
	r.Post("/visits/{id}/prescriptions:validate", s.require(authz.PrescriptionCreate, s.validatePrescription))
	r.Post("/visits/{id}/prescriptions", s.require(authz.PrescriptionCreate, s.createPrescription))
	r.Post("/prescriptions/{id}/dispense", s.require(authz.Dispense, s.dispense))
}

func (s *Server) listDrugs(w http.ResponseWriter, r *http.Request) {
	identityValue, _ := identity.From(r.Context())
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := s.DB.Query(r.Context(), `select d.id,d.name,d.generic_name,d.form,d.strength,d.active from medications.drugs d where d.active and ($1='' or d.name ilike '%'||$1||'%' or d.generic_name ilike '%'||$1||'%') and (exists(select 1 from medications.branch_drugs bd where bd.drug_id=d.id and bd.branch_id=$2) or exists(select 1 from medications.inventory_batches b where b.drug_id=d.id and b.branch_id=$2 and b.quantity_on_hand>0)) order by d.name limit 100`, q, identityValue.ActiveBranch)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var name, generic, form string
		var strength *string
		var active bool
		if err = rows.Scan(&id, &name, &generic, &form, &strength, &active); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": id, "name": name, "generic_name": generic, "form": form, "strength": strength, "active": active})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func (s *Server) listInventory(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	q := strings.TrimSpace(r.URL.Query().Get("drug"))
	rows, err := s.DB.Query(r.Context(), `select b.id,b.drug_id,d.name,d.generic_name,b.batch_no,b.expiry_date,b.quantity_on_hand,b.reorder_level from medications.inventory_batches b join medications.drugs d on d.id=b.drug_id where b.branch_id=$1 and ($2='' or d.name ilike '%'||$2||'%' or d.generic_name ilike '%'||$2||'%') order by d.name,b.expiry_date limit 300`, id.ActiveBranch, q)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var bid, did uuid.UUID
		var name, generic, batch string
		var expiry time.Time
		var stock, reorder int
		if err = rows.Scan(&bid, &did, &name, &generic, &batch, &expiry, &stock, &reorder); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": bid, "drug_id": did, "drug_name": name, "generic_name": generic, "batch_no": batch, "expiry_date": expiry.Format("2006-01-02"), "quantity_on_hand": stock, "reorder_level": reorder})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func (s *Server) inventoryAlerts(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	rows, err := s.DB.Query(r.Context(), `select b.id,d.name,b.batch_no,b.expiry_date,b.quantity_on_hand,b.reorder_level,case when b.expiry_date<current_date then 'expired' when b.expiry_date<=current_date+60 then 'expiring' else 'low_stock' end from medications.inventory_batches b join medications.drugs d on d.id=b.drug_id where b.branch_id=$1 and (b.quantity_on_hand<=b.reorder_level or b.expiry_date<=current_date+60) order by b.expiry_date`, id.ActiveBranch)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var bid uuid.UUID
		var name, batch, kind string
		var expiry time.Time
		var stock, reorder int
		if err = rows.Scan(&bid, &name, &batch, &expiry, &stock, &reorder, &kind); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": bid, "drug_name": name, "batch_no": batch, "expiry_date": expiry.Format("2006-01-02"), "quantity_on_hand": stock, "reorder_level": reorder, "kind": kind})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

type receiveStockInput struct {
	DrugID       uuid.UUID `json:"drug_id"`
	BatchNo      string    `json:"batch_no"`
	ExpiryDate   string    `json:"expiry_date"`
	Quantity     int       `json:"quantity"`
	ReorderLevel int       `json:"reorder_level"`
}

func (s *Server) receiveStock(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	var in receiveStockInput
	if httpx.Decode(r, &in) != nil || in.DrugID == uuid.Nil || strings.TrimSpace(in.BatchNo) == "" || in.Quantity < 1 || in.ReorderLevel < 0 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid stock receipt", "Drug, batch, positive quantity, and valid reorder level are required")
		return
	}
	expiry, err := time.Parse("2006-01-02", in.ExpiryDate)
	if err != nil || !expiry.After(time.Now()) {
		httpx.WriteProblem(w, 400, "invalid_expiry", "Invalid stock receipt", "Expiry date must be in the future")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `insert into medications.branch_drugs(branch_id,drug_id,added_by) values($1,$2,$3) on conflict(branch_id,drug_id) do nothing`, id.ActiveBranch, in.DrugID, id.UserID); err != nil {
		writeDBError(w, err)
		return
	}
	batchID := uuid.New()
	err = tx.QueryRow(r.Context(), `insert into medications.inventory_batches(id,branch_id,drug_id,batch_no,expiry_date,quantity_on_hand,reorder_level) values($1,$2,$3,$4,$5,$6,$7) on conflict(branch_id,drug_id,batch_no) do update set quantity_on_hand=medications.inventory_batches.quantity_on_hand+excluded.quantity_on_hand,reorder_level=excluded.reorder_level,expiry_date=excluded.expiry_date,version=medications.inventory_batches.version+1,updated_at=now() returning id`, batchID, id.ActiveBranch, in.DrugID, strings.TrimSpace(in.BatchNo), expiry, in.Quantity, in.ReorderLevel).Scan(&batchID)
	if err != nil {
		httpx.WriteProblem(w, 400, "invalid_stock_receipt", "Invalid stock receipt", "Drug or batch could not be received")
		return
	}
	_, err = tx.Exec(r.Context(), `insert into medications.stock_movements(id,batch_id,kind,quantity,reason,actor_id) values($1,$2,'receive',$3,'Stock received',$4)`, uuid.New(), batchID, in.Quantity, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,branch_id,outcome) values($1,$2,$3,'inventory.received','inventory_batch',$4,$5,'success')`, uuid.New(), id.UserID, string(id.Role), batchID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": batchID, "branch_id": id.ActiveBranch, "drug_id": in.DrugID, "batch_no": in.BatchNo, "expiry_date": in.ExpiryDate, "quantity_on_hand": in.Quantity, "reorder_level": in.ReorderLevel})
}
func (s *Server) adjustStock(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	batchID, ok := parseID(w, r)
	if !ok {
		return
	}
	var in struct {
		Delta  int    `json:"delta"`
		Reason string `json:"reason"`
	}
	if httpx.Decode(r, &in) != nil || in.Delta == 0 || len(strings.TrimSpace(in.Reason)) < 5 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid adjustment", "A nonzero delta and reason of at least five characters are required")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var stock int
	err = tx.QueryRow(r.Context(), `select quantity_on_hand from medications.inventory_batches where id=$1 and branch_id=$2 for update`, batchID, id.ActiveBranch).Scan(&stock)
	if err != nil || stock+in.Delta < 0 {
		httpx.WriteProblem(w, 409, "insufficient_stock", "Stock unavailable", "Adjustment would result in negative stock")
		return
	}
	_, err = tx.Exec(r.Context(), `update medications.inventory_batches set quantity_on_hand=quantity_on_hand+$2,version=version+1,updated_at=now() where id=$1`, batchID, in.Delta)
	if err != nil {
		writeDBError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `insert into medications.stock_movements(id,batch_id,kind,quantity,reason,actor_id) values($1,$2,'adjust',$3,$4,$5)`, uuid.New(), batchID, in.Delta, strings.TrimSpace(in.Reason), id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,branch_id,outcome) values($1,$2,$3,'inventory.adjusted','inventory_batch',$4,$5,'success')`, uuid.New(), id.UserID, string(id.Role), batchID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}

type prescriptionItemInput struct {
	DrugID       uuid.UUID `json:"drug_id"`
	Dose         string    `json:"dose"`
	Frequency    string    `json:"frequency"`
	DurationDays int       `json:"duration_days"`
	Quantity     int       `json:"quantity"`
	Instructions string    `json:"instructions"`
}
type prescriptionInput struct {
	Items          []prescriptionItemInput `json:"items"`
	OverrideReason string                  `json:"override_reason"`
}
type warning struct {
	ItemIndex int    `json:"item_index"`
	Type      string `json:"type"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
}

func (s *Server) prescriptionWarnings(r *http.Request, visitID uuid.UUID, items []prescriptionItemInput) ([]warning, error) {
	var patientID uuid.UUID
	if err := s.DB.QueryRow(r.Context(), `select patient_id from ehr.visits where id=$1`, visitID).Scan(&patientID); err != nil {
		return nil, err
	}
	warnings := []warning{}
	for index, item := range items {
		var name, generic string
		if err := s.DB.QueryRow(r.Context(), `select name,generic_name from medications.drugs where id=$1 and active`, item.DrugID).Scan(&name, &generic); err != nil {
			return nil, err
		}
		rows, err := s.DB.Query(r.Context(), `select substance,severity from ehr.allergies where patient_id=$1 and status='active'`, patientID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var substance, severity string
			if err = rows.Scan(&substance, &severity); err != nil {
				rows.Close()
				return nil, err
			}
			if strings.Contains(strings.ToLower(name+" "+generic), strings.ToLower(substance)) || strings.Contains(strings.ToLower(substance), strings.ToLower(generic)) {
				warnings = append(warnings, warning{ItemIndex: index, Type: "allergy", Severity: severity, Message: "A recorded allergy may be related to this medicine"})
			}
		}
		rows.Close()
	}
	return warnings, nil
}
func decodePrescription(r *http.Request) (prescriptionInput, error) {
	var in prescriptionInput
	err := httpx.Decode(r, &in)
	if err != nil {
		return in, err
	}
	if len(in.Items) == 0 || len(in.Items) > 50 {
		return in, errors.New("invalid item count")
	}
	for _, item := range in.Items {
		if item.DrugID == uuid.Nil || strings.TrimSpace(item.Dose) == "" || strings.TrimSpace(item.Frequency) == "" || item.DurationDays < 1 || item.Quantity < 1 {
			return in, errors.New("invalid prescription item")
		}
	}
	return in, nil
}
func (s *Server) validatePrescription(w http.ResponseWriter, r *http.Request) {
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	in, err := decodePrescription(r)
	if err != nil {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid prescription", "Provide valid medicine, dose, frequency, duration, and quantity for each item")
		return
	}
	warnings, err := s.prescriptionWarnings(r, visitID, in.Items)
	if err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{"warnings": warnings})
}
func (s *Server) createPrescription(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	visitID, ok := parseID(w, r)
	if !ok {
		return
	}
	in, err := decodePrescription(r)
	if err != nil {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid prescription", "Provide valid medicine, dose, frequency, duration, and quantity for each item")
		return
	}
	var patientID, providerID uuid.UUID
	var status string
	err = s.DB.QueryRow(r.Context(), `select patient_id,provider_id,status from ehr.visits where id=$1 and branch_id=$2`, visitID, id.ActiveBranch).Scan(&patientID, &providerID, &status)
	if err != nil || providerID != id.UserID || status != "open" {
		httpx.WriteProblem(w, 404, "visit_not_available", "Not found", "Open visit was not found")
		return
	}
	warnings, err := s.prescriptionWarnings(r, visitID, in.Items)
	if err != nil {
		writeDBError(w, err)
		return
	}
	severe := false
	for _, item := range warnings {
		if item.Severity == "severe" {
			severe = true
		}
	}
	if severe && len(strings.TrimSpace(in.OverrideReason)) < 10 {
		httpx.WriteProblem(w, 409, "allergy_conflict", "Safety review required", "A severe allergy warning requires a documented override reason")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	warningsJSON, _ := json.Marshal(warnings)
	prescriptionID := uuid.New()
	_, err = tx.Exec(r.Context(), `insert into medications.prescriptions(id,visit_id,patient_id,prescriber_id,branch_id,status,warnings,override_reason,expires_at) values($1,$2,$3,$4,$5,'issued',$6,$7,now()+interval '30 days')`, prescriptionID, visitID, patientID, id.UserID, id.ActiveBranch, warningsJSON, nullIfEmpty(in.OverrideReason))
	if err != nil {
		writeDBError(w, err)
		return
	}
	for _, item := range in.Items {
		_, err = tx.Exec(r.Context(), `insert into medications.prescription_items(id,prescription_id,drug_id,dose,frequency,duration_days,quantity,instructions) values($1,$2,$3,$4,$5,$6,$7,nullif($8,''))`, uuid.New(), prescriptionID, item.DrugID, strings.TrimSpace(item.Dose), strings.TrimSpace(item.Frequency), item.DurationDays, item.Quantity, strings.TrimSpace(item.Instructions))
		if err != nil {
			writeDBError(w, err)
			return
		}
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'prescription.issued','prescription',$4,$5,$6,'success')`, uuid.New(), id.UserID, string(id.Role), prescriptionID, patientID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": prescriptionID, "visit_id": visitID, "patient_id": patientID, "status": "issued", "warnings": warnings, "version": 1})
}

func (s *Server) listPrescriptions(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	rows, err := s.DB.Query(r.Context(), `select p.id,p.patient_id,p.prescriber_id,p.branch_id,p.status,p.created_at,p.version from medications.prescriptions p where ($1::uuid is null or p.branch_id=$1) and ($2::uuid is null or p.patient_id=$2) and ($3='' or p.status=any(string_to_array($3,','))) order by p.created_at desc limit 200`, branchUUID(id), patientUUID(id), r.URL.Query().Get("status"))
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var pid, patient, prescriber, branch uuid.UUID
		var status string
		var created time.Time
		var version int
		if err = rows.Scan(&pid, &patient, &prescriber, &branch, &status, &created, &version); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": pid, "patient_id": patient, "prescriber_id": prescriber, "branch_id": branch, "status": status, "created_at": created, "version": version})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func branchUUID(id identity.Identity) any {
	if id.Role == identity.Patient {
		return nil
	}
	return id.ActiveBranch
}
func patientUUID(id identity.Identity) any {
	if id.Role == identity.Patient {
		return id.PatientID
	}
	return nil
}
func (s *Server) getPrescription(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	prescriptionID, ok := parseID(w, r)
	if !ok {
		return
	}
	var patientID, branchID uuid.UUID
	var prescriber uuid.UUID
	var status string
	var warnings []byte
	var version int
	err := s.DB.QueryRow(r.Context(), `select patient_id,branch_id,prescriber_id,status,warnings,version from medications.prescriptions where id=$1`, prescriptionID).Scan(&patientID, &branchID, &prescriber, &status, &warnings, &version)
	if err != nil || (id.Role != identity.Patient && branchID != id.ActiveBranch) || (id.Role == identity.Patient && patientID != id.PatientID) {
		httpx.WriteProblem(w, 404, "prescription_not_found", "Not found", "Prescription was not found")
		return
	}
	var patient map[string]any
	if id.Role == identity.Pharmacist {
		var first, last, sex string
		var age int
		if err = s.DB.QueryRow(r.Context(), `select first_name,last_name,sex,date_part('year',age(dob))::int from ehr.patients where id=$1`, patientID).Scan(&first, &last, &sex, &age); err == nil {
			patient = map[string]any{"id": patientID, "full_name": strings.TrimSpace(first + " " + last), "sex": sex, "age": age}
		}
	}
	items := []map[string]any{}
	rows, err := s.DB.Query(r.Context(), `select i.id,i.drug_id,d.name,i.dose,i.frequency,i.duration_days,i.quantity,i.quantity_dispensed,i.instructions from medications.prescription_items i join medications.drugs d on d.id=i.drug_id where i.prescription_id=$1`, prescriptionID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	for rows.Next() {
		var itemID, drugID uuid.UUID
		var name, dose, frequency string
		var duration, quantity, dispensed int
		var instructions *string
		if err = rows.Scan(&itemID, &drugID, &name, &dose, &frequency, &duration, &quantity, &dispensed, &instructions); err != nil {
			rows.Close()
			writeDBError(w, err)
			return
		}
		entry := map[string]any{"id": itemID, "drug": map[string]any{"id": drugID, "name": name}, "dose": dose, "frequency": frequency, "duration_days": duration, "quantity": quantity, "quantity_dispensed": dispensed, "instructions": instructions}
		if id.Role == identity.Pharmacist {
			batches, queryErr := s.DB.Query(r.Context(), `select id,batch_no,expiry_date,quantity_on_hand from medications.inventory_batches where branch_id=$1 and drug_id=$2 and quantity_on_hand>0 and expiry_date>=current_date order by expiry_date limit 10`, branchID, drugID)
			if queryErr == nil {
				suggested := []map[string]any{}
				for batches.Next() {
					var bid uuid.UUID
					var batch string
					var expiry time.Time
					var stock int
					if batches.Scan(&bid, &batch, &expiry, &stock) == nil {
						suggested = append(suggested, map[string]any{"batch_id": bid, "batch_no": batch, "expiry_date": expiry.Format("2006-01-02"), "quantity_on_hand": stock})
					}
				}
				batches.Close()
				entry["suggested_batches"] = suggested
			}
		}
		items = append(items, entry)
	}
	rows.Close()
	var warningList any
	_ = json.Unmarshal(warnings, &warningList)
	httpx.WriteJSON(w, 200, map[string]any{"id": prescriptionID, "status": status, "version": version, "patient": patient, "warnings": warningList, "items": items})
}

type dispenseLine struct {
	ItemID         uuid.UUID `json:"item_id"`
	BatchID        uuid.UUID `json:"batch_id"`
	Quantity       int       `json:"quantity"`
	WarningAckNote string    `json:"warning_ack_note"`
}

func (s *Server) dispense(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	prescriptionID, ok := parseID(w, r)
	if !ok {
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		httpx.WriteProblem(w, 400, "idempotency_key_required", "Request key required", "Provide Idempotency-Key for dispensing")
		return
	}
	var in struct {
		Lines []dispenseLine `json:"lines"`
	}
	if httpx.Decode(r, &in) != nil || len(in.Lines) == 0 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid dispensing request", "At least one dispensing line is required")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var patientID, branchID uuid.UUID
	var status string
	var warnings []byte
	if err = tx.QueryRow(r.Context(), `select patient_id,branch_id,status,warnings from medications.prescriptions where id=$1 for update`, prescriptionID).Scan(&patientID, &branchID, &status, &warnings); err != nil || branchID != id.ActiveBranch {
		httpx.WriteProblem(w, 404, "prescription_not_found", "Not found", "Prescription was not found")
		return
	}
	if status != "issued" && status != "partially_dispensed" {
		httpx.WriteProblem(w, 409, "invalid_transition", "Conflict", "Prescription cannot be dispensed in its current state")
		return
	}
	var warningsList []warning
	_ = json.Unmarshal(warnings, &warningsList)
	hasWarnings := len(warningsList) > 0
	for _, line := range in.Lines {
		if line.ItemID == uuid.Nil || line.BatchID == uuid.Nil || line.Quantity < 1 {
			httpx.WriteProblem(w, 400, "validation_failed", "Invalid dispensing line", "Item, batch, and positive quantity are required")
			return
		}
		if hasWarnings && len(strings.TrimSpace(line.WarningAckNote)) < 5 {
			httpx.WriteProblem(w, 409, "warning_ack_required", "Safety review required", "Add a note confirming warning review")
			return
		}
		var already int
		err = tx.QueryRow(r.Context(), `select quantity from medications.dispensations where idempotency_key=$1 and prescription_item_id=$2`, key, line.ItemID).Scan(&already)
		if err == nil {
			if already != line.Quantity {
				httpx.WriteProblem(w, 409, "idempotency_replay_mismatch", "Conflict", "Idempotency key was used with a different request")
				return
			}
			continue
		}
		if err != pgx.ErrNoRows {
			writeDBError(w, err)
			return
		}
		var drugID uuid.UUID
		var quantity, dispensed int
		err = tx.QueryRow(r.Context(), `select drug_id,quantity,quantity_dispensed from medications.prescription_items where id=$1 and prescription_id=$2 for update`, line.ItemID, prescriptionID).Scan(&drugID, &quantity, &dispensed)
		if err != nil || dispensed+line.Quantity > quantity {
			httpx.WriteProblem(w, 409, "invalid_quantity", "Invalid quantity", "Dispensing quantity exceeds the remaining prescription")
			return
		}
		var stock int
		var expiry time.Time
		err = tx.QueryRow(r.Context(), `select quantity_on_hand,expiry_date from medications.inventory_batches where id=$1 and drug_id=$2 and branch_id=$3 for update`, line.BatchID, drugID, branchID).Scan(&stock, &expiry)
		if err != nil || expiry.Before(time.Now()) || stock < line.Quantity {
			httpx.WriteProblem(w, 409, "insufficient_stock", "Stock unavailable", "Selected batch is expired or does not have enough stock")
			return
		}
		_, err = tx.Exec(r.Context(), `update medications.inventory_batches set quantity_on_hand=quantity_on_hand-$2,version=version+1,updated_at=now() where id=$1`, line.BatchID, line.Quantity)
		if err != nil {
			writeDBError(w, err)
			return
		}
		_, err = tx.Exec(r.Context(), `update medications.prescription_items set quantity_dispensed=quantity_dispensed+$2 where id=$1`, line.ItemID, line.Quantity)
		if err != nil {
			writeDBError(w, err)
			return
		}
		_, err = tx.Exec(r.Context(), `insert into medications.dispensations(id,prescription_item_id,batch_id,pharmacist_id,quantity,warning_ack_note,idempotency_key) values($1,$2,$3,$4,$5,nullif($6,''),$7)`, uuid.New(), line.ItemID, line.BatchID, id.UserID, line.Quantity, strings.TrimSpace(line.WarningAckNote), key)
		if err != nil {
			writeDBError(w, err)
			return
		}
		_, err = tx.Exec(r.Context(), `insert into medications.stock_movements(id,batch_id,kind,quantity,reference_type,reference_id,actor_id) values($1,$2,'dispense',$3,'prescription',$4,$5)`, uuid.New(), line.BatchID, -line.Quantity, prescriptionID, id.UserID)
		if err != nil {
			writeDBError(w, err)
			return
		}
	}
	var remaining int
	if err = tx.QueryRow(r.Context(), `select coalesce(sum(quantity-quantity_dispensed),0) from medications.prescription_items where prescription_id=$1`, prescriptionID).Scan(&remaining); err != nil {
		writeDBError(w, err)
		return
	}
	next := "partially_dispensed"
	if remaining == 0 {
		next = "dispensed"
	}
	_, err = tx.Exec(r.Context(), `update medications.prescriptions set status=$2,version=version+1,updated_at=now() where id=$1`, prescriptionID, next)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,outcome) values($1,$2,$3,'prescription.dispensed','prescription',$4,$5,$6,'success')`, uuid.New(), id.UserID, string(id.Role), prescriptionID, patientID, branchID); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{"id": prescriptionID, "status": next, "version": 1})
}

var _ = strconv.Itoa
