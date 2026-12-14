import { screen } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import { preferenceStore as preferences } from '@/stores/preferenceStore'
import Component from './ListenTogetherGlow.vue'

describe('listenTogetherGlow.vue', () => {
  const h = createHarness({
    beforeEach: () => (preferences.state.show_listen_together_glow = true),
    afterEach: () => {
      listenTogetherService.state.session = null
      h.setReadOnlyProperty(document, 'fullscreenElement', null)
    },
  })

  const makeMember = (): ListeningSessionMember => {
    const { id, name, avatar } = h.factory('user').make()
    return { id, name, avatar, is_host: false }
  }

  const enterSession = (members = [makeMember(), makeMember()]) => {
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
      members,
    }
  }

  it('glows only while others are in the session', async () => {
    h.render(Component)
    expect(screen.queryByTestId('listen-together-glow')).toBeNull()

    enterSession()
    await h.tick()
    screen.getByTestId('listen-together-glow')

    enterSession([makeMember()])
    await h.tick()
    expect(screen.queryByTestId('listen-together-glow')).toBeNull()
  })

  it('does not glow with the preference off', () => {
    preferences.state.show_listen_together_glow = false
    enterSession()
    h.render(Component)

    expect(screen.queryByTestId('listen-together-glow')).toBeNull()
  })

  it('moves into the element shown in full screen', async () => {
    const player = document.body.appendChild(document.createElement('footer'))
    enterSession()
    h.render(Component)

    h.setReadOnlyProperty(document, 'fullscreenElement', player)
    document.dispatchEvent(new Event('fullscreenchange'))
    await h.tick()

    expect(player.contains(screen.getByTestId('listen-together-glow'))).toBe(true)
  })
})
