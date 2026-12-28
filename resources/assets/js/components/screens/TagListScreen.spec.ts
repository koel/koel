import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { tagStore } from '@/stores/tagStore'
import Component from './TagListScreen.vue'

describe('tagListScreen', () => {
  const h = createHarness()

  const renderComponent = (tags: Tag[]) => {
    const fetchMock = h.mock(tagStore, 'fetchAll').mockImplementation(async () => tagStore.init(tags))

    h.render(Component, {
      global: {
        stubs: {
          TagCard: h.stub('tag-card'),
        },
      },
    })

    return { fetchMock }
  }

  it('renders the fetched tags', async () => {
    const { fetchMock } = renderComponent(h.factory('tag').make(3))

    await waitFor(() => expect(screen.queryAllByTestId('tag-card')).toHaveLength(3))
    expect(fetchMock).toHaveBeenCalled()
  })

  it('shows the empty state without tags', async () => {
    renderComponent([])

    await waitFor(() => screen.getByTestId('screen-empty-state'))
  })
})
