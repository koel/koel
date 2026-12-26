import { render, screen } from '@testing-library/vue'
import { describe, it, vi } from 'vite-plus/test'
import { authService } from '@/services/authService'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './App.vue'

describe('remote/App.vue', () => {
  const h = createHarness({
    beforeEach: () => vi.stubGlobal('PublicKeyCredential', { parseRequestOptionsFromJSON: vi.fn() }),
    afterEach: () => vi.unstubAllGlobals(),
  })

  it('renders the passkey login button for a guest', async () => {
    h.mock(authService, 'hasApiToken', false)

    render(Component, {
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await screen.findByRole('button', { name: 'Log in with a passkey' })
  })
})
