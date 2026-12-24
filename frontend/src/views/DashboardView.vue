<script setup>
// Primary surface when no break is active. Shows the next-break countdown,
// progress toward the next long break, today's stats, and primary controls.

import { computed, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { state, isPaused, isAutoPaused, isAnyPaused, pauseReason, pauseDetail, pauseReasonText, statsHistory, ui, api } from '../lib/store'
import { useCountdown, formatHMS } from '../composables/useCountdown'
import BrandMark from '../components/BrandMark.vue'
import StatsRow from '../components/StatsRow.vue'
import StatsHistory from '../components/StatsHistory.vue'
import LongBreakProgress from '../components/LongBreakProgress.vue'

const { t } = useI18n()
const target = toRef(() => state.snapshot.nextBreakAt)
const seconds = useCountdown(target)

const nextKindLabel = computed(() =>
  state.snapshot.nextKind === 'long' ? t('dashboard.nextLong') : t('dashboard.nextShort')
)

const isAway = computed(() => pauseReason.value === 'idle' || pauseDetail.value === t('pause.detailAway'))

const statusLabel = computed(() => {
  if (isAutoPaused.value) {
    if (isAway.value) return t('pause.awayPaused')
    return t('pause.pausedDetail', { detail: pauseDetail.value || t('pause.detailBusy') })
  }
  if (isPaused.value) return t('pause.paused')
  return t('pause.upNext')
})
</script>

<template>
  <div class="dashboard">
    <div class="titlebar-drag" />

    <header class="dashboard__header">
      <div class="brand">
        <BrandMark :size="32" />
        <span class="brand__text">Ruhzeit</span>
        <span class="brand__dot" :class="{ 'brand__dot--paused': isAnyPaused }" />
      </div>
      <button class="btn btn--ghost btn--icon" @click="ui.openPreferences" :aria-label="t('common.preferences')">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <circle cx="12" cy="12" r="3" />
          <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h0a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51h0a1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v0a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
        </svg>
      </button>
    </header>

    <section class="next-break" :class="{ 'next-break--paused': isAnyPaused }">
      <div class="next-break__art" aria-hidden="true">
        <span class="next-break__sun" />
        <span class="next-break__sea" />
        <span class="next-break__glow" />
      </div>
      <div class="next-break__content">
        <div class="next-break__label">
          <span class="next-break__pulse" :class="{ 'next-break__pulse--paused': isAnyPaused }" />
          {{ statusLabel }}
        </div>
        <div class="next-break__time">
          <template v-if="isAnyPaused">—</template>
          <template v-else>{{ formatHMS(seconds) }}</template>
        </div>
        <div class="next-break__sub">{{ nextKindLabel }}</div>
      </div>
    </section>

    <div v-if="isAnyPaused" class="pause-pill" role="status">
      <span class="pause-pill__icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="8.5" />
          <path d="M8.5 8.5v7M15.5 8.5v7" stroke-linecap="round" />
        </svg>
      </span>
      <span class="pause-pill__label">{{ t('pause.pausedBecause') }}</span>
      <span class="pause-pill__text">{{ pauseReasonText }}</span>
    </div>

    <div class="actions">
      <button class="btn btn--primary actions__primary" @click="api.takeBreakNow">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <path d="M8 5.5v13l10.5-6.5L8 5.5Z" fill="currentColor" stroke="none" />
        </svg>
        {{ t('dashboard.takeBreak') }}
      </button>
      <button v-if="isAnyPaused" class="btn btn--soft" @click="api.resumeBreaks">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <path d="M8 5.5v13l10.5-6.5L8 5.5Z" fill="currentColor" stroke="none" />
        </svg>
        {{ t('dashboard.resume') }}
      </button>
      <button v-else class="btn btn--soft" @click="api.pauseBreaks">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <path d="M8.5 6v12M15.5 6v12" stroke-linecap="round" />
        </svg>
        {{ t('dashboard.pause') }}
      </button>
      <button
        class="btn btn--ghost btn--icon actions__reset"
        @click="api.resetBreaks"
        :title="t('dashboard.resetTitle')"
        :aria-label="t('dashboard.reset')"
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path d="M4.5 12a7.5 7.5 0 1 0 2.2-5.3L4.5 8.5" stroke-linecap="round" stroke-linejoin="round" />
          <path d="M4.5 4.5v4h4" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>

    <div v-if="isAutoPaused" class="busy-note card" :class="{ 'busy-note--away': isAway }">
      <span class="busy-note__icon" aria-hidden="true">
        <svg v-if="isAway" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M19.5 14.5A7.5 7.5 0 0 1 9.5 4.5a8 8 0 1 0 10 10Z" stroke-linejoin="round" />
        </svg>
        <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M4.5 12a7.5 7.5 0 1 0 2.2-5.3L4.5 8.5" stroke-linecap="round" stroke-linejoin="round" />
          <path d="M4.5 4.5v4h4M12 8v4.2l2.8 1.8" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </span>
      <div class="busy-note__body">
        <div class="busy-note__title">{{ isAway ? t('pause.noteAwayTitle') : t('pause.noteAutoTitle') }}</div>
        <div class="busy-note__text">
          <template v-if="isAway">
            {{ t('pause.noteAwayBefore') }}
            <strong>{{ t('pause.noteAwayStrong') }}</strong>
            {{ t('pause.noteAwayAfter') }}
          </template>
          <template v-else>
            {{ t('pause.noteAutoBefore') }}
            <strong>{{ pauseDetail || t('pause.busyActivity') }}</strong>{{ t('pause.noteAutoAfter') }}
          </template>
        </div>
      </div>
    </div>

    <LongBreakProgress
      :completed="state.snapshot.shortsCompleted"
      :total="state.config?.schedule?.longEvery || 3"
    />

    <StatsHistory :history="statsHistory" />

    <StatsRow :stats="state.snapshot.stats" />
  </div>
</template>

<style scoped>
.dashboard {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  padding: 0 22px 18px;
  gap: 12px;
  background: transparent;
}

.dashboard__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 34px;
  margin-bottom: 0;
  flex-shrink: 0;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}
.brand__text {
  font-size: 15px;
  font-weight: 650;
  letter-spacing: -0.01em;
  color: var(--fg);
}
.brand__dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--success);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--success) 18%, transparent);
  transition: background 0.2s ease;
}
.brand__dot--paused {
  background: var(--warning);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--warning) 18%, transparent);
}

/* Hero calculation card -------------------------------------------------- */
.next-break {
  position: relative;
  overflow: hidden;
  flex-shrink: 0;
  text-align: center;
  padding: 19px 22px 18px;
  border-radius: 24px;
  color: white;
  background:
    radial-gradient(90% 120% at 84% -10%, rgba(255, 196, 120, 0.42), transparent 52%),
    radial-gradient(85% 100% at 0% 0%, color-mix(in srgb, var(--accent) 66%, #38bdf8), transparent 62%),
    linear-gradient(150deg, #0a1d33 0%, color-mix(in srgb, var(--accent) 42%, #0d5268) 48%, #0f766e 100%);
  border: 1px solid rgba(255, 255, 255, 0.14);
  box-shadow: 0 20px 46px color-mix(in srgb, var(--accent) 22%, rgba(6, 24, 42, 0.30)),
              inset 0 1px 0 rgba(255, 255, 255, 0.18);
}
.next-break--paused {
  background:
    radial-gradient(85% 115% at 84% -10%, rgba(255, 196, 120, 0.32), transparent 52%),
    radial-gradient(85% 100% at 0% 0%, color-mix(in srgb, var(--accent) 36%, #64748b), transparent 62%),
    linear-gradient(150deg, #142334 0%, color-mix(in srgb, var(--accent) 26%, #334155) 50%, #3f5661 100%);
}
.next-break__art {
  position: absolute;
  inset: 0;
  pointer-events: none;
  overflow: hidden;
}
.next-break__sun {
  position: absolute;
  width: 160px;
  height: 160px;
  right: -28px;
  top: -50px;
  border-radius: 50%;
  background: radial-gradient(circle at 42% 38%, #fff3cf, #ffd88a 52%, rgba(255, 180, 92, 0.1) 75%);
  opacity: 0.72;
  filter: blur(0.5px);
  transition: opacity 0.3s ease;
}
.next-break--paused .next-break__sun { opacity: 0.34; }
.next-break__glow {
  position: absolute;
  width: 260px;
  height: 260px;
  left: -100px;
  bottom: -160px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--accent) 55%, #7dd3fc);
  filter: blur(50px);
  opacity: 0.36;
}
.next-break__sea {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 44%;
  background: linear-gradient(180deg, transparent, rgba(4, 20, 36, 0.28));
}
.next-break__content {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.next-break__label {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.11);
  border: 1px solid rgba(255, 255, 255, 0.14);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.82);
  backdrop-filter: blur(12px);
}
.next-break__pulse {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #86efac;
  box-shadow: 0 0 0 4px rgba(134, 239, 172, 0.16);
  animation: pulse-soft 2.4s ease-in-out infinite;
}
.next-break__pulse--paused {
  background: #fcd34d;
  box-shadow: 0 0 0 4px rgba(252, 211, 77, 0.16);
}
.next-break__time {
  font-size: 58px;
  font-weight: 200;
  line-height: 1.02;
  font-variant-numeric: tabular-nums;
  margin: 9px 0 3px;
  letter-spacing: -0.045em;
  color: #ffffff;
  text-shadow: 0 4px 28px rgba(0, 0, 0, 0.22);
}
.next-break--paused .next-break__time { color: rgba(255, 255, 255, 0.58); }
.next-break__sub {
  font-size: 12px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.68);
  letter-spacing: 0.01em;
}

/* Pause banner ----------------------------------------------------------- */
.pause-pill {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  padding: 7px 13px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--warning) 9%, var(--bg-elev));
  border: 1px solid color-mix(in srgb, var(--warning) 25%, var(--border));
  box-shadow: var(--shadow-sm), var(--glass-highlight);
  font-size: 12px;
  color: var(--fg-muted);
  text-align: center;
  flex-wrap: wrap;
  backdrop-filter: blur(18px);
}
.pause-pill__icon {
  display: inline-flex;
  width: 15px;
  height: 15px;
  color: var(--warning);
  flex-shrink: 0;
}
.pause-pill__icon svg { width: 100%; height: 100%; }
.pause-pill__label {
  font-size: 9.5px;
  font-weight: 800;
  letter-spacing: 0.09em;
  text-transform: uppercase;
  color: color-mix(in srgb, var(--warning) 78%, var(--fg));
  white-space: nowrap;
}
.pause-pill__text { color: var(--fg); font-weight: 500; }

/* Actions ---------------------------------------------------------------- */
.actions {
  display: grid;
  grid-template-columns: 1.55fr 1fr auto;
  gap: 9px;
  flex-shrink: 0;
}
.actions .btn { min-height: 38px; padding-block: 9px; }
.actions__primary { padding-block: 10px; }
.actions__reset {
  width: 38px;
  height: 38px;
  border: 1px solid var(--border);
  background: var(--bg-elev);
  box-shadow: var(--shadow-sm), var(--glass-highlight);
  backdrop-filter: blur(18px);
}

/* Busy info -------------------------------------------------------------- */
.busy-note {
  display: flex;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 18px;
  background: color-mix(in srgb, var(--warning) 8%, var(--bg-elev));
  border-color: color-mix(in srgb, var(--warning) 24%, var(--border));
  box-shadow: var(--shadow-sm), var(--glass-highlight);
}
.busy-note__icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 11px;
  flex-shrink: 0;
  color: var(--warning);
  background: color-mix(in srgb, var(--warning) 15%, transparent);
}
.busy-note__icon svg { width: 17px; height: 17px; }
.busy-note__body { min-width: 0; }
.busy-note__title {
  font-size: 9.5px;
  font-weight: 800;
  letter-spacing: 0.09em;
  text-transform: uppercase;
  color: color-mix(in srgb, var(--warning) 74%, var(--fg));
  margin-bottom: 3px;
}
.busy-note--away {
  background: color-mix(in srgb, var(--accent) 8%, var(--bg-elev));
  border-color: color-mix(in srgb, var(--accent) 24%, var(--border));
}
.busy-note--away .busy-note__icon {
  color: var(--accent);
  background: var(--accent-soft);
}
.busy-note--away .busy-note__title {
  color: color-mix(in srgb, var(--accent) 72%, var(--fg));
}
.busy-note__text {
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--fg-muted);
}
.busy-note__text strong { color: var(--fg); font-weight: 650; }
</style>
