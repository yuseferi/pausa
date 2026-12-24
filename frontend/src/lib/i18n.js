import { createI18n } from 'vue-i18n'
import en from '../locales/en'
import de from '../locales/de'

export const SUPPORTED_LANGUAGES = ['en', 'de']

export const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: 'en',
  fallbackLocale: 'en',
  messages: { en, de },
})

export function normalizeLanguage(lang) {
  return SUPPORTED_LANGUAGES.includes(lang) ? lang : 'en'
}

// resolveLanguage turns the stored preference ("system", "en", "de") and the
// detected OS language into a supported UI language.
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
  }
  return next
}
