<script setup>
// Preferences diagnostics for busy detection. Shows each signal's latest
// reading and lets the user force a fresh sample ("Test detection").
// Rendered only when the platform advertises BusyDetection.

import { computed, onMounted, onUnmounted, ref } from 'vue'
import { api } from '../../lib/api'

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
  return d.toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
})

function stateLabel(state) {
  switch (state) {
    case 'active':
      return 'Active'
    case 'unavailable':
      return 'Unavailable'
    default:
      return 'Idle'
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
      error.value = 'Detection test did not return a result.'
    }
  } catch {
    error.value = 'Detection test failed.'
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
        <div class="detection-health__title">Signal status</div>
        <div class="detection-health__meta">
          <template v-if="health?.busy">
            Busy now: {{ health.reason || 'activity detected' }}
          </template>
          <template v-else>No busy signals active</template>
          <span v-if="sampledLabel"> · sampled {{ sampledLabel }}</span>
        </div>
      </div>
      <button
        type="button"
        class="btn btn--soft btn--sm"
        :disabled="loading"
        @click="refresh"
      >
        {{ loading ? 'Testing…' : 'Test detection' }}
      </button>
    </div>

    <p v-if="hasUnavailable" class="detection-health__warning" role="status">
      Some sources are unavailable. Ruhzeit keeps using the remaining signals.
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
          <span class="signal__label">{{ signal.label }}</span>
          <span class="signal__detail">{{ signal.detail }}</span>
        </span>
        <span class="signal__state" :class="`signal__state--${signal.state}`">
          {{ stateLabel(signal.state) }}
        </span>
      </li>
    </ul>
    <p v-else-if="!error" class="detection-health__meta">
      Waiting for a detection sample…
    </p>
  </div>
</template>

<style scoped>
.detection-health {
  padding: 12px 14px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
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
  gap: 8px;
}
.signal {
  display: flex;
  align-items: center;
  gap: 10px;
}
.signal__dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--fg-faint);
}
.signal__dot--active { background: var(--accent); }
.signal__dot--unavailable { background: var(--danger); }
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
.signal__state--active { color: var(--accent); }
.signal__state--unavailable { color: var(--danger); }
</style>
