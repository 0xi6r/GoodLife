package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type accessClaims struct {
	Role      identity.Role `json:"role"`
	BranchIDs []uuid.UUID   `json:"branches"`
	PatientID uuid.UUID     `json:"patient_id,omitempty"`
	jwt.RegisteredClaims
}
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type registerRequest struct {
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	DateOfBirth string `json:"date_of_birth"`
	Sex         string `json:"sex"`
	Password    string `json:"password"`
}

func (s *Server) registerPatient(w http.ResponseWriter, r *http.Request) {
	var input registerRequest
	if httpx.Decode(r, &input) != nil || strings.TrimSpace(input.FullName) == "" || !strings.Contains(input.Email, "@") || len(input.Password) < 10 || (input.Sex != "F" && input.Sex != "M" && input.Sex != "O") {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid registration", "Provide a name, valid email, date of birth, sex, and password with at least 10 characters")
		return
	}
	dob, err := time.Parse("2006-01-02", input.DateOfBirth)
	if err != nil || dob.After(time.Now()) {
		httpx.WriteProblem(w, 400, "invalid_date", "Invalid date of birth", "Enter a valid date in the past")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		httpx.WriteProblem(w, 500, "internal_error", "Request failed", "Account could not be created")
		return
	}
	id := uuid.New()
	_, err = s.DB.Exec(r.Context(), `insert into auth.users(id,email,phone,date_of_birth,sex,password_hash,role,full_name,status) values($1,lower($2),nullif($3,''),$4,$5,$6,'patient',$7,'active')`, id, input.Email, strings.TrimSpace(input.Phone), dob, input.Sex, string(hash), strings.TrimSpace(input.FullName))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			httpx.WriteProblem(w, 409, "account_exists", "Account unavailable", "An account with those details may already exist")
			return
		}
		s.Logger.Error("patient registration database operation failed", "error", err)
		writeDBError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, map[string]any{"id": id, "role": "patient", "status": "verification_pending"})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	if httpx.Decode(r, &input) != nil || strings.TrimSpace(input.Email) == "" || input.Password == "" {
		httpx.WriteProblem(w, 400, "validation_failed", "Invalid request", "Email and password are required")
		return
	}
	var userID uuid.UUID
	var passwordHash, role, status string
	var lockedUntil *time.Time
	err := s.DB.QueryRow(r.Context(), `select id,password_hash,role,status,locked_until from auth.users where email=lower($1)`, strings.TrimSpace(input.Email)).Scan(&userID, &passwordHash, &role, &status, &lockedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"), []byte(input.Password))
		httpx.WriteProblem(w, 401, "invalid_credentials", "Sign in failed", "Email or password is incorrect")
		return
	}
	if err != nil {
		s.Logger.Error("login user lookup failed", "error", err)
		writeDBError(w, err)
		return
	}
	if status != "active" || (lockedUntil != nil && time.Now().Before(*lockedUntil)) {
		_ = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password))
		httpx.WriteProblem(w, 423, "account_locked", "Account unavailable", "Sign-in is temporarily unavailable")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil {
		_, _ = s.DB.Exec(r.Context(), `update auth.users set failed_logins=failed_logins+1,locked_until=case when failed_logins+1>=5 then now()+interval '15 minutes' else locked_until end,status=case when failed_logins+1>=5 then 'locked' else status end,updated_at=now() where id=$1`, userID)
		httpx.WriteProblem(w, 401, "invalid_credentials", "Sign in failed", "Email or password is incorrect")
		return
	}
	branches, patientID, err := s.loadUserScope(r.Context(), userID)
	if err != nil {
		s.Logger.Error("login scope lookup failed", "error", err)
		httpx.WriteProblem(w, 500, "internal_error", "Request failed", "Sign-in could not be completed")
		return
	}
	if identity.Role(role) != identity.Patient && len(branches) == 0 {
		httpx.WriteProblem(w, 403, "branch_assignment_required", "Account unavailable", "Contact an administrator to complete account setup")
		return
	}
	_, _ = s.DB.Exec(r.Context(), `update auth.users set failed_logins=0,locked_until=null,last_login_at=now(),updated_at=now() where id=$1`, userID)
	s.issueSession(w, r, userID, identity.Role(role), branches, patientID)
}

func (s *Server) issueSession(w http.ResponseWriter, r *http.Request, userID uuid.UUID, role identity.Role, branches []uuid.UUID, patientID uuid.UUID) {
	now := time.Now()
	claims := accessClaims{Role: role, BranchIDs: branches, PatientID: patientID, RegisteredClaims: jwt.RegisteredClaims{Subject: userID.String(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.Config.AccessTokenTTL)), ID: uuid.NewString(), Issuer: "goodlife-api"}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Config.JWTSigningKey)
	if err != nil {
		httpx.WriteProblem(w, 500, "internal_error", "Request failed", "Session could not be created")
		return
	}
	refresh, err := newOpaqueToken()
	if err != nil {
		httpx.WriteProblem(w, 500, "internal_error", "Request failed", "Session could not be created")
		return
	}
	family := uuid.New()
	_, err = s.DB.Exec(r.Context(), `insert into auth.refresh_tokens(id,user_id,family_id,token_hash,expires_at,user_agent) values($1,$2,$3,$4,$5,$6)`, uuid.New(), userID, family, hashToken(refresh), now.Add(s.Config.RefreshTokenTTL), r.UserAgent())
	if err != nil {
		httpx.WriteProblem(w, 500, "internal_error", "Request failed", "Session could not be created")
		return
	}
	s.setRefreshCookie(w, refresh, now.Add(s.Config.RefreshTokenTTL))
	httpx.WriteJSON(w, 200, map[string]any{"access_token": token, "expires_in": int(s.Config.AccessTokenTTL.Seconds())})
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("goodlife_refresh")
	if err != nil || cookie.Value == "" {
		httpx.WriteProblem(w, 401, "invalid_refresh", "Authentication required", "Refresh session is invalid")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var rowID, userID, familyID uuid.UUID
	var expires time.Time
	var revoked *time.Time
	err = tx.QueryRow(r.Context(), `select id,user_id,family_id,expires_at,revoked_at from auth.refresh_tokens where token_hash=$1 for update`, hashToken(cookie.Value)).Scan(&rowID, &userID, &familyID, &expires, &revoked)
	if err != nil || time.Now().After(expires) {
		s.clearRefreshCookie(w)
		httpx.WriteProblem(w, 401, "invalid_refresh", "Authentication required", "Refresh session is invalid")
		return
	}
	if revoked != nil {
		_, _ = tx.Exec(r.Context(), `update auth.refresh_tokens set revoked_at=coalesce(revoked_at,now()) where family_id=$1`, familyID)
		_ = tx.Commit(r.Context())
		s.clearRefreshCookie(w)
		httpx.WriteProblem(w, 401, "refresh_reuse", "Authentication required", "Refresh session is invalid")
		return
	}
	newRefresh, err := newOpaqueToken()
	if err != nil {
		writeDBError(w, err)
		return
	}
	newID := uuid.New()
	now := time.Now()
	if _, err = tx.Exec(r.Context(), `update auth.refresh_tokens set revoked_at=$2,replaced_by=$3 where id=$1`, rowID, now, newID); err != nil {
		writeDBError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into auth.refresh_tokens(id,user_id,family_id,token_hash,expires_at,user_agent) values($1,$2,$3,$4,$5,$6)`, newID, userID, familyID, hashToken(newRefresh), now.Add(s.Config.RefreshTokenTTL), r.UserAgent()); err != nil {
		writeDBError(w, err)
		return
	}
	branches, patientID, err := s.loadUserScope(r.Context(), userID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	var role identity.Role
	if err = tx.QueryRow(r.Context(), `select role from auth.users where id=$1 and status='active'`, userID).Scan(&role); err != nil {
		httpx.WriteProblem(w, 401, "account_unavailable", "Authentication required", "Account is unavailable")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeDBError(w, err)
		return
	}
	// Send the replacement cookie only after the rotation transaction is committed.
	s.setRefreshCookie(w, newRefresh, now.Add(s.Config.RefreshTokenTTL))
	claims := accessClaims{Role: role, BranchIDs: branches, PatientID: patientID, RegisteredClaims: jwt.RegisteredClaims{Subject: userID.String(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.Config.AccessTokenTTL)), ID: uuid.NewString(), Issuer: "goodlife-api"}}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Config.JWTSigningKey)
	if err != nil {
		httpx.WriteProblem(w, 500, "internal_error", "Request failed", "Session could not be renewed")
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{"access_token": access, "expires_in": int(s.Config.AccessTokenTTL.Seconds())})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("goodlife_refresh"); err == nil {
		_, _ = s.DB.Exec(r.Context(), `update auth.refresh_tokens set revoked_at=coalesce(revoked_at,now()) where token_hash=$1`, hashToken(cookie.Value))
	}
	s.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
func (s *Server) setRefreshCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: "goodlife_refresh", Value: value, Path: "/api/v1/auth", Domain: s.Config.CookieDomain, Expires: expires, HttpOnly: true, Secure: s.Config.CookieSecure, SameSite: http.SameSiteLaxMode})
}
func (s *Server) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "goodlife_refresh", Value: "", Path: "/api/v1/auth", Domain: s.Config.CookieDomain, Expires: time.Unix(1, 0), MaxAge: -1, HttpOnly: true, Secure: s.Config.CookieSecure, SameSite: http.SameSiteLaxMode})
}
func hashToken(value string) []byte { sum := sha256.Sum256([]byte(value)); return sum[:] }
func parseAccessToken(value string, key []byte) (accessClaims, error) {
	claims := accessClaims{}
	token, err := jwt.ParseWithClaims(value, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return key, nil
	}, jwt.WithIssuer("goodlife-api"))
	if err != nil || !token.Valid {
		return claims, errors.New("invalid or expired access token")
	}
	return claims, nil
}

func (s *Server) loadUserScope(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, uuid.UUID, error) {
	rows, err := s.DB.Query(ctx, `select branch_id from auth.user_branches where user_id=$1`, userID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	defer rows.Close()
	branches := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			return nil, uuid.Nil, err
		}
		branches = append(branches, id)
	}
	var patientID uuid.UUID
	err = s.DB.QueryRow(ctx, `select coalesce((select id from ehr.patients where user_id=$1),$2::uuid)`, userID, uuid.Nil).Scan(&patientID)
	return branches, patientID, err
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	var fullName string
	var email string
	var phone *string
	var dob *time.Time
	var sex *string
	var verified *bool
	if err := s.DB.QueryRow(r.Context(), `select full_name,email,phone,date_of_birth,sex from auth.users where id=$1`, id.UserID).Scan(&fullName, &email, &phone, &dob, &sex); err != nil {
		writeDBError(w, err)
		return
	}
	type branchInfo struct {
		ID       uuid.UUID `json:"id"`
		Name     string    `json:"name"`
		Timezone string    `json:"timezone"`
	}
	branches := []branchInfo{}
	rows, err := s.DB.Query(r.Context(), `select b.id,b.name,b.timezone from admin.branches b join auth.user_branches ub on ub.branch_id=b.id where ub.user_id=$1 and b.active order by b.name`, id.UserID)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var branch branchInfo
		if err = rows.Scan(&branch.ID, &branch.Name, &branch.Timezone); err != nil {
			writeDBError(w, err)
			return
		}
		branches = append(branches, branch)
	}
	if id.Role == identity.Patient {
		var exists bool
		_ = s.DB.QueryRow(r.Context(), `select exists(select 1 from ehr.patients where user_id=$1)`, id.UserID).Scan(&exists)
		verified = &exists
	}
	var photoUpdatedAt *time.Time
	photoErr := s.DB.QueryRow(r.Context(), `select updated_at from auth.user_profile_photos where user_id=$1`, id.UserID).Scan(&photoUpdatedAt)
	if photoErr != nil && !errors.Is(photoErr, pgx.ErrNoRows) {
		writeDBError(w, photoErr)
		return
	}
	var photoURL any
	if photoUpdatedAt != nil {
		photoURL = "/api/v1/me/photo"
	}
	var dateOfBirth any
	if dob != nil {
		dateOfBirth = dob.Format("2006-01-02")
	}
	httpx.WriteJSON(w, 200, map[string]any{"id": id.UserID, "full_name": fullName, "email": email, "phone": phone, "date_of_birth": dateOfBirth, "sex": sex, "role": id.Role, "branches": branches, "permissions": authz.List(id.Role), "patient_id": nilUUID(id.PatientID), "verified": verified, "photo_url": photoURL, "photo_updated_at": photoUpdatedAt})
}
func nilUUID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

var _ = pgx.ErrNoRows
