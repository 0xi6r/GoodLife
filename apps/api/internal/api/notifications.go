package api

import (
	"net/http"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/google/uuid"
)

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	rows, err := s.DB.Query(r.Context(), `select id,kind,title,body,ref_type,ref_id,read_at,created_at from notifications.notifications where user_id=$1 order by created_at desc limit 100`, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var notification uuid.UUID
		var kind, title string
		var body, refType *string
		var refID *uuid.UUID
		var readAt *time.Time
		var created time.Time
		if err = rows.Scan(&notification, &kind, &title, &body, &refType, &refID, &readAt, &created); err != nil {
			writeDBError(w, err)
			return
		}
		data = append(data, map[string]any{"id": notification, "kind": kind, "title": title, "body": body, "ref_type": refType, "ref_id": refID, "read_at": readAt, "created_at": created})
	}
	httpx.WriteJSON(w, 200, map[string]any{"data": data, "next_cursor": nil})
}
func (s *Server) readNotification(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	notification, ok := parseID(w, r)
	if !ok {
		return
	}
	tag, err := s.DB.Exec(r.Context(), `update notifications.notifications set read_at=coalesce(read_at,now()) where id=$1 and user_id=$2`, notification, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 404, "notification_not_found", "Not found", "Notification was not found")
		return
	}
	w.WriteHeader(204)
}
func (s *Server) readAllNotifications(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	if _, err := s.DB.Exec(r.Context(), `update notifications.notifications set read_at=now() where user_id=$1 and read_at is null`, id.UserID); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}

func (s *Server) deleteNotification(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	notification, ok := parseID(w, r)
	if !ok {
		return
	}
	tag, err := s.DB.Exec(r.Context(), `delete from notifications.notifications where id=$1 and user_id=$2`, notification, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteProblem(w, 404, "notification_not_found", "Not found", "Notification was not found")
		return
	}
	w.WriteHeader(204)
}

func (s *Server) deleteAllNotifications(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	if _, err := s.DB.Exec(r.Context(), `delete from notifications.notifications where user_id=$1`, id.UserID); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(204)
}
