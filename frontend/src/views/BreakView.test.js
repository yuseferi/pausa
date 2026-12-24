import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { readFileSync } from 'node:fs'

vi.mock('../lib/store', async () => {
  const { reactive } = await import('vue')
  const state = reactive({
    snapshot: { currentKind: 'long' },
    config: { display: { showBreathing: true, showExerciseTips: true } },
    break: {
      durationSeconds: 300,
      secondsLeft: 281,
      tip: { id: 1, category: 'stretch', text: 'Reach for the sky' },
    },
  })
  const api = {
    skipBreak: vi.fn(),
    postponeBreak: vi.fn(),
    snoozeBreak: vi.fn(),
  }
  return { state, api }
})

import BreakView from './BreakView.vue'
import { state, api } from '../lib/store'

function mountBreak() {
  return mount(BreakView, { attachTo: document.body })
}

describe('BreakView accessibility', () => {
  beforeEach(() => {
    state.snapshot.currentKind = 'long'
    state.config.display.showBreathing = true
    state.config.display.showExerciseTips = true
    state.break.durationSeconds = 300
    state.break.secondsLeft = 281
    state.break.tip = { id: 1, category: 'stretch', text: 'Reach for the sky' }
    api.skipBreak.mockClear()
    api.postponeBreak.mockClear()
    api.snoozeBreak.mockClear()
  })
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('exposes a labelled modal dialog and timer', async () => {
    const wrapper = mountBreak()
    await nextTick()
    await nextTick()

    const dialog = wrapper.find('[role="dialog"]')
    expect(dialog.exists()).toBe(true)
    expect(dialog.attributes('aria-modal')).toBe('true')
    expect(dialog.attributes('aria-labelledby')).toBe('break-kind break-heading')
    expect(wrapper.find('#break-kind').text()).toContain('Long break')
    expect(wrapper.find('#break-heading').text()).toBe('Time to recharge')

    const timer = wrapper.find('[role="timer"]')
    expect(timer.exists()).toBe(true)
    expect(timer.attributes('aria-label')).toBe('4:41 remaining')
    expect(wrapper.find('.countdown__inner').attributes('aria-hidden')).toBe('true')
    expect(wrapper.find('.breathe__circle').attributes('aria-label')).toContain('Breathing guide')

    wrapper.unmount()
  })

  it('labels all break actions and supports keyboard/click activation', async () => {
    const wrapper = mountBreak()
    const buttons = wrapper.findAll('.break__actions button')
    expect(buttons).toHaveLength(4)
    expect(buttons.map((b) => b.attributes('aria-label'))).toEqual([
      'Postpone',
      'Postpone +5m',
      'Postpone +15m',
      'Skip',
    ])
    expect(buttons[0].attributes('aria-keyshortcuts')).toBe('P')
    expect(buttons[3].attributes('aria-keyshortcuts')).toBe('Escape Space')
    expect(wrapper.findAll('kbd').every((k) => k.attributes('aria-hidden') === 'true')).toBe(true)

    await buttons[0].trigger('click')
    await buttons[1].trigger('click')
    await buttons[2].trigger('click')
    await buttons[3].trigger('click')
    expect(api.postponeBreak).toHaveBeenCalledTimes(1)
    expect(api.snoozeBreak).toHaveBeenNthCalledWith(1, 5)
    expect(api.snoozeBreak).toHaveBeenNthCalledWith(2, 15)
    expect(api.skipBreak).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('handles keyboard shortcuts without hijacking modifier keys or button activation', async () => {
    const wrapper = mountBreak()
    await nextTick()

    window.dispatchEvent(new KeyboardEvent('keydown', { code: 'KeyP', bubbles: true, cancelable: true }))
    expect(api.postponeBreak).toHaveBeenCalledTimes(1)

    window.dispatchEvent(new KeyboardEvent('keydown', { code: 'KeyP', metaKey: true, bubbles: true, cancelable: true }))
    expect(api.postponeBreak).toHaveBeenCalledTimes(1)

    window.dispatchEvent(new KeyboardEvent('keydown', { code: 'Escape', bubbles: true, cancelable: true }))
    expect(api.skipBreak).toHaveBeenCalledTimes(1)

    const skip = wrapper.findAll('.break__actions button')[3]
    const space = new KeyboardEvent('keydown', { code: 'Space', key: ' ', bubbles: true, cancelable: true })
    skip.element.dispatchEvent(space)
    expect(space.defaultPrevented).toBe(false)
    expect(api.skipBreak).toHaveBeenCalledTimes(1)

    window.dispatchEvent(new KeyboardEvent('keydown', { code: 'Space', key: ' ', bubbles: true, cancelable: true }))
    expect(api.skipBreak).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('moves focus into the dialog, traps Tab, and restores focus on close', async () => {
    const trigger = document.createElement('button')
    trigger.textContent = 'Open'
    document.body.appendChild(trigger)
    trigger.focus()
    expect(document.activeElement).toBe(trigger)

    const wrapper = mountBreak()
    await nextTick()
    await nextTick()
    const dialog = wrapper.find('[role="dialog"]').element
    expect(document.activeElement).toBe(dialog)

    const buttons = wrapper.findAll('.break__actions button')
    const first = buttons[0].element
    const last = buttons[3].element

    last.focus()
    const forward = new KeyboardEvent('keydown', { key: 'Tab', code: 'Tab', bubbles: true, cancelable: true })
    last.dispatchEvent(forward)
    expect(forward.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(first)

    const backward = new KeyboardEvent('keydown', { key: 'Tab', code: 'Tab', shiftKey: true, bubbles: true, cancelable: true })
    first.dispatchEvent(backward)
    expect(backward.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(last)

    dialog.focus()
    const backwardFromDialog = new KeyboardEvent('keydown', { key: 'Tab', code: 'Tab', shiftKey: true, bubbles: true, cancelable: true })
    dialog.dispatchEvent(backwardFromDialog)
    expect(document.activeElement).toBe(last)

    wrapper.unmount()
    expect(document.activeElement).toBe(trigger)
    trigger.remove()
  })

  it('keeps reduced-motion rules for the break animations', () => {
    const source = readFileSync('src/views/BreakView.vue', 'utf8')
    expect(source).toContain('@media (prefers-reduced-motion: reduce)')
    expect(source).toContain('animation: none !important')
  })
})
