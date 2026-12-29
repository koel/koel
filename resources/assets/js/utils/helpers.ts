import { isObject } from 'lodash-es'
import type { AsyncComponentLoader, Component, DeepReadonly, InjectionKey } from 'vue'
import {
  defineAsyncComponent as baseDefineAsyncComponent,
  inject,
  isRef,
  provide,
  readonly,
  shallowReadonly,
  toRaw,
} from 'vue'
import type { ReadonlyInjectionKey } from '@/config/symbols'
import { logger } from '@/utils/logger'
import { sha256 } from '@/utils/crypto'
import { isSong } from '@/utils/typeGuards'

import LoadingComponent from '@/components/ui/Loading.vue'

export const use = <T>(value: T | undefined | null, cb: (arg: T) => void) => {
  if (typeof value === 'undefined' || value === null) {
    return
  }

  cb(value)
}

export const arrayify = <T>(maybeArray: MaybeArray<T>) => (Array.isArray(maybeArray) ? maybeArray : [maybeArray])

// @ts-ignore
export const noop = () => {}

export const uniqBy = <T>(items: readonly T[], key: keyof T) => {
  const seen = new Set<unknown>()

  return items.filter(item => {
    if (seen.has(item[key])) {
      return false
    }

    seen.add(item[key])
    return true
  })
}

export const unionBy = <T>(items: readonly T[], others: readonly T[], key: keyof T) =>
  uniqBy([...items, ...others], key)

export const differenceBy = <T>(items: readonly T[], excluded: readonly (T | undefined)[], key: keyof T) => {
  const excludedKeys = new Set<unknown>(excluded.map(item => item?.[key]))

  return items.filter(item => !excludedKeys.has(item[key]))
}

export const pick = <T extends object, K extends keyof T>(object: T, ...keys: K[]) =>
  Object.fromEntries(keys.filter(key => key in object).map(key => [key, object[key]])) as Pick<T, K>

const isPlainObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && [Object.prototype, null].includes(Object.getPrototypeOf(value))

export const merge = <T extends object>(target: T, source: object): T => {
  const object = target as Record<string, unknown>

  for (const [key, value] of Object.entries(source)) {
    if (key === '__proto__') {
      continue
    }

    const current = Object.hasOwn(object, key) ? object[key] : undefined

    if (Array.isArray(value)) {
      object[key] = merge(Array.isArray(current) ? current : [], value)
    } else if (isPlainObject(value)) {
      object[key] = merge(typeof current === 'object' && current !== null ? current : {}, value)
    } else if (value !== undefined || !(key in object)) {
      object[key] = value
    }
  }

  return target
}

export const limitBy = <T>(arr: T[], count: number, offset: number = 0): T[] => arr.slice(offset, offset + count)

export const provideReadonly = <T>(key: ReadonlyInjectionKey<T>, value: T, deep = true, mutator?: Closure) => {
  mutator = mutator || (v => (isRef(value) ? (value.value = v) : (value = v)))

  if (!isObject(value)) {
    logger.warn(`value cannot be made readonly: ${value}`)
    provide(key, [value, mutator])
  } else {
    provide(key, [
      deep ? (readonly(value) as unknown as DeepReadonly<T>) : (shallowReadonly(value) as unknown as Readonly<T>),
      mutator,
    ])
  }
}

export const requireInjection = <T>(key: InjectionKey<T>, defaultValue?: T) => {
  const value = inject(key, defaultValue)

  if (typeof value === 'undefined') {
    throw new TypeError(`Missing injection: ${key.toString()}`)
  }

  return value
}

export const appendNewById = <T extends { id: string }>(list: T[], items: T[]) => {
  const knownIds = new Set(toRaw(list).map(({ id }) => id))

  const newItems = items.filter(({ id }) => {
    if (knownIds.has(id)) {
      return false
    }

    knownIds.add(id)
    return true
  })

  list.push(...newItems)
}

export const moveItemsInList = <T>(list: T[], items: T | T[], target: T, placement: Placement) => {
  if (!list.includes(target)) {
    throw new Error('Target not found in list')
  }

  const subset = arrayify(items)

  const updatedList = list.filter(item => !subset.includes(item))
  const targetIndex = updatedList.indexOf(target)
  updatedList.splice(placement === 'before' ? targetIndex : targetIndex + 1, 0, ...subset)

  return updatedList.every((item, index) => item === list[index]) ? list : updatedList
}

export const gravatar = async (email: string, size = 192) => {
  const hash = await sha256(email.trim().toLowerCase())
  const { url, default: fallback } = window.KOEL.gravatar
  const query = new URLSearchParams({ s: String(size), d: fallback })

  return `${url}/${hash}?${query}`
}

export const openPopup = (url: string, name: string, width: number, height: number, parent: Window) => {
  const y = parent.top!.outerHeight / 2 + parent.top!.screenY - height / 2
  const x = parent.top!.outerWidth / 2 + parent.top!.screenX - width / 2
  return parent.open(
    url,
    name,
    `toolbar=no, location=no, directories=no, status=no, menubar=no, scrollbars=no, resizable=no, copyhistory=no, width=${width}, height=${height}, top=${y}, left=${x}`,
  )
}
let leavingOnPurpose = false

export const isLeavingOnPurpose = () => leavingOnPurpose

const withoutHash = (url: string) => url.split('#')[0]

const isFragmentNavigation = (url: string) => url.includes('#') && withoutHash(url) === withoutHash(location.href)

/**
 * Go to another page without asking "Leave site?" first.
 */
export const navigateToUrl = (url: string) => {
  leavingOnPurpose = !isFragmentNavigation(new URL(url, location.href).href)
  location.assign(url)
}

/**
 * Force reloading window regardless of "Confirm before reload" setting.
 * This is handy for certain cases, for example Last.fm connect/disconnect.
 */
export const forceReloadWindow = (): void => {
  if (window.RUNNING_UNIT_TESTS) {
    return
  }

  leavingOnPurpose = true
  window.location.reload()
}

export const copyText = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
  } catch (error: unknown) {
    logger.warn('Failed to copy text to clipboard using navigator.clipboard.writeText()', error)

    let copyArea = document.querySelector<HTMLTextAreaElement>('#copyArea')

    if (!copyArea) {
      copyArea = document.createElement('textarea')
      copyArea.id = 'copyArea'
      document.body.appendChild(copyArea)
    }

    copyArea.style.position = 'absolute'
    copyArea.style.left = '0'
    copyArea.style.top = `${window.scrollY || document.documentElement.scrollTop}px`
    copyArea.value = text
    copyArea.focus()
    copyArea.select()
    document.execCommand('copy')
  }
}

export const getPlayableProp = <SK extends keyof Song, EK extends keyof Episode>(
  playable: Playable,
  songKey: SK,
  episodeKey: EK,
): Song[SK] | Episode[EK] => {
  return isSong(playable) ? playable[songKey] : playable[episodeKey]
}

export const isPlayableOnlyThroughSession = (playable?: Streamable | null) =>
  Boolean(playable && isSong(playable as Playable) && (playable as Song).only_through_session)

export const defineAsyncComponent = (loader: AsyncComponentLoader, loadingComponent?: Component) => {
  return baseDefineAsyncComponent({
    loader,
    loadingComponent: loadingComponent || LoadingComponent,
    errorComponent: () => null,
  })
}

export const flattenParams = <T extends object>(params: T): Record<string, string> => {
  const result: Record<string, string> = {}

  for (const [key, value] of Object.entries(params)) {
    if (Array.isArray(value)) {
      value.forEach((v, i) => (result[`${key}[${i}]`] = String(v)))
    } else if (value !== undefined && value !== null) {
      result[key] = String(value)
    }
  }

  return result
}

export const hasVisibleText = (html?: string | null) => {
  const container = document.createElement('div')
  container.innerHTML = html ?? ''

  return Boolean(container.textContent?.trim())
}
