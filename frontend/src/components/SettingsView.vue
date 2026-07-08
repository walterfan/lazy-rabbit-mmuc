<script setup lang="ts">
import type { ServerSettings } from '../protocol'

defineProps<{ settings: ServerSettings | null }>()
const emit = defineEmits<{ back: [] }>()
</script>

<template>
  <div
    class="mx-auto mt-10 max-w-lg rounded-lg border border-teal-200 bg-white/80 p-6 shadow backdrop-blur"
  >
    <h1 class="mb-4 text-xl font-semibold text-slate-700">Server Settings</h1>
    <p class="mb-4 text-xs text-slate-500">These are configured at startup and are read-only.</p>
    <dl v-if="settings" data-test="settings-list" class="space-y-2 text-sm">
      <div class="flex justify-between border-b py-1">
        <dt>Allow guests</dt>
        <dd data-test="set-guests">{{ settings.allowGuests ? 'Yes' : 'No (login required)' }}</dd>
      </div>
      <div class="flex justify-between border-b py-1">
        <dt>Enforce room password</dt>
        <dd data-test="set-enforce">{{ settings.enforceRoomPassword ? 'Yes' : 'Optional' }}</dd>
      </div>
      <div class="flex justify-between border-b py-1">
        <dt>Room number rule</dt>
        <dd>{{ settings.roomNumberMin }}–{{ settings.roomNumberMax }} digits</dd>
      </div>
      <div class="flex justify-between border-b py-1">
        <dt>Room password rule</dt>
        <dd data-test="set-pwrule">
          {{ settings.passwordMin }}–{{ settings.passwordMax }}
          {{ settings.passwordRule === 'digits' ? 'digits' : 'letters/digits' }}
        </dd>
      </div>
    </dl>
    <p v-else class="text-sm text-slate-500">Loading settings…</p>
    <button class="mt-4 text-sm text-teal-600 underline" @click="emit('back')">Back</button>
  </div>
</template>
