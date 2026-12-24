// Register keyboard shortcuts for the duration of a component's lifetime.
// Pass a map of `'KeyCode'` (e.g. 'Escape', 'Space', 'KeyB') to handler.
// Modifier keys can be combined with '+': 'Meta+B', 'Shift+Escape'.

import { onMounted, onUnmounted } from 'vue'

const isTypingTarget = (el) =>
  !!el && (
    el.tagName === 'INPUT' ||
    el.tagName === 'TEXTAREA' ||
    el.tagName === 'SELECT' ||
    el.isContentEditable
  )

const isNativeActivationTarget = (el) =>
  !!el && (
    el.tagName === 'BUTTON' ||
    el.tagName === 'A' ||
    el.getAttribute?.('role') === 'button'
  )

export function useShortcuts(map) {
  const handler = (e) => {
    if (e.defaultPrevented || e.isComposing || e.repeat) return

    // Ignore when typing in form fields.
    if (isTypingTarget(e.target)) return

    // Let Space/Enter activate a focused button or link natively instead of
    // hijacking them as global single-key shortcuts.
    if ((e.code === 'Space' || e.code === 'Enter') && isNativeActivationTarget(e.target)) {
      return
    }

    const parts = []
    if (e.metaKey)  parts.push('Meta')
    if (e.ctrlKey)  parts.push('Ctrl')
    if (e.shiftKey) parts.push('Shift')
    if (e.altKey)   parts.push('Alt')
    const combo = [...parts, e.code].join('+')
    const plainKey = parts.length === 0
    const fn = map[combo] || (plainKey ? map[e.code] : undefined)
    if (typeof fn === 'function') {
      e.preventDefault()
      fn(e)
    }
  }
  onMounted(() => window.addEventListener('keydown', handler))
  onUnmounted(() => window.removeEventListener('keydown', handler))
}
