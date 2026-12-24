<script setup>
// Preferences diagnostics for busy detection. Shows each signal's latest
// reading and lets the user force a fresh sample ("Test detection").
// Rendered only when the platform advertises BusyDetection.

import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../../lib/api'

const { t, locale } = useI18n()
const health = ref(null)
const loading = ref(false)
const error = ref('')
let pollTimer = null

const signals = computed(() => health.value?.signals || [])
const hasUnavailable = computed(() =>
  signals.value.some((s) => s.state === 'unavailable')
)

const sampledLabel = computed(() => {
  const raw = health.value?.sampledAt
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 2000) return ''
  return d.toLocaleTimeString(locale.value, {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
})

const SIGNAL_LABEL_KEYS = {
  microphone: 'prefs.detection.signalMicrophone',
  now_playing: 'prefs.detection.signalNowPlaying',
  browser: 'prefs.detection.signalBrowser',
}

const SIGNAL_DETAIL_KEYS = {
  'No input device in use': 'prefs.detection.detailMicIdle',
  'Input device in use (call, meeting, or dictation)': 'prefs.detection.detailMicActive',
  'Nothing playing': 'prefs.detection.detailNpIdle',
  'Media is playing': 'prefs.detection.detailNpActive',
  'MediaRemote unavailable or timed out': 'prefs.detection.detailNpUnavailable',
  'Frontmost app is not a supported browser': 'prefs.detection.detailNotBrowser',
}

function translateSignalLabel(signal) {
  const key = SIGNAL_LABEL_KEYS[signal.id]
  return key ? t(key) : signal.label
}

function translateSignalDetail(signal) {
  const key = SIGNAL_DETAIL_KEYS[signal.detail]
  if (key) return t(key)
  // Backend detail may include a browser name or an error message; keep it
  // as-is rather than trying to translate dynamic fragments.
  return signal.detail
}

function stateLabel(state) {
  switch (state) {
    case 'active':
      return t('prefs.detection.stateActive')
    case 'unavailable':
      return t('prefs.detection.stateUnavailable')
    default:
      return t('prefs.detection.stateIdle')
  }
}

async function load() {
  const res = await api.getDetectionHealth()
  if (res) {
    health.value = res
    error.value = ''
  }
}

async function refresh() {
  loading.value = true
  error.value = ''
  try {
    const res = await api.refreshDetection()
    if (res) {
      health.value = res
    } else {
      error.value = t('prefs.detection.noResult')
    }
  } catch {
    error.value = t('prefs.detection.error')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  // The backend samples every 2s; refresh the panel while preferences stay
  // open so the status is live.
  pollTimer = setInterval(load, 2500)
})
onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<template>
  <div class="detection-health">
    <div class="detection-health__head">
      <div>
        <div class="detection-health__title">{{ t('prefs.detection.title') }}</div>
        <div class="detection-health__meta">
          <template v-if="health?.busy">
            {{ t('prefs.detection.busyNow', { detail: health.reason || t('pause.busyActivity') }) }}
          </template>
          <template v-else>{{ t('prefs.detection.noBusy') }}</template>
          <span v-if="sampledLabel">{{ t('prefs.detection.sampled', { time: sampledLabel }) }}</span>
        </div>
      </div>
      <button
        type="button"
        class="btn btn--soft btn--sm"
        :disabled="loading"
        @click="refresh"
      >
        {{ loading ? t('prefs.detection.testing') : t('prefs.detection.test') }}
      </button>
    </div>

    <p v-if="hasUnavailable" class="detection-health__warning" role="status">
      {{ t('prefs.detection.warning') }}
    </p>
    <p v-if="error" class="detection-health__error" role="alert">{{ error }}</p>

    <ul v-if="signals.length" class="signal-list">
      <li v-for="(signal, i) in signals" :key="signal.id || i" class="signal">
        <span
          class="signal__dot"
          :class="`signal__dot--${signal.state}`"
          aria-hidden="true"
        />
        <span class="signal__body">
          <span class="signal__label">{{ translateSignalLabel(signal) }}</span>
          <span class="signal__detail">{{ translateSignalDetail(signal) }}</span>
        </span>
        <span class="signal__state" :class="`signal__state--${signal.state}`">
          {{ stateLabel(signal.state) }}
        </span>
      </li>
    </ul>
    <p v-else-if="!error" class="detection-health__meta">
      {{ t('prefs.detection.waiting') }}
    </p>
  </div>
</template>

<style scoped>
.detection-health {
  padding: 13px 14px;
  background: color-mix(in srgb, var(--bg-elev-strong) 72%, transparent);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: var(--shadow-sm);
}
.detection-health__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}
.detection-health__title {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
}
.detection-health__meta {
  font-size: 11.5px;
  color: var(--fg-faint);
  margin-top: 1px;
}
.detection-health__warning {
  font-size: 12px;
  color: color-mix(in srgb, var(--warning) 75%, var(--fg));
  background: color-mix(in srgb, var(--warning) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--warning) 28%, var(--border));
  border-radius: 8px;
  padding: 7px 10px;
  margin-bottom: 8px;
}
.detection-health__error {
  font-size: 12px;
  color: var(--danger);
  margin-bottom: 8px;
}
.signal-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.signal {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 9px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--fg) 3%, transparent);
}
.signal__dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--fg-faint);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--fg) 7%, transparent);
}
.signal__dot--active {
  background: var(--success);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--success) 16%, transparent);
}
.signal__dot--unavailable {
  background: var(--danger);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--danger) 16%, transparent);
}
.signal__body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.signal__label {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--fg);
}
.signal__detail {
  font-size: 11.5px;
  color: var(--fg-faint);
  overflow-wrap: anywhere;
}
.signal__state {
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--fg-faint);
  white-space: nowrap;
}
.signal__state--active { color: var(--success); }
.signal__state--unavailable { color: var(--danger); }
</style>
