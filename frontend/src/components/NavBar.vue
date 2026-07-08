<script setup lang="ts">
defineProps<{
  active?: string
  loggedIn?: boolean
  userName?: string
}>()
const emit = defineEmits<{
  navigate: [target: string]
  login: []
  logout: []
  signup: []
}>()

const items = [
  { key: 'home', label: 'Home' },
  { key: 'room', label: 'Room' },
  { key: 'setting', label: 'Setting' },
]
</script>

<template>
  <nav class="flex items-center justify-between bg-slate-800 px-4 py-3 text-white shadow">
    <div class="flex items-center gap-6">
      <span class="text-lg font-semibold">lazy-rabbit-mmuc</span>
      <ul class="flex gap-4 text-sm">
        <li v-for="it in items" :key="it.key">
          <button
            :data-test="`nav-${it.key}`"
            class="rounded px-2 py-1 hover:bg-slate-700"
            :class="{ 'bg-slate-700 font-semibold': active === it.key }"
            @click="emit('navigate', it.key)"
          >
            {{ it.label }}
          </button>
        </li>
      </ul>
    </div>
    <div class="flex items-center gap-3 text-sm">
      <template v-if="loggedIn">
        <span data-test="nav-user" class="text-slate-300">{{ userName }}</span>
        <button
          data-test="nav-logout"
          class="rounded bg-slate-600 px-3 py-1 hover:bg-slate-500"
          @click="emit('logout')"
        >
          Logout
        </button>
      </template>
      <template v-else>
        <button
          data-test="nav-login"
          class="rounded bg-slate-600 px-3 py-1 hover:bg-slate-500"
          @click="emit('login')"
        >
          Login
        </button>
        <button
          data-test="nav-signup"
          class="rounded bg-blue-600 px-3 py-1 hover:bg-blue-500"
          @click="emit('signup')"
        >
          Signup
        </button>
      </template>
    </div>
  </nav>
</template>
