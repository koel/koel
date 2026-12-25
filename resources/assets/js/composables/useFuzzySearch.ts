import type Fuse from 'fuse.js'
import type { Ref } from 'vue'
import { isRef, shallowRef, triggerRef, watch } from 'vue'

type Path<T> = T extends object
  ? {
      [K in keyof T]: `${Exclude<K, symbol>}${'' | `.${Path<T[K]>}`}`
    }[keyof T]
  : never

const FuseClass = shallowRef<typeof Fuse | null>(null)
let fuseLoading: Promise<void> | null = null

export const loadFuse = () => {
  fuseLoading ??= import('fuse.js')
    .then(({ default: loaded }) => {
      FuseClass.value = loaded
    })
    .catch(() => {
      fuseLoading = null
    })

  return fuseLoading
}

export const useFuzzySearch = <T>(items: T[] | Ref<T[]>, keys: Path<T>[] | string[]) => {
  let fuse: Fuse<T> | null = null
  const documents = shallowRef<T[]>([])
  let isIndexStale = true

  const setDocuments = (newDocuments: T[]) => {
    documents.value = newDocuments
    isIndexStale = true
    triggerRef(documents)
  }

  const ensureIndexIsFresh = (LoadedFuse: typeof Fuse, currentDocuments: T[]) => {
    if (!fuse) {
      fuse = new LoadedFuse<T>(currentDocuments, { keys })
    } else if (isIndexStale) {
      fuse.setCollection(currentDocuments)
    }

    isIndexStale = false

    return fuse
  }

  if (isRef<T[]>(items)) {
    setDocuments(items.value)
    watch(items, () => setDocuments(items.value), { deep: 1 })
  } else {
    setDocuments(items)
  }

  const search = (query: string | null) => {
    query = query?.trim() ?? null
    const currentDocuments = documents.value

    if (!query) {
      return currentDocuments
    }

    const LoadedFuse = FuseClass.value

    if (!LoadedFuse) {
      void loadFuse()
      return currentDocuments
    }

    return ensureIndexIsFresh(LoadedFuse, currentDocuments)
      .search(query)
      .map(result => result.item)
  }

  return {
    search,
    setDocuments,
  }
}
