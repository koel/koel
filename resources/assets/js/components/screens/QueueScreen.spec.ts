import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { commonStore } from '@/stores/commonStore'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { playbackService } from '@/services/QueuePlaybackService'
import Component from './QueueScreen.vue'

describe('queueScreen.vue', () => {
  const h = createHarness()

  const renderComponent = (playables: Playable[] = []) => {
    queueStore.state.playables = playables

    h.render(Component, {
      global: {
        stubs: {
          PlayableList: h.stub('song-list'),
        },
      },
    })
  }

  it('renders the queue', () => {
    renderComponent(h.factory('song').make(3))

    expect(screen.queryByTestId('song-list')).toBeTruthy()
    expect(screen.queryByTestId('screen-empty-state')).toBeNull()
  })

  it('renders an empty state if no songs queued', () => {
    renderComponent()

    expect(screen.queryByTestId('song-list')).toBeNull()
    expect(screen.queryByTestId('screen-empty-state')).toBeTruthy()
  })

  it('has an option to plays some random songs if the library is not empty', async () => {
    h.createAudioPlayer()

    commonStore.state.song_count = 300
    const fetchRandomMock = h.mock(queueStore, 'fetchRandom')
    const playMock = h.mock(playbackService, 'playFirstInQueue')

    renderComponent()
    await h.user.click(screen.getByRole('button', { name: 'playing some random songs' }))

    await waitFor(() => {
      expect(fetchRandomMock).toHaveBeenCalled()
      expect(playMock).toHaveBeenCalled()
    })
  })

  it('shows only the skeleton while fetching random songs', async () => {
    commonStore.state.song_count = 300
    h.mock(queueStore, 'fetchRandom').mockReturnValue(new Promise(() => {}))

    renderComponent()
    await h.user.click(screen.getByRole('button', { name: 'playing some random songs' }))

    await screen.findByRole('status', { name: 'Loading' })
    expect(screen.queryByTestId('screen-empty-state')).toBeNull()
  })

  it('shuffles all', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(3)
    renderComponent(songs)
    const playMock = h.mock(playbackService, 'queueAndPlay')

    await h.user.click(screen.getByRole('button', { name: 'Shuffle All' }))
    await waitFor(() => expect(playMock).toHaveBeenCalledWith(songs, true))
  })

  it('queues the playable from a queue link', async () => {
    const song = h.factory('song').make()
    const resolveMock = h.mock(playableStore, 'resolve').mockResolvedValue(song)
    const queueMock = h.mock(queueStore, 'queue')

    renderComponent()
    h.visit(`/songs/${song.id}`)

    await waitFor(() => {
      expect(resolveMock).toHaveBeenCalledWith(song.id)
      expect(queueMock).toHaveBeenCalledWith(song)
    })
  })
})
