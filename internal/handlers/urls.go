package handlers

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "strings"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"

    httpx "url-shortener/internal/http"
    "url-shortener/internal/repository"
    "url-shortener/internal/shortener"
)

type Server struct {
    repo    *repository.URLRepository
    baseURL string
}

func NewServer(repo *repository.URLRepository, baseURL string) *Server {
    return &Server{repo: repo, baseURL: strings.TrimRight(baseURL, "/")}
}

func (s *Server) Router() http.Handler {
    r := chi.NewRouter()
    r.Use(middleware.RequestID)
    r.Use(middleware.RealIP)
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)

    r.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK); _, _ = w.Write([]byte("ok")) })

    r.Route("/api/v1", func(r chi.Router) {
        r.Post("/shorten", s.handleShorten)
        r.Get("/info/{code}", s.handleInfo)
        r.Delete("/{code}", s.handleDelete)
    })

    r.Get("/{code}", s.handleRedirect)

    return r
}

type shortenRequest struct {
    URL       string `json:"url"`
    Custom    string `json:"custom_code,omitempty"`
    ExpiresIn int    `json:"expires_in_seconds,omitempty"`
}

type shortenResponse struct {
    Code      string     `json:"code"`
    ShortURL  string     `json:"short_url"`
    Original  string     `json:"original_url"`
    CreatedAt time.Time  `json:"created_at"`
    ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (s *Server) handleShorten(w http.ResponseWriter, r *http.Request) {
    var req shortenRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { httpx.Error(w, 400, "invalid JSON body"); return }

    if req.URL == "" { httpx.Error(w, 400, "url is required"); return }
    if !isValidURL(req.URL) { httpx.Error(w, 400, "url must start with http:// or https://"); return }

    code := req.Custom
    var err error
    if code != "" {
        if !shortener.IsValidCustomCode(code) { httpx.Error(w, 400, "custom_code must be 4-64 URL-safe chars (A-Z, a-z, 0-9, - or _)"); return }
        exists, err := s.repo.Exists(r.Context(), code)
        if err != nil { httpx.Error(w, 500, "db error"); return }
        if exists { httpx.Error(w, 409, "custom code already in use"); return }
    } else {
        for i := 0; i < 5; i++ {
            code, err = shortener.RandomCode(7)
            if err != nil { httpx.Error(w, 500, "code generation failed"); return }
            exists, err := s.repo.Exists(r.Context(), code)
            if err != nil { httpx.Error(w, 500, "db error"); return }
            if !exists { break }
        }
    }

    var expiresAt *time.Time
    if req.ExpiresIn > 0 {
        e := time.Now().Add(time.Duration(req.ExpiresIn) * time.Second)
        expiresAt = &e
    }

    u, err := s.repo.Create(r.Context(), code, req.URL, expiresAt)
    if err != nil { httpx.Error(w, 500, "could not save url"); return }

    resp := shortenResponse{
        Code:      u.Code,
        ShortURL:  fmt.Sprintf("%s/%s", s.baseURL, u.Code),
        Original:  u.Original,
        CreatedAt: u.CreatedAt,
        ExpiresAt: u.ExpiresAt,
    }
    httpx.JSON(w, http.StatusCreated, resp)
}

func (s *Server) handleRedirect(w http.ResponseWriter, r *http.Request) {
    code := chi.URLParam(r, "code")
    if code == "" { http.NotFound(w, r); return }
    ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
    defer cancel()
    m, err := s.repo.GetByCode(ctx, code)
    if err != nil { httpx.Error(w, 500, "db error"); return }
    if m == nil { http.NotFound(w, r); return }
    if m.ExpiresAt != nil && time.Now().After(*m.ExpiresAt) {
        httpx.Error(w, 410, "link expired")
        return
    }
    _ = s.repo.RecordClick(r.Context(), m.ID, realIP(r), r.UserAgent(), r.Referer())
    http.Redirect(w, r, m.Original, http.StatusFound)
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
    code := chi.URLParam(r, "code")
    if code == "" { httpx.Error(w, 400, "code is required"); return }
    stats, err := s.repo.StatsByCode(r.Context(), code)
    if err != nil { httpx.Error(w, 500, "db error"); return }
    if stats == nil { httpx.Error(w, 404, "not found"); return }
    stats.ShortURL = fmt.Sprintf("%s/%s", s.baseURL, stats.Code)
    httpx.JSON(w, 200, stats)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
    code := chi.URLParam(r, "code")
    ok, err := s.repo.DeleteByCode(r.Context(), code)
    if err != nil { httpx.Error(w, 500, "db error"); return }
    if !ok { httpx.Error(w, 404, "not found"); return }
    httpx.JSON(w, 200, map[string]string{"status":"deleted"})
}

// helpers

func isValidURL(raw string) bool {
    u, err := url.Parse(raw)
    if err != nil { return false }
    if u.Scheme != "http" && u.Scheme != "https" { return false }
    return u.Host != ""
}

func realIP(r *http.Request) string {
    if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
        parts := strings.Split(xff, ",")
        return strings.TrimSpace(parts[0])
    }
    if xr := r.Header.Get("X-Real-IP"); xr != "" { return xr }
    return r.RemoteAddr
}
