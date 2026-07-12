// Package metrics exposes Prometheus collectors for chat activity, wired to
// domain/transport events (Metrics-Driven Development).
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds the chat collectors.
type Metrics struct {
	reg *prometheus.Registry

	RoomsActive         prometheus.Gauge
	OccupantsConnected  prometheus.Gauge
	MessagesBroadcast   prometheus.Counter
	ConnectionsTotal    prometheus.Counter
	HistorySize         prometheus.Gauge
	PresenceTransitions prometheus.Counter
	AudioPublishers     prometheus.Gauge
	AudioForwarded      prometheus.Counter
	AudioNegotiations   *prometheus.CounterVec
	VideoPublishers     prometheus.Gauge
	VideoForwarded      prometheus.Counter
}

// New creates a fresh registry and registers the chat collectors on it.
func New() *Metrics {
	reg := prometheus.NewRegistry()
	factory := promauto.With(reg)
	return &Metrics{
		reg: reg,
		RoomsActive: factory.NewGauge(prometheus.GaugeOpts{
			Name: "chat_rooms_active",
			Help: "Number of active chat rooms.",
		}),
		OccupantsConnected: factory.NewGauge(prometheus.GaugeOpts{
			Name: "chat_occupants_connected",
			Help: "Number of connected occupants across all rooms.",
		}),
		MessagesBroadcast: factory.NewCounter(prometheus.CounterOpts{
			Name: "chat_messages_broadcast_total",
			Help: "Total text messages broadcast to rooms.",
		}),
		ConnectionsTotal: factory.NewCounter(prometheus.CounterOpts{
			Name: "chat_connections_accepted_total",
			Help: "Total WebSocket connections accepted.",
		}),
		HistorySize: factory.NewGauge(prometheus.GaugeOpts{
			Name: "chat_history_messages",
			Help: "Number of messages retained in the most recently updated room's history buffer.",
		}),
		PresenceTransitions: factory.NewCounter(prometheus.CounterOpts{
			Name: "chat_presence_transitions_total",
			Help: "Total occupant presence transitions (join, leave, disconnect, kick).",
		}),
		AudioPublishers: factory.NewGauge(prometheus.GaugeOpts{
			Name: "chat_audio_publishers",
			Help: "Number of occupants currently publishing audio across all rooms.",
		}),
		AudioForwarded: factory.NewCounter(prometheus.CounterOpts{
			Name: "chat_audio_packets_forwarded_total",
			Help: "Total audio media packets forwarded to subscribers by the SFU.",
		}),
		AudioNegotiations: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "chat_audio_negotiations_total",
			Help: "Total WebRTC audio negotiations by outcome.",
		}, []string{"outcome"}),
		VideoPublishers: factory.NewGauge(prometheus.GaugeOpts{
			Name: "chat_video_publishers",
			Help: "Number of occupants currently publishing video across all rooms.",
		}),
		VideoForwarded: factory.NewCounter(prometheus.CounterOpts{
			Name: "chat_video_packets_forwarded_total",
			Help: "Total video media packets forwarded to subscribers by the SFU.",
		}),
	}
}

// Registry returns the underlying Prometheus registry for the HTTP handler.
func (m *Metrics) Registry() *prometheus.Registry { return m.reg }
