<script setup>
// Full-screen break surface. Driven entirely by backend events:
// - duration & tip arrive in EventBreakStart
// - secondsLeft is updated by EventBreakTick once per second
// - EventBreakEnd / Skipped flips us back to DashboardView
//
// We never run our own countdown. The UI just renders what the store says.

import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { state, api } from '../lib/store'
import { useShortcuts } from '../composables/useShortcuts'
import BreakCountdown from '../components/BreakCountdown.vue'
import BreathingGuide from '../components/BreathingGuide.vue'
import ExerciseTip from '../components/ExerciseTip.vue'

const { t } = useI18n()

const kind = computed(() => state.snapshot.currentKind || 'short')
const isLong = computed(() => kind.value === 'long')
const duration = computed(() => state.break.durationSeconds)
const remaining = computed(() => state.break.secondsLeft)

const showBreathing = computed(() => isLong.value && state.config?.display?.showBreathing)
const showTip = computed(() => state.config?.display?.showExerciseTips !== false)

const title = computed(() => isLong.value ? t('break.longBreak') : t('break.shortBreak'))
const heading = computed(() => isLong.value ? t('break.recharge') : t('break.restEyes'))

useShortcuts({
  Escape:        () => api.skipBreak(),
  KeyP:          () => api.postponeBreak(),
  Space:         () => api.skipBreak(),
})

// --- Accessibility ---------------------------------------------------------
// Move focus into the fullscreen dialog, keep Tab inside it, and restore focus
// when the break view closes. The native host also restores the previously
// active application after the break.
const dialogEl = ref(null)
let previouslyFocused = null

const FOCUSABLE = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

const onKeydown = (e) => {
  if (e.key !== 'Tab' || !dialogEl.value) return
  const nodes = Array.from(dialogEl.value.querySelectorAll(FOCUSABLE))
    .filter((n) => !n.hasAttribute('hidden') && n.getAttribute('aria-hidden') !== 'true')
  if (nodes.length === 0) return

  const first = nodes[0]
  const last = nodes[nodes.length - 1]
  const active = document.activeElement
  const onContainerOrOutside = !dialogEl.value.contains(active) || active === dialogEl.value

  if (e.shiftKey && (active === first || onContainerOrOutside)) {
    e.preventDefault()
    last.focus()
  } else if (!e.shiftKey && (active === last || onContainerOrOutside)) {
    e.preventDefault()
    first.focus()
  }
}

onMounted(async () => {
  previouslyFocused = document.activeElement
  window.addEventListener('keydown', onKeydown)
  await nextTick()
  dialogEl.value?.focus()
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  if (previouslyFocused && previouslyFocused.isConnected && typeof previouslyFocused.focus === 'function') {
    previouslyFocused.focus()
  }
})
</script>

<template>
  <div
    ref="dialogEl"
    class="break"
    :class="{ 'break--long': isLong }"
    role="dialog"
    aria-modal="true"
    aria-labelledby="break-kind break-heading"
    tabindex="-1"
  >
    <div class="break__bg" aria-hidden="true">
      <div class="break__gradient" />
      <div class="break__aurora break__aurora--one" />
      <div class="break__aurora break__aurora--two" />
      <div class="break__aurora break__aurora--three" />
      <div class="break__particles">
        <span v-for="i in 18" :key="i" class="particle" :style="{
          '--x': `${(i * 53) % 100}%`,
          '--y': `${(i * 37) % 100}%`,
          '--d': `${20 + (i % 10) * 2}s`,
          '--delay': `${i * 0.4}s`,
        }" />
      </div>
      <div class="break__vignette" />
    </div>

    <div class="break__content">
      <div id="break-kind" class="break__badge">
        <span class="break__badge-dot" aria-hidden="true" />
        {{ title }}
      </div>

      <h1 id="break-heading" class="break__heading">{{ heading }}</h1>

      <ExerciseTip v-if="showTip" :tip="state.break.tip" />

      <div class="break__stage">
        <BreakCountdown
          :duration="duration"
          :remaining="remaining"
        />

        <BreathingGuide v-if="showBreathing" />
      </div>

      <div class="break__actions">
        <button
          type="button"
          class="btn break__btn"
          :aria-label="t('break.postpone')"
          aria-keyshortcuts="P"
          @click="api.postponeBreak"
        >
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <circle cx="12" cy="12" r="8.5" />
            <path d="M12 7.5V12l3 1.8" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          {{ t('break.postpone') }}
          <kbd aria-hidden="true">P</kbd>
        </button>
        <button
          type="button"
          class="btn break__btn break__btn--snooze"
          :aria-label="`${t('break.postpone')} +5m`"
          @click="api.snoozeBreak(5)"
        >
          +5m
        </button>
        <button
          type="button"
          class="btn break__btn break__btn--snooze"
          :aria-label="`${t('break.postpone')} +15m`"
          @click="api.snoozeBreak(15)"
        >
          +15m
        </button>
        <button
          type="button"
          class="btn break__btn break__btn--ghost"
          :aria-label="t('break.skip')"
          aria-keyshortcuts="Escape Space"
          @click="api.skipBreak"
        >
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path d="M7 6.5v11l7-5.5-7-5.5ZM17 6.5v11" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          {{ t('break.skip') }}
          <kbd aria-hidden="true">Esc</kbd>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.break {
  position: fixed;
  inset: 0;
  overflow: hidden;
  display: grid;
  place-items: center;
  color: white;
}
.break:focus { outline: none; }
.break :focus-visible {
  outline: 2px solid #ffffff;
  outline-offset: 3px;
}

.break__bg { position: absolute; inset: 0; overflow: hidden; }
.break__gradient {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(80% 65% at 82% 10%, rgba(255, 190, 110, 0.34), transparent 56%),
    radial-gradient(70% 60% at 12% 86%, color-mix(in srgb, var(--accent) 55%, #14b8a6), transparent 60%),
    linear-gradient(145deg, #07131f 0%, #0b2a3f 38%, color-mix(in srgb, var(--accent) 46%, #0f766e) 100%);
  background-size: 180% 180%;
  animation: shift 28s ease-in-out infinite;
}
.break--long .break__gradient {
  background:
    radial-gradient(80% 65% at 82% 10%, rgba(255, 190, 110, 0.34), transparent 56%),
    radial-gradient(70% 60% at 12% 86%, rgba(56, 189, 248, 0.25), transparent 60%),
    linear-gradient(145deg, #0d0a24 0%, #2e1065 42%, #5b21b6 78%, #7c3aed 100%);
  background-size: 180% 180%;
}
@keyframes shift {
  0%, 100% { background-position: 0% 50%; }
  50%      { background-position: 100% 50%; }
}

.break__aurora {
  position: absolute;
  border-radius: 50%;
  filter: blur(70px);
  pointer-events: none;
}
.break__aurora--one {
  width: 340px;
  height: 340px;
  left: -120px;
  top: -120px;
  background: color-mix(in srgb, var(--accent) 60%, #38bdf8);
  opacity: 0.26;
  animation: drift-one 22s ease-in-out infinite alternate;
}
.break__aurora--two {
  width: 300px;
  height: 300px;
  right: -100px;
  bottom: -90px;
  background: #ffb86b;
  opacity: 0.18;
  animation: drift-two 26s ease-in-out infinite alternate;
}
.break__aurora--three {
  width: 260px;
  height: 260px;
  left: 48%;
  top: 22%;
  background: #2dd4bf;
  opacity: 0.12;
  animation: drift-one 30s ease-in-out infinite alternate-reverse;
}
.break--long .break__aurora--one { background: #7c3aed; opacity: 0.30; }
.break--long .break__aurora--three { background: #f472b6; opacity: 0.16; }
@keyframes drift-one {
  from { transform: translate(0, 0) scale(1); }
  to   { transform: translate(42px, 30px) scale(1.12); }
}
@keyframes drift-two {
  from { transform: translate(0, 0) scale(1); }
  to   { transform: translate(-36px, -26px) scale(1.10); }
}

.break__particles { position: absolute; inset: 0; pointer-events: none; }
.particle {
  position: absolute;
  left: var(--x); top: var(--y);
  width: 3px; height: 3px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.45);
  box-shadow: 0 0 8px rgba(255, 240, 210, 0.45);
  animation: float-particle var(--d) ease-in-out var(--delay) infinite;
}
@keyframes float-particle {
  0%, 100% { transform: translate(0, 0) scale(1); opacity: 0.22; }
  50%      { transform: translate(14px, -24px) scale(1.35); opacity: 0.7; }
}
.break__vignette {
  position: absolute;
  inset: 0;
  background: radial-gradient(90% 80% at 50% 46%, transparent 42%, rgba(2, 8, 16, 0.38) 100%);
}

.break__content {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 28px 32px;
  max-width: 540px;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 15px;
}

.break__badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 13px;
  background: rgba(255, 255, 255, 0.10);
  border: 1px solid rgba(255, 255, 255, 0.16);
  backdrop-filter: blur(16px);
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.13em;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.84);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.12);
}
.break__badge-dot {
  width: 6px; height: 6px;
  border-radius: 50%;
  background: #86efac;
  box-shadow: 0 0 0 4px rgba(134, 239, 172, 0.14);
  animation: pulse-soft 2.2s ease-in-out infinite;
}

.break__heading {
  font-size: 42px;
  font-weight: 300;
  line-height: 1.08;
  letter-spacing: -0.035em;
  background: linear-gradient(180deg, #ffffff 30%, rgba(255, 255, 255, 0.72));
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  filter: drop-shadow(0 4px 24px rgba(0, 0, 0, 0.22));
}

.break__stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 4px 0 2px;
}

.break__actions {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-top: 4px;
  flex-wrap: wrap;
}
.break__btn {
  background: rgba(255, 255, 255, 0.11);
  color: rgba(255, 255, 255, 0.96);
  border: 1px solid rgba(255, 255, 255, 0.18);
  backdrop-filter: blur(18px) saturate(130%);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.14);
  padding: 11px 16px;
}
.break__btn:hover {
  background: rgba(255, 255, 255, 0.18);
  border-color: rgba(255, 255, 255, 0.28);
  transform: translateY(-1px);
}
.break__btn--snooze {
  padding: 11px 13px;
  font-variant-numeric: tabular-nums;
  background: rgba(255, 255, 255, 0.07);
  color: rgba(255, 255, 255, 0.88);
  border-color: rgba(255, 255, 255, 0.13);
  box-shadow: none;
}
.break__btn--snooze:hover {
  background: rgba(255, 255, 255, 0.14);
  border-color: rgba(255, 255, 255, 0.24);
}
.break__btn--ghost {
  background: rgba(255, 255, 255, 0.04);
  color: rgba(255, 255, 255, 0.92);
  border-color: rgba(255, 255, 255, 0.14);
  box-shadow: none;
}
.break__btn--ghost:hover {
  background: rgba(255, 255, 255, 0.10);
  color: white;
}

kbd {
  font-family: -apple-system, 'SF Mono', ui-monospace, monospace;
  font-size: 9.5px;
  font-weight: 600;
  line-height: 1;
  padding: 3px 5px;
  background: rgba(255, 255, 255, 0.14);
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 5px;
  margin-left: 2px;
  color: rgba(255, 255, 255, 0.78);
}

@media (max-width: 520px) {
  .break__heading { font-size: 34px; }
  .break__content { padding: 20px; gap: 12px; }
}

@media (prefers-reduced-motion: reduce) {
  .break__gradient,
  .break__aurora,
  .particle,
  .break__badge-dot { animation: none !important; }
  .break__btn { transition: none !important; }
  .break__btn:hover { transform: none; }
}
</style>
