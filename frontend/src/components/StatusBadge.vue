<script setup>
defineProps({
  text: { type: String, required: true },
  tone: { type: String, default: 'off' }
})
</script>

<template>
  <span class="badge" :class="`badge--${tone}`">{{ text }}</span>
</template>
