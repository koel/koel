import { describe, expect, it } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './SmartPlaylistSelectionFields.vue'

describe('smartPlaylistSelectionFields', () => {
  const h = createHarness()

  const renderComponent = (limit: SmartPlaylistLimit | null, order: SmartPlaylistOrder | null) =>
    h.render(Component, { props: { limit, order } })

  it('turns on a limit of 25 songs', async () => {
    const { emitted } = renderComponent(null, null)

    await h.user.click(screen.getByRole('checkbox'))

    expect(emitted()['update:limit'][0]).toEqual([{ value: 25, unit: 'songs' }])
  })

  it('turns the limit off', async () => {
    const { emitted } = renderComponent({ value: 2, unit: 'hours' }, 'random')

    await h.user.click(screen.getByRole('checkbox'))

    expect(emitted()['update:limit'][0]).toEqual([null])
  })

  it('selects by title until another order is picked', async () => {
    const { emitted } = renderComponent(null, null)

    const select = screen.getByRole('combobox', { name: 'Selected by' }) as HTMLSelectElement
    expect(select.value).toBe('title')

    await h.user.selectOptions(select, 'most_played')

    expect(emitted()['update:order'][0]).toEqual(['most_played'])
  })
})
