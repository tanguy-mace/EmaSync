package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yuyugnat/emasync/internal/config"
	"github.com/yuyugnat/emasync/internal/mail"
	"github.com/yuyugnat/emasync/internal/schedule"
)

const SchoolDomain = "etu.mines-ales.fr"

type Server struct {
	store    *config.Store
	mailSvc  *mail.Service
	schedCli *schedule.Client
	mux      *http.ServeMux
	schedMu  sync.Mutex
}

func New(store *config.Store) *Server {
	mailSvc := mail.NewService()
	schedCli := schedule.NewClient()

	if snap := store.Snapshot(); snap.Account != nil {
		mailSvc.SetCredentials(snap.Account.LocalPart, snap.Account.Password)
	}

	s := &Server{
		store:    store,
		mailSvc:  mailSvc,
		schedCli: schedCli,
		mux:      http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) Handler() http.Handler {
	return corsMiddleware(s.mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/session", s.handleSession)
	s.mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	s.mux.HandleFunc("POST /api/settings/theme", s.handleSetTheme)

	// Mail routes
	s.mux.HandleFunc("GET /api/mail/folders", s.handleMailFolders)
	s.mux.HandleFunc("GET /api/mail/messages", s.handleMailMessages)
	s.mux.HandleFunc("GET /api/mail/search", s.handleMailSearch)
	s.mux.HandleFunc("GET /api/mail/message/{uid}", s.handleMailGetMessage)
	s.mux.HandleFunc("GET /api/mail/attachment/{uid}/{index}", s.handleMailAttachment)
	s.mux.HandleFunc("PATCH /api/mail/message/{uid}/flags", s.handleMailFlags)
	s.mux.HandleFunc("DELETE /api/mail/message/{uid}", s.handleMailDelete)

	// Schedule routes
	s.mux.HandleFunc("GET /api/schedule", s.handleSchedule)

	// Embedded Svelte SPA fallback
	s.mux.Handle("/", s.spaHandler())
}

func (s *Server) spaHandler() http.Handler {
	sub, err := fs.Sub(webDistFS, "webdist")
	if err != nil {
		return http.NotFoundHandler()
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		if f, err := sub.Open(p); err == nil {
			_ = f.Close()
			if strings.HasPrefix(p, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		idx, err := sub.Open("index.html")
		if err != nil {
			http.Error(w, "Interface web non compilée (lancez npm run build dans frontend/)", http.StatusNotFound)
			return
		}
		defer idx.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.Copy(w, idx)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "time": time.Now().Format(time.RFC3339)})
}

func (s *Server) handleSession(w http.ResponseWriter, _ *http.Request) {
	snap := s.store.Snapshot()
	var safeAcc map[string]any
	if snap.Account != nil {
		safeAcc = map[string]any{
			"local_part": snap.Account.LocalPart,
			"email":      snap.Account.Email,
			"first_name": snap.Account.FirstName,
			"last_name":  snap.Account.LastName,
			"full_name":  snap.Account.FullName,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": snap.Account != nil,
		"account":       safeAcc,
		"theme":         snap.Theme,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LocalPart string `json:"local_part"`
		Password  string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	localPart := strings.TrimSpace(strings.ToLower(body.LocalPart))
	localPart = strings.TrimSuffix(localPart, "@"+SchoolDomain)
	if idx := strings.Index(localPart, "@"); idx > 0 {
		localPart = localPart[:idx]
	}
	password := body.Password
	if localPart == "" || password == "" {
		writeErr(w, http.StatusBadRequest, "Veuillez renseigner votre identifiant et votre mot de passe.")
		return
	}
	fullEmail := localPart + "@" + SchoolDomain

	var wg sync.WaitGroup
	var imapErr error
	var vecuRes *schedule.LoginResponse
	var vecuErr error

	wg.Add(2)
	go func() {
		defer wg.Done()
		imapErr = s.mailSvc.VerifyLogin(localPart, password)
	}()
	go func() {
		defer wg.Done()
		vecuRes, vecuErr = s.schedCli.Login(r.Context(), fullEmail, password)
	}()
	wg.Wait()

	if imapErr != nil && vecuErr != nil {
		if strings.Contains(strings.ToLower(imapErr.Error()), "incorrect") || strings.Contains(strings.ToLower(imapErr.Error()), "authentication") {
			writeErr(w, http.StatusUnauthorized, "Identifiant ou mot de passe incorrect.")
		} else {
			writeErr(w, http.StatusBadGateway, fmt.Sprintf("Connexion impossible (Mail: %v | EDT: %v)", imapErr, vecuErr))
		}
		return
	}
	if imapErr != nil {
		writeErr(w, http.StatusUnauthorized, "Connexion webmail refusée : "+imapErr.Error())
		return
	}
	if vecuErr != nil {
		writeErr(w, http.StatusUnauthorized, "Connexion emploi du temps refusée : "+vecuErr.Error())
		return
	}

	firstName := strings.TrimSpace(vecuRes.Surname)
	lastName := formatLastName(vecuRes.Name)
	fullName := strings.TrimSpace(firstName + " " + lastName)
	if fullName == "" {
		fullName = localPart
	}

	acc := &config.SchoolAccount{
		LocalPart:        localPart,
		Email:            fullEmail,
		FirstName:        firstName,
		LastName:         lastName,
		FullName:         fullName,
		Password:         password,
		VecuAccessToken:  vecuRes.AccessToken,
		VecuRefreshToken: vecuRes.RefreshToken,
	}
	if err := s.store.SetAccount(acc); err != nil {
		writeErr(w, http.StatusInternalServerError, "Impossible d'enregistrer la session.")
		return
	}
	s.mailSvc.SetCredentials(localPart, password)
	s.schedCli.ClearCache()

	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"account": map[string]any{
			"local_part": acc.LocalPart,
			"email":      acc.Email,
			"first_name": acc.FirstName,
			"last_name":  acc.LastName,
			"full_name":  acc.FullName,
		},
	})
}

func formatLastName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	parts := strings.Split(s, "-")
	for i, p := range parts {
		r := []rune(strings.ToLower(p))
		if len(r) > 0 {
			r[0] = []rune(strings.ToUpper(string(r[0])))[0]
			parts[i] = string(r)
		}
	}
	return strings.Join(parts, "-")
}

func (s *Server) handleLogout(w http.ResponseWriter, _ *http.Request) {
	_ = s.store.SetAccount(nil)
	s.mailSvc.Clear()
	s.schedCli.ClearCache()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSetTheme(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Theme string `json:"theme"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "Requête invalide")
		return
	}
	if err := s.store.SetTheme(body.Theme); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"theme": s.store.Snapshot().Theme})
}

func (s *Server) handleMailFolders(w http.ResponseWriter, _ *http.Request) {
	folders, err := s.mailSvc.ListFolders()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"folders": folders})
}

func (s *Server) handleMailMessages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	folder := q.Get("folder")
	if folder == "" {
		folder = "INBOX"
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 40
	}
	force := q.Get("force") == "1" || q.Get("force") == "true"

	res, err := s.mailSvc.ListMessages(folder, offset, limit, force)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleMailSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	days, _ := strconv.Atoi(q.Get("days"))
	params := mail.SearchParams{
		Folder:         q.Get("folder"),
		Query:          q.Get("q"),
		From:           q.Get("from"),
		Subject:        q.Get("subject"),
		UnreadOnly:     q.Get("unread") == "1" || q.Get("unread") == "true",
		FlaggedOnly:    q.Get("flagged") == "1" || q.Get("flagged") == "true",
		HasAttachments: q.Get("attachments") == "1" || q.Get("attachments") == "true",
		Days:           days,
		ServerSearch:   q.Get("server") == "1" || q.Get("server") == "true",
	}
	msgs, err := s.mailSvc.Search(params)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

func (s *Server) handleMailGetMessage(w http.ResponseWriter, r *http.Request) {
	uid64, err := strconv.ParseUint(r.PathValue("uid"), 10, 32)
	if err != nil || uid64 == 0 {
		writeErr(w, http.StatusBadRequest, "UID invalide")
		return
	}
	folder := r.URL.Query().Get("folder")
	if folder == "" {
		folder = "INBOX"
	}
	det, err := s.mailSvc.GetMessage(folder, uint32(uid64))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	if !det.Read && r.URL.Query().Get("mark_read") != "0" {
		t := true
		det.Read = true
		go func() {
			_ = s.mailSvc.SetFlags(folder, uint32(uid64), &t, nil)
		}()
	}
	writeJSON(w, http.StatusOK, det)
}

func (s *Server) handleMailAttachment(w http.ResponseWriter, r *http.Request) {
	uid64, err := strconv.ParseUint(r.PathValue("uid"), 10, 32)
	if err != nil || uid64 == 0 {
		writeErr(w, http.StatusBadRequest, "UID invalide")
		return
	}
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || idx < 0 {
		writeErr(w, http.StatusBadRequest, "Index pièce jointe invalide")
		return
	}
	folder := r.URL.Query().Get("folder")
	if folder == "" {
		folder = "INBOX"
	}
	att, err := s.mailSvc.GetAttachment(folder, uint32(uid64), idx)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	ct := att.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, att.Filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(att.Data)
}

func (s *Server) handleMailFlags(w http.ResponseWriter, r *http.Request) {
	uid64, err := strconv.ParseUint(r.PathValue("uid"), 10, 32)
	if err != nil || uid64 == 0 {
		writeErr(w, http.StatusBadRequest, "UID invalide")
		return
	}
	var body struct {
		Folder  string `json:"folder"`
		Read    *bool  `json:"read"`
		Flagged *bool  `json:"flagged"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "Requête invalide")
		return
	}
	if err := s.mailSvc.SetFlags(body.Folder, uint32(uid64), body.Read, body.Flagged); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMailDelete(w http.ResponseWriter, r *http.Request) {
	uid64, err := strconv.ParseUint(r.PathValue("uid"), 10, 32)
	if err != nil || uid64 == 0 {
		writeErr(w, http.StatusBadRequest, "UID invalide")
		return
	}
	folder := r.URL.Query().Get("folder")
	if err := s.mailSvc.DeleteMessage(folder, uint32(uid64)); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSchedule(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	start := q.Get("start")
	end := q.Get("end")
	if start == "" || end == "" {
		now := time.Now()
		wd := int(now.Weekday())
		if wd == 0 {
			wd = 7
		}
		mon := now.AddDate(0, 0, -(wd - 1))
		start = mon.Format("2006-01-02")
		end = mon.AddDate(0, 0, 6).Format("2006-01-02")
	}
	force := q.Get("force") == "1" || q.Get("force") == "true"

	courses, err := s.fetchScheduleAuthed(r.Context(), start, end, force)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"start":   start,
		"end":     end,
		"courses": courses,
	})
}

func (s *Server) fetchScheduleAuthed(ctx context.Context, start, end string, force bool) ([]schedule.Course, error) {
	snap := s.store.Snapshot()
	if snap.Account == nil {
		return nil, errors.New("non connecté")
	}

	courses, err := s.schedCli.GetProgramme(ctx, snap.Account.VecuAccessToken, start, end, force)
	if err == nil {
		return courses, nil
	}
	var unauth schedule.ErrUnauthorized
	if !errors.As(err, &unauth) {
		return nil, err
	}

	s.schedMu.Lock()
	defer s.schedMu.Unlock()

	snap = s.store.Snapshot()
	if snap.Account == nil {
		return nil, errors.New("non connecté")
	}

	if snap.Account.VecuRefreshToken != "" {
		if ref, err := s.schedCli.Refresh(ctx, snap.Account.VecuRefreshToken); err == nil && ref.AccessToken != "" {
			_ = s.store.UpdateVecuTokens(ref.AccessToken, ref.RefreshToken)
			return s.schedCli.GetProgramme(ctx, ref.AccessToken, start, end, force)
		}
	}

	if snap.Account.Password != "" {
		if loginRes, err := s.schedCli.Login(ctx, snap.Account.Email, snap.Account.Password); err == nil {
			_ = s.store.UpdateVecuTokens(loginRes.AccessToken, loginRes.RefreshToken)
			return s.schedCli.GetProgramme(ctx, loginRes.AccessToken, start, end, force)
		}
	}
	return nil, errors.New("session emploi du temps expirée, reconnectez-vous")
}
