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
      <div>
        <div class="history__title">{{ $t('history.title') }}</div>
        <div class="history__range">{{ rangeCaption }}</div>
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
        <div class="breakdown__item">
          <dt>{{ $t('history.breakTime') }}</dt>
          <dd>{{ formatBreakDuration(summary.breakSeconds) }}</dd>
        </div>
      </dl>
    </template>
  </section>
</template>

<style scoped>
.history {
  padding: 14px 16px;
  margin-top: 0;
}
.history__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}
.history__title {
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--fg-muted);
}
.history__range {
  font-size: 11px;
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
  line-height: 1.2;
}
.streak__label {
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--fg-faint);
}
.streak__value {
  font-size: 14px;
  font-weight: 700;
  color: var(--accent);
  font-variant-numeric: tabular-nums;
}
.streak--empty .streak__value { color: var(--fg-faint); }

.range-toggle {
  display: inline-flex;
  padding: 2px;
  border-radius: 8px;
  background: var(--bg-deep);
  border: 1px solid var(--border);
}
.range-btn {
  border: 0;
  background: transparent;
  color: var(--fg-muted);
  font: inherit;
  font-size: 11px;
  font-weight: 600;
  padding: 3px 8px;
  border-radius: 6px;
  cursor: pointer;
}
.range-btn--active {
  background: var(--bg-elev);
  color: var(--fg);
  box-shadow: var(--shadow-sm);
}

.chart {
  display: flex;
  align-items: flex-end;
  gap: 4px;
  height: 84px;
}
.chart__col {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}
.chart__bar-wrap {
  height: 64px;
  width: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}
.chart__bar {
  width: 100%;
  max-width: 28px;
  border-radius: 4px 4px 2px 2px;
  background: var(--accent);
  transition: height 0.2s ease;
}
.chart__bar--zero {
  background: var(--bg-deep);
  border: 1px solid var(--border);
}
.chart__label {
  height: 12px;
  font-size: 9px;
  color: var(--fg-faint);
  white-space: nowrap;
  overflow: visible;
}

.breakdown {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 6px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}
.breakdown__item {
  text-align: center;
}
.breakdown__item dt {
  font-size: 9px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--fg-faint);
}
.breakdown__item dd {
  font-size: 15px;
  font-weight: 600;
  color: var(--fg);
  font-variant-numeric: tabular-nums;
  margin: 1px 0 0;
}

.history__empty {
  padding: 14px 8px 10px;
  text-align: center;
}
.history__empty-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
}
.history__empty-text {
  font-size: 12px;
  color: var(--fg-faint);
  margin-top: 2px;
}

@media (prefers-reduced-motion: reduce) {
  .chart__bar { transition: none; }
}
</style>
