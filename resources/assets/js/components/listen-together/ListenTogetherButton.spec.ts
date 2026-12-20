import { screen } from '@testing-library/vue'
import type { Mock } from 'vite-plus/test'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { assertOpenContextMenu } from '@/__tests__/assertions'
import { listenTogetherService } from '@/services/listenTogetherService'
import { socketService } from '@/services/socketService'
import { useContextMenu } from '@/composables/useContextMenu'
import ListenTogetherContextMenu from '@/components/listen-together/ListenTogetherContextMenu.vue'
import ListenTogetherStartContextMenu from '@/components/listen-together/ListenTogetherStartContextMenu.vue'
import Component from './ListenTogetherButton.vue'

vi.mock('@/composables/useContextMenu')

describe('listenTogetherButton.vue', () => {
  const h = createHarness({
    afterEach: () => {
      listenTogetherService.state.session = null
    },
  })

  const member = (overrides: Partial<ListeningSessionMember> = {}): ListeningSessionMember => ({
    id: crypto.randomUUID(),
    name: 'Member',
    avatar: 'https://example.com/avatar.jpg',
    is_host: false,
    is_connected: true,
    ...overrides,
  })

  const makeSession = (members: ListeningSessionMember[]): ListeningSession => ({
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
    members,
  })

  it('is hidden without Plus', () => {
    h.mock(socketService, 'reachesBrowsers').mockReturnValue(true)
    h.render(Component)

    expect(screen.queryByRole('button')).toBeNull()
  })

  it('is hidden when live updates cannot reach browsers', async () => {
    h.mock(socketService, 'reachesBrowsers').mockReturnValue(false)

    await h.withPlusEdition(() => {
      h.render(Component)

      expect(screen.queryByRole('button')).toBeNull()
    })
  })

  it('opens the start menu, even with an empty queue', async () => {
    const { openContextMenu } = useContextMenu()
    h.mock(socketService, 'reachesBrowsers').mockReturnValue(true)

    await h.withPlusEdition(async () => {
      h.render(Component)
      await h.user.click(screen.getByRole('button', { name: 'Listen Together' }))
    })

    await assertOpenContextMenu(openContextMenu as Mock, ListenTogetherStartContextMenu)
  })

  it('shows the members and opens the session menu while in a session', async () => {
    const { openContextMenu } = useContextMenu()
    listenTogetherService.state.session = makeSession([member(), member()])

    await h.withPlusEdition(async () => {
      h.render(Component)

      expect(screen.getAllByRole('img')).toHaveLength(2)

      await h.user.click(screen.getByRole('button', { name: 'Listen Together' }))
    })

    await assertOpenContextMenu(openContextMenu as Mock, ListenTogetherContextMenu)
  })

  it('shows the current user first among the members', async () => {
    const me = h.factory('user').state('current').make() as CurrentUser
    h.actingAsUser(me)
    listenTogetherService.state.session = makeSession([
      member({ name: 'Host', is_host: true }),
      member({ id: me.id, name: me.name }),
    ])

    await h.withPlusEdition(() => {
      h.render(Component)

      expect(screen.getAllByRole('img')[0].getAttribute('alt')).toBe(`Avatar of ${me.name}`)
    })
  })
})
