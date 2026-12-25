package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"divismart/backend/internal/auth"
	"divismart/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Identity struct {
	UserID     int
	IsDemo     bool
	CanLogout  bool
	CarteiraID *int
}

type Server struct {
	cfg config.Config
	db  *pgxpool.Pool
	now func() time.Time
	mux *http.ServeMux
}

func New(cfg config.Config, db *pgxpool.Pool) *Server {
	s := &Server{
		cfg: cfg,
		db:  db,
		now: time.Now,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

func ValidateSessionSecret(secret string) error {
	if len(secret) < 32 {
		return fmt.Errorf("SESSION_SECRET precisa de pelo menos 32 bytes")
	}
	return nil
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.health)
	s.mux.HandleFunc("POST /users_register", s.register)
	s.mux.HandleFunc("POST /users_login", s.login)
	s.mux.HandleFunc("POST /forgot-password", s.forgotPassword)
	s.mux.HandleFunc("POST /reset-password", s.resetPassword)
	s.mux.HandleFunc("GET /profile_load", s.auth(s.profileLoad))
	s.mux.HandleFunc("PUT /users_update", s.authDemo(s.usersUpdate))
	s.mux.HandleFunc("GET /get_user_name", s.auth(s.userName))
	s.mux.HandleFunc("GET /verify_session", s.verifySession)
	s.mux.HandleFunc("POST /set_active_carteira", s.auth(s.setActiveCarteira))
	s.mux.HandleFunc("POST /logout", s.logout)
	s.mux.HandleFunc("GET /users_load", s.auth(s.usersLoad))
	s.mux.HandleFunc("POST /users_demo_login", s.demoLogin)

	s.mux.HandleFunc("POST /carteira", s.authDemo(s.carteiraCreate))
	s.mux.HandleFunc("POST /carteira_load", s.auth(s.carteiraLoad))
	s.mux.HandleFunc("POST /carteira_name", s.auth(s.carteiraName))
	s.mux.HandleFunc("POST /carteira_dados", s.auth(s.carteiraDados))
	s.mux.HandleFunc("POST /carteira_delete", s.authDemo(s.carteiraDelete))
	s.mux.HandleFunc("POST /acoes_cadastro", s.authDemo(s.acoesCadastro))
	s.mux.HandleFunc("POST /fii_cadastro", s.authDemo(s.fiiCadastro))
	s.mux.HandleFunc("POST /tesouro_cadastro", s.authDemo(s.tesouroCadastro))
	s.mux.HandleFunc("POST /carteira_ativos", s.auth(s.carteiraAtivos))

	s.mux.HandleFunc("POST /cotacoes_load", s.auth(s.cotacoesLoad))
	s.mux.HandleFunc("POST /dividendos_load", s.auth(s.dividendosLoad))
	s.mux.HandleFunc("POST /dividendos_agenda", s.auth(s.dividendosAgenda))
	s.mux.HandleFunc("POST /chart_dividendos", s.auth(s.chartDividendos))
	s.mux.HandleFunc("POST /ativos_load", s.auth(s.ativosLoad))
	s.mux.HandleFunc("GET /noticias", s.auth(s.noticias))
	s.mux.HandleFunc("POST /relatorios_load", s.auth(s.relatoriosLoad))
}

func (s *Server) Handler() http.Handler {
	return s.withHeaders(s.withCORS(s.mux))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ok")
}

func (s *Server) ListenAndServe() error {
	if err := ValidateSessionSecret(s.cfg.SessionSecret); err != nil {
		return err
	}
	addr := ":" + s.cfg.Port
	log.Printf("Server rodando na porta %s.", s.cfg.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return srv.ListenAndServe()
}

type idKey struct{}

func withIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, idKey{}, id)
}

func identityOf(r *http.Request) Identity {
	id, _ := r.Context().Value(idKey{}).(Identity)
	return id
}

func (s *Server) readIdentity(r *http.Request) (Identity, bool) {
	claims, ok := auth.ReadBearer(s.cfg.SessionSecret, r.Header.Get("Authorization"), s.now())
	if !ok || claims.UserID == 0 {
		return Identity{}, false
	}
	return Identity{
		UserID:     claims.UserID,
		IsDemo:     claims.IsDemo,
		CanLogout:  claims.CanLogout,
		CarteiraID: claims.CarteiraID,
	}, true
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.readIdentity(r)
		if !ok {
			writeText(w, http.StatusUnauthorized, "Usuário não autenticado")
			return
		}
		next(w, r.WithContext(withIdentity(r.Context(), id)))
	}
}

func (s *Server) authDemo(next http.HandlerFunc) http.HandlerFunc {
	return s.auth(func(w http.ResponseWriter, r *http.Request) {
		id := identityOf(r)
		var isDemo bool
		err := s.db.QueryRow(r.Context(), "SELECT is_demo FROM users WHERE userid = $1", id.UserID).Scan(&isDemo)
		if err != nil && !errors.Is(err, errNoRows) {
			log.Printf("demo middleware: %v", err)
			writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
			return
		}
		if id.IsDemo || isDemo {
			writeText(w, http.StatusForbidden, "Conta demonstrativa: somente leitura.")
			return
		}
		next(w, r)
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	allowed := map[string]struct{}{}
	for _, origin := range s.cfg.AllowedOrigins {
		allowed[origin] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if _, ok := allowed[origin]; ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		next.ServeHTTP(w, r)
	})
}

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(bytes.TrimRight(buf.Bytes(), "\n"))
}

func readBody(r *http.Request) (map[string]any, error) {
	raw, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var body map[string]any
	if err := dec.Decode(&body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	return body, nil
}

func fieldString(body map[string]any, key string) string {
	v, ok := body[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

func sqlArg(v any) any {
	n, ok := v.(json.Number)
	if !ok {
		return v
	}
	if i, err := n.Int64(); err == nil {
		return i
	}
	if f, err := n.Float64(); err == nil {
		return f
	}
	return n.String()
}

func missing(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case json.Number:
		return t.String() == "" || t.String() == "0"
	case bool:
		return !t
	case float64:
		return t == 0
	default:
		return false
	}
}

func intPtrFrom(v any) (*int, bool) {
	switch t := v.(type) {
	case json.Number:
		i, err := t.Int64()
		if err != nil {
			f, ferr := t.Float64()
			if ferr != nil {
				return nil, false
			}
			n := int(f)
			return &n, true
		}
		n := int(i)
		return &n, true
	case float64:
		n := int(t)
		return &n, true
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(t))
		if err != nil {
			return nil, false
		}
		return &i, true
	default:
		return nil, false
	}
}

func tokenString(s *Server, id Identity) (string, error) {
	return auth.Create(s.cfg.SessionSecret, id.UserID, id.IsDemo, id.CanLogout, id.CarteiraID, s.now(), auth.MaxAge)
}
