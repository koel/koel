import { screen } from '@testing-library/vue'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { Filter } from '@/config/hooks'
import { addFilter, removeFilter } from '@/hooks'
import { authService } from '@/services/authService'
import { HTTPError } from '@/services/http'
import { logger } from '@/utils/logger'
import Component from './CredentialsLoginForm.vue'

const mockToastError = vi.fn()

vi.mock('@/composables/useMessageToaster', () => ({
  useMessageToaster: () => ({
    toastLoading: vi.fn(() => 'toast-id'),
    toastError: mockToastError,
    toastSuccess: vi.fn(),
    updateToast: vi.fn(),
    dismissToast: vi.fn(),
  }),
}))

describe('credentialsLoginForm.vue', () => {
  const h = createHarness({
    authenticated: false,
  })

  const fillAndSubmit = async () => {
    await h.type(screen.getByPlaceholderText('Your email address'), 'john@doe.com')
    await h.type(screen.getByPlaceholderText('Your password'), 'secret')
    await h.user.click(screen.getByTestId('submit'))
  }

  it('fills in the email from the login hint, focuses the password and drops the hint from the address', async () => {
    window.history.replaceState(null, '', '/?login_hint=john%40doe.com#/home')
    h.render(Component)

    expect(screen.getByPlaceholderText<HTMLInputElement>('Your email address').value).toBe('john@doe.com')
    expect(screen.getByPlaceholderText<HTMLInputElement>('Your email address').readOnly).toBe(false)
    expect(screen.getByPlaceholderText('Your email address').hasAttribute('autofocus')).toBe(false)
    expect(screen.getByPlaceholderText('Your password').hasAttribute('autofocus')).toBe(true)
    expect(window.location.search).toBe('')
    expect(window.location.hash).toBe('#/home')

    window.history.replaceState(null, '', '/')
  })

  it('drops an empty login hint from the address and focuses the email', async () => {
    window.history.replaceState(null, '', '/?login_hint=#/home')
    h.render(Component)

    expect(screen.getByPlaceholderText('Your email address').hasAttribute('autofocus')).toBe(true)
    expect(window.location.search).toBe('')

    window.history.replaceState(null, '', '/')
  })

  it('emits loggedIn on successful login', async () => {
    const loginMock = h.mock(authService, 'login')
    const { emitted } = h.render(Component)

    await fillAndSubmit()

    expect(loginMock).toHaveBeenCalledWith('john@doe.com', 'secret')
    expect(emitted().loggedIn).toBeTruthy()
  })

  it('emits twoFactorRequired when a challenge is returned', async () => {
    h.mock(authService, 'login').mockResolvedValue({ login_token: 'login-token-abc' })
    const { emitted } = h.render(Component)

    await fillAndSubmit()
    await h.tick()

    expect(emitted().twoFactorRequired?.[0]).toEqual(['login-token-abc'])
    expect(emitted().loggedIn).toBeFalsy()
  })

  it('enters the error state on failed login', async () => {
    h.mock(authService, 'login').mockRejectedValue('Unauthenticated')
    const logMock = h.mock(logger, 'error')
    const { emitted } = h.render(Component)

    await fillAndSubmit()
    await h.tick()

    expect(emitted().loggedIn).toBeFalsy()
    expect(screen.getByTestId('login-form').classList.contains('error')).toBe(true)
    expect(logMock).toHaveBeenCalledWith('Unauthenticated')
  })

  it('tells the user to wait when logins are throttled', async () => {
    h.mock(authService, 'login').mockRejectedValue(
      new HTTPError(new Response(null, { status: 429 }), new Request('http://test/api/me'), {} as any),
    )
    h.mock(logger, 'error')
    h.render(Component)

    await fillAndSubmit()
    await h.tick()

    expect(mockToastError).toHaveBeenCalledOnce()
  })

  it('emits forgotPassword when the button is clicked', async () => {
    const { emitted } = h.render(Component)

    await h.user.click(screen.getByRole('button', { name: 'Forgot password?' }))

    expect(emitted().forgotPassword).toBeTruthy()
  })

  it('links forgot password to the filtered URL with the typed email', async () => {
    const handle = addFilter<string | null>(Filter.FORGOT_PASSWORD_URL, () => 'https://example.com/reset?ref=login')
    h.render(Component)

    await h.type(screen.getByPlaceholderText('Your email address'), 'john@doe.com')

    expect(screen.queryByRole('button', { name: 'Forgot password?' })).toBeNull()
    expect(screen.getByRole('link', { name: 'Forgot password?' }).getAttribute('href')).toBe(
      'https://example.com/reset?ref=login&email=john%40doe.com',
    )

    removeFilter(handle)
  })

  it('hides the forgot-password link when the mailer is not configured', () => {
    window.KOEL.mailer_configured = false
    h.render(Component)

    expect(screen.queryByRole('button', { name: 'Forgot password?' })).toBeNull()
    window.KOEL.mailer_configured = true
  })
})
