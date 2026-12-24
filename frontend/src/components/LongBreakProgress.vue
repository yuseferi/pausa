<script setup>
defineProps({
  completed: { type: Number, required: true },
  total:     { type: Number, required: true },
})
</script>

<template>
  <div class="progress">
    <div class="progress__label">
      {{ $t('progress.label', { completed, total }) }}
    </div>
    <div class="progress__dots" aria-hidden="true">
      <span
        v-for="i in total" :key="i"
        class="dot"
        :class="{ 'dot--filled': i <= completed }"
      />
    </div>
  </div>
</template>

<style scoped>
.progress {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 9px 14px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 16px;
  box-shadow: var(--shadow-sm), var(--glass-highlight);
  backdrop-filter: blur(18px) saturate(135%);
}
.progress__label {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--fg-muted);
  line-height: 1.35;
}
.progress__dots {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}
.dot {
  width: 20px;
  height: 5px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--fg) 12%, transparent);
  transition: background 0.25s ease, box-shadow 0.25s ease, transform 0.25s ease;
}
.dot--filled {
  background: linear-gradient(90deg, color-mix(in srgb, var(--accent) 62%, #ffffff), var(--accent));
  box-shadow: 0 2px 8px var(--accent-glow);
}
</style>
