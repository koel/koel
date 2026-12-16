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

  it('fades the users who are away', () => {
    const [present, away] = [h.factory('user').make(), h.factory('user').make()]
    h.render(Component, { props: { users: [present, away], awayUserIds: [away.id] } })

    expect(screen.getByAltText(`Avatar of ${away.name}`).classList.contains('opacity-40')).toBe(true)
    expect(screen.getByAltText(`Avatar of ${present.name}`).classList.contains('opacity-40')).toBe(false)
  })

  it('does not show remainder for 3 or fewer', () => {
    const users = [h.factory('user').make(), h.factory('user').make()]
    h.render(Component, { props: { users } })
    expect(screen.queryByText(/more/)).toBeNull()
  })
})
