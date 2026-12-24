import { config } from '@vue/test-utils'
import { i18n } from './src/lib/i18n'

// Every mounted component gets the real i18n instance (English by default).
config.global.plugins = [i18n]

// Vitest setup. jsdom does not implement matchMedia, which the store reads
// when resolving the theme; stub it so importing the store never throws.
if (typeof window !== 'undefined' && !window.matchMedia) {
  window.matchMedia = (query) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener() {},
    removeListener() {},
    addEventListener() {},
    removeEventListener() {},
    dispatchEvent() {
      return false
    },
  })
}
