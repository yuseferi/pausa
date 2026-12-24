import { describe, it, expect, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { useShortcuts } from './useShortcuts'

const Fixture = ({ shortcuts }) => defineComponent({
  setup() {
    useShortcuts(shortcuts)
    return () => h('div', [
      h('input', { 'data-testid': 'input' }),
      h('button', { 'data-testid': 'button' }, 'Action'),
    ])
  },
})

function mountShortcuts(shortcuts) {
  return mount(Fixture({ shortcuts }), { attachTo: document.body })
}

function keydown(target, init = {}) {
  const event = new KeyboardEvent('keydown', {
    bubbles: true,
    cancelable: true,
    ...init,
  })
  target.dispatchEvent(event)
  return event
}

describe('useShortcuts', () => {
  it('fires a plain shortcut and prevents the browser default', () => {
    const handler = vi.fn()
    const wrapper = mountShortcuts({ KeyP: handler })
    const event = keydown(window, { code: 'KeyP' })
    expect(handler).toHaveBeenCalledTimes(1)
    expect(event.defaultPrevented).toBe(true)
    wrapper.unmount()
  })

  it('does not turn modifier combos into plain-key shortcuts', () => {
    const plain = vi.fn()
    const combo = vi.fn()
    const wrapper = mountShortcuts({ KeyP: plain, 'Meta+KeyP': combo })
    keydown(window, { code: 'KeyP', metaKey: true })
    expect(combo).toHaveBeenCalledTimes(1)
    expect(plain).not.toHaveBeenCalled()

    keydown(window, { code: 'KeyP', metaKey: true, shiftKey: true })
    expect(plain).not.toHaveBeenCalled()
    expect(combo).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('ignores shortcuts while typing in form fields', () => {
    const handler = vi.fn()
    const wrapper = mountShortcuts({ KeyP: handler })
    const event = keydown(wrapper.find('input').element, { code: 'KeyP' })
    expect(handler).not.toHaveBeenCalled()
    expect(event.defaultPrevented).toBe(false)
    wrapper.unmount()
  })

  it('lets Space and Enter activate a focused button natively', () => {
    const handler = vi.fn()
    const wrapper = mountShortcuts({ Space: handler, Enter: handler })
    const button = wrapper.find('button').element
    const space = keydown(button, { code: 'Space', key: ' ' })
    const enter = keydown(button, { code: 'Enter', key: 'Enter' })
    expect(handler).not.toHaveBeenCalled()
    expect(space.defaultPrevented).toBe(false)
    expect(enter.defaultPrevented).toBe(false)

    keydown(window, { code: 'Space', key: ' ' })
    expect(handler).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('ignores key repeats', () => {
    const handler = vi.fn()
    const wrapper = mountShortcuts({ KeyP: handler })
    keydown(window, { code: 'KeyP', repeat: true })
    expect(handler).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
