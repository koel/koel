import { screen, waitFor, within } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { listenTogetherService } from '@/services/listenTogetherService'
import Component from './JoinListeningSessionForm.vue'

const mockHandleHttpError = vi.fn()

vi.mock('@/composables/useErrorHandler', () => ({
  useErrorHandler: () => ({
    handleHttpError: mockHandleHttpError,
  }),
}))

describe('joinListeningSessionForm.vue', () => {
  const h = createHarness({
    beforeEach: () => mockHandleHttpError.mockReset(),
  })

  const typeCode = async (code: string) => {
    const boxes = within(screen.getByTestId('one-time-code-input')).getAllByRole('textbox')

    for (let i = 0; i < code.length; i++) {
      await h.type(boxes[i], code[i])
    }
  }

  it('joins once all six characters are in', async () => {
    const joinMock = h.mock(listenTogetherService, 'joinWithCode').mockResolvedValue(undefined)
    const { emitted } = h.render(Component)

    await typeCode('k7qf3m')

    await waitFor(() => expect(joinMock).toHaveBeenCalledWith('K7QF3M'))
    await waitFor(() => expect(emitted().close).toBeTruthy())
  })

  it('reports a code that joins nothing', async () => {
    const error = new Error('Not found')
    h.mock(listenTogetherService, 'joinWithCode').mockRejectedValue(error)
    h.render(Component)

    await typeCode('AAAAAA')

    await waitFor(() => expect(mockHandleHttpError).toHaveBeenCalledWith(error, { 404: 'Invalid code.' }))
  })
})
