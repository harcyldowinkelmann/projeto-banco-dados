<script setup lang="ts">
defineProps<{ name: string }>()
const paths: Record<string,string> = {
  cross: 'M9 3h6v6h6v6h-6v6H9v-6H3V9h6z',
  users: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2 M20 21v-2a4 4 0 0 0-3-3.87 M13 3a4 4 0 0 1 0 8 M13 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0',
  capsule: 'M9 15l6-6 M7 17l-1-1a5 5 0 0 1 0-7l3-3a5 5 0 0 1 7 0l2 2a5 5 0 0 1 0 7l-3 3a5 5 0 0 1-7 0z',
  box: 'M3 7l9-4 9 4v10l-9 4-9-4z M3 7l9 5 9-5 M12 12v9 M7 5l9 5',
  truck: 'M1 3h14v13H1z M15 8h4l3 4v4h-7 M9 18a2 2 0 1 1-4 0 2 2 0 0 1 4 0 M20 18a2 2 0 1 1-4 0 2 2 0 0 1 4 0',
  doctor: 'M6 3v5a6 6 0 0 0 12 0V3 M4 3h4 M16 3h4 M12 14v3a4 4 0 0 0 8 0v-3 M22 12a2 2 0 1 1-4 0 2 2 0 0 1 4 0',
  heart: 'M20 5a5 5 0 0 0-8 1 5 5 0 0 0-8-1c-3 3-1 6 1 8l7 7 7-7c2-2 4-5 1-8z',
  clipboard: 'M9 3h6v4H9z M9 5H5v16h14V5h-4 M8 12h8 M8 16h6',
  search: 'M16 10a6 6 0 1 1-12 0 6 6 0 0 1 12 0 M14 14l6 6',
  home: 'M3 11l9-8 9 8 M5 10v11h5v-7h4v7h5V10',
}
</script>
<template><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="paths[name] || paths.cross" /></svg></template>
