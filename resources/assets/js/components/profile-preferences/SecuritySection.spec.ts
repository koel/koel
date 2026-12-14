import { afterEach, describe, expect, it } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './SecuritySection.vue'

describe('securitySection.vue', () => {
  const h = createHarness()

  afterEach(() => {
    window.KOEL.is_demo = false
  })

  const renderComponent = (twoFactor: boolean) =>
    h.actingAsUser(h.factory('user').make({ two_factor: twoFactor }) as CurrentUser).render(Component, {
      global: {
        stubs: {
          ChangePasswordForm: h.stub('change-password-form'),
          TwoFactorAuthSettings: h.stub('two-factor-settings'),
          PasskeySettings: h.stub('passkey-settings'),
          OtherSessions: h.stub('other-sessions'),
        },
      },
    })

  const shownSections = () =>
    ['change-password-form', 'two-factor-settings', 'passkey-settings', 'other-sessions'].filter(id =>
      screen.queryByTestId(id),
    )

  it('shows every section outside the demo', () => {
    renderComponent(false)

    expect(shownSections()).toEqual([
      'change-password-form',
      'two-factor-settings',
      'passkey-settings',
      'other-sessions',
    ])
  })

  it.each([
    [false, ['change-password-form']],
    [true, ['change-password-form', 'two-factor-settings']],
  ])('in the demo, with two-factor %s, shows only %j', (twoFactor, sections) => {
    window.KOEL.is_demo = true
    renderComponent(twoFactor)

    expect(shownSections()).toEqual(sections)
  })
})
