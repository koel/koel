import { fireEvent, screen } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'

import Component from './KoelPlusModal.vue'

describe('koelPlusModal.vue', () => {
  const h = createHarness()

  it('opens checkout in a new tab and closes', async () => {
    const { emitted } = h.render(Component)
    const purchaseLink = screen.getByRole('link', { name: 'Purchase Koel Plus' })

    purchaseLink.addEventListener('click', event => event.preventDefault())
    await h.user.click(purchaseLink)

    expect(purchaseLink.getAttribute('target')).toBe('_blank')
    expect(emitted().close).toHaveLength(1)
  })

  it('shows form to activate Koel Plus', async () => {
    h.render(Component)
    await h.user.click(screen.getByText('I have a license key'))
    screen.getByTestId('activateForm')
  })

  it('closes on Escape', async () => {
    const { emitted } = h.render(Component)

    await fireEvent.keyDown(screen.getByTestId('koel-plus'), { key: 'Escape' })

    expect(emitted().close).toHaveLength(1)
  })
})
