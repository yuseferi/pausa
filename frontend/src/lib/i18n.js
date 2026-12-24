import { createI18n } from 'vue-i18n'
import { messages, LANGUAGE_OPTIONS } from '../locales'

export { LANGUAGE_OPTIONS }
export const SUPPORTED_LANGUAGES = LANGUAGE_OPTIONS.map((l) => l.code)
export const RTL_LANGUAGES = ['ar', 'fa', 'ur', 'he']

export function languageName(code) {
  return LANGUAGE_OPTIONS.find((l) => l.code === code)?.name || code
}

export const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: 'en',
  fallbackLocale: 'en',
  messages,
})

export function normalizeLanguage(lang) {
  return SUPPORTED_LANGUAGES.includes(lang) ? lang : 'en'
}

// resolveLanguage turns the stored preference ("system", a language code)
// and the detected OS language into a supported UI language.
export function resolveLanguage(pref, system) {
  if (pref && pref !== 'system' && SUPPORTED_LANGUAGES.includes(pref)) return pref
  if (SUPPORTED_LANGUAGES.includes(system)) return system
  return 'en'
}

export function setLanguage(lang) {
  const next = normalizeLanguage(lang)
  i18n.global.locale.value = next
  if (typeof document !== 'undefined') {
    document.documentElement.lang = next
    document.documentElement.dir = RTL_LANGUAGES.includes(next) ? 'rtl' : 'ltr'
  }
  return next
}
