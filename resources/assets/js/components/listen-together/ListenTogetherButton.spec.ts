import { screen } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import { socketService } from '@/services/socketService'
import { queueStore } from '@/stores/queueStore'
import Component from './ListenTogetherButton.vue'

const mockHandleHttpError = vi.fn()

vi.mock('@/composables/useErrorHandler', () => ({
  useErrorHandler: () => ({
    handleHttpError: mockHandleHttpError,
  }),
}))

describe('listenTogetherButton.vue', () => {
  const h = createHarness({
    afterEach: () => {
      listenTogetherService.state.session = null
      queueStore.state.playables = []
    },
  })

  const member = (): ListeningSessionMember => ({
    id: crypto.randomUUID(),
    name: 'Member',
    avatar: 'https://example.com/avatar.jpg',
    is_host: false,
    is_connected: true,
  })

  it('is hidden without Plus', () => {
    queueStore.state.playables = h.factory('song').make(2)
    h.render(Component)

    expect(screen.queryByRole('button')).toBeNull()
  })

  it('starts a session from the queue', async () => {
    queueStore.state.playables = h.factory('song').make(2)
    h.mock(socketService, 'reachesBrowsers').mockReturnValue(true)
    const startMock = h.mock(listenTogetherService, 'start').mockResolvedValue('http://localhost/#/listen-together/x')

    await h.withPlusEdition(async () => {
      h.render(Component)
      await h.user.click(screen.getByRole('button', { name: 'Listen Together' }))
    })

    expect(startMock).toHaveBeenCalled()
  })

  it('reports a failed start', async () => {
    queueStore.state.playables = h.factory('song').make(2)
    h.mock(socketService, 'reachesBrowsers').mockReturnValue(true)
    const error = new Error('Server error')
    h.mock(listenTogetherService, 'start').mockRejectedValue(error)

    await h.withPlusEdition(async () => {
      h.render(Component)
      await h.user.click(screen.getByRole('button', { name: 'Listen Together' }))
    })

    expect(mockHandleHttpError).toHaveBeenCalledWith(error)
  })

  it('is hidden when live updates cannot reach browsers', async () => {
    queueStore.state.playables = h.factory('song').make(2)
    h.mock(socketService, 'reachesBrowsers').mockReturnValue(false)

    await h.withPlusEdition(() => {
      h.render(Component)

      expect(screen.queryByRole('button')).toBeNull()
    })
  })

  it('is hidden with an empty queue', async () => {
    await h.withPlusEdition(() => {
      h.render(Component)

      expect(screen.queryByRole('button')).toBeNull()
    })
  })

  it('shows the members and does not start another session while in one', async () => {
    listenTogetherService.state.session = {
      type: 'listening-sessions',
      token: crypto.randomUUID(),
      current_song_id: null,
      anchor_position: 0,
      anchored_at: 0,
      is_playing: false,
      version: 0,
      server_time: 0,
      songs: [],
      members: [member(), member()],
    }

    const startMock = h.mock(listenTogetherService, 'start')

    await h.withPlusEdition(async () => {
      h.render(Component)

      expect(screen.getAllByRole('img')).toHaveLength(2)

      await h.user.click(screen.getByRole('button', { name: 'Listen Together' }))
    })

    expect(startMock).not.toHaveBeenCalled()
  })
})
