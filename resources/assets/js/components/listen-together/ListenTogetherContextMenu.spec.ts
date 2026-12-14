import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import { copyText } from '@/utils/helpers'
import Component from './ListenTogetherContextMenu.vue'

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('listenTogetherContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => vi.mocked(copyText).mockClear(),
  })

  it('copies the invite link', async () => {
    h.mock(listenTogetherService, 'inviteLink').mockReturnValue('https://koel.test/listen-together/abc')
    h.render(Component)

    await h.user.click(screen.getByText('Copy Invite Link'))

    await waitFor(() => expect(copyText).toHaveBeenCalledWith('https://koel.test/listen-together/abc'))
  })

  it('leaves the session', async () => {
    const leaveMock = h.mock(listenTogetherService, 'leave').mockResolvedValue(undefined)
    h.render(Component)

    await h.user.click(screen.getByText('Leave'))

    await waitFor(() => expect(leaveMock).toHaveBeenCalled())
  })
})
