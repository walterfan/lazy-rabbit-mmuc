// Command loadtest drives a burst of messages through a running server to
// check the MDD acceptance targets (see docs/mdd-targets.md). It connects N
// occupants to one room, sends messages for a duration, and reports the
// achieved throughput and broadcast latency p95.
//
// Usage: go run ./scripts/loadtest -addr localhost:8750 -room load1 -n 10 -rate 200 -dur 10s
package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type envelope struct {
	Type string `json:"type"`
	Room string `json:"room,omitempty"`
	Nick string `json:"nick,omitempty"`
	Body string `json:"body,omitempty"`
	Seq  int64  `json:"seq,omitempty"`
}

func main() {
	addr := flag.String("addr", "localhost:8750", "server host:port")
	room := flag.String("room", "load1", "room number")
	n := flag.Int("n", 10, "number of occupants")
	rate := flag.Int("rate", 200, "target messages per second (across the room)")
	dur := flag.Duration("dur", 10*time.Second, "test duration")
	flag.Parse()

	u := url.URL{Scheme: "ws", Host: *addr, Path: "/ws"}
	conns := make([]*websocket.Conn, *n)
	for i := 0; i < *n; i++ {
		c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			log.Fatalf("dial %d: %v", i, err)
		}
		if err := c.WriteJSON(envelope{Type: "join", Room: *room, Nick: fmt.Sprintf("u%d", i)}); err != nil {
			log.Fatalf("join %d: %v", i, err)
		}
		conns[i] = c
	}

	// Reader on conn 0 measures end-to-end latency using message receipt time.
	var (
		mu       sync.Mutex
		received int
		latMS    []float64
	)
	sendTimes := &sync.Map{} // seq -> time.Time (approx; first sender wins)

	go func() {
		for {
			var e envelope
			if err := conns[0].ReadJSON(&e); err != nil {
				return
			}
			if e.Type != "message" {
				continue
			}
			if t, ok := sendTimes.Load(e.Seq); ok {
				lat := float64(time.Since(t.(time.Time)).Microseconds()) / 1000.0
				mu.Lock()
				received++
				latMS = append(latMS, lat)
				mu.Unlock()
			}
		}
	}()

	interval := time.Second / time.Duration(*rate)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	deadline := time.Now().Add(*dur)
	sent := 0
	idx := 0
	for time.Now().Before(deadline) {
		<-ticker.C
		c := conns[idx%*n]
		idx++
		body := fmt.Sprintf("msg-%d", sent)
		now := time.Now()
		// We don't know the server seq in advance; approximate by tagging the
		// body index; the reader matches on seq via a best-effort store keyed by
		// the send order. For simplicity we store by sent counter as seq proxy.
		sendTimes.Store(int64(sent+1), now)
		if err := c.WriteJSON(envelope{Type: "message", Body: body}); err != nil {
			break
		}
		sent++
	}

	time.Sleep(500 * time.Millisecond) // drain

	mu.Lock()
	defer mu.Unlock()
	elapsed := dur.Seconds()
	throughput := float64(sent) / elapsed
	sort.Float64s(latMS)
	p95 := 0.0
	if len(latMS) > 0 {
		p95 = latMS[int(float64(len(latMS))*0.95)%len(latMS)]
	}

	fmt.Printf("occupants=%d sent=%d throughput=%.1f msg/s p95_latency=%.2f ms\n",
		*n, sent, throughput, p95)

	// Report against MDD targets (see docs/mdd-targets.md).
	ok := throughput >= float64(*rate)*0.9
	fmt.Printf("target >= %d msg/s: %v\n", *rate, ok)

	for _, c := range conns {
		_ = c.Close()
	}
}
