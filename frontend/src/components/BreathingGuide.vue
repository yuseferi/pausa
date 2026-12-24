<script setup>
// Pure-CSS breathing animation. 4 seconds in, 4 seconds out (8s loop).
// No JS timers; we rely on the keyframes for both the size and label
// transitions. Users who prefer reduced motion get a static (non-animated)
// circle via the media query in the style block.
</script>

<template>
  <div class="breathe">
    <div
      class="breathe__circle"
      role="img"
      :aria-label="$t('breathing.aria')"
    >
      <span class="breathe__ring breathe__ring--one" aria-hidden="true" />
      <span class="breathe__ring breathe__ring--two" aria-hidden="true" />
      <span class="breathe__label" aria-hidden="true">{{ $t('breathing.label') }}</span>
    </div>
  </div>
</template>

<style scoped>
.breathe {
  display: grid;
  place-items: center;
}
.breathe__circle {
  position: relative;
  width: 84px;
  height: 84px;
  border-radius: 50%;
  background: radial-gradient(circle at 38% 30%, rgba(255,255,255,0.30), rgba(255,255,255,0.08) 58%, rgba(255,255,255,0.04));
  border: 1px solid rgba(255, 255, 255, 0.20);
  box-shadow: inset 0 1px 0 rgba(255,255,255,0.25), 0 0 34px rgba(255, 226, 170, 0.22);
  backdrop-filter: blur(12px);
  display: grid;
  place-items: center;
  animation: breathe 8s cubic-bezier(0.37, 0, 0.63, 1) infinite;
}
.breathe__ring {
  position: absolute;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.20);
  pointer-events: none;
}
.breathe__ring--one {
  inset: -8px;
  animation: breathe-ring 8s cubic-bezier(0.37, 0, 0.63, 1) infinite;
}
.breathe__ring--two {
  inset: -17px;
  border-color: rgba(255, 255, 255, 0.10);
  animation: breathe-ring 8s cubic-bezier(0.37, 0, 0.63, 1) 0.2s infinite;
}
.breathe__label {
  position: relative;
  z-index: 1;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  opacity: 0.86;
}
@keyframes breathe {
  0%, 100% { transform: scale(1); }
  50%      { transform: scale(1.42); }
}
@keyframes breathe-ring {
  0%, 100% { transform: scale(0.92); opacity: 0.5; }
  50%      { transform: scale(1.22); opacity: 0.15; }
}
@media (prefers-reduced-motion: reduce) {
  .breathe__circle, .breathe__ring { animation: none; }
}
</style>
