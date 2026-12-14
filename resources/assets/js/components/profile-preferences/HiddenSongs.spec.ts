import { screen, waitFor } from '@testing-library/vue'
import { beforeAll, describe, expect, it } from 'vite-plus/test'
import { reactive } from 'vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playableStore } from '@/stores/playableStore'
import Component from './HiddenSongs.vue'

describe('hiddenSongs.vue', () => {
  const h = createHarness()

  beforeAll(async () => await import('@/components/playable/playable-list/PlayableList.vue'))

  it('shows a skeleton while the hidden songs load', () => {
    h.mock(playableStore, 'fetchHiddenSongs').mockReturnValue(new Promise(() => {}))
    h.render(Component)

    screen.getByRole('status', { name: 'Loading' })
  })

  it('says so when no songs are hidden', async () => {
    h.mock(playableStore, 'fetchHiddenSongs').mockResolvedValue([])
    h.render(Component)

    await screen.findByText('You haven’t hidden any songs.')
  })

  it('lists the hidden songs and drops the ones that get unhidden', async () => {
    const songs = reactive([
      h.factory('song').make({ hidden: true }),
      h.factory('song').make({ hidden: true }),
      h.factory('song').make({ hidden: true }),
    ])

    h.mock(playableStore, 'fetchHiddenSongs').mockResolvedValue(songs)
    h.render(Component)

    await waitFor(() => expect(screen.getAllByTestId('song-item')).toHaveLength(3))

    songs[0].hidden = false

    await waitFor(() => expect(screen.getAllByTestId('song-item')).toHaveLength(2))
  })
})
