import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Router from '@/router'
import { tagStore } from '@/stores/tagStore'
import Component from './RenameTagForm.vue'

describe('renameTagForm.vue', () => {
  const h = createHarness()

  it('renames the tag', async () => {
    const tag = h.factory('tag').make({ name: 'Chill' })
    const renameMock = h.mock(tagStore, 'rename').mockResolvedValue({ ...tag, name: 'Mellow' })

    const { emitted } = h.render(Component, {
      props: {
        tag,
      },
    })

    await h.type(screen.getByRole('textbox', { name: 'Tag name' }), 'Mellow')
    await h.user.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() => expect(renameMock).toHaveBeenCalledWith(tag, 'Mellow'))
    await waitFor(() => expect(emitted().close).toBeTruthy())
  })

  it('goes to the tag it was merged into', async () => {
    const tag = h.factory('tag').make({ name: 'Chill' })
    const namesake = h.factory('tag').make({ name: 'Mellow' })
    h.mock(tagStore, 'rename').mockResolvedValue(namesake)
    const goMock = h.mock(Router, 'go')
    h.visit(`tags/${tag.id}`)

    h.render(Component, {
      props: {
        tag,
      },
    })

    await h.type(screen.getByRole('textbox', { name: 'Tag name' }), 'Mellow')
    await h.user.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() => expect(goMock).toHaveBeenCalledWith(Router.url('tags.show', { id: namesake.id })))
  })
})
