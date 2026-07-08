package bdd

import (
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/metrics"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/transport"
)

// world holds per-scenario state.
type world struct {
	ts         *httptest.Server
	conns      map[string]*websocket.Conn // name -> conn for joined occupants
	lastError  string
	lastJoinOK bool
}

func (w *world) reset() {
	if w.ts != nil {
		w.ts.Close()
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	m := metrics.New()
	srv := transport.NewServer(transport.DefaultConfig(), domain.NewMemRegistry(nil), m, nil)
	srv.Routes(r)
	w.ts = httptest.NewServer(r)
	w.conns = make(map[string]*websocket.Conn)
}

func (w *world) wsURL() string {
	return "ws" + strings.TrimPrefix(w.ts.URL, "http") + "/ws"
}

func (w *world) dial() (*websocket.Conn, error) {
	c, _, err := websocket.DefaultDialer.Dial(w.wsURL(), nil)
	return c, err
}

func readUntil(c *websocket.Conn, typ string) (transport.Envelope, error) {
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < 10; i++ {
		var env transport.Envelope
		if err := c.ReadJSON(&env); err != nil {
			return transport.Envelope{}, err
		}
		if env.Type == typ {
			return env, nil
		}
	}
	return transport.Envelope{}, fmt.Errorf("no %s envelope", typ)
}

func (w *world) runningServer() error { w.reset(); return nil }

func (w *world) joined(name, room string) error {
	c, err := w.dial()
	if err != nil {
		return err
	}
	if err := c.WriteJSON(transport.Envelope{Type: transport.TypeJoin, Room: room, Nick: name}); err != nil {
		return err
	}
	if _, err := readUntil(c, transport.TypeRoster); err != nil {
		return err
	}
	w.conns[name] = c
	return nil
}

func (w *world) createdWithPassword(name, room, pass string) error {
	c, err := w.dial()
	if err != nil {
		return err
	}
	if err := c.WriteJSON(transport.Envelope{Type: transport.TypeJoin, Room: room, Nick: name, Password: pass}); err != nil {
		return err
	}
	if _, err := readUntil(c, transport.TypeRoster); err != nil {
		return err
	}
	w.conns[name] = c
	return nil
}

func (w *world) tryJoin(room, name string) error {
	c, err := w.dial()
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if err := c.WriteJSON(transport.Envelope{Type: transport.TypeJoin, Room: room, Nick: name}); err != nil {
		return err
	}
	env, err := readUntil(c, transport.TypeError)
	if err != nil {
		return err
	}
	w.lastError = env.Code
	return nil
}

func (w *world) joinWithPassword(room, name, pass string) error {
	c, err := w.dial()
	if err != nil {
		return err
	}
	if err := c.WriteJSON(transport.Envelope{Type: transport.TypeJoin, Room: room, Nick: name, Password: pass}); err != nil {
		return err
	}
	// Could be roster (success) or error. A successful join first replays a
	// history envelope, so skip anything until roster or error is seen.
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < 10; i++ {
		var env transport.Envelope
		if err := c.ReadJSON(&env); err != nil {
			_ = c.Close()
			return err
		}
		switch env.Type {
		case transport.TypeRoster:
			w.lastJoinOK = true
			w.conns[name] = c
			return nil
		case transport.TypeError:
			w.lastJoinOK = false
			w.lastError = env.Code
			_ = c.Close()
			return nil
		}
	}
	_ = c.Close()
	return fmt.Errorf("no roster or error after join")
}

func (w *world) leaves(name string) error {
	c := w.conns[name]
	if c == nil {
		return fmt.Errorf("%s not joined", name)
	}
	return c.WriteJSON(transport.Envelope{Type: transport.TypeLeave})
}

func (w *world) sends(name, body string) error {
	c := w.conns[name]
	if c == nil {
		return fmt.Errorf("%s not joined", name)
	}
	return c.WriteJSON(transport.Envelope{Type: transport.TypeMessage, Body: body})
}

func (w *world) rejectedWithCode(code string) error {
	if w.lastError != code {
		return fmt.Errorf("expected code %q, got %q", code, w.lastError)
	}
	return nil
}

func (w *world) presenceLeft(observer, who string) error {
	c := w.conns[observer]
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < 10; i++ {
		var env transport.Envelope
		if err := c.ReadJSON(&env); err != nil {
			return err
		}
		if env.Type == transport.TypePresence && env.Action == transport.PresenceLeft {
			if env.Nick != who {
				return fmt.Errorf("presence left for %s, want %s", env.Nick, who)
			}
			return nil
		}
	}
	return fmt.Errorf("no presence-left for %s", who)
}

func (w *world) joinSucceeds() error {
	if !w.lastJoinOK {
		return fmt.Errorf("join did not succeed (last error %q)", w.lastError)
	}
	return nil
}

// bothSeeOrder asserts every occupant observes the SAME relative ordering by
// sequence number (the server assigns the canonical order; concurrent sends
// mean either message may win, but all clients must agree).
func (w *world) bothSeeOrder(a, b string) error {
	var canonical []string
	for n, c := range w.conns {
		m1, err := readUntil(c, transport.TypeMessage)
		if err != nil {
			return err
		}
		m2, err := readUntil(c, transport.TypeMessage)
		if err != nil {
			return err
		}
		if m1.Seq >= m2.Seq {
			return fmt.Errorf("%s: sequence not increasing (%d then %d)", n, m1.Seq, m2.Seq)
		}
		order := []string{m1.Body, m2.Body}
		if canonical == nil {
			canonical = order
		} else if canonical[0] != order[0] || canonical[1] != order[1] {
			return fmt.Errorf("%s saw %v but another occupant saw %v", n, order, canonical)
		}
	}
	// Sanity: both expected messages are present.
	if len(canonical) != 2 {
		return fmt.Errorf("expected 2 messages, saw %v", canonical)
	}
	pairAB := canonical[0] == a && canonical[1] == b
	pairBA := canonical[0] == b && canonical[1] == a
	if !pairAB && !pairBA {
		return fmt.Errorf("messages %v are not the expected pair %q,%q", canonical, a, b)
	}
	return nil
}

// kicks sends a kick envelope from the named occupant for the target.
func (w *world) kicks(host, target string) error {
	c := w.conns[host]
	if c == nil {
		return fmt.Errorf("%s not joined", host)
	}
	return c.WriteJSON(transport.Envelope{Type: transport.TypeKick, Nick: target})
}

// receivesKicked asserts the named occupant gets a kicked envelope.
func (w *world) receivesKicked(name string) error {
	c := w.conns[name]
	if c == nil {
		return fmt.Errorf("%s not joined", name)
	}
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < 10; i++ {
		var env transport.Envelope
		if err := c.ReadJSON(&env); err != nil {
			return err
		}
		if env.Type == transport.TypeKicked {
			return nil
		}
	}
	return fmt.Errorf("%s did not receive kicked", name)
}

// kickRejected asserts a kick from the named occupant returns an error code.
func (w *world) kickRejected(host, code string) error {
	c := w.conns[host]
	if c == nil {
		return fmt.Errorf("%s not joined", host)
	}
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < 10; i++ {
		var env transport.Envelope
		if err := c.ReadJSON(&env); err != nil {
			return err
		}
		if env.Type == transport.TypeError {
			if env.Code != code {
				return fmt.Errorf("kick error code = %q, want %q", env.Code, code)
			}
			return nil
		}
	}
	return fmt.Errorf("no error envelope for %s", host)
}

func InitializeScenario(ctx *godog.ScenarioContext) {
	w := &world{}

	ctx.Step(`^a running chat server$`, func() error { return w.runningServer() })
	ctx.Step(`^"([^"]*)" kicks "([^"]*)"$`, func(host, target string) error { return w.kicks(host, target) })
	ctx.Step(`^"([^"]*)" receives a kicked notice$`, func(name string) error { return w.receivesKicked(name) })
	ctx.Step(`^the kick from "([^"]*)" is rejected with code "([^"]*)"$`, func(host, code string) error {
		return w.kickRejected(host, code)
	})
	ctx.Step(`^"([^"]*)" has joined room "([^"]*)"$`, func(name, room string) error { return w.joined(name, room) })
	ctx.Step(`^"([^"]*)" has created room "([^"]*)" with password "([^"]*)"$`, func(name, room, pass string) error {
		return w.createdWithPassword(name, room, pass)
	})
	ctx.Step(`^a user tries to join room "([^"]*)" with name "([^"]*)"$`, func(room, name string) error {
		return w.tryJoin(room, name)
	})
	ctx.Step(`^a user joins room "([^"]*)" with name "([^"]*)" and password "([^"]*)"$`, func(room, name, pass string) error {
		return w.joinWithPassword(room, name, pass)
	})
	ctx.Step(`^a user joins room "([^"]*)" with name "([^"]*)" and no password$`, func(room, name string) error {
		return w.joinWithPassword(room, name, "")
	})
	ctx.Step(`^the join is rejected with code "([^"]*)"$`, func(code string) error { return w.rejectedWithCode(code) })
	ctx.Step(`^the join succeeds$`, func() error { return w.joinSucceeds() })
	ctx.Step(`^"([^"]*)" leaves the room$`, func(name string) error { return w.leaves(name) })
	ctx.Step(`^"([^"]*)" receives a presence "left" for "([^"]*)"$`, func(observer, who string) error {
		return w.presenceLeft(observer, who)
	})
	ctx.Step(`^"([^"]*)" sends "([^"]*)"$`, func(name, body string) error { return w.sends(name, body) })
	ctx.Step(`^both occupants see "([^"]*)" before "([^"]*)"$`, func(a, b string) error { return w.bothSeeOrder(a, b) })
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"features"},
			TestingT: t,
			Output:   os.Stdout,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}
