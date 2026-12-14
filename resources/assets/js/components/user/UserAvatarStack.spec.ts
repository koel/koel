import { screen } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './UserAvatarStack.vue'

describe('userAvatarStack.vue', () => {
  const h = createHarness()

  it('displays up to 3 users', () => {
    const users = Array.from({ length: 5 }, () => h.factory('user').make())
    const { container } = h.render(Component, { props: { users } })
    expect(container.querySelectorAll('li')).toHaveLength(3)
  })

  it('shows remainder count when more than 3', () => {
    const users = Array.from({ length: 5 }, () => h.factory('user').make())
    h.render(Component, { props: { users } })
    screen.getByText('+2 more')
  })

  it('does not show remainder for 3 or fewer', () => {
    const users = [h.factory('user').make(), h.factory('user').make()]
    h.render(Component, { props: { users } })
    expect(screen.queryByText(/more/)).toBeNull()
  })
})
