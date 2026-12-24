import { describe, it, expect } from 'vitest'
import en from '../locales/en'
import de from '../locales/de'
import { resolveLanguage, normalizeLanguage } from './i18n'

function flatten(obj, prefix = '') {
  return Object.entries(obj).flatMap(([k, v]) => {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) return flatten(v, key)
    return [key]
  })
}

describe('i18n', () => {
  it('keeps English and German catalogs in key parity', () => {
    const enKeys = flatten(en).sort()
    const deKeys = flatten(de).sort()
    expect(deKeys).toEqual(enKeys)
  })

  it('resolves explicit and system language preferences', () => {
    expect(resolveLanguage('de', 'en')).toBe('de')
    expect(resolveLanguage('en', 'de')).toBe('en')
    expect(resolveLanguage('system', 'de')).toBe('de')
    expect(resolveLanguage('system', 'fr')).toBe('en')
    expect(resolveLanguage('', 'de')).toBe('de')
    expect(resolveLanguage('bogus', 'de')).toBe('de')
    expect(normalizeLanguage('bogus')).toBe('en')
  })
})
