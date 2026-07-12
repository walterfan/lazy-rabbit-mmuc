package transport

import "time"

// Envelope types exchanged over the WebSocket. Phase-1 types plus reserved
// Phase-2 WebRTC signaling types.
const (
	TypeJoin     = "join"
	TypeLeave    = "leave"
	TypePresence = "presence"
	TypeMessage  = "message"
	TypeRoster   = "roster"
	TypeHistory  = "history"
	TypeError    = "error"

	// Moderation: kick (client->server, names target) and kicked
	// (server->client notification to the removed occupant).
	TypeKick   = "kick"
	TypeKicked = "kicked"

	// Reserved Phase-2 SFU signaling types (not yet implemented).
	TypeWebRTCOffer  = "webrtc-offer"
	TypeWebRTCAnswer = "webrtc-answer"
	TypeWebRTCICE    = "webrtc-ice"
)

// Presence actions (kept for backward compatibility: joined/left).
const (
	PresenceJoined = "joined"
	PresenceLeft   = "left"
	// Audio publishing transitions, carried as presence actions so clients can
	// render an audio indicator without a new envelope type.
	PresenceAudioOn  = "audio-on"
	PresenceAudioOff = "audio-off"
	// Video publishing transitions, carried as presence actions so clients can
	// render a video indicator without a new envelope type.
	PresenceVideoOn  = "video-on"
	PresenceVideoOff = "video-off"
)

// Error codes for signaling (machine-readable).
const (
	CodeNotJoined      = "not_joined"
	CodeWebRTCFailed   = "webrtc_failed"
	CodeNotImplemented = "not_implemented"
)

// Presence reasons carried on presence events (additive to Action).
const (
	ReasonJoined       = "joined"
	ReasonLeft         = "left"
	ReasonDisconnected = "disconnected"
	ReasonKicked       = "kicked"
)

// Presence states on the wire (mirrors domain.Presence).
const (
	PresenceStateOnline  = "online"
	PresenceStateOffline = "offline"
)

// OccupantView is the wire representation of an occupant.
type OccupantView struct {
	Name            string `json:"name"`
	Role            string `json:"role"`
	Presence        string `json:"presence,omitempty"`
	Publishing      bool   `json:"publishing,omitempty"`      // true when publishing audio
	PublishingVideo bool   `json:"publishingVideo,omitempty"` // true when publishing video
}

// MessageView is the wire representation of a retained history message.
type MessageView struct {
	Seq  int64     `json:"seq"`
	Nick string    `json:"nick"`
	Body string    `json:"body"`
	TS   time.Time `json:"ts"`
}

// Envelope is the single JSON message shape carried over the WebSocket.
// Fields are optional depending on type.
type Envelope struct {
	Type      string         `json:"type"`
	Room      string         `json:"room,omitempty"`
	Nick      string         `json:"nick,omitempty"`
	Password  string         `json:"password,omitempty"`
	Token     string         `json:"token,omitempty"` // JWT on join
	Body      string         `json:"body,omitempty"`
	Seq       int64          `json:"seq,omitempty"`
	TS        time.Time      `json:"ts,omitempty"`
	Action    string         `json:"action,omitempty"`   // for presence: joined/left
	Reason    string         `json:"reason,omitempty"`   // presence reason: joined/left/disconnected/kicked
	Presence  string         `json:"presence,omitempty"` // presence state of the subject occupant
	Role      string         `json:"role,omitempty"`     // role of the subject occupant (for presence)
	Occupants []OccupantView `json:"occupants,omitempty"`
	Messages  []MessageView  `json:"messages,omitempty"` // history replay payload
	Error     string         `json:"error,omitempty"`
	Code      string         `json:"code,omitempty"` // machine-readable error code

	// WebRTC audio signaling (Phase-2). All additive/omitempty so older clients
	// ignore them. Media never flows through the envelope — only SDP/ICE.
	SDP           string  `json:"sdp,omitempty"`           // offer/answer SDP
	Candidate     string  `json:"candidate,omitempty"`     // ICE candidate string
	SDPMid        string  `json:"sdpMid,omitempty"`        // ICE candidate sdpMid
	SDPMLineIndex *uint16 `json:"sdpMLineIndex,omitempty"` // ICE candidate m-line index
	Target        string  `json:"target,omitempty"`        // signaling addressee (occupant name)
}
