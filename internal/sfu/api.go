// Package sfu implements a per-room selective forwarding unit (SFU) for audio
// built on Pion WebRTC. Each occupant publishes one Opus track to the server,
// which forwards it to the other occupants of the same room. All WebRTC/Pion
// code lives here so internal/transport stays thin and internal/domain stays
// media-free.
//
// Concurrency: Pion invokes callbacks (OnICECandidate, OnTrack,
// OnConnectionStateChange) on its own goroutines. Callers (the transport hub)
// pass callback funcs that must be safe to call from those goroutines; the hub
// bridges them back onto its single goroutine via a channel. The SFU guards its
// own maps with a mutex.
package sfu

import (
	"fmt"
	"net"

	"github.com/pion/ice/v4"
	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/intervalpli"
	"github.com/pion/webrtc/v4"
)

// ICEServer is a transport-agnostic ICE server description (STUN/TURN).
type ICEServer struct {
	URLs       []string
	Username   string
	Credential string
}

// Config configures the shared WebRTC API.
type Config struct {
	// ICEServers advertised to peers (STUN and optional TURN).
	ICEServers []ICEServer
	// UDPMuxPort, when > 0, binds a single UDP port for all SRTP media via
	// SetICEUDPMux. When 0, Pion uses ephemeral ports (fine for local tests).
	UDPMuxPort int
}

// API wraps a shared *webrtc.API plus the ICE configuration used to create
// PeerConnections. Build one per process and reuse it for all rooms.
type API struct {
	api        *webrtc.API
	iceServers []webrtc.ICEServer
	udpMux     ice.UDPMux // may be nil
}

// NewAPI builds the shared WebRTC API: a MediaEngine registering Opus audio and
// VP8 video, the default interceptor registry (plus a PLI generator so late
// video subscribers get a keyframe), and a SettingEngine optionally bound to a
// single UDP mux port. It returns an error if the media engine, interceptors,
// or UDP mux cannot be set up.
func NewAPI(cfg Config) (*API, error) {
	me := &webrtc.MediaEngine{}
	if err := me.RegisterCodec(webrtc.RTPCodecParameters{
		RTPCodecCapability: webrtc.RTPCodecCapability{
			MimeType:    webrtc.MimeTypeOpus,
			ClockRate:   48000,
			Channels:    2,
			SDPFmtpLine: "minptime=10;useinbandfec=1",
		},
		PayloadType: 111,
	}, webrtc.RTPCodecTypeAudio); err != nil {
		return nil, fmt.Errorf("register opus codec: %w", err)
	}
	if err := me.RegisterCodec(webrtc.RTPCodecParameters{
		RTPCodecCapability: webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeVP8,
			ClockRate: 90000,
			RTCPFeedback: []webrtc.RTCPFeedback{
				{Type: "nack"},
				{Type: "nack", Parameter: "pli"},
			},
		},
		PayloadType: 96,
	}, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, fmt.Errorf("register vp8 codec: %w", err)
	}

	ir := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(me, ir); err != nil {
		return nil, fmt.Errorf("register interceptors: %w", err)
	}
	// Periodically request a keyframe (PLI) so subscribers that join mid-stream
	// can decode video promptly.
	pli, err := intervalpli.NewReceiverInterceptor()
	if err != nil {
		return nil, fmt.Errorf("new pli interceptor: %w", err)
	}
	ir.Add(pli)

	se := webrtc.SettingEngine{}
	var mux ice.UDPMux
	if cfg.UDPMuxPort > 0 {
		conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero, Port: cfg.UDPMuxPort})
		if err != nil {
			return nil, fmt.Errorf("listen udp on :%d: %w", cfg.UDPMuxPort, err)
		}
		mux = webrtc.NewICEUDPMux(nil, conn)
		se.SetICEUDPMux(mux)
	}

	api := webrtc.NewAPI(
		webrtc.WithMediaEngine(me),
		webrtc.WithInterceptorRegistry(ir),
		webrtc.WithSettingEngine(se),
	)

	return &API{
		api:        api,
		iceServers: toPionICEServers(cfg.ICEServers),
		udpMux:     mux,
	}, nil
}

func toPionICEServers(in []ICEServer) []webrtc.ICEServer {
	out := make([]webrtc.ICEServer, 0, len(in))
	for _, s := range in {
		srv := webrtc.ICEServer{URLs: s.URLs}
		if s.Credential != "" {
			srv.Username = s.Username
			srv.Credential = s.Credential
		}
		out = append(out, srv)
	}
	return out
}

func (a *API) configuration() webrtc.Configuration {
	return webrtc.Configuration{ICEServers: a.iceServers}
}
