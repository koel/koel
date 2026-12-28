import { describe, expect, it } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playlistStore } from '@/stores/playlistStore'
import { tagStore } from '@/stores/tagStore'
import Component from './SmartPlaylistRuleInput.vue'

describe('smartPlaylistRuleInput', () => {
  const h = createHarness()

  const renderComponent = (type: SmartPlaylistModel['type'], value?: any) => {
    return h.render(Component, {
      props: {
        type,
        modelValue: value,
      },
    })
  }

  it('renders a text input', () => {
    renderComponent('text', 'foo')
    expect(screen.getByDisplayValue('foo').getAttribute('type')).toBe('text')
  })

  it('starts a rating at zero stars', () => {
    const { emitted } = renderComponent('rating', '')

    expect(emitted()['update:modelValue'][0]).toEqual([0])
    screen.getByRole('radiogroup')
  })

  it('resets a rating to zero stars when its value is cleared', async () => {
    const { emitted, rerender } = renderComponent('rating', 3)

    await rerender({ type: 'rating', modelValue: '' })

    expect(emitted()['update:modelValue']).toEqual([[0]])
  })

  it('starts a favorite rule at yes', () => {
    const { emitted } = renderComponent('boolean', '')

    expect(emitted()['update:modelValue'][0]).toEqual([true])
  })

  it('offers only standard playlists and starts at the first one', () => {
    const [standard, otherStandard] = h.factory('playlist').make(2)
    const smart = h.factory('playlist').make({ is_smart: true })
    playlistStore.state.playlists = [standard, smart, otherStandard]

    const { emitted } = renderComponent('playlist', '')

    expect(emitted()['update:modelValue'][0]).toEqual([standard.id])
    expect(screen.getAllByRole('option').map(option => option.getAttribute('value'))).toEqual([
      standard.id,
      otherStandard.id,
    ])
  })

  it('offers the tags and starts at the first one', () => {
    const tags = h.factory('tag').make(2)
    tagStore.state.tags = tags

    const { emitted } = renderComponent('tag', '')

    expect(emitted()['update:modelValue'][0]).toEqual([tags[0].id])
    expect(screen.getAllByRole('option').map(option => option.getAttribute('value'))).toEqual(tags.map(tag => tag.id))
  })
})
