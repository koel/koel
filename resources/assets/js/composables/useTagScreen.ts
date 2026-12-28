import { computed, onBeforeUnmount, ref } from 'vue'
import { eventBus } from '@/utils/eventBus'
import { tagStore } from '@/stores/tagStore'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { usePageTitle } from '@/composables/usePageTitle'
import { useRouter } from '@/composables/useRouter'

export const useTagScreen = (screen: ScreenName) => {
  const { getRouteParam, go, onScreenActivated, triggerNotFound, url } = useRouter()
  const { handleHttpError } = useErrorHandler('dialog')

  const id = ref<Tag['id']>('')
  const tag = computed(() => tagStore.byId(id.value))

  usePageTitle().useScreenTitle(screen, () => tag.value?.name)

  let unmounted = false
  onBeforeUnmount(() => (unmounted = true))

  const handleFetchError = (error: unknown) => {
    if (unmounted) {
      return
    }

    handleHttpError(error, {
      403: () => triggerNotFound(),
      404: () => triggerNotFound(),
    })
  }

  const onTagShown = (refresh: () => unknown) => {
    const onTagsUpdated = () => {
      if (!tag.value) {
        go(url('tags.index'))
        return
      }

      refresh()
    }

    onScreenActivated(screen, () => {
      id.value = getRouteParam('id')
      refresh()
    })

    eventBus.on('TAGS_UPDATED', onTagsUpdated)
    onBeforeUnmount(() => eventBus.off('TAGS_UPDATED', onTagsUpdated))
  }

  return { id, tag, handleFetchError, onTagShown }
}
