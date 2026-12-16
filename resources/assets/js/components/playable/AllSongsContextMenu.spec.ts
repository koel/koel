import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { playlistRadioService } from '@/services/playlistRadioService'
import Component from './AllSongsContextMenu.vue'

describe('allSongsContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      playlistRadioService.state.links = {}
      h.mock(playlistRadioService, 'fetchLink').mockResolvedValue(null)
    },
  })

  it('offers a radio of the library', () => {
    h.render(Component)

    expect(playlistRadioService.fetchLink).toHaveBeenCalledWith('library')
  })
})
