<script setup lang="ts">
import { computed, ref, type ComponentPublicInstance } from 'vue'
import type { OccupantView, ChatMessage } from '../protocol'

const props = defineProps<{
  room: string
  currentUser: string
  occupants: OccupantView[]
  messages: ChatMessage[]
  audioEnabled?: boolean
  audioActive?: boolean
  audioMuted?: boolean
  remoteStreams?: MediaStream[]
  videoEnabled?: boolean
  videoActive?: boolean
  remoteVideoStreams?: MediaStream[]
  localVideoStream?: MediaStream | null
}>()
const emit = defineEmits<{
  send: [body: string]
  join: []
  leave: []
  kickoff: [name: string]
  clear: []
  save: []
  audioJoin: []
  audioMute: []
  videoJoin: []
  videoStop: []
}>()

const draft = ref('')
const selected = ref('')

// The current user is the host only if their occupant entry has role owner.
const isHost = computed(
  () => props.occupants.find((o) => o.name === props.currentUser)?.role === 'owner',
)

function submit() {
  const body = draft.value.trim()
  if (!body) return
  emit('send', body)
  draft.value = ''
}

function kickoff() {
  if (selected.value && selected.value !== props.currentUser) {
    emit('kickoff', selected.value)
    selected.value = ''
  }
}

// Attach a MediaStream to an <audio> element (srcObject is a property, not an
// attribute, so it must be set imperatively).
function attachStream(el: Element | ComponentPublicInstance | null, stream: MediaStream) {
  if (el instanceof HTMLMediaElement && el.srcObject !== stream) {
    el.srcObject = stream
  }
}
</script>

<template>
  <div class="mx-auto mt-6 flex max-w-5xl gap-4 px-4">
    <!-- Left quick menu -->
    <aside
      data-test="quick-menu"
      class="flex w-40 flex-col gap-2 rounded-lg border border-teal-200 bg-white/70 p-3 shadow-sm backdrop-blur"
    >
      <h3 class="mb-1 text-xs font-semibold uppercase tracking-wide text-teal-700">Actions</h3>
      <button
        data-test="qm-join"
        class="rounded bg-teal-600 px-3 py-2 text-sm text-white hover:bg-teal-500"
        @click="emit('join')"
      >
        Join
      </button>
      <button
        data-test="qm-leave"
        class="rounded bg-amber-600 px-3 py-2 text-sm text-white hover:bg-amber-500"
        @click="emit('leave')"
      >
        Leave
      </button>
      <button
        v-if="isHost"
        data-test="qm-kickoff"
        class="rounded bg-red-600 px-3 py-2 text-sm text-white hover:bg-red-500 disabled:opacity-50"
        :disabled="!selected || selected === currentUser"
        @click="kickoff"
      >
        Kickoff
      </button>
      <button
        data-test="qm-clear"
        class="rounded bg-slate-500 px-3 py-2 text-sm text-white hover:bg-slate-400"
        @click="emit('clear')"
      >
        Clear
      </button>
      <button
        data-test="qm-save"
        class="rounded bg-slate-500 px-3 py-2 text-sm text-white hover:bg-slate-400"
        @click="emit('save')"
      >
        Save
      </button>
      <template v-if="audioEnabled">
        <button
          v-if="!audioActive"
          data-test="qm-audio-join"
          class="rounded bg-emerald-600 px-3 py-2 text-sm text-white hover:bg-emerald-500"
          @click="emit('audioJoin')"
        >
          Join Audio
        </button>
        <button
          v-else
          data-test="qm-audio-mute"
          class="rounded px-3 py-2 text-sm text-white"
          :class="
            audioMuted ? 'bg-slate-500 hover:bg-slate-400' : 'bg-emerald-700 hover:bg-emerald-600'
          "
          @click="emit('audioMute')"
        >
          {{ audioMuted ? 'Unmute' : 'Mute' }}
        </button>
      </template>
      <template v-if="videoEnabled">
        <button
          v-if="!videoActive"
          data-test="qm-video-start"
          class="rounded bg-indigo-600 px-3 py-2 text-sm text-white hover:bg-indigo-500"
          @click="emit('videoJoin')"
        >
          Start Video
        </button>
        <button
          v-else
          data-test="qm-video-stop"
          class="rounded bg-indigo-700 px-3 py-2 text-sm text-white hover:bg-indigo-600"
          @click="emit('videoStop')"
        >
          Stop Video
        </button>
      </template>
    </aside>

    <!-- Occupants -->
    <aside class="w-48 rounded-lg border border-teal-200 bg-white/70 p-3 shadow-sm backdrop-blur">
      <h2 class="mb-2 font-semibold text-slate-700">Room {{ room }}</h2>
      <ul data-test="occupants" class="space-y-1 text-sm">
        <li v-for="o in occupants" :key="o.name">
          <label class="flex cursor-pointer items-center gap-2" data-test="occupant">
            <input
              v-if="isHost && o.name !== currentUser"
              v-model="selected"
              type="radio"
              :value="o.name"
              class="accent-red-600"
            />
            <span
              data-test="presence-dot"
              class="inline-block h-2 w-2 shrink-0 rounded-full"
              :class="(o.presence ?? 'online') === 'offline' ? 'bg-slate-300' : 'bg-green-500'"
              :title="(o.presence ?? 'online') === 'offline' ? 'offline' : 'online'"
            ></span>
            <span
              :class="{
                'font-semibold': o.name === currentUser,
                'text-slate-400': (o.presence ?? 'online') === 'offline',
              }"
              >{{ o.name }}</span
            >
            <span v-if="o.role === 'owner'" class="text-xs text-teal-600">(host)</span>
            <span
              v-if="o.publishing"
              data-test="audio-indicator"
              class="text-xs text-emerald-600"
              title="publishing audio"
              >🔊</span
            >
            <span
              v-if="o.publishingVideo"
              data-test="video-indicator"
              class="text-xs text-indigo-600"
              title="publishing video"
              >📹</span
            >
          </label>
        </li>
      </ul>
    </aside>

    <!-- Remote audio playback (hidden; autoplay after the join-audio gesture) -->
    <audio
      v-for="(stream, i) in remoteStreams ?? []"
      :key="i"
      :ref="(el) => attachStream(el, stream)"
      data-test="remote-audio"
      autoplay
    ></audio>

    <!-- Video tiles: local self-view + remote streams -->
    <aside
      v-if="videoActive || (remoteVideoStreams ?? []).length"
      data-test="video-tiles"
      class="flex w-48 flex-col gap-2 rounded-lg border border-indigo-200 bg-white/70 p-2 shadow-sm backdrop-blur"
    >
      <video
        v-if="videoActive && localVideoStream"
        :ref="(el) => attachStream(el, localVideoStream as MediaStream)"
        data-test="local-video"
        class="w-full rounded bg-black"
        autoplay
        playsinline
        muted
      ></video>
      <video
        v-for="(stream, i) in remoteVideoStreams ?? []"
        :key="i"
        :ref="(el) => attachStream(el, stream)"
        data-test="remote-video"
        class="w-full rounded bg-black"
        autoplay
        playsinline
      ></video>
    </aside>

    <!-- Chat -->
    <section
      class="flex flex-1 flex-col rounded-lg border border-teal-200 bg-white/80 p-3 shadow-sm backdrop-blur"
    >
      <ul data-test="messages" class="mb-3 h-96 flex-1 space-y-1 overflow-y-auto text-sm">
        <li
          v-for="m in messages"
          :key="m.seq"
          :data-test="m.system ? 'notice' : 'message'"
          class="leading-relaxed"
          :class="{ 'italic text-slate-400': m.system }"
        >
          <template v-if="m.system">— {{ m.body }} —</template>
          <template v-else>
            <span class="font-medium text-teal-700">{{ m.sender }}:</span> {{ m.body }}
          </template>
        </li>
      </ul>
      <form class="flex gap-2" @submit.prevent="submit">
        <input
          v-model="draft"
          data-test="composer"
          class="flex-1 rounded border border-slate-300 px-3 py-2 focus:border-teal-500 focus:outline-none"
          placeholder="Type a message"
        />
        <button
          type="submit"
          data-test="send"
          class="rounded bg-teal-600 px-4 text-white hover:bg-teal-500"
        >
          Send
        </button>
      </form>
    </section>
  </div>
</template>
