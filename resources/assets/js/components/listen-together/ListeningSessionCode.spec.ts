import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { copyText } from '@/utils/helpers'
import Component from './ListeningSessionCode.vue'

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('listeningSessionCode.vue', () => {
  const h = createHarness()

  it('copies the code', async () => {
    const { emitted } = h.render(Component, { props: { code: 'K7QF3M' } })

    await h.user.click(screen.getByTestId('listen-together-code'))

    await waitFor(() => expect(copyText).toHaveBeenCalledWith('K7QF3M'))
    expect(emitted().copied).toBeTruthy()
  })
})
