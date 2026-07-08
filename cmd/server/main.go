// Command server runs the lazy-rabbit-mmuc chat backend: WebSocket chat,
// auth (signup/login), settings, health check, and Prometheus metrics.
package main

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/auth"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/metrics"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/transport"
)

// envList splits a comma-separated env var into a trimmed, non-empty slice.
func envList(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// loadICE builds the WebRTC ICE config from env vars, keeping DefaultConfig's
// STUN default unless STUN_URLS is set.
func loadICE(def transport.ICEConfig) transport.ICEConfig {
	if urls := envList("STUN_URLS"); urls != nil {
		def.STUNURLs = urls
	}
	def.TURNURLs = envList("TURN_URLS")
	def.TURNUsername = os.Getenv("TURN_USERNAME")
	def.TURNCredential = os.Getenv("TURN_CREDENTIAL")
	if p := strings.TrimSpace(os.Getenv("UDP_MUX_PORT")); p != "" {
		if port, err := strconv.Atoi(p); err == nil {
			def.UDPMuxPort = port
		} else {
			log.Printf("invalid UDP_MUX_PORT %q; ignoring", p)
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func loadSettings() domain.Settings {
	s := domain.DefaultSettings()
	s.AllowGuests = envBool("ALLOW_GUESTS", s.AllowGuests)
	s.EnforceRoomPassword = envBool("ENFORCE_ROOM_PASSWORD", s.EnforceRoomPassword)
	if rule := strings.ToLower(strings.TrimSpace(os.Getenv("ROOM_PASSWORD_RULE"))); rule != "" {
		switch domain.PasswordRule(rule) {
		case domain.PasswordRuleDigits:
			s.PasswordRule = domain.PasswordRuleDigits
		case domain.PasswordRuleAlphanumeric:
			s.PasswordRule = domain.PasswordRuleAlphanumeric
		default:
			log.Printf("unknown ROOM_PASSWORD_RULE %q; using %q", rule, s.PasswordRule)
		}
	}
	return s
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8750"
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	m := metrics.New()
	registry := domain.NewMemRegistry(nil)

	cfg := transport.DefaultConfig()
	cfg.Settings = loadSettings()
	cfg.ICE = loadICE(cfg.ICE)

	// Set up accounts. Required when guests are disabled; optional otherwise.
	var authService transport.Authenticator
	dbPath := os.Getenv("USER_DB_PATH")
	if dbPath == "" {
		dbPath = "./data/users.db"
	}
	store, err := auth.OpenSQLiteStore(dbPath)
	if err != nil {
		log.Fatalf("open user store: %v", err)
	}
	defer func() { _ = store.Close() }()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if !cfg.Settings.AllowGuests {
			log.Fatalf("JWT_SECRET is required when ALLOW_GUESTS is false")
		}
		log.Printf("JWT_SECRET unset; using an ephemeral per-process secret (tokens won't survive restart)")
	}
	tokens := auth.NewTokenService(secret, 24*time.Hour)
	authService = auth.NewService(store, tokens)

	srv := transport.NewServer(cfg, registry, m, authService)
	srv.Routes(r)
	log.Printf("settings: allowGuests=%v enforcePassword=%v passwordRule=%s",
		cfg.Settings.AllowGuests, cfg.Settings.EnforceRoomPassword, cfg.Settings.PasswordRule)

	// Serve the built frontend (single-artifact deployment). Override the
	// directory with STATIC_DIR; empty disables static serving.
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "frontend/dist"
	}
	if _, err := os.Stat(staticDir); err == nil {
		srv.ServeStatic(r, staticDir)
		log.Printf("serving frontend from %s", staticDir)
	} else {
		log.Printf("static dir %q not found; frontend not served (run: make frontend-build)", staticDir)
	}

	// TLS is cert-gated: set both TLS_CERT and TLS_KEY to enable HTTPS/WSS;
	// leave either empty for plaintext HTTP (local dev).
	certFile := os.Getenv("TLS_CERT")
	keyFile := os.Getenv("TLS_KEY")

	if certFile != "" && keyFile != "" {
		log.Printf("lazy-rabbit-mmuc listening on %s (https)", addr)
		if err := r.RunTLS(addr, certFile, keyFile); err != nil {
			log.Fatalf("server error: %v", err)
		}
		return
	}

	log.Printf("lazy-rabbit-mmuc listening on %s (http)", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
