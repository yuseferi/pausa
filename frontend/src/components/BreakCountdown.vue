<script setup>
// Circular countdown driven by `duration` and `remaining` props (both in
// seconds). The store updates `remaining` every second from backend ticks;
// CSS handles the smooth visual interpolation.

import { computed, useId } from 'vue'
import { formatHMS } from '../composables/useCountdown'

const props = defineProps({
  duration:  { type: Number, required: true }, // total break length
  remaining: { type: Number, required: true }, // seconds left
})

const uid = useId().replace(/[^a-zA-Z0-9_-]/g, '')
const gradientId = `countdown-fill-${uid}`

const radius = 84
const circumference = 2 * Math.PI * radius

const dashoffset = computed(() => {
  if (props.duration <= 0) return circumference
  const ratio = Math.max(0, Math.min(1, props.remaining / props.duration))
  return circumference * (1 - ratio)
})

const display = computed(() => formatHMS(props.remaining))
</script>

<template>
  <div
    class="countdown"
    role="timer"
    :aria-label="`${display} ${$t('countdown.remaining')}`"
  >
    <div class="countdown__halo" aria-hidden="true" />
    <svg class="countdown__svg" viewBox="0 0 200 200" aria-hidden="true">
      <defs>
        <linearGradient :id="gradientId" x1="30" y1="20" x2="170" y2="180" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stop-color="#fff3cf" />
          <stop offset="48%" stop-color="#ffd88a" />
          <stop offset="100%" stop-color="#ffffff" />
        </linearGradient>
      </defs>
      <circle class="countdown__track" cx="100" cy="100" :r="radius" fill="none" stroke-width="5" />
      <circle class="countdown__ticks" cx="100" cy="100" r="96" fill="none" stroke-width="1" />
      <circle
        class="countdown__fill"
        cx="100" cy="100" :r="radius"
        fill="none" stroke-width="7"
        :stroke="`url(#${gradientId})`"
        :stroke-dasharray="circumference"
        :stroke-dashoffset="dashoffset"
      />
    </svg>
    <div class="countdown__inner" aria-hidden="true">
      <div class="countdown__time">{{ display }}</div>
      <div class="countdown__label">{{ $t('countdown.remaining') }}</div>
    </div>
  </div>
</template>

<style scoped>
.countdown {
  position: relative;
  width: 204px;
  height: 204px;
  display: grid;
  place-items: center;
}
.countdown__halo {
  position: absolute;
  inset: 16px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 232, 186, 0.20), transparent 68%);
  filter: blur(10px);
}
.countdown__svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
  overflow: visible;
}
.countdown__track { stroke: rgba(255, 255, 255, 0.16); }
.countdown__ticks {
  stroke: rgba(255, 255, 255, 0.10);
  stroke-dasharray: 1 8;
}
.countdown__fill {
  stroke-linecap: round;
  transition: stroke-dashoffset 1s linear;
  filter: drop-shadow(0 0 12px rgba(255, 220, 150, 0.5));
}
.countdown__inner {
  position: relative;
  z-index: 1;
  width: 152px;
  height: 152px;
  border-radius: 50%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.10);
  border: 1px solid rgba(255, 255, 255, 0.14);
  backdrop-filter: blur(18px) saturate(130%);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.15);
  text-align: center;
}
.countdown__time {
  font-size: 42px;
  font-weight: 200;
  line-height: 1.05;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.04em;
  text-shadow: 0 2px 18px rgba(0, 0, 0, 0.16);
}
.countdown__label {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  opacity: 0.86;
  margin-top: 4px;
}
</style>
