import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import Component from './JoinListeningSession.vue'

const goMock = vi.fn()

vi.mock('@/composables/useRouter', () => ({
  useRouter: () => ({
    go: goMock,
    url: (name: string) => `/#/${name}`,
    getRouteParam: () => 'session-token-123',
    getCurrentScreen: () => 'ListenTogether.Join',
  }),
}))

describe('joinListeningSession.vue', () => {
  const h = createHarness()

  it('waits for a click before joining, so the browser lets the audio start', async () => {
    const joinMock = h.mock(listenTogetherService, 'join').mockResolvedValue(undefined)

    h.render(Component)
    await h.tick()

    expect(joinMock).not.toHaveBeenCalled()

    await h.user.click(screen.getByTestId('join-listening-session'))

    await waitFor(() => {
      expect(joinMock).toHaveBeenCalledWith('session-token-123')
      expect(goMock).toHaveBeenCalledWith('/#/queue')
    })
  })
})
