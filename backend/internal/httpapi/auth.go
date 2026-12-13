package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"divismart/backend/internal/auth"
	"divismart/backend/internal/mail"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var errNoRows = pgx.ErrNoRows

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusBadRequest, "Bad Request")
		return
	}
	email := fieldString(body, "email")
	nome := fieldString(body, "nome")
	sobrenome := fieldString(body, "sobrenome")
	senha := fieldString(body, "senha")

	var existing int
	err = s.db.QueryRow(r.Context(), "SELECT userid FROM users WHERE email = $1", email).Scan(&existing)
	if err == nil {
		writeText(w, http.StatusBadRequest, "O email informado já foi utilizado!")
		return
	}
	if !errors.Is(err, errNoRows) {
		log.Printf("Erro no registro: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(senha), 10)
	if err != nil {
		log.Printf("Erro no registro: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	var userID int
	err = s.db.QueryRow(r.Context(),
		"INSERT INTO users (email, nome, sobrenome, password) VALUES ($1, $2, $3, $4) RETURNING userid",
		email, nome, sobrenome, string(hash),
	).Scan(&userID)
	if err != nil {
		log.Printf("Erro no registro: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	token, err := auth.Create(s.cfg.SessionSecret, userID, false, true, nil, s.now(), auth.MaxAge)
	if err != nil {
		log.Printf("Erro no registro: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Registro realizado com sucesso",
		"token":   token,
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusBadRequest, "Bad Request")
		return
	}
	var userID int
	var hash string
	err = s.db.QueryRow(r.Context(), "SELECT userid, password FROM users WHERE email = $1", fieldString(body, "email")).Scan(&userID, &hash)
	if errors.Is(err, errNoRows) {
		writeText(w, http.StatusUnauthorized, "Credenciais inválidas")
		return
	}
	if err != nil {
		log.Printf("Erro no login: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(fieldString(body, "senha"))) != nil {
		writeText(w, http.StatusUnauthorized, "Credenciais inválidas")
		return
	}
	token, err := auth.Create(s.cfg.SessionSecret, userID, false, true, nil, s.now(), auth.MaxAge)
	if err != nil {
		log.Printf("Erro no login: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Login successful",
		"token":   token,
	})
}

func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Informe um e-mail válido."})
		return
	}
	email := strings.ToLower(strings.TrimSpace(fieldString(body, "email")))
	if email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Informe um e-mail válido."})
		return
	}
	const generic = "Se o e-mail estiver registrado, um link de redefinição foi enviado."
	var userID int
	var nome, storedEmail string
	err = s.db.QueryRow(r.Context(),
		"SELECT userid, nome, email FROM users WHERE LOWER(email) = $1", email,
	).Scan(&userID, &nome, &storedEmail)
	if errors.Is(err, errNoRows) {
		writeJSON(w, http.StatusOK, map[string]string{"message": generic})
		return
	}
	if err != nil {
		log.Printf("Erro ao solicitar redefinição: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Não foi possível processar a solicitação."})
		return
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		log.Printf("Erro ao solicitar redefinição: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Não foi possível processar a solicitação."})
		return
	}
	token := hex.EncodeToString(raw)
	hash, err := bcrypt.GenerateFromPassword([]byte(token), 10)
	if err != nil {
		log.Printf("Erro ao solicitar redefinição: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Não foi possível processar a solicitação."})
		return
	}
	expires := s.now().Add(time.Hour)
	_, err = s.db.Exec(r.Context(), `
		INSERT INTO password_resets ("userId", token_hash, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT ("userId")
		DO UPDATE SET
		  token_hash = EXCLUDED.token_hash,
		  expires_at = EXCLUDED.expires_at,
		  created_at = NOW()`, userID, string(hash), expires)
	if err != nil {
		log.Printf("Erro ao solicitar redefinição: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Não foi possível processar a solicitação."})
		return
	}
	resetURL := s.cfg.FrontendURL + "/reset-password?token=" + url.QueryEscape(token)
	err = mail.Send(s.cfg, mail.Message{
		To:      storedEmail,
		Subject: "Redefinição de senha - DiviSmart",
		HTML:    mail.PasswordResetHTML(nome, resetURL),
		Text:    "Olá, " + nome + ". Acesse este link para redefinir sua senha: " + resetURL,
	})
	if err != nil {
		log.Printf("Erro ao solicitar redefinição: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Não foi possível processar a solicitação."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": generic})
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusBadRequest, "Token e nova senha são obrigatórios.")
		return
	}
	token := fieldString(body, "token")
	password := fieldString(body, "password")
	if token == "" || password == "" {
		writeText(w, http.StatusBadRequest, "Token e nova senha são obrigatórios.")
		return
	}
	rows, err := s.db.Query(r.Context(), `
		SELECT pr."userId", pr.token_hash, u.email
		FROM password_resets pr
		JOIN users u ON pr."userId" = u.userid
		WHERE pr.expires_at > NOW()`)
	if err != nil {
		log.Printf("Erro no reset-password: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
		return
	}
	defer rows.Close()

	var userID int
	var email string
	found := false
	for rows.Next() {
		var id int
		var hash string
		var rowEmail string
		if err := rows.Scan(&id, &hash, &rowEmail); err != nil {
			log.Printf("Erro no reset-password: %v", err)
			writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(token)) == nil {
			userID = id
			email = rowEmail
			found = true
			break
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("Erro no reset-password: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
		return
	}
	if !found {
		writeText(w, http.StatusBadRequest, "Token de redefinição inválido ou expirado.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		log.Printf("Erro no reset-password: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
		return
	}
	if _, err := s.db.Exec(r.Context(), "UPDATE users SET password = $1 WHERE userid = $2", string(hash), userID); err != nil {
		log.Printf("Erro no reset-password: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
		return
	}
	if _, err := s.db.Exec(r.Context(), `DELETE FROM password_resets WHERE "userId" = $1`, userID); err != nil {
		log.Printf("Erro no reset-password: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
		return
	}
	if err := mail.Send(s.cfg, mail.Message{
		To:      email,
		Subject: "Sua senha foi redefinida - DiviSmart",
		HTML:    mail.PasswordChangedHTML(),
		Text:    "Sua senha foi redefinida com sucesso!",
	}); err != nil {
		log.Printf("Erro no reset-password: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao redefinir a senha.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Sua senha foi redefinida com sucesso!"})
}

func (s *Server) profileLoad(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var email, nome, sobrenome string
	err := s.db.QueryRow(r.Context(),
		"SELECT email, nome, sobrenome FROM users WHERE userid = $1", id.UserID,
	).Scan(&email, &nome, &sobrenome)
	if errors.Is(err, errNoRows) {
		writeText(w, http.StatusNotFound, "Usuário não encontrado")
		return
	}
	if err != nil {
		log.Printf("Erro ao carregar perfil: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"email": email, "nome": nome, "sobrenome": sobrenome,
	})
}

func (s *Server) usersUpdate(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusBadRequest, "Email, nome e sobrenome são obrigatórios.")
		return
	}
	email := strings.TrimSpace(fieldString(body, "email"))
	nome := strings.TrimSpace(fieldString(body, "nome"))
	sobrenome := strings.TrimSpace(fieldString(body, "sobrenome"))
	if email == "" || nome == "" || sobrenome == "" {
		writeText(w, http.StatusBadRequest, "Email, nome e sobrenome são obrigatórios.")
		return
	}
	var other int
	err = s.db.QueryRow(r.Context(),
		"SELECT userid FROM users WHERE email = $1 AND userid <> $2", email, id.UserID,
	).Scan(&other)
	if err == nil {
		writeText(w, http.StatusBadRequest, "O email informado já foi utilizado!")
		return
	}
	if !errors.Is(err, errNoRows) {
		log.Printf("Erro ao atualizar perfil: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	var userID int
	var outEmail, outNome, outSobrenome string
	err = s.db.QueryRow(r.Context(), `
		UPDATE users
		SET email = $1, nome = $2, sobrenome = $3
		WHERE userid = $4
		RETURNING userid, email, nome, sobrenome`,
		email, nome, sobrenome, id.UserID,
	).Scan(&userID, &outEmail, &outNome, &outSobrenome)
	if errors.Is(err, errNoRows) {
		writeText(w, http.StatusNotFound, "Usuário não encontrado")
		return
	}
	if err != nil {
		log.Printf("Erro ao atualizar perfil: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Perfil atualizado com sucesso",
		"user": map[string]any{
			"userid": userID, "email": outEmail, "nome": outNome, "sobrenome": outSobrenome,
		},
	})
}

func (s *Server) userName(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var nome string
	err := s.db.QueryRow(r.Context(), "SELECT nome FROM users WHERE userid = $1", id.UserID).Scan(&nome)
	if errors.Is(err, errNoRows) {
		writeText(w, http.StatusNotFound, "Nome de usuário não encontrado")
		return
	}
	if err != nil {
		log.Printf("Erro ao obter nome do usuário: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"Nome": nome})
}

func (s *Server) verifySession(w http.ResponseWriter, r *http.Request) {
	id, ok := s.readIdentity(r)
	if !ok {
		writeText(w, http.StatusUnauthorized, "Sessão expirada")
		return
	}
	var isDemo, canLogout bool
	err := s.db.QueryRow(r.Context(),
		"SELECT is_demo, can_logout FROM users WHERE userid = $1", id.UserID,
	).Scan(&isDemo, &canLogout)
	if err != nil && !errors.Is(err, errNoRows) {
		log.Printf("Erro ao verificar sessão: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	resp := map[string]any{
		"authenticated": true,
		"isDemo":        id.IsDemo || isDemo,
		"canLogout":     true,
	}
	if err == nil {
		resp["canLogout"] = canLogout
	}
	if id.CarteiraID != nil {
		resp["carteiraId"] = *id.CarteiraID
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) setActiveCarteira(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusBadRequest, "CarteiraID não informado")
		return
	}
	raw, exists := body["cID"]
	if !exists || missing(raw) {
		writeText(w, http.StatusBadRequest, "CarteiraID não informado")
		return
	}
	carteiraID, ok := intPtrFrom(raw)
	if !ok {
		writeText(w, http.StatusBadRequest, "CarteiraID não informado")
		return
	}
	id.CarteiraID = carteiraID
	token, err := tokenString(s, id)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message":    "Carteira ativa definida",
		"carteiraId": *carteiraID,
		"token":      token,
	})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	writeText(w, http.StatusOK, "sucesso")
}

func (s *Server) usersLoad(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var nome string
	err := s.db.QueryRow(r.Context(), "SELECT nome FROM users WHERE userid = $1", id.UserID).Scan(&nome)
	if errors.Is(err, errNoRows) {
		writeText(w, http.StatusUnauthorized, "Usuário não encontrado")
		return
	}
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"Nome": nome})
}

func (s *Server) demoLogin(w http.ResponseWriter, r *http.Request) {
	var userID int
	err := s.db.QueryRow(r.Context(),
		"SELECT userid FROM users WHERE email = $1", s.cfg.DemoUserEmail,
	).Scan(&userID)
	if errors.Is(err, errNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Usuário de demonstração não encontrado."})
		return
	}
	if err != nil {
		log.Printf("Erro na rota /users_demo_login: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor."})
		return
	}
	names := []string{"Carteira Conservadora", "Carteira Moderada", "Carteira Arrojada"}
	for _, nome := range names {
		var one int
		err := s.db.QueryRow(r.Context(), `
			SELECT 1 FROM carteiras
			WHERE userid = $1 AND nome = $2 AND deletedat IS NULL`, userID, nome).Scan(&one)
		if errors.Is(err, errNoRows) {
			if _, err := s.db.Exec(r.Context(),
				"INSERT INTO carteiras (nome, userid) VALUES ($1, $2)", nome, userID); err != nil {
				log.Printf("Erro na rota /users_demo_login: %v", err)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor."})
				return
			}
			continue
		}
		if err != nil {
			log.Printf("Erro na rota /users_demo_login: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor."})
			return
		}
	}
	var carteiraID *int
	var found int
	err = s.db.QueryRow(r.Context(), `
		SELECT carteiraid FROM carteiras
		WHERE userid = $1 AND deletedat IS NULL
		ORDER BY carteiraid ASC
		LIMIT 1`, userID).Scan(&found)
	if err == nil {
		carteiraID = &found
	} else if !errors.Is(err, errNoRows) {
		log.Printf("Erro na rota /users_demo_login: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor."})
		return
	}
	token, err := auth.Create(s.cfg.SessionSecret, userID, true, false, carteiraID, s.now(), auth.MaxAge)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor."})
		return
	}
	resp := map[string]any{
		"message":   "Login de demonstração realizado com sucesso.",
		"isDemo":    true,
		"canLogout": false,
		"token":     token,
	}
	if carteiraID != nil {
		resp["carteiraId"] = *carteiraID
	} else {
		resp["carteiraId"] = nil
	}
	writeJSON(w, http.StatusOK, resp)
}
