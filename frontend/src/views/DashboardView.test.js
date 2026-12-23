import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('../lib/store', async () => {
  const { ref, computed } = await import('vue')
  const pauseReason = ref('manual')
  const autoPauseReason = ref('')
  const isPaused = computed(() => pauseReason.value === 'manual')
  const isAutoPaused = computed(() => pauseReason.value !== '' && pauseReason.value !== 'manual')
  const isAnyPaused = computed(() => isPaused.value || isAutoPaused.value)
  const pauseDetail = computed(() => autoPauseReason.value)
  const pauseReasonText = computed(() => {
    if (isPaused.value) return 'you paused the timer'
    return autoPauseReason.value
  })
  return {
    state: {
      snapshot: {
        phase: 'paused',
        nextKind: 'short',
        nextBreakAt: null,
        shortsCompleted: 0,
        stats: { breaksTaken: 0, breaksSkipped: 0, breaksPostponed: 0, naturalBreaks: 0 },
      },
      config: { schedule: { longEvery: 3 } },
    },
    isPaused,
    isAutoPaused,
    isAnyPaused,
    pauseReason,
    autoPauseReason,
    pauseDetail,
    pauseReasonText,
    statsHistory: ref([]),
    ui: { openPreferences: vi.fn() },
    api: { takeBreakNow: vi.fn(), pauseBreaks: vi.fn(), resumeBreaks: vi.fn(), resetBreaks: vi.fn() },
  }
})

vi.mock('../composables/useCountdown', () => ({
  useCountdown: () => ({ value: 0 }),
  formatHMS: () => '00:00',
}))

vi.mock('../components/StatsRow.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../components/LongBreakProgress.vue', () => ({ default: { template: '<div />' } }))

import DashboardView from './DashboardView.vue'

describe('DashboardView pause reason pill', () => {
  it('shows why the timer is paused', () => {
    const wrapper = mount(DashboardView)
    const pill = wrapper.find('.pause-pill')
    expect(pill.exists()).toBe(true)
    expect(pill.text()).toContain('Paused because')
    expect(pill.text()).toContain('you paused the timer')
    wrapper.unmount()
  })
})
