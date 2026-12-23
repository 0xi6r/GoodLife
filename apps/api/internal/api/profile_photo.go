package api

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	"github.com/0xi6r/GoodLife/apps/api/internal/platform/httpx"
	"github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const maxProfilePhotoSize = 2 << 20

func (s *Server) getProfilePhoto(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	s.getPhotoForUser(w, r, id.UserID)
}

func (s *Server) getUserPhoto(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseID(w, r)
	if !ok { return }
	s.getPhotoForUser(w, r, userID)
}

func (s *Server) getPhotoForUser(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	var mimeType string
	var photo []byte
	err := s.DB.QueryRow(r.Context(), `select mime_type,photo from auth.user_profile_photos where user_id=$1`, userID).Scan(&mimeType, &photo)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteProblem(w, 404, "photo_not_found", "Photo not found", "No profile photo has been uploaded")
		return
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(photo)
}

func (s *Server) putProfilePhoto(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	s.putPhotoForUser(w, r, id.UserID)
}

func (s *Server) putUserPhoto(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseID(w, r)
	if !ok { return }
	s.putPhotoForUser(w, r, userID)
}

func (s *Server) putPhotoForUser(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	r.Body = http.MaxBytesReader(w, r.Body, maxProfilePhotoSize+(64<<10))
	if err := r.ParseMultipartForm(256 << 10); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.WriteProblem(w, 413, "photo_too_large", "Photo too large", "Choose an image smaller than 2 MB")
			return
		}
		httpx.WriteProblem(w, 400, "invalid_photo", "Invalid photo", "Upload a JPEG or PNG image in the photo field")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, _, err := r.FormFile("photo")
	if err != nil {
		httpx.WriteProblem(w, 400, "missing_photo", "Photo required", "Choose a JPEG or PNG image to upload")
		return
	}
	defer file.Close()
	photo, err := io.ReadAll(io.LimitReader(file, maxProfilePhotoSize+1))
	if err != nil {
		httpx.WriteProblem(w, 400, "invalid_photo", "Invalid photo", "The uploaded image could not be read")
		return
	}
	if len(photo) == 0 || len(photo) > maxProfilePhotoSize {
		httpx.WriteProblem(w, 413, "photo_too_large", "Photo too large", "Choose an image smaller than 2 MB")
		return
	}
	contentType := http.DetectContentType(photo[:min(len(photo), 512)])
	if contentType != "image/jpeg" && contentType != "image/png" {
		httpx.WriteProblem(w, 415, "unsupported_photo", "Unsupported image", "Use a JPEG or PNG image")
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(photo))
	if err != nil || (format != "jpeg" && format != "png") || config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 || int64(config.Width)*int64(config.Height) > 16_000_000 {
		httpx.WriteProblem(w, 400, "invalid_photo", "Invalid image", "Use a valid image no larger than 4096 by 4096 pixels")
		return
	}
	_, err = s.DB.Exec(r.Context(), `insert into auth.user_profile_photos(user_id,mime_type,photo,updated_at) values($1,$2,$3,now()) on conflict(user_id) do update set mime_type=excluded.mime_type,photo=excluded.photo,updated_at=now()`, userID, contentType, photo)
	if err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteProfilePhoto(w http.ResponseWriter, r *http.Request) {
	id, _ := identity.From(r.Context())
	s.deletePhotoForUser(w, r, id.UserID)
}

func (s *Server) deleteUserPhoto(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseID(w, r)
	if !ok { return }
	s.deletePhotoForUser(w, r, userID)
}

func (s *Server) deletePhotoForUser(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	if _, err := s.DB.Exec(r.Context(), `delete from auth.user_profile_photos where user_id=$1`, userID); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
