<script setup lang="ts">
const year = new Date().getFullYear()
</script>

<template>
  <footer
    data-test="footer"
    class="border-t bg-slate-100 px-4 py-3 text-center text-xs text-slate-500"
  >
    &copy; {{ year }} lazy-rabbit-mmuc &middot; Simple multi-user chat &middot; MIT License
  </footer>
</template>
