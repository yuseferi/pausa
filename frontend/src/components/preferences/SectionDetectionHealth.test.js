import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('../../lib/api', () => ({
  api: {
    getDetectionHealth: vi.fn(),
    refreshDetection: vi.fn(),
  },
}))

import { api } from '../../lib/api'
import SectionDetectionHealth from './SectionDetectionHealth.vue'

const health = (overrides = {}) => ({
  sampledAt: '2026-01-01T10:00:00Z',
  busy: false,
  reason: '',
  signals: [
    { id: 'microphone', label: 'Microphone', state: 'idle', detail: 'No input device in use' },
    { id: 'now_playing', label: 'Now Playing', state: 'idle', detail: 'Nothing playing' },
    { id: 'browser', label: 'Browser tab', state: 'idle', detail: 'Frontmost app is not a supported browser' },
  ],
  ...overrides,
})

describe('SectionDetectionHealth', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    api.getDetectionHealth.mockReset()
    api.refreshDetection.mockReset()
    api.getDetectionHealth.mockResolvedValue(health())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('lists each signal with its state and detail', async () => {
    api.getDetectionHealth.mockResolvedValue(
      health({
        busy: true,
        reason: 'media playing',
        signals: [
          { id: 'microphone', label: 'Microphone', state: 'idle', detail: 'No input device in use' },
          { id: 'now_playing', label: 'Now Playing', state: 'active', detail: 'Media is playing' },
          { id: 'browser', label: 'Browser tab', state: 'unavailable', detail: 'osascript timed out after 500ms' },
        ],
      })
    )

    const wrapper = mount(SectionDetectionHealth)
    await flushPromises()

    const items = wrapper.findAll('.signal')
    expect(items).toHaveLength(3)
    expect(items[1].text()).toContain('Now Playing')
    expect(items[1].text()).toContain('Active')
    expect(items[2].text()).toContain('Unavailable')
    expect(items[2].text()).toContain('osascript timed out')
    expect(wrapper.text()).toContain('Busy now: media playing')
    expect(wrapper.find('.detection-health__warning').exists()).toBe(true)

    wrapper.unmount()
  })

  it('runs a fresh detection sample when "Test detection" is clicked', async () => {
    api.refreshDetection.mockResolvedValue(
      health({
        busy: true,
        reason: 'in a meeting',
        signals: [
          { id: 'microphone', label: 'Microphone', state: 'active', detail: 'Input device in use' },
        ],
      })
    )

    const wrapper = mount(SectionDetectionHealth)
    await flushPromises()

    const button = wrapper.find('button')
    expect(button.text()).toBe('Test detection')
    await button.trigger('click')
    await flushPromises()

    expect(api.refreshDetection).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('Busy now: in a meeting')
    expect(wrapper.find('.signal').text()).toContain('Active')

    wrapper.unmount()
  })

  it('shows an error when the refresh fails', async () => {
    api.refreshDetection.mockRejectedValue(new Error('boom'))

    const wrapper = mount(SectionDetectionHealth)
    await flushPromises()

    await wrapper.find('button').trigger('click')
    await flushPromises()

    expect(wrapper.find('.detection-health__error').text()).toContain('Detection test failed')
    wrapper.unmount()
  })
})
