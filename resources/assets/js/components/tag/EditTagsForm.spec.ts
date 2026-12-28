import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { tagStore } from '@/stores/tagStore'
import Component from './EditTagsForm.vue'

describe('editTagsForm.vue', () => {
  const h = createHarness()

  it('adds the new tags and removes the dropped ones', async () => {
    const songs = h.factory('song').make(2)
    const chill = h.factory('tag').make({ name: 'Chill' })
    const rock = h.factory('tag').make({ name: 'Rock' })
    const updateMock = h.mock(tagStore, 'updateTaggableTags')

    h.render(Component, {
      props: {
        taggables: songs,
        tags: [chill, rock],
      },
    })

    await h.user.click(screen.getByRole('button', { name: 'Remove Rock' }))
    await h.type(screen.getByRole('textbox', { name: 'tags' }), 'Road Trip{Enter}')
    await h.user.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() => expect(updateMock).toHaveBeenCalledWith(songs, ['Road Trip'], ['Rock']))
  })

  it('keeps a tag whose case changed', async () => {
    const songs = [h.factory('song').make()]
    const chill = h.factory('tag').make({ name: 'Chill' })
    const updateMock = h.mock(tagStore, 'updateTaggableTags')

    h.render(Component, {
      props: {
        taggables: songs,
        tags: [chill],
      },
    })

    await h.user.click(screen.getByRole('button', { name: 'Remove Chill' }))
    await h.type(screen.getByRole('textbox', { name: 'tags' }), 'chill{Enter}')
    await h.user.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() => expect(updateMock).toHaveBeenCalledWith(songs, [], []))
  })
})
