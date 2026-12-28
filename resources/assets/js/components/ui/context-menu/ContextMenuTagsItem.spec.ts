import { describe, it, vi } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { assertOpenModal } from '@/__tests__/assertions'
import { tagStore } from '@/stores/tagStore'
import EditTagsForm from '@/components/tag/EditTagsForm.vue'

const openModalMock = vi.fn()

vi.mock('@/composables/useModal', () => ({
  useModal: () => ({
    openModal: openModalMock,
  }),
}))

import Component from './ContextMenuTagsItem.vue'

describe('contextMenuTagsItem.vue', () => {
  const h = createHarness({
    beforeEach: () => openModalMock.mockClear(),
  })

  it('opens the tags form with the tags the items share', async () => {
    const albums = h.factory('album').make(2)
    const tags = h.factory('tag').make(2)
    h.mock(tagStore, 'fetchShared').mockResolvedValue(tags)

    h.render(Component, {
      props: {
        taggables: albums,
      },
    })

    await h.user.click(screen.getByText('Tags…'))

    await assertOpenModal(openModalMock, EditTagsForm, { taggables: albums, tags })
  })
})
