import type { Mock } from 'vite-plus/test'
import { describe, it, vi } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { useContextMenu } from '@/composables/useContextMenu'
import { assertOpenContextMenu } from '@/__tests__/assertions'
import TagContextMenu from '@/components/tag/TagContextMenu.vue'
import Component from './TagCard.vue'

vi.mock('@/composables/useContextMenu')

describe('tagCard.vue', () => {
  const h = createHarness()

  it('requests context menu', async () => {
    const { openContextMenu } = useContextMenu()
    const tag = h.factory('tag').make()

    h.render(Component, { props: { tag, size: 2 } })

    await h.trigger(screen.getByRole('listitem'), 'contextMenu')
    await assertOpenContextMenu(openContextMenu as Mock, TagContextMenu, { tag })
  })
})
