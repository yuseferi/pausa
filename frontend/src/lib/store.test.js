import { describe, it, expect, vi, beforeAll } from 'vitest'

// The store reaches the Wails bindings through ./api. Stub the whole module so
// tests never import the generated bindings or touch the runtime.
vi.mock('./api', () => ({
  api: {
    getConfig: vi.fn(),
    getSnapshot: vi.fn(),
    getCapabilities: vi.fn(),
    getStatsHistory: vi.fn(),
    getSystemLanguage: vi.fn(),
    isFirstLaunch: vi.fn(),
    saveConfig: vi.fn(),
    markFirstLaunchComplete: vi.fn(),
    on: vi.fn(() => () => {}),
    off: vi.fn(),
  },
}))

import { api } from './api'
import {
  state, onBreak, ui, init, saveConfig, completeWelcome,
  isAnyPaused, pauseReason, pauseDetail, pauseReasonText,
  statsHistory, loadStatsHistory,
} from './store'

const handlers = {}
api.on.mockImplementation((event, handler) => {
  handlers[event] = handler
  return () => {}
})

const baseSnapshot = {
  phase: 'scheduled',
  nextKind: 'short',
  nextBreakAt: '2026-01-01T00:10:00Z',
  currentKind: '',
  breakEndsAt: null,
  shortsCompleted: 0,
  shortsUntilLong: 0,
  stats: { breaksTaken: 0, breaksSkipped: 0, breaksPostponed: 0, naturalBreaks: 0 },
}

beforeAll(async () => {
  api.getConfig.mockResolvedValue({ display: { theme: 'system', accentColor: '#0ea5e9' } })
  api.getSnapshot.mockResolvedValue(baseSnapshot)
  api.isFirstLaunch.mockResolvedValue(true)
  // A lite (Windows/Linux) platform: the store's all-true defaults must be
  // narrowed by what the backend reports.
  api.getCapabilities.mockResolvedValue({
    nativeOverlays: false,
    systemTray: false,
    dockIcon: false,
    loginItem: false,
    busyDetection: false,
    idleDetection: false,
  })
  api.getStatsHistory.mockResolvedValue([
    { date: '2026-01-01', taken: 2, skipped: 0, postponed: 0, natural: 0, breakSeconds: 40 },
  ])
  api.getSystemLanguage.mockResolvedValue('en')
  await init()
})

describe('store', () => {
  it('hydrates config, snapshot, and first-launch state on init', () => {
    expect(state.ready).toBe(true)
    expect(state.config.display.accentColor).toBe('#0ea5e9')
    expect(state.snapshot.phase).toBe('scheduled')
    expect(state.firstLaunch).toBe(true)
    expect(state.capabilities.nativeOverlays).toBe(false)
    expect(state.capabilities.systemTray).toBe(false)
    expect(state.capabilities.idleDetection).toBe(false)
    expect(handlers['scheduler:event']).toBeTypeOf('function')
    expect(handlers['scheduler:hydrate']).toBeTypeOf('function')
    expect(handlers['config:updated']).toBeTypeOf('function')
    expect(statsHistory.value).toHaveLength(1)
    expect(statsHistory.value[0].taken).toBe(2)
  })

  it('refreshes stats history after a break outcome event', async () => {
    api.getStatsHistory.mockClear()
    api.getStatsHistory.mockResolvedValueOnce([
      { date: '2026-01-01', taken: 3, skipped: 0, postponed: 0, natural: 0, breakSeconds: 60 },
    ])
    handlers['scheduler:event']({
      kind: 'breakEnd',
      snapshot: { ...baseSnapshot, stats: { ...baseSnapshot.stats, breaksTaken: 3 } },
    })
    await Promise.resolve()
    await Promise.resolve()
    expect(api.getStatsHistory).toHaveBeenCalledWith(365)
    expect(statsHistory.value[0].taken).toBe(3)
    // Restore the fixture for later tests.
    api.getStatsHistory.mockResolvedValue([
      { date: '2026-01-01', taken: 2, skipped: 0, postponed: 0, natural: 0, breakSeconds: 40 },
    ])
    await loadStatsHistory()
  })

  it('tracks the break lifecycle from scheduler events', () => {
    handlers['scheduler:event']({
      kind: 'breakStart',
      snapshot: { ...baseSnapshot, phase: 'on_break', currentKind: 'short' },
      breakKind: 'short',
      durationSeconds: 20,
      secondsLeft: 20,
      tip: { id: 1, text: 'Look away', category: 'eyes' },
    })
    expect(onBreak.value).toBe(true)
    expect(state.break.durationSeconds).toBe(20)
    expect(state.break.secondsLeft).toBe(20)
    expect(state.break.tip.text).toBe('Look away')

    handlers['scheduler:event']({
      kind: 'breakTick',
      snapshot: { ...baseSnapshot, phase: 'on_break' },
      secondsLeft: 7,
    })
    expect(state.break.secondsLeft).toBe(7)

    handlers['scheduler:event']({ kind: 'breakEnd', snapshot: baseSnapshot })
    expect(onBreak.value).toBe(false)
    expect(state.break.secondsLeft).toBe(0)
  })

  it('exposes typed pause reasons and readable explanations', () => {
    handlers['scheduler:event']({
      kind: 'autoPaused',
      snapshot: {
        ...baseSnapshot,
        phase: 'auto_paused',
        pauseReason: 'microphone',
        autoPauseReason: 'in a meeting',
      },
    })
    expect(isAnyPaused.value).toBe(true)
    expect(pauseReason.value).toBe('microphone')
    expect(pauseDetail.value).toBe('in a meeting')
    expect(pauseReasonText.value).toBe('your microphone is in use')

    handlers['scheduler:event']({
      kind: 'autoPaused',
      snapshot: { ...baseSnapshot, phase: 'auto_paused', pauseReason: 'media', autoPauseReason: 'media playing' },
    })
    expect(pauseReason.value).toBe('media')
    expect(pauseReasonText.value).toBe('media is playing')

    handlers['scheduler:event']({
      kind: 'autoPaused',
      snapshot: { ...baseSnapshot, phase: 'auto_paused', pauseReason: 'idle', autoPauseReason: 'away' },
    })
    expect(pauseDetail.value).toBe('away')
    expect(pauseReasonText.value).toBe("you've been away from the keyboard")

    // Typed fallback when the platform busy source gives no detail label.
    handlers['scheduler:event']({
      kind: 'autoPaused',
      snapshot: { ...baseSnapshot, phase: 'auto_paused', pauseReason: 'microphone', autoPauseReason: '' },
    })
    expect(pauseDetail.value).toBe('in a meeting')
    expect(pauseReasonText.value).toBe('your microphone is in use')

    handlers['scheduler:event']({
      kind: 'paused',
      snapshot: { ...baseSnapshot, phase: 'paused', pauseReason: 'manual', autoPauseReason: '' },
    })
    expect(isAnyPaused.value).toBe(true)
    expect(pauseReason.value).toBe('manual')
    expect(pauseReasonText.value).toBe('you paused the timer')

    handlers['scheduler:event']({
      kind: 'resumed',
      snapshot: { ...baseSnapshot, pauseReason: '', autoPauseReason: '' },
    })
    expect(isAnyPaused.value).toBe(false)
    expect(pauseReason.value).toBe('')
    expect(pauseReasonText.value).toBe('Ruhzeit detected activity')
  })

  it('opens and closes preferences', () => {
    ui.openPreferences()
    expect(state.ui.preferencesOpen).toBe(true)
    ui.closePreferences()
    expect(state.ui.preferencesOpen).toBe(false)
  })

  it('applies the config returned by the backend on save', async () => {
    api.saveConfig.mockResolvedValue({ display: { theme: 'dark', accentColor: '#ef4444' } })
    await saveConfig({ display: { theme: 'dark' } })
    expect(state.config.display.theme).toBe('dark')
    expect(state.config.display.accentColor).toBe('#ef4444')
  })

  it('clears firstLaunch after the welcome completes', async () => {
    api.markFirstLaunchComplete.mockResolvedValue(undefined)
    await completeWelcome()
    expect(state.firstLaunch).toBe(false)
  })
})
