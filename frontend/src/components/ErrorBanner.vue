<script setup>
defineProps({
  message: { type: String, required: true },
  title: { type: String, default: 'Не удалось выполнить действие' },
  tone: { type: String, default: 'error' },
  retry: { type: Boolean, default: false }
})

const emit = defineEmits(['retry'])
</script>

<template>
  <div class="alert" :class="`alert--${tone}`" role="alert">
    <div class="alert__text">
      <strong>{{ title }}</strong>
      <div>{{ message }}</div>
    </div>
    <button v-if="retry" class="btn btn--sm" type="button" @click="emit('retry')">
      Повторить
    </button>
  </div>
</template>
