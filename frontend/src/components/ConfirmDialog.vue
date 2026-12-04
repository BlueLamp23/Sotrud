<script setup>
import BaseModal from './BaseModal.vue'

defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, required: true },
  message: { type: String, default: '' },
  confirmLabel: { type: String, default: 'Подтвердить' },
  cancelLabel: { type: String, default: 'Отмена' },
  dangerous: { type: Boolean, default: false },
  busy: { type: Boolean, default: false }
})

const emit = defineEmits(['confirm', 'cancel'])
</script>

<template>
  <BaseModal :open="open" :title="title" @close="emit('cancel')">
    <p>{{ message }}</p>
    <template #footer>
      <button class="btn" type="button" :disabled="busy" @click="emit('cancel')">
        {{ cancelLabel }}
      </button>
      <button
        class="btn"
        :class="dangerous ? 'btn--danger' : 'btn--primary'"
        type="button"
        :disabled="busy"
        @click="emit('confirm')"
      >
        {{ busy ? 'Удаление...' : confirmLabel }}
      </button>
    </template>
  </BaseModal>
</template>
