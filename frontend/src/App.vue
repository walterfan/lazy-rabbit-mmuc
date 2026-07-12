<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import NavBar from './components/NavBar.vue'
import AppFooter from './components/AppFooter.vue'
import EntryScreen from './components/EntryScreen.vue'
import ChatScreen from './components/ChatScreen.vue'
import AuthView from './components/AuthView.vue'
import SettingsView from './components/SettingsView.vue'
import { useChat } from './composables/useChat'
import { useAuth } from './composables/useAuth'
import type { ServerSettings } from './protocol'

const chat = useChat()
const auth = useAuth()

// view: 'entry' | 'auth' | 'settings' (chat is shown when joined)
const view = ref<'entry' | 'auth' | 'settings'>('entry')
const authMode = ref<'login' | 'signup'>('login')
const settings = ref<ServerSettings | null>(null)
const notice = ref('')

// Room number carried in the URL, e.g. /rooms/111222. Prefills the entry
// screen so a shared link opens the right room (password/name still prompted).
function roomFromPath(): string {
  const m = /^\/rooms\/([0-9]+)\/?$/.exec(window.location.pathname)
  return m ? m[1] : ''
}
const initialRoom = ref(roomFromPath())

// Keep the browser URL in sync with the current room without a full reload.
function syncURL(room: string) {
  const path = room ? `/rooms/${room}` : '/'
  if (window.location.pathname !== path) {
    window.history.pushState({}, '', path)
  }
}

// Update initialRoom when the user navigates back/forward.
function onPopState() {
  initialRoom.value = roomFromPath()
}

// Reflect the room in the URL as the chat join state changes.
watch(
  () => [chat.joined.value, chat.room.value] as const,
  ([isJoined, room]) => {
    syncURL(isJoined ? room : '')
  },
)

const activeNav = computed(() => {
  if (chat.joined.value) return 'room'
  if (view.value === 'settings') return 'setting'
  return 'home'
})

onMounted(async () => {
  window.addEventListener('popstate', onPopState)
  try {
    const resp = await fetch('/api/settings')
    if (resp.ok) {
      settings.value = (await resp.json()) as ServerSettings
      if (settings.value?.iceServers) chat.setICEServers(settings.value.iceServers)
    }
  } catch {
    // settings are optional for the UI; entry falls back to defaults
  }
})

onUnmounted(() => {
  window.removeEventListener('popstate', onPopState)
})

const audioEnabled = computed(() => settings.value?.audioEnabled ?? false)
const videoEnabled = computed(() => settings.value?.videoEnabled ?? false)

function onJoin(room: string, name: string, password: string) {
  chat.join(room, name, password, auth.token.value || undefined)
}

function onNavigate(target: string) {
  notice.value = ''
  if (target === 'home') view.value = 'entry'
  else if (target === 'setting') view.value = 'settings'
  else if (target === 'room' && !chat.joined.value) {
    view.value = 'entry'
    notice.value = 'Join a room from the entry screen.'
  }
}

function openLogin() {
  authMode.value = 'login'
  view.value = 'auth'
}
function openSignup() {
  authMode.value = 'signup'
  view.value = 'auth'
}

async function onAuthSubmit(username: string, password: string) {
  if (authMode.value === 'signup') {
    const ok = await auth.signup(username, password)
    if (ok) {
      // Auto-login after signup.
      if (await auth.login(username, password)) view.value = 'entry'
    }
  } else {
    if (await auth.login(username, password)) view.value = 'entry'
  }
}

function onLogout() {
  auth.logout()
}

function onKickoff(name: string) {
  chat.kick(name)
}
</script>

<template>
  <div class="flex min-h-screen flex-col">
    <NavBar
      :active="activeNav"
      :logged-in="auth.loggedIn.value"
      :user-name="auth.username.value"
      @navigate="onNavigate"
      @login="openLogin"
      @logout="onLogout"
      @signup="openSignup"
    />

    <main class="flex-1">
      <p
        v-if="notice"
        data-test="notice"
        class="mx-auto mt-4 max-w-3xl rounded bg-amber-100 px-4 py-2 text-center text-sm text-amber-800"
      >
        {{ notice }}
      </p>

      <!-- Chat when joined -->
      <ChatScreen
        v-if="chat.joined.value"
        :room="chat.room.value"
        :current-user="chat.name.value"
        :occupants="chat.occupants.value"
        :messages="chat.messages.value"
        :audio-enabled="audioEnabled"
        :audio-active="chat.audioActive.value"
        :audio-muted="chat.audioMuted.value"
        :remote-streams="chat.remoteStreams.value"
        :video-enabled="videoEnabled"
        :video-active="chat.videoActive.value"
        :remote-video-streams="chat.remoteVideoStreams.value"
        :local-video-stream="chat.localVideoStream.value"
        @send="chat.sendMessage"
        @join="onNavigate('room')"
        @leave="chat.leave"
        @kickoff="onKickoff"
        @clear="chat.clearMessages"
        @save="chat.saveHistory"
        @audio-join="chat.joinAudio"
        @audio-mute="() => chat.muteAudio()"
        @video-join="chat.joinVideo"
        @video-stop="chat.stopVideo"
      />

      <!-- Auth -->
      <AuthView
        v-else-if="view === 'auth'"
        :mode="authMode"
        :error-message="auth.errorMessage.value"
        @submit="onAuthSubmit"
        @switch-mode="(m) => (authMode = m)"
        @cancel="view = 'entry'"
      />

      <!-- Settings -->
      <SettingsView v-else-if="view === 'settings'" :settings="settings" @back="view = 'entry'" />

      <!-- Entry (default) -->
      <EntryScreen
        v-else
        :error-message="chat.errorMessage.value"
        :settings="settings"
        :logged-in="auth.loggedIn.value"
        :current-user="auth.username.value"
        :initial-room="initialRoom"
        @join="onJoin"
      />
    </main>

    <AppFooter />
  </div>
</template>
