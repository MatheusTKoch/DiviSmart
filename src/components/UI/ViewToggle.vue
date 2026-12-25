<script setup lang="ts">
defineProps<{ modelValue: "dias" | "lista" }>();
defineEmits<{ "update:modelValue": [v: "dias" | "lista"] }>();
</script>

<template>
  <div class="view-toggle" role="tablist" aria-label="Visualização da agenda">
    <button
      type="button"
      role="tab"
      :aria-selected="modelValue === 'dias'"
      :class="{ active: modelValue === 'dias' }"
      @click="$emit('update:modelValue', 'dias')"
    >
      Dias
    </button>
    <button
      type="button"
      role="tab"
      :aria-selected="modelValue === 'lista'"
      :class="{ active: modelValue === 'lista' }"
      @click="$emit('update:modelValue', 'lista')"
    >
      Lista
    </button>
  </div>
</template>

<style scoped>
.view-toggle {
  display: inline-flex;
  padding: 0.2rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  gap: 0.2rem;
}

.view-toggle button {
  border: none;
  background: transparent;
  color: var(--text-muted);
  padding: 0.45rem 0.9rem;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
  cursor: pointer;
}

.view-toggle button.active {
  color: var(--text-main);
  background: rgba(59, 130, 246, 0.18);
}
</style>
