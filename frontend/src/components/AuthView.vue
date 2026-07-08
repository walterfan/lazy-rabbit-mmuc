<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ mode: 'login' | 'signup'; errorMessage?: string }>()
const emit = defineEmits<{
  submit: [username: string, password: string]
  switchMode: [mode: 'login' | 'signup']
  cancel: []
}>()

const username = ref('')
const password = ref('')

function submit() {
  if (!username.value || !password.value) return
  emit('submit', username.value, password.value)
}
</script>

<template>
  <div
    class="mx-auto mt-16 max-w-sm rounded-lg border border-teal-200 bg-white/80 p-6 shadow backdrop-blur"
  >
    <h1 class="mb-4 text-xl font-semibold text-slate-700">
      {{ props.mode === 'login' ? 'Login' : 'Sign up' }}
    </h1>
    <form class="space-y-3" @submit.prevent="submit">
      <input
        v-model="username"
        data-test="auth-username"
        class="w-full rounded border px-3 py-2"
        placeholder="Username"
      />
      <input
        v-model="password"
        data-test="auth-password"
        type="password"
        class="w-full rounded border px-3 py-2"
        placeholder="Password"
      />
      <button
        type="submit"
        data-test="auth-submit"
        :disabled="!username || !password"
        class="w-full rounded bg-teal-600 py-2 text-white disabled:opacity-50"
      >
        {{ props.mode === 'login' ? 'Login' : 'Create account' }}
      </button>
      <p v-if="props.errorMessage" data-test="auth-error" class="text-sm text-red-600">
        {{ props.errorMessage }}
      </p>
      <div class="flex justify-between text-xs text-slate-500">
        <button
          type="button"
          data-test="auth-switch"
          class="underline"
          @click="emit('switchMode', props.mode === 'login' ? 'signup' : 'login')"
        >
          {{ props.mode === 'login' ? 'Need an account? Sign up' : 'Have an account? Login' }}
        </button>
        <button type="button" class="underline" @click="emit('cancel')">Back</button>
      </div>
    </form>
  </div>
</template>
