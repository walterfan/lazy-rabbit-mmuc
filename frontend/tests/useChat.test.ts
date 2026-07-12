import { describe, it, expect, vi } from 'vitest'
import { useChat, type AudioDeps } from '../src/composables/useChat'
import { EnvType, PresenceAction, PresenceReason, PresenceState } from '../src/protocol'

// A minimal fake WebSocket that lets tests drive open/message events.
class FakeWS {
  onopen: (() => void) | null = null
  onmessage: ((ev: { data: string }) => void) | null = null
  onclose: (() => void) | null = null
  sent: string[] = []
  send(data: string) {
    this.sent.push(data)
  }
  close() {
    this.onclose?.()
  }
  fireOpen() {
    this.onopen?.()
  }
  fireMessage(obj: unknown) {
    this.onmessage?.({ data: JSON.stringify(obj) })
  }
}

function setup() {
  const ws = new FakeWS()
  const chat = useChat(() => ws as unknown as WebSocket, 'ws://test/ws')
  return { ws, chat }
}

describe('useChat join flow', () => {
  it('sends a join envelope on open and becomes joined on roster', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    expect(chat.connected.value).toBe(true)
    expect(JSON.parse(ws.sent[0])).toMatchObject({
      type: EnvType.Join,
      room: '1234',
      nick: 'alice',
    })

    ws.fireMessage({
      type: EnvType.Roster,
      room: '1234',
      occupants: [{ name: 'alice', role: 'owner' }],
    })
    expect(chat.joined.value).toBe(true)
    expect(chat.occupants.value).toHaveLength(1)
  })

  it('includes password when provided', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'bob', 'secret')
    ws.fireOpen()
    expect(JSON.parse(ws.sent[0])).toMatchObject({ password: 'secret' })
  })

  it('stays not-joined and surfaces error on error envelope', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({ type: EnvType.Error, code: 'name_taken', error: 'name already in use' })
    expect(chat.joined.value).toBe(false)
    expect(chat.errorMessage.value).toContain('name already in use')
  })
})

describe('useChat live updates', () => {
  it('adds and removes occupants on presence', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({ type: EnvType.Roster, occupants: [{ name: 'alice', role: 'owner' }] })

    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.Joined, nick: 'bob' })
    expect(chat.occupants.value.map((o) => o.name)).toContain('bob')

    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.Left, nick: 'bob' })
    expect(chat.occupants.value.map((o) => o.name)).not.toContain('bob')
  })

  it('appends incoming messages', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({ type: EnvType.Roster, occupants: [] })
    ws.fireMessage({ type: EnvType.Message, seq: 1, nick: 'bob', body: 'hi' })
    expect(chat.messages.value).toHaveLength(1)
    expect(chat.messages.value[0]).toMatchObject({ sender: 'bob', body: 'hi' })
  })
})

describe('useChat history + presence', () => {
  it('seeds messages from a history envelope in order', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'bob', '')
    ws.fireOpen()
    ws.fireMessage({
      type: EnvType.History,
      messages: [
        { seq: 1, nick: 'alice', body: 'first' },
        { seq: 2, nick: 'alice', body: 'second' },
      ],
    })
    ws.fireMessage({ type: EnvType.Roster, occupants: [{ name: 'alice', role: 'owner' }] })
    expect(chat.messages.value.map((m) => m.body)).toEqual(['first', 'second'])
    expect(chat.messages.value.every((m) => !m.system)).toBe(true)
  })

  it('roster carries presence state', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({
      type: EnvType.Roster,
      occupants: [{ name: 'alice', role: 'owner', presence: PresenceState.Online }],
    })
    expect(chat.occupants.value[0].presence).toBe(PresenceState.Online)
  })

  it('marks occupant offline on disconnect and keeps them listed', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({
      type: EnvType.Roster,
      occupants: [
        { name: 'alice', role: 'owner', presence: PresenceState.Online },
        { name: 'bob', role: 'participant', presence: PresenceState.Online },
      ],
    })
    ws.fireMessage({
      type: EnvType.Presence,
      action: PresenceAction.Left,
      reason: PresenceReason.Disconnected,
      nick: 'bob',
      presence: PresenceState.Offline,
    })
    const bob = chat.occupants.value.find((o) => o.name === 'bob')
    expect(bob).toBeTruthy()
    expect(bob?.presence).toBe(PresenceState.Offline)
  })

  it('removes occupant on explicit leave and kick', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({
      type: EnvType.Roster,
      occupants: [
        { name: 'alice', role: 'owner' },
        { name: 'bob', role: 'participant' },
        { name: 'carol', role: 'participant' },
      ],
    })
    ws.fireMessage({
      type: EnvType.Presence,
      action: PresenceAction.Left,
      reason: PresenceReason.Left,
      nick: 'bob',
    })
    ws.fireMessage({
      type: EnvType.Presence,
      action: PresenceAction.Left,
      reason: PresenceReason.Kicked,
      nick: 'carol',
    })
    expect(chat.occupants.value.map((o) => o.name)).toEqual(['alice'])
  })

  it('appends distinct system notices for join/leave events', () => {
    const { ws, chat } = setup()
    chat.join('1234', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({ type: EnvType.Roster, occupants: [{ name: 'alice', role: 'owner' }] })
    ws.fireMessage({
      type: EnvType.Presence,
      action: PresenceAction.Joined,
      reason: PresenceReason.Joined,
      nick: 'bob',
      role: 'participant',
    })
    ws.fireMessage({
      type: EnvType.Presence,
      action: PresenceAction.Left,
      reason: PresenceReason.Left,
      nick: 'bob',
    })
    const notices = chat.messages.value.filter((m) => m.system)
    expect(notices).toHaveLength(2)
    expect(notices[0].body).toContain('bob joined')
    expect(notices[1].body).toContain('bob left')
    // Notices have unique keys.
    const seqs = notices.map((n) => n.seq)
    expect(new Set(seqs).size).toBe(seqs.length)
  })
})

describe('useChat auth + moderation', () => {
  it('sends the token in the join envelope when provided', () => {
    const { ws, chat } = setup()
    chat.join('123456', 'alice', '', 'jwt-abc')
    ws.fireOpen()
    expect(JSON.parse(ws.sent[0])).toMatchObject({ token: 'jwt-abc' })
  })

  it('sends a kick envelope for the target', () => {
    const { ws, chat } = setup()
    chat.join('123456', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({ type: EnvType.Roster, occupants: [{ name: 'alice', role: 'owner' }] })
    chat.kick('bob')
    const kickMsg = ws.sent.map((s) => JSON.parse(s)).find((m) => m.type === EnvType.Kick)
    expect(kickMsg).toMatchObject({ type: EnvType.Kick, nick: 'bob' })
  })

  it('leaves the room and surfaces a message on kicked', () => {
    const { ws, chat } = setup()
    chat.join('123456', 'alice', '')
    ws.fireOpen()
    ws.fireMessage({ type: EnvType.Roster, occupants: [{ name: 'alice', role: 'owner' }] })
    expect(chat.joined.value).toBe(true)
    ws.fireMessage({ type: EnvType.Kicked, room: '123456', nick: 'alice' })
    expect(chat.joined.value).toBe(false)
    expect(chat.kicked.value).toBe(true)
    expect(chat.errorMessage.value).toContain('removed')
  })
})

// --- Audio (WebRTC) ---

class FakeTrack {
  enabled = true
  stop = vi.fn()
  constructor(public kind: 'audio' | 'video' = 'audio') {}
}
class FakeStream {
  private audio = [new FakeTrack('audio')]
  private video = [new FakeTrack('video')]
  getAudioTracks() {
    return this.audio
  }
  getVideoTracks() {
    return this.video
  }
}
class FakePC {
  onicecandidate: ((ev: { candidate: RTCIceCandidate | null }) => void) | null = null
  ontrack: ((ev: { streams: MediaStream[]; track: MediaStreamTrack }) => void) | null = null
  localDescription: RTCSessionDescriptionInit | null = null
  remoteDescription: RTCSessionDescriptionInit | null = null
  added: RTCIceCandidateInit[] = []
  closed = false
  addTrack = vi.fn()
  createOffer = vi.fn(
    async () => ({ type: 'offer', sdp: 'OFFER_SDP' }) as RTCSessionDescriptionInit,
  )
  createAnswer = vi.fn(
    async () => ({ type: 'answer', sdp: 'ANSWER_SDP' }) as RTCSessionDescriptionInit,
  )
  async setLocalDescription(d: RTCSessionDescriptionInit) {
    this.localDescription = d
  }
  async setRemoteDescription(d: RTCSessionDescriptionInit) {
    this.remoteDescription = d
  }
  async addIceCandidate(c: RTCIceCandidateInit) {
    this.added.push(c)
  }
  close() {
    this.closed = true
  }
}

function setupAudio() {
  const ws = new FakeWS()
  const stream = new FakeStream()
  const pc = new FakePC()
  const audioDeps: AudioDeps = {
    getUserMedia: vi.fn(async () => stream as unknown as MediaStream),
    peerConnectionFactory: vi.fn(() => pc as unknown as RTCPeerConnection),
  }
  const chat = useChat(() => ws as unknown as WebSocket, 'ws://test/ws', audioDeps)
  chat.join('123456', 'alice', '')
  ws.fireOpen()
  ws.fireMessage({ type: EnvType.Roster, occupants: [{ name: 'alice', role: 'owner' }] })
  return { ws, chat, pc, stream }
}

function lastSent(ws: FakeWS, type: string) {
  return ws.sent
    .map((s) => JSON.parse(s))
    .reverse()
    .find((m) => m.type === type)
}

describe('useChat audio', () => {
  it('joinAudio captures mic, creates offer, and sends webrtc-offer', async () => {
    const { ws, chat, pc } = setupAudio()
    await chat.joinAudio()
    expect(pc.addTrack).toHaveBeenCalled()
    expect(pc.createOffer).toHaveBeenCalled()
    const offer = lastSent(ws, EnvType.WebRTCOffer)
    expect(offer).toMatchObject({ type: EnvType.WebRTCOffer, sdp: 'OFFER_SDP' })
    expect(chat.audioActive.value).toBe(true)
  })

  it('applies a webrtc-answer to the peer connection', async () => {
    const { ws, chat, pc } = setupAudio()
    await chat.joinAudio()
    ws.fireMessage({ type: EnvType.WebRTCAnswer, sdp: 'THE_ANSWER' })
    await Promise.resolve()
    expect(pc.remoteDescription).toMatchObject({ type: 'answer', sdp: 'THE_ANSWER' })
  })

  it('adds an incoming webrtc-ice candidate', async () => {
    const { ws, chat, pc } = setupAudio()
    await chat.joinAudio()
    ws.fireMessage({ type: EnvType.WebRTCICE, candidate: 'cand:1', sdpMid: '0', sdpMLineIndex: 0 })
    await Promise.resolve()
    expect(pc.added).toHaveLength(1)
    expect(pc.added[0]).toMatchObject({ candidate: 'cand:1', sdpMid: '0', sdpMLineIndex: 0 })
  })

  it('muteAudio toggles the local track without renegotiating', async () => {
    const { ws, chat, stream } = setupAudio()
    await chat.joinAudio()
    const sentBefore = ws.sent.length
    chat.muteAudio()
    expect(chat.audioMuted.value).toBe(true)
    expect(stream.getAudioTracks()[0].enabled).toBe(false)
    // No new signaling was sent (no renegotiation).
    expect(ws.sent.length).toBe(sentBefore)
    chat.muteAudio()
    expect(chat.audioMuted.value).toBe(false)
    expect(stream.getAudioTracks()[0].enabled).toBe(true)
  })

  it('reflects audio-on/off presence as occupant publishing state', () => {
    const { ws, chat } = setupAudio()
    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.Joined, nick: 'bob' })
    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.AudioOn, nick: 'bob' })
    expect(chat.occupants.value.find((o) => o.name === 'bob')?.publishing).toBe(true)
    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.AudioOff, nick: 'bob' })
    expect(chat.occupants.value.find((o) => o.name === 'bob')?.publishing).toBe(false)
  })
})

describe('useChat video', () => {
  it('joinVideo captures the camera, adds a video track, and sends webrtc-offer', async () => {
    const { ws, chat, pc } = setupAudio()
    await chat.joinVideo()
    expect(pc.addTrack).toHaveBeenCalled()
    expect(pc.createOffer).toHaveBeenCalled()
    const offer = lastSent(ws, EnvType.WebRTCOffer)
    expect(offer).toMatchObject({ type: EnvType.WebRTCOffer, sdp: 'OFFER_SDP' })
    expect(chat.videoActive.value).toBe(true)
    expect(chat.localVideoStream.value).not.toBeNull()
  })

  it('reuses the shared peer connection for audio then video', async () => {
    const { chat, pc } = setupAudio()
    await chat.joinAudio()
    await chat.joinVideo()
    // Both media types negotiated on the same connection instance.
    expect(pc.addTrack).toHaveBeenCalledTimes(2)
    expect(chat.audioActive.value).toBe(true)
    expect(chat.videoActive.value).toBe(true)
  })

  it('routes remote video tracks into remoteVideoStreams and audio into remoteStreams', async () => {
    const { chat, pc } = setupAudio()
    await chat.joinVideo()
    const videoStream = { id: 'v' } as unknown as MediaStream
    const audioStream = { id: 'a' } as unknown as MediaStream
    pc.ontrack?.({ streams: [videoStream], track: { kind: 'video' } as MediaStreamTrack })
    pc.ontrack?.({ streams: [audioStream], track: { kind: 'audio' } as MediaStreamTrack })
    expect(chat.remoteVideoStreams.value.map((s) => s.id)).toEqual(['v'])
    expect(chat.remoteStreams.value.map((s) => s.id)).toEqual(['a'])
  })

  it('stopVideo releases the camera and closes the idle connection', async () => {
    const { chat, pc, stream } = setupAudio()
    await chat.joinVideo()
    chat.stopVideo()
    expect(stream.getVideoTracks()[0].stop).toHaveBeenCalled()
    expect(chat.videoActive.value).toBe(false)
    expect(chat.localVideoStream.value).toBeNull()
    // No audio active, so the shared connection is torn down.
    expect(pc.closed).toBe(true)
  })

  it('stopVideo keeps audio and the connection alive when audio is active', async () => {
    const { chat, pc } = setupAudio()
    await chat.joinAudio()
    await chat.joinVideo()
    chat.stopVideo()
    expect(chat.videoActive.value).toBe(false)
    expect(chat.audioActive.value).toBe(true)
    expect(pc.closed).toBe(false)
  })

  it('reflects video-on/off presence as occupant publishingVideo state', () => {
    const { ws, chat } = setupAudio()
    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.Joined, nick: 'bob' })
    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.VideoOn, nick: 'bob' })
    expect(chat.occupants.value.find((o) => o.name === 'bob')?.publishingVideo).toBe(true)
    ws.fireMessage({ type: EnvType.Presence, action: PresenceAction.VideoOff, nick: 'bob' })
    expect(chat.occupants.value.find((o) => o.name === 'bob')?.publishingVideo).toBe(false)
  })
})
