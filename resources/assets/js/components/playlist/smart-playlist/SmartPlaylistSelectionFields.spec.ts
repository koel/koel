import { describe, expect, it } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './SmartPlaylistSelectionFields.vue'

describe('smartPlaylistSelectionFields', () => {
  const h = createHarness()

  const renderComponent = (limit: SmartPlaylistLimit | null, order: SmartPlaylistOrder | null) =>
    h.render(Component, { props: { limit, order } })

  it('turns on a limit of 25 songs selected at random', async () => {
    const { emitted } = renderComponent(null, null)

    await h.user.click(screen.getByRole('checkbox'))

    expect(emitted()['update:limit'].at(-1)).toEqual([{ value: 25, unit: 'songs' }])
    expect(emitted()['update:order'].at(-1)).toEqual(['random'])
  })

  it('turns the limit and its selection off', async () => {
    const { emitted } = renderComponent({ value: 2, unit: 'hours' }, 'most_played')

    await h.user.click(screen.getByRole('checkbox'))

    expect(emitted()['update:limit'].at(-1)).toEqual([null])
    expect(emitted()['update:order'].at(-1)).toEqual([null])
  })

  it('keeps the limit fields in place but disabled while the limit is off', () => {
    renderComponent(null, null)

    expect(screen.getByRole('spinbutton', { name: 'Limit' }).matches(':disabled')).toBe(true)
    expect(screen.getByRole('combobox', { name: 'Selected by' }).matches(':disabled')).toBe(true)
  })

  it('picks another selection while the limit is on', async () => {
    const { emitted } = renderComponent({ value: 25, unit: 'songs' }, 'random')

    await h.user.selectOptions(screen.getByRole('combobox', { name: 'Selected by' }), 'most_played')

    expect(emitted()['update:order'].at(-1)).toEqual(['most_played'])
  })
})
