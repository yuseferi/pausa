<script setup>
defineProps({ stats: { type: Object, required: true } })
</script>

<template>
  <div class="stats">
    <div class="stat stat--taken">
      <span class="stat__icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="8.5" />
          <path d="M8.5 12.2l2.3 2.3 4.8-5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </span>
      <div class="stat__value">{{ stats.breaksTaken }}</div>
      <div class="stat__label">{{ $t('stats.taken') }}</div>
    </div>
    <div class="stat stat--natural">
      <span class="stat__icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M19.5 5.5c-7.8.2-12.6 4.8-12.6 10.8 0 1.2.3 2.1.6 2.7 4.8-.2 11.8-3.3 12-13.5Z" stroke-linejoin="round" />
          <path d="M7.5 18.5c1.8-4.2 4.5-7.2 8-9.5" stroke-linecap="round" />
        </svg>
      </span>
      <div class="stat__value">{{ stats.naturalBreaks }}</div>
      <div class="stat__label">{{ $t('stats.natural') }}</div>
    </div>
    <div class="stat stat--postponed">
      <span class="stat__icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="8.5" />
          <path d="M12 7.5V12l3 1.8" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </span>
      <div class="stat__value">{{ stats.breaksPostponed }}</div>
      <div class="stat__label">{{ $t('stats.postponed') }}</div>
    </div>
    <div class="stat stat--skipped stat--muted">
      <span class="stat__icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M6.5 6.5l11 11M17.5 6.5l-11 11" stroke-linecap="round" />
        </svg>
      </span>
      <div class="stat__value">{{ stats.breaksSkipped }}</div>
      <div class="stat__label">{{ $t('stats.skipped') }}</div>
    </div>
  </div>
</template>

<style scoped>
.stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 9px;
}
.stat {
  position: relative;
  text-align: center;
  padding: 9px 8px 8px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 16px;
  box-shadow: var(--shadow-sm), var(--glass-highlight);
  backdrop-filter: blur(18px) saturate(135%);
  overflow: hidden;
}
.stat::after {
  content: '';
  position: absolute;
  inset: auto 12px 0;
  height: 2px;
  border-radius: 2px 2px 0 0;
  background: currentColor;
  opacity: 0.35;
}
.stat__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 23px;
  height: 23px;
  border-radius: 8px;
  margin-bottom: 3px;
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 12%, transparent);
}
.stat__icon svg { width: 13px; height: 13px; }
.stat__value {
  font-size: 20px;
  font-weight: 650;
  line-height: 1.15;
  font-variant-numeric: tabular-nums;
  color: var(--fg);
  letter-spacing: -0.03em;
}
.stat__label {
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.09em;
  text-transform: uppercase;
  color: var(--fg-faint);
  margin-top: 2px;
}
.stat--taken { color: var(--accent); }
.stat--natural { color: #17a673; }
.stat--natural .stat__icon {
  color: #17a673;
  background: color-mix(in srgb, #17a673 13%, transparent);
}
.stat--postponed { color: var(--sun); }
.stat--postponed .stat__icon {
  color: #d97706;
  background: color-mix(in srgb, var(--sun) 20%, transparent);
}
.stat--skipped { color: var(--fg-faint); }
.stat--skipped .stat__icon {
  color: var(--fg-faint);
  background: color-mix(in srgb, var(--fg) 7%, transparent);
}
.stat--muted .stat__value { color: var(--fg-faint); }
</style>
