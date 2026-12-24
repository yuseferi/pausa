<script setup>
// Ruhzeit mark: a quiet horizon — warm sun resting on a twilight sea.
import { computed, useId } from 'vue'

const props = defineProps({
  size: { type: [Number, String], default: 32 },
})

const uid = useId().replace(/[^a-zA-Z0-9_-]/g, '')
const bgId = `brand-bg-${uid}`
const sunId = `brand-sun-${uid}`
const clipId = `brand-clip-${uid}`

const dimension = computed(() =>
  typeof props.size === 'number' ? `${props.size}px` : props.size
)
</script>

<template>
  <svg
    class="brand-mark"
    :style="{ width: dimension, height: dimension }"
    viewBox="0 0 64 64"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <defs>
      <clipPath :id="clipId">
        <rect x="2" y="2" width="60" height="60" rx="16" />
      </clipPath>
      <linearGradient :id="bgId" x1="8" y1="2" x2="56" y2="62" gradientUnits="userSpaceOnUse">
        <stop offset="0%" stop-color="#0b1f3a" />
        <stop offset="52%" stop-color="#0d5268" />
        <stop offset="100%" stop-color="#0f766e" />
      </linearGradient>
      <linearGradient :id="sunId" x1="32" y1="21" x2="32" y2="38" gradientUnits="userSpaceOnUse">
        <stop offset="0%" stop-color="#fff3cf" />
        <stop offset="58%" stop-color="#ffd88a" />
        <stop offset="100%" stop-color="#ffb45c" />
      </linearGradient>
    </defs>
    <g :clip-path="`url(#${clipId})`">
      <rect x="2" y="2" width="60" height="60" :fill="`url(#${bgId})`" />
      <circle cx="49" cy="12" r="18" fill="#ffb86b" opacity="0.16" />
      <circle cx="11" cy="11" r="9" fill="#ffffff" opacity="0.08" />
      <path d="M18.5 37a13.5 13.5 0 0 1 27 0Z" :fill="`url(#${sunId})`" />
      <rect x="11" y="36" width="42" height="2.6" rx="1.3" fill="#ffe3a8" />
      <rect x="21" y="41.5" width="22" height="2.2" rx="1.1" fill="#ffd88a" opacity="0.55" />
      <rect x="26" y="46" width="12" height="1.8" rx="0.9" fill="#ffd88a" opacity="0.34" />
      <circle cx="17.5" cy="17" r="1.1" fill="#fff3cf" opacity="0.55" />
      <circle cx="48.5" cy="15" r="0.8" fill="#fff3cf" opacity="0.45" />
    </g>
    <rect
      x="2.75"
      y="2.75"
      width="58.5"
      height="58.5"
      rx="15.25"
      stroke="white"
      stroke-opacity="0.16"
      stroke-width="1.5"
    />
  </svg>
</template>

<style scoped>
.brand-mark {
  display: block;
  flex-shrink: 0;
  filter: drop-shadow(0 6px 14px rgba(6, 24, 42, 0.24));
}
</style>
