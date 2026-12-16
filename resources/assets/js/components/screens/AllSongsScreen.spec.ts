import { screen, waitFor } from '@testing-library/vue'
import type { Mock } from 'vite-plus/test'
import { describe, expect, it, vi } from 'vite-plus/test'
import { defineComponent, nextTick } from 'vue'
import { SelectedPlayablesKey } from '@/config/symbols'
import { requireInjection } from '@/utils/helpers'
import { createHarness } from '@/__tests__/TestHarness'
import { assertOpenContextMenu } from '@/__tests__/assertions'
import { useContextMenu } from '@/composables/useContextMenu'
import Router from '@/router'
import { commonStore } from '@/stores/commonStore'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { playbackService } from '@/services/QueuePlaybackService'
import { playlistRadioService } from '@/services/playlistRadioService'
import { eventBus } from '@/utils/eventBus'
import AllSongsContextMenu from '@/components/playable/AllSongsContextMenu.vue'
import Component from './AllSongsScreen.vue'

vi.mock('@/composables/useContextMenu')

describe('allSongsScreen.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      commonStore.state.song_count = 420
      commonStore.state.song_length = 123_456
      playableStore.state.playables = h.factory('song').make(20)
      playlistRadioService.state.links = {}
      h.mock(playlistRadioService, 'fetchLink').mockResolvedValue(null)
      h.actingAsUser()
    },
  })

  const renderComponent = async () => {
    const fetchMock = h.mock(playableStore, 'paginateSongs').mockResolvedValue('next-cursor-token')

    h.router.$currentRoute.value = {
      screen: 'Songs',
      path: '/songs',
    }

    const rendered = h.render(Component, {
      global: {
        stubs: {
          SongList: h.stub('song-list'),
        },
      },
    })

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith({
        sort: 'title',
        order: 'asc',
        cursor: '',
      }),
    )

    return [rendered, fetchMock] as const
  }

  it('shuffles', async () => {
    h.createAudioPlayer()

    const queueMock = h.mock(queueStore, 'fetchRandom')
    const playMock = h.mock(playbackService, 'playFirstInQueue')
    const goMock = h.mock(Router, 'go')
    await renderComponent()

    await h.user.click(screen.getByRole('button', { name: 'Shuffle All' }))

    await waitFor(() => {
      expect(queueMock).toHaveBeenCalled()
      expect(playMock).toHaveBeenCalled()
      expect(goMock).toHaveBeenCalledWith('/#/queue')
    })
  })

  it('keeps a new sort made while a page is loading', async () => {
    const staleSongs = h.factory('song').make(5)
    const sortedSongs = h.factory('song').make(5)
    let resolveStalePage: (cursor: string) => void = () => {}

    const paginateMock = h
      .mock(playableStore, 'paginateSongs')
      .mockImplementationOnce(
        () =>
          new Promise<string>(resolve => {
            resolveStalePage = cursor => {
              playableStore.state.playables.push(...staleSongs)
              resolve(cursor)
            }
          }),
      )
      .mockImplementationOnce(async () => {
        playableStore.state.playables.push(...sortedSongs)
        return null
      })

    h.router.$currentRoute.value = {
      screen: 'Songs',
      path: '/songs',
    }

    h.render(Component, {
      global: {
        stubs: {
          SongList: defineComponent({
            emits: ['sort'],
            template: `<button data-testid="song-list" @click="$emit('sort', 'artist_name', 'desc')" />`,
          }),
        },
      },
    })

    await h.user.click(screen.getByTestId('song-list'))
    resolveStalePage('stale-cursor')

    await waitFor(() => {
      expect(paginateMock).toHaveBeenCalledTimes(2)
      expect(paginateMock).toHaveBeenLastCalledWith({ sort: 'artist_name', order: 'desc', cursor: '' })
      expect(playableStore.state.playables).toEqual(sortedSongs)
    })
  })

  it('refetches from the start when refreshed', async () => {
    const [, fetchMock] = await renderComponent()
    fetchMock.mockClear()

    await h.user.click(screen.getByRole('button', { name: 'Refresh' }))

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith({ sort: 'title', order: 'asc', cursor: '' }))
  })

  it('clears the selection when refreshed', async () => {
    h.mock(playableStore, 'paginateSongs').mockResolvedValue(null)

    h.router.$currentRoute.value = {
      screen: 'Songs',
      path: '/songs',
    }

    h.render(Component, {
      global: {
        stubs: {
          SongList: defineComponent({
            setup: () => {
              const [, setSelectedPlayables] = requireInjection<[unknown, Closure]>(SelectedPlayablesKey)
              return { select: () => setSelectedPlayables(playableStore.state.playables.slice(0, 2)) }
            },
            template: `<button data-testid="song-list" @click="select" />`,
          }),
        },
      },
    })

    await h.user.click(screen.getByTestId('song-list'))
    expect(screen.queryByTestId('btn-shuffle-selected')).not.toBeNull()

    await h.user.click(screen.getByRole('button', { name: 'Refresh' }))

    await waitFor(() => expect(screen.queryByTestId('btn-shuffle-selected')).toBeNull())
  })

  it('refetches from the start when revisited after an upload', async () => {
    const [, fetchMock] = await renderComponent()
    fetchMock.mockClear()

    eventBus.emit('SONG_UPLOADED', h.factory('song').make())
    eventBus.emit('SONG_UPLOADED', h.factory('song').make())

    expect(fetchMock).not.toHaveBeenCalled()

    h.visit('/home')
    await nextTick()
    h.visit('/songs')

    await waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
    expect(fetchMock).toHaveBeenCalledWith({ sort: 'title', order: 'asc', cursor: '' })
  })

  it('fills an empty list right away when the library changes while shown', async () => {
    playableStore.state.playables = []
    const [, fetchMock] = await renderComponent()
    fetchMock.mockClear()

    eventBus.emit('LIBRARY_CHANGED')

    await waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
    expect(fetchMock).toHaveBeenCalledWith({ sort: 'title', order: 'asc', cursor: '' })
  })

  it('keeps a loaded list when the library changes while shown, and refetches on the next visit', async () => {
    const [, fetchMock] = await renderComponent()
    fetchMock.mockClear()

    eventBus.emit('LIBRARY_CHANGED')
    await nextTick()

    expect(fetchMock).not.toHaveBeenCalled()

    h.visit('/home')
    await nextTick()
    h.visit('/songs')

    await waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
  })

  it('refetches from the start when revisited after the library changed elsewhere', async () => {
    const [, fetchMock] = await renderComponent()
    h.visit('/home')
    await nextTick()
    fetchMock.mockClear()

    eventBus.emit('LIBRARY_CHANGED')

    expect(fetchMock).not.toHaveBeenCalled()

    h.visit('/songs')

    await waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
  })

  it('offers a reload on the empty state when the library has songs', async () => {
    playableStore.state.playables = []
    const [, fetchMock] = await renderComponent()
    fetchMock.mockClear()

    await h.user.click(screen.getByRole('button', { name: 'Reload' }))

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith({ sort: 'title', order: 'asc', cursor: '' }))
  })

  it('does not offer a reload on the empty state when the library is empty', async () => {
    commonStore.state.song_count = 0
    playableStore.state.playables = []
    await renderComponent()

    expect(screen.queryByRole('button', { name: 'Reload' })).toBeNull()
  })

  it('opens the More Actions menu', async () => {
    const { openContextMenu } = useContextMenu()
    await renderComponent()

    await h.user.click(screen.getByRole('button', { name: 'More Actions' }))

    await assertOpenContextMenu(openContextMenu as Mock, AllSongsContextMenu, {})
  })

  it('shows the radio as on air while the library is broadcast', async () => {
    playlistRadioService.state.links = { library: 'https://koel.test/radio/lib/stream.mp3' }
    await renderComponent()

    expect((await screen.findByTestId('playlist-radio-btn')).dataset.onAir).toBeDefined()
  })

  it('loads whether the library is on air', async () => {
    await renderComponent()

    expect(playlistRadioService.fetchLink).toHaveBeenCalledWith('library')
    expect(screen.getByTestId('playlist-radio-btn').dataset.onAir).toBeUndefined()
  })
})
