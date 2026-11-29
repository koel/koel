import { screen } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { commonStore } from '@/stores/commonStore'
import Component from './LyricsSearchLinks.vue'

describe('lyricsSearchLinks.vue', () => {
  const h = createHarness()

  const renderComponent = (title = 'Feast for the Vain', artist = 'Crimson Vigil') =>
    h.render(Component, { props: { title, artist } })

  it('links to the search page of each enabled service', () => {
    commonStore.state.lyrics_services = ['genius', 'lrclib', 'unknown']
    renderComponent()

    const links = screen.getAllByRole('link')

    expect(links.map(link => link.dataset.service)).toEqual(['genius', 'lrclib'])
    expect(links[0].getAttribute('href')).toBe('https://genius.com/search?q=Crimson%20Vigil%20Feast%20for%20the%20Vain')
    expect(links[1].getAttribute('href')).toBe('https://lrclib.net/search/Crimson%20Vigil%20Feast%20for%20the%20Vain')
  })

  it('links to the AZLyrics song page the way AZLyrics names it', () => {
    commonStore.state.lyrics_services = ['azlyrics']
    renderComponent("The Sweet Child O' Mine", 'The Beyoncé Roses')

    expect(screen.getByRole('link').getAttribute('href')).toBe(
      'https://www.azlyrics.com/lyrics/beyonceroses/thesweetchildomine.html',
    )
  })

  it('leaves out the AZLyrics link without an artist', () => {
    commonStore.state.lyrics_services = ['genius', 'azlyrics']
    renderComponent('Feast for the Vain', '  ')

    expect(screen.getAllByRole('link').map(link => link.dataset.service)).toEqual(['genius'])
  })

  it('renders nothing without a title', () => {
    commonStore.state.lyrics_services = ['genius']
    renderComponent('  ')

    expect(screen.queryByTestId('lyrics-search-links')).toBeNull()
  })

  it('renders nothing when no service is enabled', () => {
    commonStore.state.lyrics_services = []
    renderComponent()

    expect(screen.queryByTestId('lyrics-search-links')).toBeNull()
  })
})
