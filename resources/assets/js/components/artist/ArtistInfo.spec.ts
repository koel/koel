import type { Mock } from 'vite-plus/test'
import { describe, expect, it, vi } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { commonStore } from '@/stores/commonStore'
import { encyclopediaService } from '@/services/encyclopediaService'
import { useContextMenu } from '@/composables/useContextMenu'
import { assertOpenContextMenu } from '@/__tests__/assertions'
import ArtistContextMenu from './ArtistContextMenu.vue'
import Component from './ArtistInfo.vue'

vi.mock('@/composables/useContextMenu')

describe('artistInfo.vue', () => {
  const h = createHarness()

  const renderComponent = async (mode: EncyclopediaDisplayMode = 'aside', info?: ArtistInfo) => {
    commonStore.state.uses_last_fm = true
    info = info ?? h.factory('artist-info').make()
    const artist = h.factory('artist').make({ name: 'Led Zeppelin' })

    const fetchMock = h.mock(encyclopediaService, 'fetchForArtist').mockResolvedValue(info)

    const rendered = h.render(Component, {
      props: {
        artist,
        mode,
      },
      global: {
        stubs: {
          ArtistThumbnail: h.stub('thumbnail'),
        },
      },
    })

    await h.tick(1)
    expect(fetchMock).toHaveBeenCalledWith(artist)

    return {
      ...rendered,
      artist,
    }
  }

  it.each<[EncyclopediaDisplayMode]>([['aside'], ['full']])('renders in %s mode', async mode => {
    await renderComponent(mode)

    if (mode === 'aside') {
      screen.getByTestId('thumbnail')
    } else {
      expect(screen.queryByTestId('thumbnail')).toBeNull()
    }

    expect(screen.getByTestId('artist-info').classList.contains(mode)).toBe(true)
  })

  it('reports that there is no information to show', async () => {
    const { emitted } = await renderComponent('full', h.factory('artist-info').make({ bio: { summary: '', full: '' } }))

    expect(emitted().empty).toHaveLength(1)
  })

  it('does not report information that has text', async () => {
    const { emitted } = await renderComponent('full')

    expect(emitted().empty).toBeUndefined()
  })

  it('requests the artist context menu from the thumbnail', async () => {
    const { openContextMenu } = useContextMenu()
    const { artist } = await renderComponent()
    await h.trigger(screen.getByTestId('thumbnail'), 'contextMenu')

    await assertOpenContextMenu(openContextMenu as Mock, ArtistContextMenu, { artist })
  })
})
