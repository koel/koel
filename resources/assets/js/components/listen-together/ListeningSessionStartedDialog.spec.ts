import { screen } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import Component from './ListeningSessionStartedDialog.vue'

describe('listeningSessionStartedDialog.vue', () => {
  const h = createHarness({
    afterEach: () => {
      listenTogetherService.state.session = null
    },
  })

  it('links the invite, shows the code, and closes', async () => {
    listenTogetherService.state.session = {
      type: 'listening-sessions',
      token: crypto.randomUUID(),
      code: 'K7QF3M',
      current_song_id: null,
      anchor_position: 0,
      anchored_at: 0,
      is_playing: false,
      version: 0,
      server_time: 0,
      songs: [],
      members: [],
    }
    h.mock(listenTogetherService, 'inviteLink').mockReturnValue('https://koel.test/listen-together/abc')
    const { emitted } = h.render(Component)

    expect(screen.getByRole('link').getAttribute('href')).toBe('https://koel.test/listen-together/abc')
    expect(screen.getByTestId('listen-together-code').textContent).toContain('K7QF3M')

    await h.user.click(screen.getByRole('button', { name: 'Got it' }))

    expect(emitted().close).toBeTruthy()
  })
})
