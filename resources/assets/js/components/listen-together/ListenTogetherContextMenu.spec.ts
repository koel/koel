import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import { copyText } from '@/utils/helpers'
import Component from './ListenTogetherContextMenu.vue'

const mockShowConfirmDialog = vi.fn()

vi.mock('@/composables/useDialogBox', () => ({
  useDialogBox: () => ({
    showConfirmDialog: mockShowConfirmDialog,
    showErrorDialog: vi.fn(),
  }),
}))

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('listenTogetherContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      mockShowConfirmDialog.mockReset()
      vi.mocked(copyText).mockClear()
    },
    afterEach: () => {
      listenTogetherService.state.session = null
    },
  })

  const renderForMember = ({ isHost }: { isHost: boolean }) => {
    const user = h.factory('user').make() as CurrentUser

    const makeMember = (id: string, is_host: boolean): ListeningSessionMember => ({
      id,
      name: 'Member',
      avatar: 'https://koel.test/avatar.jpg',
      is_host,
      is_connected: true,
    })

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
      members: [makeMember(user.id, isHost), makeMember(crypto.randomUUID(), !isHost)],
    }

    h.actingAsUser(user).render(Component)
  }

  it('hides the code once the session is gone', () => {
    h.render(Component)

    expect(screen.queryByTestId('listen-together-code')).toBeNull()
  })

  it('copies the invite link', async () => {
    h.mock(listenTogetherService, 'inviteLink').mockReturnValue('https://koel.test/listen-together/abc')
    renderForMember({ isHost: true })

    await h.user.click(screen.getByText('Copy Invite Link'))

    await waitFor(() => expect(copyText).toHaveBeenCalledWith('https://koel.test/listen-together/abc'))
  })

  it('leaves the session', async () => {
    const leaveMock = h.mock(listenTogetherService, 'leave').mockResolvedValue(undefined)
    renderForMember({ isHost: true })

    await h.user.click(screen.getByText('Leave'))

    await waitFor(() => expect(leaveMock).toHaveBeenCalled())
  })

  it('offers only the host to end the session for everyone', () => {
    renderForMember({ isHost: false })

    expect(screen.queryByRole('menuitem', { name: 'End for Everyone' })).toBeNull()
  })

  it.each([
    ['ends the session for everyone once confirmed', true, 1],
    ['keeps the session when not confirmed', false, 0],
  ])('%s', async (_, confirmed, expectedCalls) => {
    mockShowConfirmDialog.mockResolvedValue(confirmed)
    const endMock = h.mock(listenTogetherService, 'endForEveryone').mockResolvedValue(undefined)
    renderForMember({ isHost: true })

    await h.user.click(screen.getByRole('menuitem', { name: 'End for Everyone' }))

    expect(mockShowConfirmDialog).toHaveBeenCalled()
    expect(endMock).toHaveBeenCalledTimes(expectedCalls)
  })
})
