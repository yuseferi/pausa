// Typed wrapper around the Wails-bound Go App. We import the generated
// bindings directly so we never have to wait for `window.go.*` to populate;
// each binding is a function that resolves once the runtime is ready.

import {
  CheckForUpdates,
  EndBreak,
  GetCapabilities,
  GetConfig,
  GetDetectionHealth,
  GetSnapshot,
  GetStatsHistory,
  GetSystemLanguage,
  GetTips,
  GetVersion,
  IsFirstLaunch,
  MarkFirstLaunchComplete,
  PauseBreaks,
  PostponeBreak,
  QuitApp,
  RefreshDetection,
  ResetBreaks,
  ResumeBreaks,
  SaveConfig,
  ShowMainWindow,
  SkipBreak,
  SnoozeBreak,
  TakeBreakNow,
} from '../../bindings/ruhzeit/internal/breakapp/app.js'
import { Events } from '@wailsio/runtime'

// Wrap each binding so it logs (rather than throws) on failure. UI code
// can `await` without try/catch when it doesn't care about the error.
const safe = (name, fn) => async (...args) => {
  try {
    return await fn(...args)
  } catch (err) {
    console.error(`api.${name} failed:`, err)
    return undefined
  }
}

// We keep our own registry per event so each api.on call gets a unique
// registration token and a disposer removes only its own registration — even
// when the same handler is registered twice, or after api.off() and a later
// re-registration. One runtime listener is registered per event while needed.
const listeners = new Map() // event -> Set<registration>
const subscribed = new Map() // event -> runtime unsubscribe function

function dispatch(event, data) {
  const set = listeners.get(event)
  if (!set) return
  for (const reg of [...set]) {
    try {
      reg.handler(data)
    } catch (err) {
      console.error(`api.on(${event}) handler failed:`, err)
    }
  }
}

export const api = {
  // Read
  getConfig:        safe('getConfig', GetConfig),
  getCapabilities:  safe('getCapabilities', GetCapabilities),
  getDetectionHealth: safe('getDetectionHealth', GetDetectionHealth),
  getSnapshot:      safe('getSnapshot', GetSnapshot),
  getStatsHistory:  safe('getStatsHistory', GetStatsHistory),
  getSystemLanguage: safe('getSystemLanguage', GetSystemLanguage),
  getTips:          safe('getTips', GetTips),
  isFirstLaunch:    safe('isFirstLaunch', IsFirstLaunch),
  getVersion:       safe('getVersion', GetVersion),
  checkForUpdates:  safe('checkForUpdates', CheckForUpdates),

  // Write
  saveConfig:               safe('saveConfig', SaveConfig),
  markFirstLaunchComplete:  safe('markFirstLaunchComplete', MarkFirstLaunchComplete),

  // Commands
  takeBreakNow:    safe('takeBreakNow', TakeBreakNow),
  endBreak:        safe('endBreak', EndBreak),
  skipBreak:       safe('skipBreak', SkipBreak),
  postponeBreak:   safe('postponeBreak', PostponeBreak),
  snoozeBreak:     safe('snoozeBreak', SnoozeBreak),
  pauseBreaks:     safe('pauseBreaks', PauseBreaks),
  resumeBreaks:    safe('resumeBreaks', ResumeBreaks),
  resetBreaks:     safe('resetBreaks', ResetBreaks),
  refreshDetection: safe('refreshDetection', RefreshDetection),
  showMainWindow:  safe('showMainWindow', ShowMainWindow),
  quitApp:         safe('quitApp', QuitApp),

  // Events
  on(event, handler) {
    let set = listeners.get(event)
    if (!set) {
      set = new Set()
      listeners.set(event, set)
    }
    // A unique token per api.on call, so the disposer can only ever remove
    // its own registration.
    const reg = { handler }
    set.add(reg)
    if (!subscribed.has(event)) {
      const off = Events.On(event, (ev) => dispatch(event, ev?.data))
      subscribed.set(event, off)
    }
    return () => {
      const s = listeners.get(event)
      if (!s || !s.delete(reg)) return
      if (s.size === 0) {
        listeners.delete(event)
        const off = subscribed.get(event)
        if (off) off()
        subscribed.delete(event)
      }
    }
  },
  off(event) {
    listeners.delete(event)
    const off = subscribed.get(event)
    if (off) off()
    subscribed.delete(event)
  },
}
