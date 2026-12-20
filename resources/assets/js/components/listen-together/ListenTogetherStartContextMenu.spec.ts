import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { assertOpenModal } from '@/__tests__/assertions'
import { listenTogetherService } from '@/services/listenTogetherService'
import { queueStore } from '@/stores/queueStore'
import { copyText } from '@/utils/helpers'
import JoinListeningSessionForm from '@/components/listen-together/JoinListeningSessionForm.vue'
import ListeningSessionStartedDialog from '@/components/listen-together/ListeningSessionStartedDialog.vue'
import Component from './ListenTogetherStartContextMenu.vue'

const openModalMock = vi.fn()
const mockHandleHttpError = vi.fn()

vi.mock('@/composables/useModal', () => ({
  useModal: () => ({
    openModal: openModalMock,
  }),
}))

vi.mock('@/composables/useErrorHandler', () => ({
  useErrorHandler: () => ({
    handleHttpError: mockHandleHttpError,
  }),
}))

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('listenTogetherStartContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      openModalMock.mockReset()
      mockHandleHttpError.mockReset()
      vi.mocked(copyText).mockClear()
    },
    afterEach: () => {
      queueStore.state.playables = []
    },
  })

  it('starts a session, copies its invite link, and tells about it', async () => {
    queueStore.state.playables = h.factory('song').make(2)
    h.mock(listenTogetherService, 'start').mockResolvedValue('https://koel.test/listen-together/abc')
    h.render(Component)

    await h.user.click(screen.getByText('Start a Session'))

    await waitFor(() => expect(copyText).toHaveBeenCalledWith('https://koel.test/listen-together/abc'))
    await waitFor(() => assertOpenModal(openModalMock, ListeningSessionStartedDialog))
  })

  it('reports a failed start', async () => {
    queueStore.state.playables = h.factory('song').make(2)
    const error = new Error('Server error')
    h.mock(listenTogetherService, 'start').mockRejectedValue(error)
    h.render(Component)

    await h.user.click(screen.getByText('Start a Session'))

    await waitFor(() => expect(mockHandleHttpError).toHaveBeenCalledWith(error))
  })

  it('offers no start with an empty queue', () => {
    h.render(Component)

    expect(screen.queryByText('Start a Session')).toBeNull()
  })

  it('opens the form to join with a code', async () => {
    h.render(Component)

    await h.user.click(screen.getByText('Join with a Code…'))

    await waitFor(() => assertOpenModal(openModalMock, JoinListeningSessionForm))
  })
})
