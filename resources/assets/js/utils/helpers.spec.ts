import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { defineComponent, h, reactive } from 'vue'
import { render, screen } from '@testing-library/vue'
import {
  appendNewById,
  arrayify,
  defineAsyncComponent,
  flattenParams,
  gravatar,
  hasVisibleText,
  isLeavingOnPurpose,
  limitBy,
  merge,
  moveItemsInList,
  navigateToUrl,
  use,
} from './helpers'

describe('helpers utils', () => {
  describe('gravatar()', () => {
    // Must match the URL built by the gravatar() PHP helper, which is what the server serves as an avatar.
    const EMAIL_SHA256 = 'efbe2fad818a477cc2eef45f6be5fd0a1111aead627c3529562f17f0375d4523'

    afterEach(() => (window.KOEL.gravatar = { url: 'https://www.gravatar.com/avatar', default: 'robohash' }))

    it('identifies the email by its SHA-256 hash', async () => {
      expect(await gravatar('koel@example.com')).toBe(
        `https://www.gravatar.com/avatar/${EMAIL_SHA256}?s=192&d=robohash`,
      )
    })

    it('normalizes the email before hashing', async () => {
      expect(await gravatar('  KOEL@Example.com  ')).toBe(await gravatar('koel@example.com'))
    })

    it('honors the configured URL and default', async () => {
      window.KOEL.gravatar = { url: 'https://gravatar.example.com/avatar', default: 'identicon' }

      expect(await gravatar('koel@example.com', 64)).toBe(
        `https://gravatar.example.com/avatar/${EMAIL_SHA256}?s=64&d=identicon`,
      )
    })

    it('encodes a default that is an image URL', async () => {
      window.KOEL.gravatar = { url: 'https://www.gravatar.com/avatar', default: 'https://example.com/avatar.png' }

      expect(await gravatar('koel@example.com')).toBe(
        `https://www.gravatar.com/avatar/${EMAIL_SHA256}?s=192&d=https%3A%2F%2Fexample.com%2Favatar.png`,
      )
    })
  })

  it('use() triggers a closure with a defined value', () => {
    const mock = vi.fn()
    use('foo', mock)
    expect(mock).toHaveBeenCalledWith('foo')
  })

  it('use() does not trigger a closure with an undefined value', () => {
    const mock = vi.fn()
    use(undefined, mock)
    expect(mock).not.toHaveBeenCalled()
  })

  it.each([
    ['foo', ['foo']],
    [
      ['foo', 'bar'],
      ['foo', 'bar'],
    ],
  ])('turns the parameter into an array', (input, output) => expect(arrayify(input)).toEqual(output))

  it.each([
    [2, 0, ['a', 'b']],
    [2, 1, ['b', 'c']],
    [1, 0, ['a']],
    [1, 2, ['c']],
    [0, 0, []],
    [0, 1, []],
  ])('takes %d elements from %d position', (count, position, result) => {
    expect(limitBy(['a', 'b', 'c', 'd'], count, position)).toEqual(result)
  })

  describe('moveItemsInList', () => {
    const list = ['a', 'b', 'c', 'd', 'e']

    it.each([
      [['c'], 'a', 'before', ['c', 'a', 'b', 'd', 'e']],
      [['a'], 'c', 'after', ['b', 'c', 'a', 'd', 'e']],
      [['b', 'c'], 'e', 'after', ['a', 'd', 'e', 'b', 'c']],
      [['a', 'c'], 'd', 'before', ['b', 'a', 'c', 'd', 'e']],
      [['b', 'd'], 'a', 'after', ['a', 'b', 'd', 'c', 'e']],
    ] as const)('moves %j %s %s', (items, target, placement, expected) => {
      expect(moveItemsInList(list, [...items], target, placement)).toEqual(expected)
    })

    it.each([
      [['b'], 'c', 'before'],
      [['c'], 'b', 'after'],
      [['b', 'c'], 'd', 'before'],
      [['c', 'd'], 'b', 'after'],
    ] as const)('leaves the list intact when moving %j %s %s', (items, target, placement) => {
      expect(moveItemsInList(list, [...items], target, placement)).toBe(list)
    })

    it('throws if the target is not in the list', () => {
      expect(() => moveItemsInList(list, 'a', 'z', 'before')).toThrow('Target not found in list')
    })
  })

  it('appendNewById() appends only items whose id is not in the list yet', () => {
    const list = reactive([{ id: 'a' }, { id: 'b' }])

    appendNewById(list, [{ id: 'b' }, { id: 'c' }, { id: 'c' }, { id: 'd' }])

    expect(list.map(({ id }) => id)).toEqual(['a', 'b', 'c', 'd'])
  })

  describe('merge', () => {
    it('does not write into the object prototype', () => {
      const target: Record<string, unknown> = {}

      merge(target, JSON.parse('{"__proto__": {"polluted": true}}'))

      expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    })
  })

  describe('flattenParams', () => {
    it('flattens scalar values', () => {
      expect(flattenParams({ type: 'album', id: 42 })).toEqual({ type: 'album', id: '42' })
    })

    it('flattens array values with indexed keys', () => {
      expect(flattenParams({ ids: ['a', 'b', 'c'] })).toEqual({
        'ids[0]': 'a',
        'ids[1]': 'b',
        'ids[2]': 'c',
      })
    })

    it('handles mixed scalar and array values', () => {
      expect(flattenParams({ type: 'songs', ids: [1, 2] })).toEqual({
        type: 'songs',
        'ids[0]': '1',
        'ids[1]': '2',
      })
    })

    it('skips null and undefined values', () => {
      expect(flattenParams({ type: 'favorites', id: null, extra: undefined })).toEqual({ type: 'favorites' })
    })
  })

  describe('defineAsyncComponent', () => {
    it('stops showing the loading state once the component fails to load', async () => {
      vi.spyOn(console, 'error').mockImplementation(() => {})
      vi.spyOn(console, 'warn').mockImplementation(() => {})

      const FailingComponent = defineAsyncComponent(() =>
        Promise.reject(new Error('Failed to fetch dynamically imported module')),
      )

      render(defineComponent({ render: () => h('div', h(FailingComponent)) }))

      await new Promise(resolve => setTimeout(resolve, 300))

      expect(screen.queryByRole('status', { name: 'Loading' })).toBeNull()
    })
  })

  it.each<[string | undefined, boolean]>([
    ['<p>Some text</p>', true],
    [undefined, false],
    ['', false],
    ['  \n ', false],
    ['<p></p><br>', false],
    ['&nbsp;&nbsp;', false],
    ['<p>&nbsp;</p>', false],
  ])('hasVisibleText() for %j returns %s', (html, expected) => {
    expect(hasVisibleText(html)).toBe(expected)
  })

  it.each([
    ['/songs', true],
    ['#/songs', false],
  ])('navigateToUrl(%j) marks leaving on purpose: %s', (url, expected) => {
    navigateToUrl(url)
    expect(isLeavingOnPurpose()).toBe(expected)
  })

  it('marks leaving on purpose when navigating to the current URL', () => {
    navigateToUrl(window.location.href.split('#')[0])
    expect(isLeavingOnPurpose()).toBe(true)
  })
})
