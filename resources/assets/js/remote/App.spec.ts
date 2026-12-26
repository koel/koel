import { render, screen } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { authService } from '@/services/authService'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './App.vue'

describe('remote/App.vue', () => {
  const h = createHarness()

  it('renders the login form for a guest', async () => {
    h.mock(authService, 'hasApiToken', false)

    render(Component, {
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    expect(await screen.findByTestId('login-form')).toBeTruthy()
  })
})
