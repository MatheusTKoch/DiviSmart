package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config mirrors the environment the Node process already reads.
// Redis is intentionally absent: the Bearer token is the credential.
type Config struct {
	Port                  string
	PostgresUser          string
	PostgresPassword      string
	PostgresDB            string
	PostgresHost          string
	PostgresPort          string
	SessionSecret         string
	AllowedOrigins        []string
	SMTPHost              string
	SMTPPort              int
	SMTPSecure            bool
	SMTPUser              string
	SMTPPassword          string
	SMTPFrom              string
	FrontendURL           string
	DemoUserEmail         string
	StateDir              string
	AppUser               string
	AppPassword           string
	B3ArquivosBase        string
	B3CotahistBase        string
	B3ListedCompanyURL    string
	B3ListedFundsURL      string
	TesouroCKANURL        string
	TesouroCupomCKANURL   string
	CVMFIIMensalURL       string
	IngestMinInterval     time.Duration
	IngestHTTPTimeout     time.Duration
	IngestBackfillTimeout time.Duration
}

func Load() Config {
	// Do not override variables already injected by Compose.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173,https://matheustkoch.github.io"
	}
	var allowed []string
	for _, origin := range strings.Split(origins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			allowed = append(allowed, origin)
		}
	}

	smtpPort := 587
	if raw := os.Getenv("SMTP_PORT"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			smtpPort = n
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}
	pgPort := os.Getenv("POSTGRES_PORT")
	if pgPort == "" {
		pgPort = "5432"
	}
	demo := strings.TrimSpace(os.Getenv("DEMO_USER_EMAIL"))
	if demo == "" {
		demo = "demo@divismart.com"
	}

	return Config{
		Port:                  port,
		PostgresUser:          os.Getenv("POSTGRES_USER"),
		PostgresPassword:      os.Getenv("POSTGRES_PASSWORD"),
		PostgresDB:            os.Getenv("POSTGRES_DB"),
		PostgresHost:          envOr("POSTGRES_HOST_DB", "db"),
		PostgresPort:          pgPort,
		SessionSecret:         os.Getenv("SESSION_SECRET"),
		AllowedOrigins:        allowed,
		SMTPHost:              os.Getenv("SMTP_HOST"),
		SMTPPort:              smtpPort,
		SMTPSecure:            os.Getenv("SMTP_SECURE") == "true",
		SMTPUser:              os.Getenv("SMTP_USER"),
		SMTPPassword:          os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:              os.Getenv("SMTP_FROM"),
		FrontendURL:           os.Getenv("FRONTEND_URL"),
		DemoUserEmail:         demo,
		StateDir:              os.Getenv("DIVISMART_STATE_DIR"),
		AppUser:               os.Getenv("APP_USER"),
		AppPassword:           os.Getenv("APP_PASSWORD"),
		B3ArquivosBase:        envOr("B3_ARQUIVOS_BASE", "https://arquivos.b3.com.br"),
		B3CotahistBase:        envOr("B3_COTAHIST_BASE", "https://bvmf.bmfbovespa.com.br/InstDados/SerHist"),
		B3ListedCompanyURL:    envOr("B3_LISTED_COMPANY_URL", "https://sistemaswebb3-listados.b3.com.br/listedCompaniesProxy/CompanyCall/GetListedSupplementCompany"),
		B3ListedFundsURL:      envOr("B3_LISTED_FUNDS_URL", "https://sistemaswebb3-listados.b3.com.br/fundsProxy/fundsCall/GetListedSupplementFunds"),
		TesouroCKANURL:        envOr("TESOURO_CKAN_URL", "https://www.tesourotransparente.gov.br/ckan/api/3/action/package_show?id=taxas-dos-titulos-ofertados-pelo-tesouro-direto"),
		TesouroCupomCKANURL:   envOr("TESOURO_CUPOM_CKAN_URL", "https://www.tesourotransparente.gov.br/ckan/api/3/action/package_show?id=resgates-do-tesouro-direto"),
		CVMFIIMensalURL:       envOr("CVM_FII_MENSAL_URL", "https://dados.cvm.gov.br/dados/FII/DOC/INF_MENSAL/DADOS"),
		IngestMinInterval:     envDuration("INGEST_MIN_INTERVAL", 2*time.Second),
		IngestHTTPTimeout:     envDuration("INGEST_HTTP_TIMEOUT", 60*time.Second),
		IngestBackfillTimeout: envDuration("INGEST_BACKFILL_TIMEOUT", 5*time.Minute),
	}
}

func envDuration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c Config) AppDSN() string {
	return dsn(c.PostgresUser, c.PostgresPassword, c.PostgresHost, c.PostgresPort, c.PostgresDB)
}

func (c Config) AdminDSN() string {
	return dsn(c.PostgresUser, c.PostgresPassword, c.PostgresHost, c.PostgresPort, "template1")
}

func dsn(user, password, host, port, database string) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   fmt.Sprintf("%s:%s", host, port),
		Path:   "/" + database,
	}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	return u.String()
}
