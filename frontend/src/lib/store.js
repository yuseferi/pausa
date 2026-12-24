// Lightweight reactive store. Wraps Vue's reactive() so any component can
// `import { state } from './store'` and read or react to it. Mutations
// happen through named actions defined here so behavior stays discoverable.

import { reactive, computed, readonly, watch } from 'vue'
import { api } from './api'
import { i18n, resolveLanguage, setLanguage } from './i18n'

const _state = reactive({
  ready: false,
  firstLaunch: false,
  config: null,
  systemLanguage: 'en',
  // What the host platform supports. Defaults to everything so a failed or
  // missing call never hides a setting that actually works; the backend
  // narrows it on Windows/Linux.
  capabilities: {
    nativeOverlays: true,
    systemTray: true,
    dockIcon: true,
    loginItem: true,
    busyDetection: true,
    idleDetection: true,
  },
  snapshot: {
    phase: 'idle',
    nextKind: 'short',
    nextBreakAt: null,
    currentKind: '',
    breakEndsAt: null,
    shortsCompleted: 0,
    shortsUntilLong: 0,
    stats: { breaksTaken: 0, breaksSkipped: 0, breaksPostponed: 0, naturalBreaks: 0 },
    pauseReason: '',
    autoPauseReason: '',
  },
  // Live break info populated from EventBreakStart
  break: {
    durationSeconds: 0,
    secondsLeft: 0,
    tip: { id: 0, text: '', category: '' },
  },
  ui: {
    preferencesOpen: false,
  },
  // Persisted daily break aggregates (oldest → newest) for the history view.
  statsHistory: [],
  notification: null, // {kind: 'short'|'long', secondsUntil} when scheduler:event fires EventNotify
})

export const state = readonly(_state)

export const onBreak     = computed(() => _state.snapshot.phase === 'on_break')
export const isPaused    = computed(() => _state.snapshot.phase === 'paused')
export const isAutoPaused = computed(() => _state.snapshot.phase === 'auto_paused')
export const isAnyPaused  = computed(() => isPaused.value || isAutoPaused.value)
export const pauseReason  = computed(() => _state.snapshot.pauseReason || '')
export const autoPauseReason = computed(() => _state.snapshot.autoPauseReason || '')
export const statsHistory = computed(() => _state.statsHistory || [])
const KNOWN_BUSY_DETAILS = {
  'in a meeting': 'detailInMeeting',
  'media playing': 'detailMedia',
  'in call · media': 'detailMicMedia',
  'away': 'detailAway',
  'busy': 'detailBusy',
}

function localizedBusyDetail(raw) {
  const key = KNOWN_BUSY_DETAILS[raw]
  return key ? i18n.global.t(`pause.${key}`) : raw
}

function localizedAutoReason(raw) {
  const key = KNOWN_BUSY_DETAILS[raw]
  if (raw === 'away') return i18n.global.t('pause.idle')
  return key ? i18n.global.t(`pause.${key}`) : raw
}

// pauseDetail falls back to the typed reason when the platform busy source
// did not supply a free-form label (e.g. "in a meeting").
export const pauseDetail = computed(() => {
  if (autoPauseReason.value) return localizedBusyDetail(autoPauseReason.value)
  switch (pauseReason.value) {
    case 'microphone': return i18n.global.t('pause.detailInMeeting')
    case 'media': return i18n.global.t('pause.detailMedia')
    case 'microphone_media': return i18n.global.t('pause.detailMicMedia')
    case 'idle': return i18n.global.t('pause.detailAway')
    case 'busy': return i18n.global.t('pause.detailBusy')
    default: return ''
  }
})
// pauseReasonText is a short phrase completing "Paused because …".
export const pauseReasonText = computed(() => {
  const tr = i18n.global.t
  if (isPaused.value) return tr('pause.manual')
  switch (pauseReason.value) {
    case 'idle': return tr('pause.idle')
    case 'microphone': return tr('pause.microphone')
    case 'media': return tr('pause.media')
    case 'microphone_media': return tr('pause.microphone_media')
    case 'busy':
      return autoPauseReason.value
        ? tr('pause.busyWithDetail', { detail: localizedAutoReason(autoPauseReason.value) })
        : tr('pause.busy')
    default:
      if (autoPauseReason.value === 'away') return tr('pause.idle')
      if (autoPauseReason.value) return localizedAutoReason(autoPauseReason.value)
      return tr('pause.default')
  }
})
export const locale = computed(() =>
  resolveLanguage(_state.config?.general?.language || 'system', _state.systemLanguage)
)
export const themeMode = computed(() => {
  const t = _state.config?.display?.theme || 'system'
  if (t !== 'system') return t
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
})

export const accent = computed(() => _state.config?.display?.accentColor || '#0ea5e9')

// ---------- Actions ----------

export async function init() {
  if (window.__ruhzeitInited) return
  window.__ruhzeitInited = true

  const [config, snapshot, firstLaunch, capabilities, history, systemLanguage] = await Promise.all([
    api.getConfig(),
    api.getSnapshot(),
    api.isFirstLaunch(),
    api.getCapabilities(),
    api.getStatsHistory(365),
    api.getSystemLanguage ? api.getSystemLanguage() : Promise.resolve(null),
  ])
  if (systemLanguage) _state.systemLanguage = systemLanguage
  if (config) _state.config = config
  if (capabilities) _state.capabilities = { ..._state.capabilities, ...capabilities }
  if (Array.isArray(history)) _state.statsHistory = history
  applyLanguage()
  applySnapshot(snapshot)
  _state.firstLaunch = !!firstLaunch
  _state.ready = true

  api.on('scheduler:event', onSchedulerEvent)
  api.on('scheduler:hydrate', onSchedulerHydrate)
  api.on('config:updated', (cfg) => {
    if (cfg) {
      _state.config = cfg
      applyLanguage()
    }
  })
  api.on('ui:open-preferences', () => { _state.ui.preferencesOpen = true })

  watch(locale, (lang) => setLanguage(lang), { immediate: true })

  // Sync the document theme attribute whenever theme changes.
  watch(themeMode, (mode) => {
    document.documentElement.dataset.theme = mode
  }, { immediate: true })

  watch(accent, (color) => {
    document.documentElement.style.setProperty('--accent', color)
  }, { immediate: true })
}

function onSchedulerHydrate(snap) {
  applySnapshot(snap)
}

// applySnapshot accepts either a bare scheduler snapshot or the enriched
// payload (which adds durationSeconds/tip/breakKind for an in-progress
// break), and folds the break details into state.break.
function applySnapshot(payload) {
  if (!payload) return
  _state.snapshot = payload.snapshot || payload
  if (payload.durationSeconds != null) {
    _state.break.durationSeconds = payload.durationSeconds
    _state.break.secondsLeft = payload.durationSeconds
  }
  if (payload.tip) _state.break.tip = payload.tip
}

function onSchedulerEvent(ev) {
  if (!ev) return
  _state.snapshot = ev.snapshot

  switch (ev.kind) {
    case 'breakStart':
      _state.break.durationSeconds = ev.durationSeconds || 0
      _state.break.secondsLeft = ev.durationSeconds || 0
      _state.break.tip = ev.tip || { id: 0, text: '', category: '' }
      _state.notification = null
      break
    case 'breakTick':
      _state.break.secondsLeft = ev.secondsLeft
      break
    case 'breakEnd':
    case 'skipped':
    case 'natural':
      _state.break.secondsLeft = 0
      break
    case 'notify':
      _state.notification = { kind: ev.breakKind, secondsUntil: ev.secondsUntil }
      break
    case 'paused':
    case 'resumed':
    case 'postponed':
      _state.notification = null
      break
    case 'reset':
      _state.break.secondsLeft = 0
      _state.notification = null
      break
  }

  // A break outcome changes persisted history; refresh it in the background.
  if (ev.kind === 'breakEnd' || ev.kind === 'skipped' || ev.kind === 'postponed' || ev.kind === 'natural') {
    void loadStatsHistory()
  }
}

// loadStatsHistory fetches the persisted daily aggregates. The backend
// flushes any queued stats events before reading, so the result includes the
// break event that triggered this refresh.
export async function loadStatsHistory() {
  const history = await api.getStatsHistory(365)
  if (Array.isArray(history)) _state.statsHistory = history
  return history
}

function applyLanguage() {
  setLanguage(locale.value)
}

export async function saveConfig(cfg) {
  const saved = await api.saveConfig(cfg)
  if (saved) {
    _state.config = saved
    applyLanguage()
  }
  return saved
}

export async function completeWelcome() {
  await api.markFirstLaunchComplete()
  _state.firstLaunch = false
}

export const ui = {
  openPreferences() { _state.ui.preferencesOpen = true },
  closePreferences() { _state.ui.preferencesOpen = false },
}

export { api }
