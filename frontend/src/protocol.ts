// Wire protocol shared with the Go backend. One JSON Envelope type.

export const EnvType = {
  Join: 'join',
  Leave: 'leave',
  Presence: 'presence',
  Message: 'message',
  Roster: 'roster',
  History: 'history',
  Error: 'error',
  Kick: 'kick',
  Kicked: 'kicked',
  WebRTCOffer: 'webrtc-offer',
  WebRTCAnswer: 'webrtc-answer',
  WebRTCICE: 'webrtc-ice',
} as const

export const PresenceAction = {
  Joined: 'joined',
  Left: 'left',
  AudioOn: 'audio-on',
  AudioOff: 'audio-off',
  VideoOn: 'video-on',
  VideoOff: 'video-off',
} as const

// Presence reasons carried on presence events (additive to action).
export const PresenceReason = {
  Joined: 'joined',
  Left: 'left',
  Disconnected: 'disconnected',
  Kicked: 'kicked',
} as const

// Presence states mirrored from the domain.
export const PresenceState = {
  Online: 'online',
  Offline: 'offline',
} as const

export type Presence = 'online' | 'offline'

export interface OccupantView {
  name: string
  role: string
  presence?: Presence
  publishing?: boolean
  publishingVideo?: boolean
}

// MessageView is the wire shape of a retained history message.
export interface MessageView {
  seq: number
  nick: string
  body: string
  ts?: string
}

export interface Envelope {
  type: string
  room?: string
  nick?: string
  password?: string
  token?: string
  body?: string
  seq?: number
  ts?: string
  action?: string
  reason?: string
  presence?: Presence
  role?: string
  occupants?: OccupantView[]
  messages?: MessageView[]
  error?: string
  code?: string
  // WebRTC audio signaling (additive).
  sdp?: string
  candidate?: string
  sdpMid?: string
  sdpMLineIndex?: number
  target?: string
}

export interface ICEServerConfig {
  urls: string[]
  username?: string
  credential?: string
}

export interface ServerSettings {
  allowGuests: boolean
  enforceRoomPassword: boolean
  passwordRule: 'digits' | 'alphanumeric'
  roomNumberMin: number
  roomNumberMax: number
  passwordMin: number
  passwordMax: number
  audioEnabled?: boolean
  videoEnabled?: boolean
  iceServers?: ICEServerConfig[]
}

export interface ChatMessage {
  seq: number
  sender: string
  body: string
  ts?: string
  // system marks an in-chat notice (e.g. join/leave) rendered distinctly from
  // normal chat messages.
  system?: boolean
}
