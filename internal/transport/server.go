package transport

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/auth"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/metrics"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/sfu"
)

// signupStatus maps a signup error to an HTTP status code.
func signupStatus(err error) int {
	switch {
	case errors.Is(err, auth.ErrUserExists):
		return http.StatusConflict
	case errors.Is(err, auth.ErrInvalidInput):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// Authenticator issues and verifies tokens and manages accounts. Implemented by
// internal/auth; kept as an interface here so transport does not depend on the
// concrete store/JWT types (and tests can stub it).
type Authenticator interface {
	Signup(username, password string) error
	Login(username, password string) (token string, err error)
	Verify(token string) (username string, err error)
}

// ICEConfig configures WebRTC audio connectivity (STUN/TURN + UDP transport).
type ICEConfig struct {
	// STUNURLs are STUN server URLs (e.g. "stun:stun.l.google.com:19302").
	STUNURLs []string
	// TURNURLs are TURN server URLs; when set, TURNUsername/TURNCredential are
	// advertised with them.
	TURNURLs       []string
	TURNUsername   string
	TURNCredential string
	// UDPMuxPort, when > 0, binds a single UDP port for all SRTP media. When 0,
	// Pion uses ephemeral ports (fine for local development and tests).
	UDPMuxPort int
}

// enabled reports whether audio should be wired up (any ICE server configured).
func (i ICEConfig) enabled() bool {
	return len(i.STUNURLs) > 0 || len(i.TURNURLs) > 0
}

// Config tunes server behavior.
type Config struct {
	Limits       domain.Limits
	Settings     domain.Settings
	PingInterval time.Duration
	PongWait     time.Duration
	ICE          ICEConfig
}

// DefaultConfig returns sensible defaults. Audio uses a public STUN server and
// ephemeral UDP ports by default (suitable for local/LAN use).
func DefaultConfig() Config {
	return Config{
		Limits:       domain.DefaultLimits(),
		Settings:     domain.DefaultSettings(),
		PingInterval: 20 * time.Second,
		PongWait:     30 * time.Second,
		ICE: ICEConfig{
			STUNURLs: []string{"stun:stun.l.google.com:19302"},
		},
	}
}

// Server wires the registry, hubs, metrics, and HTTP routes together.
type Server struct {
	cfg      Config
	registry domain.RoomRegistry
	metrics  *metrics.Metrics
	auth     Authenticator
	upgrader websocket.Upgrader
	// sfuAPI is the shared WebRTC API (nil when audio is disabled or setup failed).
	sfuAPI *sfu.API

	mu   sync.Mutex
	hubs map[string]*hub
}

// NewServer constructs a Server. auth may be nil to disable accounts (guests
// only); when nil, join never requires a token. If ICE is configured, a shared
// WebRTC API is built for audio; on failure audio is disabled but the server
// still starts (text chat is unaffected).
func NewServer(cfg Config, registry domain.RoomRegistry, m *metrics.Metrics, auth Authenticator) *Server {
	s := &Server{
		cfg:      cfg,
		registry: registry,
		metrics:  m,
		auth:     auth,
		hubs:     make(map[string]*hub),
		upgrader: websocket.Upgrader{
			// Allow all origins; a production deployment should restrict this.
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
	if cfg.ICE.enabled() {
		if api, err := sfu.NewAPI(sfu.Config{
			ICEServers: iceServers(cfg.ICE),
			UDPMuxPort: cfg.ICE.UDPMuxPort,
		}); err == nil {
			s.sfuAPI = api
		}
	}
	return s
}

// iceServers maps the transport ICE config to the sfu package's ICE servers.
func iceServers(c ICEConfig) []sfu.ICEServer {
	var out []sfu.ICEServer
	if len(c.STUNURLs) > 0 {
		out = append(out, sfu.ICEServer{URLs: c.STUNURLs})
	}
	if len(c.TURNURLs) > 0 {
		out = append(out, sfu.ICEServer{
			URLs:       c.TURNURLs,
			Username:   c.TURNUsername,
			Credential: c.TURNCredential,
		})
	}
	return out
}

// Routes registers HTTP routes on the given Gin engine.
func (s *Server) Routes(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})
	r.GET("/metrics", gin.WrapH(promhttp.HandlerFor(s.metrics.Registry(), promhttp.HandlerOpts{})))
	r.GET("/ws", s.handleWS)

	// Read-only settings for the frontend (no secrets).
	r.GET("/api/settings", s.handleSettings)

	// Auth endpoints (only when accounts are enabled).
	if s.auth != nil {
		r.POST("/api/signup", s.handleSignup)
		r.POST("/api/login", s.handleLogin)
	}
}

// isAPIPath reports whether p is a server API route (never served as static).
func isAPIPath(p string) bool {
	switch p {
	case "/ws", "/metrics", "/healthz":
		return true
	}
	return len(p) >= 5 && p[:5] == "/api/"
}

// handleSettings returns the effective read-only policy, including the ICE
// server list the browser needs to build its RTCPeerConnection for audio.
func (s *Server) handleSettings(c *gin.Context) {
	set := s.cfg.Settings
	c.JSON(http.StatusOK, gin.H{
		"allowGuests":         set.AllowGuests,
		"enforceRoomPassword": set.EnforceRoomPassword,
		"passwordRule":        string(set.PasswordRule),
		"roomNumberMin":       6,
		"roomNumberMax":       9,
		"passwordMin":         6,
		"passwordMax":         9,
		"audioEnabled":        s.sfuAPI != nil,
		"videoEnabled":        s.sfuAPI != nil,
		"iceServers":          s.iceServersView(),
	})
}

// iceServerView is the browser-facing RTCIceServer shape.
type iceServerView struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

func (s *Server) iceServersView() []iceServerView {
	c := s.cfg.ICE
	out := []iceServerView{}
	if len(c.STUNURLs) > 0 {
		out = append(out, iceServerView{URLs: c.STUNURLs})
	}
	if len(c.TURNURLs) > 0 {
		out = append(out, iceServerView{
			URLs:       c.TURNURLs,
			Username:   c.TURNUsername,
			Credential: c.TURNCredential,
		})
	}
	return out
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// handleSignup creates a new account.
func (s *Server) handleSignup(c *gin.Context) {
	var body credentials
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if err := s.auth.Signup(body.Username, body.Password); err != nil {
		c.JSON(signupStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

// handleLogin verifies credentials and returns a token.
func (s *Server) handleLogin(c *gin.Context) {
	var body credentials
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	token, err := s.auth.Login(body.Username, body.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// ServeStatic serves the built frontend from dir with SPA fallback: unknown
// non-API paths return index.html so client-side routing works. API routes
// (/ws, /metrics, /healthz) are already registered and take precedence.
func (s *Server) ServeStatic(r *gin.Engine, dir string) {
	index := filepath.Join(dir, "index.html")
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		// Never hijack API routes.
		if isAPIPath(p) {
			c.Status(http.StatusNotFound)
			return
		}
		// Serve an existing static asset directly.
		if p != "/" {
			candidate := filepath.Join(dir, filepath.Clean(p))
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				c.File(candidate)
				return
			}
		}
		// SPA fallback.
		if _, err := os.Stat(index); err == nil {
			c.File(index)
			return
		}
		c.String(http.StatusNotFound, "frontend not built (run: make frontend-build)")
	})
}

// getOrCreateHub returns the running hub for a room, creating the room and hub
// if needed. The password is only used when the room is first created.
func (s *Server) getOrCreateHub(number, password string) *hub {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h, ok := s.hubs[number]; ok {
		return h
	}
	room, _ := s.registry.GetOrCreate(number, password)
	h := newHub(room, s.metrics, s.removeHub, s.sfuAPI)
	s.hubs[number] = h
	if s.metrics != nil {
		s.metrics.RoomsActive.Inc()
	}
	go h.run()
	return h
}

func (s *Server) removeHub(number string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h, ok := s.hubs[number]; ok {
		if h.sfu != nil {
			h.sfu.CloseAll()
		}
		delete(s.hubs, number)
		s.registry.Remove(number)
		if s.metrics != nil {
			s.metrics.RoomsActive.Dec()
		}
	}
}
