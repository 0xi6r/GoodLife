package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (s *Server) registerMessagingRoutes(r chi.Router) {
	r.Get("/staff", s.listMessageRecipients)
	r.Get("/messages/threads", s.listMessageThreads)
	r.Post("/messages/threads", s.createMessageThread)
	r.Get("/messages/threads/{id}", s.listThreadMessages)
	r.Post("/messages/threads/{id}", s.sendThreadMessage)
}

func (s *Server) requireStaffMessageAccess(w http.ResponseWriter, r *http.Request) (identity.Identity, bool) {
	id, ok := identity.From(r.Context())
	if !ok || id.Role == identity.Patient {
		httpx.WriteProblem(w, 403, "staff_only", "Staff messaging only", "Messaging is available to staff accounts")
		return id, false
	}
	return id, true
}

func (s *Server) listMessageRecipients(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireStaffMessageAccess(w, r); if !ok { return }
	if id.Role != identity.Admin { httpx.WriteProblem(w,403,"forbidden","Forbidden","Only admins can start staff conversations");return }
	rows,err:=s.DB.Query(r.Context(),`select id,full_name,email,role from auth.users where status='active' and role<>'patient' and id<>$1 order by full_name limit 500`,id.UserID)
	if err!=nil{writeDBError(w,err);return};defer rows.Close()
	data:=[]map[string]any{}
	for rows.Next(){var userID uuid.UUID;var name,email,role string;if err=rows.Scan(&userID,&name,&email,&role);err!=nil{writeDBError(w,err);return};data=append(data,map[string]any{"id":userID,"full_name":name,"email":email,"role":role})}
	httpx.WriteJSON(w,200,map[string]any{"data":data,"next_cursor":nil})
}

func (s *Server) listMessageThreads(w http.ResponseWriter, r *http.Request) {
	id,ok:=s.requireStaffMessageAccess(w,r);if !ok{return}
	rows,err:=s.DB.Query(r.Context(),`select t.id,peer.id,peer.full_name,peer.role,m.body,m.created_at,(select count(*) from messaging.messages unread where unread.thread_id=t.id and unread.sender_id<>$1 and unread.read_at is null) from messaging.threads t join messaging.participants mine on mine.thread_id=t.id and mine.user_id=$1 join messaging.participants other on other.thread_id=t.id and other.user_id<>$1 join auth.users peer on peer.id=other.user_id and peer.role<>'patient' left join lateral (select body,created_at from messaging.messages where thread_id=t.id order by created_at desc limit 1) m on true order by coalesce(m.created_at,t.updated_at) desc limit 200`,id.UserID)
	if err!=nil{writeDBError(w,err);return};defer rows.Close()
	data:=[]map[string]any{}
	for rows.Next(){var threadID,peerID uuid.UUID;var name,role string;var body *string;var sent *time.Time;var unread int;if err=rows.Scan(&threadID,&peerID,&name,&role,&body,&sent,&unread);err!=nil{writeDBError(w,err);return};data=append(data,map[string]any{"id":threadID,"peer_id":peerID,"peer_name":name,"peer_role":role,"last_message":body,"last_message_at":sent,"unread_count":unread})}
	httpx.WriteJSON(w,200,map[string]any{"data":data,"next_cursor":nil})
}

func (s *Server) createMessageThread(w http.ResponseWriter,r *http.Request){
	id,ok:=s.requireStaffMessageAccess(w,r);if !ok{return};if id.Role!=identity.Admin{httpx.WriteProblem(w,403,"forbidden","Forbidden","Only admins can start staff conversations");return}
	var in struct{RecipientID uuid.UUID `json:"recipient_id"`;Body string `json:"body"`}
	if httpx.Decode(r,&in)!=nil||in.RecipientID==uuid.Nil||in.RecipientID==id.UserID||len(strings.TrimSpace(in.Body))==0||len(strings.TrimSpace(in.Body))>5000{httpx.WriteProblem(w,400,"validation_failed","Invalid message","Choose a staff member and enter a message up to 5000 characters");return}
	var recipient string
	if err:=s.DB.QueryRow(r.Context(),`select full_name from auth.users where id=$1 and status='active' and role<>'patient'`,in.RecipientID).Scan(&recipient);err!=nil{httpx.WriteProblem(w,404,"staff_not_found","Staff member unavailable","Choose an active staff account");return}
	threadID,messageID:=uuid.New(),uuid.New();body:=strings.TrimSpace(in.Body);tx,err:=s.DB.Begin(r.Context());if err!=nil{writeDBError(w,err);return};defer tx.Rollback(r.Context())
	if _,err=tx.Exec(r.Context(),`insert into messaging.threads(id,created_by) values($1,$2)`,threadID,id.UserID);err!=nil{writeDBError(w,err);return}
	for _,participant:=range []uuid.UUID{id.UserID,in.RecipientID}{if _,err=tx.Exec(r.Context(),`insert into messaging.participants(thread_id,user_id) values($1,$2)`,threadID,participant);err!=nil{writeDBError(w,err);return}}
	if _,err=tx.Exec(r.Context(),`insert into messaging.messages(id,thread_id,sender_id,body) values($1,$2,$3,$4)`,messageID,threadID,id.UserID,body);err!=nil{writeDBError(w,err);return}
	if _,err=tx.Exec(r.Context(),`update messaging.threads set updated_at=now() where id=$1`,threadID);err!=nil{writeDBError(w,err);return}
	if _,err=tx.Exec(r.Context(),`insert into notifications.notifications(id,user_id,kind,title,body,ref_type,ref_id) values($1,$2,'staff_message','New staff message',$3,'message_thread',$4)`,uuid.New(),in.RecipientID,body,threadID);err!=nil{writeDBError(w,err);return}
	if err=tx.Commit(r.Context());err!=nil{writeDBError(w,err);return}
	httpx.WriteJSON(w,201,map[string]any{"id":threadID,"peer_name":recipient})
}

func (s *Server) listThreadMessages(w http.ResponseWriter,r *http.Request){
	id,ok:=s.requireStaffMessageAccess(w,r);if !ok{return};threadID,valid:=parseID(w,r);if !valid{return}
	var member bool;if err:=s.DB.QueryRow(r.Context(),`select exists(select 1 from messaging.participants p join auth.users u on u.id=p.user_id where p.thread_id=$1 and p.user_id=$2 and u.role<>'patient')`,threadID,id.UserID).Scan(&member);err!=nil{writeDBError(w,err);return};if !member{httpx.WriteProblem(w,404,"thread_not_found","Conversation unavailable","Conversation was not found");return}
	if _,err:=s.DB.Exec(r.Context(),`update messaging.messages set read_at=now() where thread_id=$1 and sender_id<>$2 and read_at is null`,threadID,id.UserID);err!=nil{writeDBError(w,err);return}
	rows,err:=s.DB.Query(r.Context(),`select m.id,m.sender_id,u.full_name,m.body,m.created_at,m.read_at from messaging.messages m join auth.users u on u.id=m.sender_id where m.thread_id=$1 order by m.created_at asc limit 500`,threadID);if err!=nil{writeDBError(w,err);return};defer rows.Close();data:=[]map[string]any{}
	for rows.Next(){var messageID,senderID uuid.UUID;var name,body string;var sent time.Time;var readAt *time.Time;if err=rows.Scan(&messageID,&senderID,&name,&body,&sent,&readAt);err!=nil{writeDBError(w,err);return};data=append(data,map[string]any{"id":messageID,"sender_id":senderID,"sender_name":name,"body":body,"created_at":sent,"read_at":readAt})}
	httpx.WriteJSON(w,200,map[string]any{"data":data,"next_cursor":nil})
}

func (s *Server) sendThreadMessage(w http.ResponseWriter,r *http.Request){
	id,ok:=s.requireStaffMessageAccess(w,r);if !ok{return};threadID,valid:=parseID(w,r);if !valid{return};var in struct{Body string `json:"body"`};if httpx.Decode(r,&in)!=nil||len(strings.TrimSpace(in.Body))==0||len(strings.TrimSpace(in.Body))>5000{httpx.WriteProblem(w,400,"validation_failed","Invalid message","Enter a message up to 5000 characters");return}
	var recipient uuid.UUID;if err:=s.DB.QueryRow(r.Context(),`select p.user_id from messaging.participants p join auth.users u on u.id=p.user_id where p.thread_id=$1 and p.user_id<>$2 and u.role<>'patient' and exists(select 1 from messaging.participants mine where mine.thread_id=p.thread_id and mine.user_id=$2)`,threadID,id.UserID).Scan(&recipient);err!=nil{httpx.WriteProblem(w,404,"thread_not_found","Conversation unavailable","Conversation was not found");return}
	body:=strings.TrimSpace(in.Body);messageID:=uuid.New();tx,err:=s.DB.Begin(r.Context());if err!=nil{writeDBError(w,err);return};defer tx.Rollback(r.Context())
	if _,err=tx.Exec(r.Context(),`insert into messaging.messages(id,thread_id,sender_id,body) values($1,$2,$3,$4)`,messageID,threadID,id.UserID,body);err!=nil{writeDBError(w,err);return};if _,err=tx.Exec(r.Context(),`update messaging.threads set updated_at=now() where id=$1`,threadID);err!=nil{writeDBError(w,err);return};if _,err=tx.Exec(r.Context(),`insert into notifications.notifications(id,user_id,kind,title,body,ref_type,ref_id) values($1,$2,'staff_message','New staff message',$3,'message_thread',$4)`,uuid.New(),recipient,body,threadID);err!=nil{writeDBError(w,err);return};if err=tx.Commit(r.Context());err!=nil{writeDBError(w,err);return}
	httpx.WriteJSON(w,201,map[string]any{"id":messageID,"thread_id":threadID,"sender_id":id.UserID,"body":body})
}
