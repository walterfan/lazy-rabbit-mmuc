package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/auth"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/metrics"
)

// newAuthServer builds a server with real auth and the given settings.
func newAuthServer(t *testing.T, settings domain.Settings) (*httptest.Server, *auth.Service) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	m := metrics.New()

	store, err := auth.OpenSQLiteStore(filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	svc := auth.NewService(store, auth.NewTokenService("test-secret", time.Hour))

	cfg := DefaultConfig()
	cfg.Settings = settings
	srv := NewServer(cfg, domain.NewMemRegistry(nil), m, svc)
	srv.Routes(r)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts, svc
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestSignupLoginEndpoints(t *testing.T) {
	ts, _ := newAuthServer(t, domain.DefaultSettings())

	// Signup.
	resp := postJSON(t, ts.URL+"/api/signup", map[string]string{"username": "alice", "password": "secret1"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("signup status = %d, want 201", resp.StatusCode)
	}
	_ = resp.Body.Close()

	// Duplicate signup -> conflict.
	resp = postJSON(t, ts.URL+"/api/signup", map[string]string{"username": "alice", "password": "secret1"})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("dup signup status = %d, want 409", resp.StatusCode)
	}
	_ = resp.Body.Close()

	// Login -> token.
	resp = postJSON(t, ts.URL+"/api/login", map[string]string{"username": "alice", "password": "secret1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d, want 200", resp.StatusCode)
	}
	var out struct{ Token string }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	_ = resp.Body.Close()
	if out.Token == "" {
		t.Fatal("login returned empty token")
	}

	// Wrong password -> 401.
	resp = postJSON(t, ts.URL+"/api/login", map[string]string{"username": "alice", "password": "nope123"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad login status = %d, want 401", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestSettingsEndpoint(t *testing.T) {
	settings := domain.Settings{AllowGuests: false, EnforceRoomPassword: true, PasswordRule: domain.PasswordRuleDigits}
	ts, _ := newAuthServer(t, settings)

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL+"/api/settings", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)

	if out["allowGuests"] != false || out["enforceRoomPassword"] != true || out["passwordRule"] != "digits" {
		t.Fatalf("settings = %+v", out)
	}
	if _, leaked := out["jwtSecret"]; leaked {
		t.Fatal("settings endpoint leaked a secret")
	}
}

func TestGuestPolicyOnJoin(t *testing.T) {
	// Guests disabled: join without token is rejected; with token is admitted.
	ts, svc := newAuthServer(t, domain.Settings{AllowGuests: false, PasswordRule: domain.PasswordRuleAlphanumeric})
	if err := svc.Signup("alice", "secret1"); err != nil {
		t.Fatal(err)
	}
	token, err := svc.Login("alice", "secret1")
	if err != nil {
		t.Fatal(err)
	}

	url := "ws" + ts.URL[len("http"):] + "/ws"

	// No token -> unauthorized.
	guest, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = guest.Close() }()
	_ = guest.WriteJSON(Envelope{Type: TypeJoin, Room: "123456", Nick: "eve"})
	env := readTypeConn(t, guest, TypeError)
	if env.Code != "unauthorized" {
		t.Fatalf("guest join = %+v, want unauthorized", env)
	}

	// Valid token -> admitted as the token's username.
	authed, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = authed.Close() }()
	_ = authed.WriteJSON(Envelope{Type: TypeJoin, Room: "123456", Nick: "ignored", Token: token})
	roster := readTypeConn(t, authed, TypeRoster)
	if len(roster.Occupants) != 1 || roster.Occupants[0].Name != "alice" {
		t.Fatalf("authed roster = %+v, want alice", roster.Occupants)
	}
}

func TestKickoff(t *testing.T) {
	ts, _ := newAuthServer(t, domain.DefaultSettings())
	url := "ws" + ts.URL[len("http"):] + "/ws"

	dialJoin := func(nick string) *websocket.Conn {
		c, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = c.WriteJSON(Envelope{Type: TypeJoin, Room: "123456", Nick: nick})
		readTypeConn(t, c, TypeRoster)
		return c
	}

	host := dialJoin("alice")
	defer func() { _ = host.Close() }()
	bob := dialJoin("bob")
	defer func() { _ = bob.Close() }()
	readTypeConn(t, host, TypePresence) // bob joined

	// Non-host cannot kick.
	_ = bob.WriteJSON(Envelope{Type: TypeKick, Nick: "alice"})
	if env := readTypeConn(t, bob, TypeError); env.Code != "forbidden" {
		t.Fatalf("non-host kick = %+v, want forbidden", env)
	}

	// Host kicks bob: bob gets kicked notification + connection closes; host
	// sees presence left.
	_ = host.WriteJSON(Envelope{Type: TypeKick, Nick: "bob"})
	if env := readTypeConn(t, bob, TypeKicked); env.Type != TypeKicked {
		t.Fatalf("bob envelope = %+v, want kicked", env)
	}
	if env := readTypeConn(t, host, TypePresence); env.Nick != "bob" || env.Action != PresenceLeft {
		t.Fatalf("host presence = %+v, want bob left", env)
	}
}

func TestKickoffSelfAndUnknownRejected(t *testing.T) {
	ts, _ := newAuthServer(t, domain.DefaultSettings())
	url := "ws" + ts.URL[len("http"):] + "/ws"
	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.WriteJSON(Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readTypeConn(t, c, TypeRoster)

	// Self-kick -> validation error.
	_ = c.WriteJSON(Envelope{Type: TypeKick, Nick: "alice"})
	if env := readTypeConn(t, c, TypeError); env.Code != "validation" {
		t.Fatalf("self-kick = %+v, want validation", env)
	}
	// Unknown target -> not_occupant.
	_ = c.WriteJSON(Envelope{Type: TypeKick, Nick: "ghost"})
	if env := readTypeConn(t, c, TypeError); env.Code != "not_occupant" {
		t.Fatalf("unknown kick = %+v, want not_occupant", env)
	}
}

// readTypeConn reads until an envelope of the given type is seen.
func readTypeConn(t *testing.T, c *websocket.Conn, typ string) Envelope {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < 10; i++ {
		var env Envelope
		if err := c.ReadJSON(&env); err != nil {
			t.Fatalf("read: %v", err)
		}
		if env.Type == typ {
			return env
		}
	}
	t.Fatalf("no %s envelope", typ)
	return Envelope{}
}
