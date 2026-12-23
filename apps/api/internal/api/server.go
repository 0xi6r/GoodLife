package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/0xi6r/GoodLife/apps/api/internal/config"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/authz"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	DB          *pgxpool.Pool
	Config      config.Config
	Logger      *slog.Logger
	authLimiter *limiter
}

func New(db *pgxpool.Pool, cfg config.Config, logger *slog.Logger) http.Handler {
	s := &Server{DB: db, Config: cfg, Logger: logger, authLimiter: newLimiter(cfg.AuthRateLimit, time.Minute)}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, s.recoverer, s.requestLog)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			httpx.WriteProblem(w, 503, "database_unavailable", "Service unavailable", "Database is not ready")
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ready"})
	})
	r.Route("/api/v1", func(api chi.Router) {
		api.Group(func(public chi.Router) {
			public.Use(s.rateLimit)
			public.Post("/auth/login", s.login)
			public.Post("/auth/register", s.registerPatient)
			public.Post("/auth/refresh", s.refresh)
			public.Post("/auth/logout", s.logout)
		})
		api.Group(func(secure chi.Router) {
			secure.Use(s.authenticate)
			secure.Get("/me", s.me)
			secure.Get("/me/photo", s.getProfilePhoto)
			secure.Put("/me/photo", s.putProfilePhoto)
			secure.Delete("/me/photo", s.deleteProfilePhoto)
			s.registerAdminRoutes(secure)
			s.registerEHRRoutes(secure)
			s.registerAppointmentRoutes(secure)
			s.registerVitalsRoutes(secure)
			s.registerMedicationRoutes(secure)
			s.registerLabRoutes(secure)
			s.registerInsuranceRoutes(secure)
			secure.Get("/notifications", s.listNotifications)
			secure.Post("/notifications/{id}/read", s.readNotification)
			secure.Post("/notifications/read-all", s.readAllNotifications)
			secure.Delete("/notifications/{id}", s.deleteNotification)
			secure.Delete("/notifications", s.deleteAllNotifications)
			s.registerMessagingRoutes(secure)
		})
	})
	return r
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				s.Logger.Error("request panic", "request_id", middleware.GetReqID(r.Context()))
				httpx.WriteProblem(w, 500, "internal_error", "Internal server error", "The request could not be completed")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		id, _ := identity.From(r.Context())
		s.Logger.Info("http request", "request_id", middleware.GetReqID(r.Context()), "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds(), "actor_id", id.UserID)
	})
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if raw == "" {
			httpx.WriteProblem(w, 401, "unauthenticated", "Authentication required", "Provide a valid access token")
			return
		}
		token, err := parseAccessToken(raw, s.Config.JWTSigningKey)
		if err != nil {
			httpx.WriteProblem(w, 401, "invalid_token", "Authentication required", "The access token is invalid or expired")
			return
		}
		userID, parseErr := uuid.Parse(token.Subject)
		if parseErr != nil {
			httpx.WriteProblem(w, 401, "invalid_token", "Authentication required", "The access token is invalid or expired")
			return
		}
		id := identity.Identity{UserID: userID, Role: token.Role, BranchIDs: token.BranchIDs, PatientID: token.PatientID}
		if id.Role == identity.Patient {
			if err := s.DB.QueryRow(r.Context(), `select coalesce((select id from ehr.patients where user_id=$1),$2::uuid)`, userID, uuid.Nil).Scan(&id.PatientID); err != nil {
				writeDBError(w, err)
				return
			}
		}
		if id.Role != identity.Patient {
			branch, parseErr := uuid.Parse(r.Header.Get("X-Branch-ID"))
			if parseErr != nil || !containsUUID(id.BranchIDs, branch) {
				httpx.WriteProblem(w, 403, "invalid_branch", "Forbidden", "Select an assigned facility using X-Branch-ID")
				return
			}
			var active bool
			if err := s.DB.QueryRow(r.Context(), "select active from admin.branches where id=$1", branch).Scan(&active); err != nil || !active {
				httpx.WriteProblem(w, 403, "invalid_branch", "Forbidden", "The selected facility is unavailable")
				return
			}
			id.ActiveBranch = branch
		}
		next.ServeHTTP(w, r.WithContext(identity.With(r.Context(), id)))
	})
}

func (s *Server) require(permission authz.Permission, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := identity.From(r.Context())
		if !ok || !authz.Allows(id.Role, permission) {
			if ok {
				_ = s.audit(r.Context(), id, "authorization.denied", chi.RouteContext(r.Context()).RoutePattern(), uuid.Nil, "denied")
			}
			httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role is not permitted to perform this action")
			return
		}
		next(w, r)
	}
}

func (s *Server) requireClaimRead(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := identity.From(r.Context())
		if !ok || (!authz.Allows(id.Role, authz.ClaimReadOwn) && !authz.Allows(id.Role, authz.ClaimRead)) {
			httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role is not permitted to view claims")
			return
		}
		next(w, r)
	}
}

func (s *Server) requirePatientRead(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := identity.From(r.Context())
		if !ok || (!authz.Allows(id.Role, authz.PatientRead) && !authz.Allows(id.Role, authz.PatientReadOwn)) {
			httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role is not permitted to view patient records")
			return
		}
		next(w, r)
	}
}

func (s *Server) requireLabRead(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := identity.From(r.Context())
		if !ok || (!authz.Allows(id.Role, authz.LabRead) && !authz.Allows(id.Role, authz.PatientReadOwn)) {
			httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role is not permitted to view lab orders")
			return
		}
		next(w, r)
	}
}

func (s *Server) requirePrescriptionRead(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := identity.From(r.Context())
		if !ok || (!authz.Allows(id.Role, authz.PrescriptionRead) && !authz.Allows(id.Role, authz.PatientReadOwn)) {
			httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role is not permitted to view prescriptions")
			return
		}
		next(w, r)
	}
}

func (s *Server) requireDrugRead(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := identity.From(r.Context())
		if !ok || (!authz.Allows(id.Role, authz.InventoryRead) && !authz.Allows(id.Role, authz.PrescriptionCreate)) {
			httpx.WriteProblem(w, 403, "forbidden", "Forbidden", "Your role is not permitted to view the medicine catalogue")
			return
		}
		next(w, r)
	}
}

func (s *Server) audit(ctx context.Context, id identity.Identity, action, resource string, patientID uuid.UUID, outcome string) error {
	_, err := s.DB.Exec(ctx, `insert into audit.audit_log(id,at,actor_id,actor_role,action,resource_type,resource_id,patient_id,branch_id,request_id,outcome) values($1,now(),$2,$3,$4,$5,nullif($6,'')::uuid,nullif($7,'00000000-0000-0000-0000-000000000000'),nullif($8,'00000000-0000-0000-0000-000000000000'),$9,$10)`, uuid.New(), id.UserID, string(id.Role), action, resource, "", patientID, id.ActiveBranch, "", outcome)
	return err
}

func writeDBError(w http.ResponseWriter, err error) {
	httpx.WriteProblem(w, 500, "database_error", "Request failed", "The request could not be completed")
}
func parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	value, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteProblem(w, 400, "invalid_id", "Invalid identifier", "A valid UUID is required")
		return uuid.Nil, false
	}
	return value, true
}
func containsUUID(items []uuid.UUID, target uuid.UUID) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
func newOpaqueToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}
func notImplemented(w http.ResponseWriter) {
	httpx.WriteProblem(w, 501, "not_implemented", "Not implemented", "This operation is not available yet")
}

type limiter struct {
	limit   int
	window  time.Duration
	entries map[string]bucket
	mu      chan struct{}
}
type bucket struct {
	count   int
	expires time.Time
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{limit: limit, window: window, entries: map[string]bucket{}, mu: make(chan struct{}, 1)}
}
func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.RemoteAddr
		if host, _, ok := strings.Cut(key, ":"); ok {
			key = host
		}
		s.authLimiter.mu <- struct{}{}
		entry := s.authLimiter.entries[key]
		now := time.Now()
		if now.After(entry.expires) {
			entry = bucket{expires: now.Add(s.authLimiter.window)}
		}
		entry.count++
		s.authLimiter.entries[key] = entry
		<-s.authLimiter.mu
		if entry.count > s.authLimiter.limit {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(time.Until(entry.expires).Seconds()))))
			httpx.WriteProblem(w, 429, "rate_limited", "Too many requests", "Try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}
