package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type catalogDrugInput struct {
	Name        string `json:"name"`
	GenericName string `json:"generic_name"`
	Form        string `json:"form"`
	Strength    string `json:"strength"`
}

func (s *Server) importDrugCatalog(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	var input struct {
		Drugs []catalogDrugInput `json:"drugs"`
	}
	if httpx.Decode(r, &input) != nil || len(input.Drugs) == 0 || len(input.Drugs) > 500 {
		httpx.WriteProblem(w, 400, "invalid_catalog", "Invalid medicine catalog", "Upload a JSON catalog containing between 1 and 500 medicines")
		return
	}
	seen := make(map[string]struct{}, len(input.Drugs))
	for i := range input.Drugs {
		item := &input.Drugs[i]
		item.Name = strings.TrimSpace(item.Name)
		item.GenericName = strings.TrimSpace(item.GenericName)
		item.Form = strings.TrimSpace(item.Form)
		item.Strength = strings.TrimSpace(item.Strength)
		if item.Name == "" || item.GenericName == "" || item.Form == "" || len(item.Name) > 160 || len(item.GenericName) > 160 || len(item.Form) > 80 || len(item.Strength) > 80 {
			httpx.WriteProblem(w, 400, "invalid_catalog_item", "Invalid medicine", "Each medicine needs a name, generic name, and form; fields must fit their limits")
			return
		}
		key := strings.ToLower(item.Name + "\x00" + item.GenericName + "\x00" + item.Form + "\x00" + item.Strength)
		if _, ok := seen[key]; ok {
			httpx.WriteProblem(w, 400, "duplicate_catalog_item", "Duplicate medicine", "The uploaded catalog contains duplicate medicine entries")
			return
		}
		seen[key] = struct{}{}
	}

	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	created, linked := 0, 0
	for _, item := range input.Drugs {
		var drugID uuid.UUID
		err = tx.QueryRow(r.Context(), `select id from medications.drugs where lower(name)=lower($1) and lower(generic_name)=lower($2) and lower(form)=lower($3) and lower(coalesce(strength,''))=lower($4) order by created_at,id limit 1`, item.Name, item.GenericName, item.Form, item.Strength).Scan(&drugID)
		if errors.Is(err, pgx.ErrNoRows) {
			drugID = uuid.New()
			err = tx.QueryRow(r.Context(), `insert into medications.drugs(id,name,generic_name,form,strength) values($1,$2,$3,$4,nullif($5,'')) returning id`, drugID, item.Name, item.GenericName, item.Form, item.Strength).Scan(&drugID)
			if err == nil {
				created++
			}
		} else if err == nil {
			_, err = tx.Exec(r.Context(), `update medications.drugs set active=true,updated_at=now() where id=$1`, drugID)
		}
		if err != nil {
			writeDBError(w, err)
			return
		}
		tag, linkErr := tx.Exec(r.Context(), `insert into medications.branch_drugs(branch_id,drug_id,added_by) values($1,$2,$3) on conflict(branch_id,drug_id) do nothing`, id.ActiveBranch, drugID, id.UserID)
		if linkErr != nil {
			writeDBError(w, linkErr)
			return
		}
		linked += int(tag.RowsAffected())
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,branch_id,outcome) values($1,$2,$3,'medication.catalog_imported','drug_catalog',$4,'success')`, uuid.New(), id.UserID, string(id.Role), id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{"created": created, "linked": linked, "processed": len(input.Drugs), "branch_id": id.ActiveBranch})
}

type restockRequest struct {
	ID                uuid.UUID  `json:"id"`
	BranchID          uuid.UUID  `json:"branch_id"`
	DrugID            *uuid.UUID `json:"drug_id"`
	DrugName          string     `json:"drug_name"`
	RequestedQuantity int        `json:"requested_quantity"`
	Reason            string     `json:"reason"`
	Status            string     `json:"status"`
	ResolutionNote    *string    `json:"resolution_note"`
	RequestedBy       uuid.UUID  `json:"requested_by"`
	RequestedByName   string     `json:"requested_by_name"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (s *Server) listRestockRequests(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	if !authz.Allows(id.Role, authz.InventoryRead) && !authz.Allows(id.Role, authz.PrescriptionCreate) {
		httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role cannot view medicine restock requests")
		return
	}
	rows, err := s.DB.Query(r.Context(), `select rr.id,rr.branch_id,rr.drug_id,rr.drug_name,rr.requested_quantity,rr.reason,rr.status,rr.resolution_note,rr.requested_by,u.full_name,rr.created_at,rr.updated_at from medications.restock_requests rr join auth.users u on u.id=rr.requested_by where rr.branch_id=$1 and ($2::boolean or rr.requested_by=$3) order by case when rr.status='open' then 0 when rr.status='ordered' then 1 else 2 end,rr.created_at desc limit 200`, id.ActiveBranch, id.Role == identity.Admin, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []restockRequest{}
	for rows.Next() {
		var item restockRequest
		if err = rows.Scan(&item.ID, &item.BranchID, &item.DrugID, &item.DrugName, &item.RequestedQuantity, &item.Reason, &item.Status, &item.ResolutionNote, &item.RequestedBy, &item.RequestedByName, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, item)
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}

func (s *Server) createRestockRequest(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	if id.Role != identity.Doctor && id.Role != identity.Pharmacist {
		httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Only clinical and pharmacy teams can request medicine restocks")
		return
	}
	var input struct {
		DrugID            uuid.UUID `json:"drug_id"`
		DrugName          string    `json:"drug_name"`
		RequestedQuantity int       `json:"requested_quantity"`
		Reason            string    `json:"reason"`
	}
	if httpx.Decode(r, &input) != nil || input.RequestedQuantity < 1 || input.RequestedQuantity > 100000 || len(strings.TrimSpace(input.Reason)) < 5 || len(strings.TrimSpace(input.Reason)) > 1000 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid restock request", "Provide a medicine, positive requested quantity, and reason of at least five characters")
		return
	}
	input.DrugName = strings.TrimSpace(input.DrugName)
	if input.DrugID != uuid.Nil {
		var catalogName string
		err := s.DB.QueryRow(r.Context(), `select d.name from medications.drugs d where d.id=$1 and d.active and (exists(select 1 from medications.branch_drugs bd where bd.drug_id=d.id and bd.branch_id=$2) or exists(select 1 from medications.inventory_batches b where b.drug_id=d.id and b.branch_id=$2 and b.quantity_on_hand>0))`, input.DrugID, id.ActiveBranch).Scan(&catalogName)
		if err != nil {
			httpx.WriteProblem(w, 404, "drug_not_found", "Medicine not found", "Choose an active medicine or submit its name")
			return
		}
		input.DrugName = catalogName
	}
	if input.DrugName == "" || len(input.DrugName) > 160 {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid restock request", "Provide the medicine name")
		return
	}
	requestID := uuid.New()
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var drug any
	if input.DrugID != uuid.Nil {
		drug = input.DrugID
	}
	_, err = tx.Exec(r.Context(), `insert into medications.restock_requests(id,branch_id,drug_id,drug_name,requested_quantity,reason,requested_by) values($1,$2,$3,$4,$5,$6,$7)`, requestID, id.ActiveBranch, drug, input.DrugName, input.RequestedQuantity, strings.TrimSpace(input.Reason), id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `insert into notifications.notifications(id,user_id,kind,title,body,ref_type,ref_id) select gen_random_uuid(),u.id,'inventory_restock_requested',$2,$3,'restock_request',$1 from auth.users u join auth.user_branches ub on ub.user_id=u.id and ub.branch_id=$4 where u.role='admin' and u.status='active'`, requestID, "Medicine restock requested", input.DrugName+" · "+strings.TrimSpace(input.Reason), id.ActiveBranch)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into audit.audit_log(id,actor_id,actor_role,action,resource_type,resource_id,branch_id,outcome) values($1,$2,$3,'inventory.restock_requested','restock_request',$4,$5,'success')`, uuid.New(), id.UserID, string(id.Role), requestID, id.ActiveBranch); err != nil {
		writeDBError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": requestID, "status": "open", "branch_id": id.ActiveBranch, "drug_name": input.DrugName})
}

func (s *Server) updateRestockRequest(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	requestID, ok := parseID(w, r)
	if !ok {
		return
	}
	var input struct {
		Status         string `json:"status"`
		ResolutionNote string `json:"resolution_note"`
	}
	if httpx.Decode(r, &input) != nil || (input.Status != "ordered" && input.Status != "fulfilled" && input.Status != "declined") || (input.Status == "declined" && len(strings.TrimSpace(input.ResolutionNote)) < 5) {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid restock update", "Choose ordered, fulfilled, or declined; declined requests need a reason")
		return
	}
	tag, err := s.DB.Exec(r.Context(), `update medications.restock_requests set status=$3,resolution_note=nullif($4,''),resolved_by=case when $3 in ('fulfilled','declined') then $5 else null end,updated_at=now() where id=$1 and branch_id=$2 and status in ('open','ordered')`, requestID, id.ActiveBranch, input.Status, strings.TrimSpace(input.ResolutionNote), id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 404, "request_not_found", "Restock request unavailable", "The request was not found or has already been closed")
		return
	}
	_ = s.audit(r.Context(), id, "inventory.restock_request_updated", "restock_request", requestID, "success")
	httpx.WriteJSON(w, 200, map[string]any{"id": requestID, "status": input.Status})
}
