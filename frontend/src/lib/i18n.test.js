import { describe, it, expect } from 'vitest'
import { messages } from '../locales'
import { resolveLanguage, normalizeLanguage, SUPPORTED_LANGUAGES } from './i18n'

function flatten(obj, prefix = '') {
  return Object.entries(obj).flatMap(([k, v]) => {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) return flatten(v, key)
    return [key]
  })
}

describe('i18n', () => {
  it('keeps every locale catalog in key parity with English', () => {
    const enKeys = flatten(messages.en).sort()
    expect(objectivesLength()).toBeGreaterThanOrEqual(40)
    for (const code of SUPPORTED_LANGUAGES) {
      const keys = flatten(messages[code]).sort()
      expect(keys, `locale ${code}`).toEqual(enKeys)
    }
  })

  function objectivesLength() {
    return SUPPORTED_LANGUAGES.length
  }

  it('resolves explicit and system language preferences', () => {
    expect(resolveLanguage('de', 'en')).toBe('de')
    expect(resolveLanguage('ja', 'en')).toBe('ja')
    expect(resolveLanguage('en', 'de')).toBe('en')
    expect(resolveLanguage('system', 'de')).toBe('de')
    expect(resolveLanguage('system', 'zh-CN')).toBe('zh-CN')
    expect(resolveLanguage('system', 'fr-CA')).toBe('en')
    expect(resolveLanguage('', 'de')).toBe('de')
    expect(resolveLanguage('bogus', 'de')).toBe('de')
    expect(normalizeLanguage('bogus')).toBe('en')
  })
})
