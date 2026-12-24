<script setup>
// Compact persisted-history panel: current streak, 7/30-day bar chart and a
// breakdown for the selected range. Pure presentation — the dashboard/store
// supplies the day aggregates.

import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  breaksOnDay,
  computeStreak,
  formatBreakDuration,
  formatDayRange,
  hasAnyActivity,
  shortMonthDay,
  summarizeDays,
  weekdayLabel,
} from '../lib/stats'

const { t, locale } = useI18n()
const props = defineProps({
  history: { type: Array, default: () => [] },
})

const ranges = [7, 30]
const range = ref(7)

const hasData = computed(() => hasAnyActivity(props.history))
const visible = computed(() => (props.history || []).slice(-range.value))
const summary = computed(() => summarizeDays(visible.value))
const streak = computed(() => computeStreak(props.history || []))
const maxBreaks = computed(() =>
  Math.max(1, ...visible.value.map((d) => breaksOnDay(d)))
)
const rangeCaption = computed(() => formatDayRange(visible.value, locale.value))

function barHeight(day) {
  const n = breaksOnDay(day)
  if (n <= 0) return '3px'
  return `${Math.max(10, Math.round((n / maxBreaks.value) * 100))}%`
}

function barLabel(day) {
  let label = t('history.barLabel', { date: shortMonthDay(day.date, locale.value), breaks: breaksOnDay(day) })
  if (day.skipped) label += t('history.barSkipped', { count: day.skipped })
  if (day.postponed) label += t('history.barPostponed', { count: day.postponed })
  return label
}

function axisLabel(day, index) {
  if (range.value === 7) return weekdayLabel(day.date, locale.value)
  const last = visible.value.length - 1
  if (index === 0 || index === Math.floor(last / 2) || index === last) {
    return shortMonthDay(day.date, locale.value)
  }
  return ''
}
</script>

<template>
  <section class="history card" :aria-label="$t('history.aria')">
    <header class="history__head">
      <div class="history__heading">
        <span class="history__glyph" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <path d="M5 19V9M10 19V5M15 19v-7M20 19v-4" stroke-linecap="round" />
          </svg>
        </span>
        <div>
          <div class="history__title">{{ $t('history.title') }}</div>
          <div class="history__range">{{ rangeCaption }}</div>
        </div>
      </div>
      <div class="history__tools">
        <div class="streak" :class="{ 'streak--empty': streak === 0 }">
          <span class="streak__label">{{ $t('history.currentStreak') }}</span>
          <span class="streak__value">
            {{ streak }} {{ streak === 1 ? $t('history.day') : $t('history.days') }}
          </span>
        </div>
        <div class="range-toggle" role="group" :aria-label="$t('history.rangeAria')">
          <button
            v-for="r in ranges"
            :key="r"
            type="button"
            class="range-btn"
            :class="{ 'range-btn--active': range === r }"
            :aria-pressed="range === r"
            @click="range = r"
          >
            {{ r }}d
          </button>
        </div>
      </div>
    </header>

    <div v-if="!hasData" class="history__empty">
      <div class="history__empty-art" aria-hidden="true">
        <span class="history__empty-sun" />
        <span class="history__empty-line" />
      </div>
      <div class="history__empty-title">{{ $t('history.emptyTitle') }}</div>
      <div class="history__empty-text">
        {{ $t('history.emptyText') }}
      </div>
    </div>

    <template v-else>
      <div
        class="chart"
        role="img"
        :aria-label="$t('history.chartAria', { days: range })"
      >
        <div class="chart__grid" aria-hidden="true"><span /><span /><span /><span /></div>
        <div v-for="(day, index) in visible" :key="day.date" class="chart__col">
          <div class="chart__bar-wrap">
            <div
              class="chart__bar"
              :class="{ 'chart__bar--zero': breaksOnDay(day) === 0 }"
              :style="{ height: barHeight(day) }"
              :title="barLabel(day)"
              :aria-label="barLabel(day)"
            />
          </div>
          <div class="chart__label">{{ axisLabel(day, index) }}</div>
        </div>
      </div>

      <dl class="breakdown">
        <div class="breakdown__item">
          <dt>{{ $t('history.taken') }}</dt>
          <dd>{{ summary.taken }}</dd>
        </div>
        <div class="breakdown__item">
          <dt>{{ $t('history.natural') }}</dt>
          <dd>{{ summary.natural }}</dd>
        </div>
        <div class="breakdown__item">
          <dt>{{ $t('history.skipped') }}</dt>
          <dd>{{ summary.skipped }}</dd>
        </div>
        <div class="breakdown__item">
          <dt>{{ $t('history.postponed') }}</dt>
          <dd>{{ summary.postponed }}</dd>
        </div>
        <div class="breakdown__item breakdown__item--wide">
          <dt>{{ $t('history.breakTime') }}</dt>
          <dd>{{ formatBreakDuration(summary.breakSeconds) }}</dd>
        </div>
      </dl>
    </template>
  </section>
</template>

<style scoped>
.history {
  padding: 13px 15px;
  border-radius: var(--radius);
}
.history__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}
.history__heading {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.history__glyph {
  display: grid;
  place-items: center;
  width: 29px;
  height: 29px;
  border-radius: 9px;
  color: var(--accent);
  background: var(--accent-soft);
  flex-shrink: 0;
}
.history__glyph svg { width: 15px; height: 15px; }
.history__title {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.09em;
  text-transform: uppercase;
  color: var(--fg-muted);
}
.history__range {
  font-size: 10.5px;
  color: var(--fg-faint);
  margin-top: 1px;
}
.history__tools {
  display: flex;
  align-items: center;
  gap: 10px;
}
.streak {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1.15;
  padding: 4px 8px;
  border-radius: 10px;
  background: var(--accent-soft);
  border: 1px solid color-mix(in srgb, var(--accent) 18%, var(--border));
}
.streak__label {
  font-size: 8.5px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: color-mix(in srgb, var(--accent) 55%, var(--fg-muted));
}
.streak__value {
  font-size: 13px;
  font-weight: 700;
  color: var(--accent-strong);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
[data-theme="dark"] .streak__value { color: color-mix(in srgb, var(--accent) 70%, #ffffff); }
.streak--empty {
  background: color-mix(in srgb, var(--fg) 4%, transparent);
  border-color: var(--border);
}
.streak--empty .streak__label,
.streak--empty .streak__value { color: var(--fg-faint); }

.range-toggle {
  display: inline-flex;
  padding: 2px;
  border-radius: 10px;
  background: var(--bg-deep);
  border: 1px solid var(--border);
}
.range-btn {
  border: 0;
  background: transparent;
  color: var(--fg-muted);
  font: inherit;
  font-size: 10.5px;
  font-weight: 700;
  padding: 4px 8px;
  border-radius: 7px;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease, box-shadow 0.15s ease;
}
.range-btn:hover { color: var(--fg); }
.range-btn--active {
  background: var(--bg-elev-strong);
  color: var(--fg);
  box-shadow: var(--shadow-sm);
}

.chart {
  position: relative;
  display: flex;
  align-items: flex-end;
  gap: 5px;
  height: 82px;
  padding-top: 2px;
}
.chart__grid {
  position: absolute;
  inset: 4px 0 16px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  pointer-events: none;
}
.chart__grid span {
  display: block;
  height: 1px;
  background: var(--border);
  opacity: 0.55;
}
.chart__col {
  position: relative;
  z-index: 1;
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 5px;
}
.chart__bar-wrap {
  height: 60px;
  width: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}
.chart__bar {
  width: 100%;
  max-width: 26px;
  border-radius: 6px 6px 3px 3px;
  background: linear-gradient(180deg,
    color-mix(in srgb, var(--accent) 68%, #ffffff) 0%,
    var(--accent) 100%);
  box-shadow: 0 3px 10px var(--accent-glow);
  transition: height 0.25s cubic-bezier(0.32, 0.72, 0, 1);
  min-height: 3px;
}
.chart__bar--zero {
  background: color-mix(in srgb, var(--fg) 10%, transparent);
  box-shadow: none;
}
.chart__label {
  height: 12px;
  font-size: 8.5px;
  font-weight: 500;
  color: var(--fg-faint);
  white-space: nowrap;
  overflow: visible;
}

.breakdown {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 6px;
  margin-top: 9px;
  padding-top: 9px;
  border-top: 1px solid var(--border);
}
.breakdown__item {
  text-align: center;
  padding: 5px 3px;
  border-radius: 9px;
  background: color-mix(in srgb, var(--fg) 3.5%, transparent);
}
.breakdown__item dt {
  font-size: 8.5px;
  font-weight: 700;
  letter-spacing: 0.07em;
  text-transform: uppercase;
  color: var(--fg-faint);
  white-space: nowrap;
}
.breakdown__item dd {
  font-size: 13px;
  font-weight: 650;
  color: var(--fg);
  font-variant-numeric: tabular-nums;
  margin: 1px 0 0;
  white-space: nowrap;
}

.history__empty {
  padding: 14px 8px 12px;
  text-align: center;
  border-radius: 14px;
  border: 1px dashed var(--border-strong);
  background: color-mix(in srgb, var(--fg) 2.5%, transparent);
}
.history__empty-art {
  position: relative;
  width: 64px;
  height: 34px;
  margin: 0 auto 10px;
  overflow: hidden;
  border-radius: 10px;
  background: linear-gradient(160deg, #0b1f3a, #0d5268 60%, #0f766e);
}
.history__empty-sun {
  position: absolute;
  left: 50%;
  bottom: 8px;
  width: 24px;
  height: 24px;
  margin-left: -12px;
  border-radius: 50%;
  background: radial-gradient(circle at 50% 35%, #fff3cf, #ffd88a 55%, #ffb45c);
  opacity: 0.9;
}
.history__empty-line {
  position: absolute;
  left: 10px;
  right: 10px;
  bottom: 8px;
  height: 2px;
  border-radius: 2px;
  background: #ffe3a8;
}
.history__empty-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
}
.history__empty-text {
  font-size: 11.5px;
  color: var(--fg-faint);
  margin-top: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .chart__bar { transition: none; }
}
</style>
