import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import StatsHistory from './StatsHistory.vue'

const day = (date, overrides = {}) => ({
  date,
  taken: 0,
  skipped: 0,
  postponed: 0,
  natural: 0,
  breakSeconds: 0,
  ...overrides,
})

function buildHistory(days) {
  const out = []
  const start = new Date(2026, 0, 1)
  for (let i = 0; i < days; i++) {
    const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i)
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
    out.push(day(date))
  }
  return out
}

describe('StatsHistory', () => {
  it('shows a friendly empty state when nothing is logged', () => {
    const wrapper = mount(StatsHistory, { props: { history: buildHistory(7) } })
    expect(wrapper.find('.history__empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('No breaks logged yet')
    expect(wrapper.find('.chart').exists()).toBe(false)
    expect(wrapper.find('.breakdown').exists()).toBe(false)
  })

  it('renders streak, 7-day chart and breakdown for the default range', () => {
    const history = buildHistory(7)
    history[4] = day(history[4].date, { taken: 2, skipped: 1, breakSeconds: 40 })
    history[5] = day(history[5].date, { natural: 1, breakSeconds: 120 })
    history[6] = day(history[6].date, { taken: 1, postponed: 1, breakSeconds: 20 })

    const wrapper = mount(StatsHistory, { props: { history } })
    expect(wrapper.find('.history__empty').exists()).toBe(false)
    expect(wrapper.find('.streak__value').text()).toBe('3 days')
    expect(wrapper.findAll('.chart__col')).toHaveLength(7)

    const values = wrapper.findAll('.breakdown__item dd').map((n) => n.text())
    expect(values).toEqual(['3', '1', '1', '1', '3m'])
  })

  it('switches to a 30-day range and recomputes the breakdown', async () => {
    const history = buildHistory(30)
    history[0] = day(history[0].date, { taken: 5, skipped: 2, breakSeconds: 600 })
    history[29] = day(history[29].date, { taken: 1, breakSeconds: 20 })

    const wrapper = mount(StatsHistory, { props: { history } })
    expect(wrapper.findAll('.chart__col')).toHaveLength(7)
    expect(wrapper.findAll('.breakdown__item dd').map((n) => n.text())).toEqual(['1', '0', '0', '0', '20s'])

    const buttons = wrapper.findAll('.range-btn')
    expect(buttons[1].attributes('aria-pressed')).toBe('false')
    await buttons[1].trigger('click')
    await nextTick()

    expect(buttons[1].attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('.chart__col')).toHaveLength(30)
    expect(wrapper.findAll('.breakdown__item dd').map((n) => n.text())).toEqual(['6', '0', '2', '0', '10m 20s'])
  })
})
