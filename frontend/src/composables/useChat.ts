import { ref, computed } from 'vue'
import {
  EnvType,
  PresenceAction,
  PresenceReason,
  PresenceState,
  type Envelope,
  type OccupantView,
  type ChatMessage,
  type Presence,
  type ICEServerConfig,
} from '../protocol'

// Allow injecting a WebSocket factory for testing.
export type WSFactory = (url: string) => WebSocket
// Injectable WebRTC factories (mockable in tests).
export type PeerConnectionFactory = (cfg: RTCConfiguration) => RTCPeerConnection
export type GetUserMedia = (constraints: MediaStreamConstraints) => Promise<MediaStream>

export interface AudioDeps {
  peerConnectionFactory?: PeerConnectionFactory
  getUserMedia?: GetUserMedia
}

function defaultWSURL(): string {
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
  return `${proto}://${window.location.host}/ws`
}

export function useChat(wsFactory?: WSFactory, url?: string, audioDeps?: AudioDeps) {
  const connected = ref(false)
  const joined = ref(false)
  const errorMessage = ref('')
  const kicked = ref(false)
  const occupants = ref<OccupantView[]>([])
  const messages = ref<ChatMessage[]>([])
  const room = ref('')
  const name = ref('')

  // Audio state.
  const audioActive = ref(false)
  const audioMuted = ref(false)
  const remoteStreams = ref<MediaStream[]>([])
  // Video state.
  const videoActive = ref(false)
  const remoteVideoStreams = ref<MediaStream[]>([])
  const localVideoStream = ref<MediaStream | null>(null)
  let iceServers: ICEServerConfig[] = []

  let socket: WebSocket | null = null
  let pc: RTCPeerConnection | null = null
  let localStream: MediaStream | null = null
  let localVideo: MediaStream | null = null
  // Synthetic descending keys for client-only system notices (which carry no
  // server sequence number) so v-for keys stay unique.
  let noticeSeq = -1

  const canSend = computed(() => connected.value && joined.value)

  // Configure the ICE servers used when opening the peer connection (from
  // server settings). Optional — defaults to no ICE servers (host/LAN).
  function setICEServers(servers: ICEServerConfig[]) {
    iceServers = servers ?? []
  }

  function addNotice(body: string, ts?: string) {
    messages.value = [...messages.value, { seq: noticeSeq--, sender: '', body, ts, system: true }]
  }

  function upsertOccupant(name: string, role: string, presence: Presence) {
    const idx = occupants.value.findIndex((o) => o.name === name)
    if (idx === -1) {
      occupants.value = [...occupants.value, { name, role, presence }]
      return
    }
    // Preserve a known owner role if the presence event omits it.
    const existing = occupants.value[idx]
    const next: OccupantView = {
      name,
      role: role || existing.role,
      presence,
    }
    occupants.value = [...occupants.value.slice(0, idx), next, ...occupants.value.slice(idx + 1)]
  }

  function setPublishing(occName: string, publishing: boolean) {
    const idx = occupants.value.findIndex((o) => o.name === occName)
    if (idx === -1) return
    const next: OccupantView = { ...occupants.value[idx], publishing }
    occupants.value = [...occupants.value.slice(0, idx), next, ...occupants.value.slice(idx + 1)]
  }

  function setPublishingVideo(occName: string, publishingVideo: boolean) {
    const idx = occupants.value.findIndex((o) => o.name === occName)
    if (idx === -1) return
    const next: OccupantView = { ...occupants.value[idx], publishingVideo }
    occupants.value = [...occupants.value.slice(0, idx), next, ...occupants.value.slice(idx + 1)]
  }

  function handle(env: Envelope) {
    switch (env.type) {
      case EnvType.History:
        // Seed the message list with retained history (oldest first), keeping
        // any notices/messages that may already exist.
        messages.value = [
          ...(env.messages ?? []).map((m) => ({
            seq: m.seq,
            sender: m.nick,
            body: m.body,
            ts: m.ts,
          })),
          ...messages.value,
        ]
        break
      case EnvType.Roster:
        occupants.value = (env.occupants ?? []).map((o) => ({
          name: o.name,
          role: o.role,
          presence: o.presence ?? PresenceState.Online,
          publishing: o.publishing ?? false,
          publishingVideo: o.publishingVideo ?? false,
        }))
        joined.value = true
        errorMessage.value = ''
        break
      case EnvType.Presence:
        if (!env.nick) break
        if (env.action === PresenceAction.AudioOn) {
          setPublishing(env.nick, true)
          addNotice(`${env.nick} started audio`, env.ts)
        } else if (env.action === PresenceAction.AudioOff) {
          setPublishing(env.nick, false)
          addNotice(`${env.nick} stopped audio`, env.ts)
        } else if (env.action === PresenceAction.VideoOn) {
          setPublishingVideo(env.nick, true)
          addNotice(`${env.nick} started video`, env.ts)
        } else if (env.action === PresenceAction.VideoOff) {
          setPublishingVideo(env.nick, false)
          addNotice(`${env.nick} stopped video`, env.ts)
        } else if (env.reason === PresenceReason.Disconnected) {
          // Keep the occupant listed but mark them offline.
          upsertOccupant(env.nick, env.role ?? '', PresenceState.Offline)
          addNotice(`${env.nick} disconnected`, env.ts)
        } else if (
          env.reason === PresenceReason.Left ||
          env.reason === PresenceReason.Kicked ||
          // Backward-compatible: a bare "left" action with no reason.
          (env.action === PresenceAction.Left && !env.reason)
        ) {
          occupants.value = occupants.value.filter((o) => o.name !== env.nick)
          const verb = env.reason === PresenceReason.Kicked ? 'was removed' : 'left'
          addNotice(`${env.nick} ${verb}`, env.ts)
        } else if (env.action === PresenceAction.Joined || env.reason === PresenceReason.Joined) {
          upsertOccupant(env.nick, env.role ?? 'participant', PresenceState.Online)
          addNotice(`${env.nick} joined`, env.ts)
        }
        break
      case EnvType.WebRTCAnswer:
        void pc?.setRemoteDescription({ type: 'answer', sdp: env.sdp })
        break
      case EnvType.WebRTCOffer:
        // Server-initiated renegotiation: apply and answer.
        void handleRenegotiation(env.sdp ?? '')
        break
      case EnvType.WebRTCICE:
        if (env.candidate !== undefined) {
          void pc?.addIceCandidate({
            candidate: env.candidate,
            sdpMid: env.sdpMid,
            sdpMLineIndex: env.sdpMLineIndex,
          })
        }
        break
      case EnvType.Message:
        messages.value = [
          ...messages.value,
          {
            seq: env.seq ?? 0,
            sender: env.nick ?? '',
            body: env.body ?? '',
            ts: env.ts,
          },
        ]
        break
      case EnvType.Kicked:
        kicked.value = true
        joined.value = false
        errorMessage.value = 'You were removed from the room by the host.'
        stopAudio()
        socket?.close()
        break
      case EnvType.Error:
        errorMessage.value = env.error ?? 'error'
        // A failed join leaves us not-joined so the entry screen stays.
        break
    }
  }

  function join(roomNumber: string, userName: string, password?: string, token?: string) {
    room.value = roomNumber
    name.value = userName
    errorMessage.value = ''
    kicked.value = false
    const factory = wsFactory ?? ((u: string) => new WebSocket(u))
    socket = factory(url ?? defaultWSURL())
    socket.onopen = () => {
      connected.value = true
      const env: Envelope = { type: EnvType.Join, room: roomNumber, nick: userName }
      if (password) env.password = password
      if (token) env.token = token
      socket?.send(JSON.stringify(env))
    }
    socket.onmessage = (ev: MessageEvent) => {
      try {
        handle(JSON.parse(ev.data as string) as Envelope)
      } catch {
        errorMessage.value = 'malformed server message'
      }
    }
    socket.onclose = () => {
      connected.value = false
      joined.value = false
      stopAudio()
    }
  }

  function sendMessage(body: string) {
    if (!canSend.value || !body) return
    socket?.send(JSON.stringify({ type: EnvType.Message, body }))
  }

  function leave() {
    stopAudio()
    socket?.send(JSON.stringify({ type: EnvType.Leave }))
    socket?.close()
  }

  // Host-only: request the server to remove an occupant.
  function kick(targetName: string) {
    if (!canSend.value || !targetName) return
    socket?.send(JSON.stringify({ type: EnvType.Kick, nick: targetName }))
  }

  function sendSignal(env: Envelope) {
    socket?.send(JSON.stringify(env))
  }

  function getMedia(c: MediaStreamConstraints): Promise<MediaStream> {
    const fn =
      audioDeps?.getUserMedia ??
      ((cc: MediaStreamConstraints) => navigator.mediaDevices.getUserMedia(cc))
    return fn(c)
  }

  // ensurePC lazily creates the shared peer connection (reused for audio and
  // video) and wires ICE + track handlers exactly once.
  function ensurePC(): RTCPeerConnection {
    if (pc) return pc
    const makePC =
      audioDeps?.peerConnectionFactory ?? ((cfg: RTCConfiguration) => new RTCPeerConnection(cfg))
    pc = makePC({ iceServers })
    pc.onicecandidate = (ev) => {
      if (!ev.candidate) return
      const c = ev.candidate
      sendSignal({
        type: EnvType.WebRTCICE,
        candidate: c.candidate,
        sdpMid: c.sdpMid ?? undefined,
        sdpMLineIndex: c.sdpMLineIndex ?? undefined,
      })
    }
    // Route remote tracks by kind: audio playback vs video display.
    pc.ontrack = (ev) => {
      const stream = ev.streams[0] ?? new MediaStream([ev.track])
      if (ev.track.kind === 'video') {
        if (!remoteVideoStreams.value.includes(stream)) {
          remoteVideoStreams.value = [...remoteVideoStreams.value, stream]
        }
      } else if (!remoteStreams.value.includes(stream)) {
        remoteStreams.value = [...remoteStreams.value, stream]
      }
    }
    return pc
  }

  // renegotiateLocal creates a fresh offer on the shared connection after adding
  // a local track (audio or video) and sends it to the server.
  async function renegotiateLocal() {
    if (!pc) return
    const offer = await pc.createOffer()
    await pc.setLocalDescription(offer)
    sendSignal({ type: EnvType.WebRTCOffer, sdp: offer.sdp })
  }

  // joinAudio captures the mic, adds it to the shared peer connection, and
  // (re)negotiates. Signaling (answer, ICE, renegotiation) is handled in handle().
  async function joinAudio() {
    if (!canSend.value || audioActive.value) return
    try {
      localStream = await getMedia({ audio: true })
    } catch {
      errorMessage.value = 'microphone permission denied'
      return
    }
    const conn = ensurePC()
    audioMuted.value = false
    localStream.getAudioTracks().forEach((t) => conn.addTrack(t, localStream as MediaStream))
    await renegotiateLocal()
    audioActive.value = true
  }

  // joinVideo captures the camera, adds it to the shared peer connection, and
  // (re)negotiates. It reuses any existing connection created for audio.
  async function joinVideo() {
    if (!canSend.value || videoActive.value) return
    try {
      localVideo = await getMedia({ video: true })
    } catch {
      errorMessage.value = 'camera permission denied'
      return
    }
    const conn = ensurePC()
    localVideo.getVideoTracks().forEach((t) => conn.addTrack(t, localVideo as MediaStream))
    localVideoStream.value = localVideo
    await renegotiateLocal()
    videoActive.value = true
  }

  // handleRenegotiation applies a server offer (new publisher added) and answers.
  async function handleRenegotiation(sdp: string) {
    if (!pc) return
    await pc.setRemoteDescription({ type: 'offer', sdp })
    const answer = await pc.createAnswer()
    await pc.setLocalDescription(answer)
    sendSignal({ type: EnvType.WebRTCAnswer, sdp: answer.sdp })
  }

  // muteAudio toggles the local track without renegotiating.
  function muteAudio(muted?: boolean) {
    const next = muted ?? !audioMuted.value
    audioMuted.value = next
    localStream?.getAudioTracks().forEach((t) => {
      t.enabled = !next
    })
  }

  // closePCIfIdle tears down the shared connection once neither audio nor video
  // is active, clearing all remote streams.
  function closePCIfIdle() {
    if (audioActive.value || videoActive.value) return
    pc?.close()
    pc = null
    remoteStreams.value = []
    remoteVideoStreams.value = []
  }

  function stopVideo() {
    localVideo?.getVideoTracks().forEach((t) => t.stop())
    localVideo = null
    localVideoStream.value = null
    videoActive.value = false
    closePCIfIdle()
  }

  function stopAudio() {
    localStream?.getAudioTracks().forEach((t) => t.stop())
    localStream = null
    audioActive.value = false
    audioMuted.value = false
    // Also tear down video and the shared connection so leave/close fully reset.
    stopVideo()
  }

  // Clear the locally displayed messages (does not affect other occupants).
  function clearMessages() {
    messages.value = []
  }

  // Save the current chat history to a downloaded text file.
  function saveHistory() {
    const lines = messages.value.map((m) => {
      const ts = m.ts ? new Date(m.ts).toISOString() : ''
      return `${ts} ${m.sender}: ${m.body}`.trim()
    })
    const header = `# Chat history — room ${room.value}\n`
    const blob = new Blob([header + lines.join('\n') + '\n'], { type: 'text/plain' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `chat-${room.value}-${Date.now()}.txt`
    a.click()
    URL.revokeObjectURL(url)
  }

  return {
    connected,
    joined,
    kicked,
    errorMessage,
    occupants,
    messages,
    room,
    name,
    canSend,
    join,
    sendMessage,
    leave,
    kick,
    clearMessages,
    saveHistory,
    // audio
    audioActive,
    audioMuted,
    remoteStreams,
    setICEServers,
    joinAudio,
    muteAudio,
    stopAudio,
    // video
    videoActive,
    remoteVideoStreams,
    localVideoStream,
    joinVideo,
    stopVideo,
    // exposed for testing
    _handle: handle,
  }
}
