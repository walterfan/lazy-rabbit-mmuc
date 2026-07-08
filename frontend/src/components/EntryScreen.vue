<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { ServerSettings } from '../protocol'

const props = defineProps<{
  errorMessage?: string
  settings?: ServerSettings | null
  loggedIn?: boolean
  currentUser?: string
  initialRoom?: string
}>()
const emit = defineEmits<{ join: [room: string, name: string, password: string] }>()

const room = ref(props.initialRoom ?? '')
const name = ref('')
const password = ref('')

// Prefill the room number from the URL (e.g. /rooms/111222) when it arrives.
watch(
  () => props.initialRoom,
  (v) => {
    if (v && !room.value) room.value = v
  },
)

const rnMin = computed(() => props.settings?.roomNumberMin ?? 6)
const rnMax = computed(() => props.settings?.roomNumberMax ?? 9)
const pwMin = computed(() => props.settings?.passwordMin ?? 6)
const pwMax = computed(() => props.settings?.passwordMax ?? 9)
const pwRule = computed(() => props.settings?.passwordRule ?? 'alphanumeric')
const enforcePw = computed(() => props.settings?.enforceRoomPassword ?? false)

// When logged in, the name comes from the token; hide the name field.
const needsName = computed(() => !props.loggedIn)

const roomValid = computed(() => {
  const v = room.value.trim()
  return v.length >= rnMin.value && v.length <= rnMax.value && /^[0-9]+$/.test(v)
})

const passwordValid = computed(() => {
  const v = password.value
  if (v === '') return !enforcePw.value // empty ok unless enforced
  if (v.length < pwMin.value || v.length > pwMax.value) return false
  return pwRule.value === 'digits' ? /^[0-9]+$/.test(v) : /^[A-Za-z0-9]+$/.test(v)
})

const nameValid = computed(() => !needsName.value || name.value.trim() !== '')

const canJoin = computed(() => roomValid.value && nameValid.value && passwordValid.value)

function submit() {
  if (!canJoin.value) return
  const joinName = props.loggedIn ? (props.currentUser ?? '') : name.value.trim()
  emit('join', room.value.trim(), joinName, password.value)
}
</script>

<template>
  <div
    class="mx-auto mt-16 max-w-sm rounded-lg border border-teal-200 bg-white/80 p-6 shadow backdrop-blur"
  >
    <h1 class="mb-4 text-xl font-semibold text-slate-700">Join a room</h1>
    <form class="space-y-3" @submit.prevent="submit">
      <div>
        <input
          v-model="room"
          data-test="room"
          class="w-full rounded border px-3 py-2"
          :placeholder="`Room number (${rnMin}-${rnMax} digits)`"
        />
        <p v-if="room && !roomValid" data-test="room-invalid" class="mt-1 text-xs text-red-600">
          Room number must be {{ rnMin }}–{{ rnMax }} digits.
        </p>
      </div>

      <input
        v-if="needsName"
        v-model="name"
        data-test="name"
        class="w-full rounded border px-3 py-2"
        placeholder="Your name"
      />
      <p v-else class="text-sm text-slate-600">
        Joining as <b>{{ currentUser }}</b>
      </p>

      <div>
        <input
          v-model="password"
          data-test="password"
          type="password"
          class="w-full rounded border px-3 py-2"
          :placeholder="enforcePw ? 'Password (required)' : 'Password (optional)'"
        />
        <p
          v-if="password && !passwordValid"
          data-test="password-invalid"
          class="mt-1 text-xs text-red-600"
        >
          Password must be {{ pwMin }}–{{ pwMax }}
          {{ pwRule === 'digits' ? 'digits' : 'letters/digits' }}.
        </p>
      </div>

      <button
        type="submit"
        data-test="join"
        :disabled="!canJoin"
        class="w-full rounded bg-teal-600 py-2 text-white disabled:opacity-50"
      >
        Join
      </button>
      <p v-if="props.errorMessage" data-test="error" class="text-sm text-red-600">
        {{ props.errorMessage }}
      </p>
    </form>
  </div>
</template>
