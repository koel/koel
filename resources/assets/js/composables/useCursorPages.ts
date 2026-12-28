import type { Ref } from 'vue'
import { computed, ref } from 'vue'

interface CursorPage<T> {
  items: T[]
  nextCursor: string | null
}

export const useCursorPages = <T>(
  fetchPage: (cursor: string) => Promise<CursorPage<T>>,
  onError: (error: unknown) => void,
) => {
  const items = ref([]) as Ref<T[]>
  const loading = ref(false)
  const cursor = ref<string | null>('')

  const showSkeletons = computed(() => loading.value && items.value.length === 0)
  const loadingMore = computed(() => loading.value && items.value.length > 0)

  let version = 0

  const fetchMore = async () => {
    if (cursor.value === null || loading.value) {
      return
    }

    const requestedVersion = version
    loading.value = true

    try {
      const page = await fetchPage(cursor.value)

      if (requestedVersion === version) {
        cursor.value = page.nextCursor
        items.value.push(...page.items)
      }
    } catch (error: unknown) {
      if (requestedVersion === version) {
        onError(error)
      }
    } finally {
      loading.value = false
    }

    if (requestedVersion !== version) {
      await refetchFromStart()
    }
  }

  const refetchFromStart = async () => {
    version++
    cursor.value = ''
    items.value = []

    await fetchMore()
  }

  return { items, loading, showSkeletons, loadingMore, fetchMore, refetchFromStart }
}
