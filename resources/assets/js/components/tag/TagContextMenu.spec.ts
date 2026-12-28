import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { DialogBoxStub } from '@/__tests__/stubs'
import Router from '@/router'
import { tagStore } from '@/stores/tagStore'
import Component from './TagContextMenu.vue'

describe('tagContextMenu.vue', () => {
  const h = createHarness()

  const renderComponent = (tag: Tag) =>
    h.render(Component, {
      props: {
        tag,
      },
    })

  it('deletes the tag after confirming', async () => {
    const tag = h.factory('tag').make()
    h.mock(DialogBoxStub.value, 'confirm', true)
    const deleteMock = h.mock(tagStore, 'delete')
    const goMock = h.mock(Router, 'go')

    renderComponent(tag)
    await h.user.click(screen.getByText('Delete'))

    await waitFor(() => expect(deleteMock).toHaveBeenCalledWith(tag))
    expect(goMock).not.toHaveBeenCalled()
  })

  it('leaves the screen of the deleted tag', async () => {
    const tag = h.factory('tag').make()
    h.mock(DialogBoxStub.value, 'confirm', true)
    h.mock(tagStore, 'delete')
    const goMock = h.mock(Router, 'go')
    h.visit(`tags/${tag.id}`)

    renderComponent(tag)
    await h.user.click(screen.getByText('Delete'))

    await waitFor(() => expect(goMock).toHaveBeenCalledWith(Router.url('tags.index')))
  })

  it('keeps the tag when not confirmed', async () => {
    const tag = h.factory('tag').make()
    h.mock(DialogBoxStub.value, 'confirm', false)
    const deleteMock = h.mock(tagStore, 'delete')

    renderComponent(tag)
    await h.user.click(screen.getByText('Delete'))

    expect(deleteMock).not.toHaveBeenCalled()
  })
})
