<template>
  <ScreenBase>
    <template #header>
      <ScreenHeader layout="collapsed">
        <template v-if="tag">
          <span class="font-thin">Tag:</span>
          {{ tag.name }}
        </template>

        <template v-if="tag" #controls>
          <Btn variant="ghost" @click="requestContextMenu">
            <Icon :icon="faEllipsis" fixed-width />
            <span class="sr-only">More Actions</span>
          </Btn>
        </template>
      </ScreenHeader>
    </template>

    <div v-if="loading || !isEmpty" class="space-y-8">
      <PlayableExcerptResultsBlock v-if="loading || items.songs.length" :playables="items.songs" :searching="loading" />
      <AlbumExcerptResultsBlock v-if="loading || items.albums.length" :albums="items.albums" :searching="loading" />
      <ArtistExcerptResultsBlock v-if="loading || items.artists.length" :artists="items.artists" :searching="loading" />
    </div>

    <ScreenEmptyState v-else>
      <template #icon>
        <Icon :icon="faTag" />
      </template>
      Nothing tagged.
    </ScreenEmptyState>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faEllipsis, faTag } from '@fortawesome/free-solid-svg-icons'
import { computed, onBeforeUnmount, ref } from 'vue'
import { defineAsyncComponent } from '@/utils/helpers'
import { eventBus } from '@/utils/eventBus'
import { tagStore, type TaggedItems } from '@/stores/tagStore'
import { useContextMenu } from '@/composables/useContextMenu'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { usePageTitle } from '@/composables/usePageTitle'
import { useRouter } from '@/composables/useRouter'

import AlbumExcerptResultsBlock from '@/components/screens/search/AlbumExcerptResultsBlock.vue'
import ArtistExcerptResultsBlock from '@/components/screens/search/ArtistExcerptResultsBlock.vue'
import Btn from '@/components/ui/form/Btn.vue'
import PlayableExcerptResultsBlock from '@/components/screens/search/PlayableExcerptResultsBlock.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenHeader from '@/components/ui/ScreenHeader.vue'

const TagContextMenu = defineAsyncComponent(() => import('@/components/tag/TagContextMenu.vue'))

const { getRouteParam, go, onScreenActivated, triggerNotFound, url } = useRouter()
const { openContextMenu } = useContextMenu()

const id = ref<Tag['id']>('')
const loading = ref(false)
const items = ref<TaggedItems>({ songs: [], albums: [], artists: [] })

const tag = computed(() => tagStore.byId(id.value))
const isEmpty = computed(() => !items.value.songs.length && !items.value.albums.length && !items.value.artists.length)

usePageTitle().useScreenTitle('Tag', () => tag.value?.name)

const fetchItems = async () => {
  loading.value = true

  try {
    items.value = await tagStore.fetchItems(id.value)
  } catch (error: unknown) {
    if ((error as any)?.status === 403 || (error as any)?.status === 404) {
      triggerNotFound()
      return
    }

    useErrorHandler('dialog').handleHttpError(error)
  } finally {
    loading.value = false
  }
}

const requestContextMenu = (event: MouseEvent) => openContextMenu<'TAG'>(TagContextMenu, event, { tag: tag.value! })

onScreenActivated('Tag', () => {
  id.value = getRouteParam('id')
  fetchItems()
})

const refetchItems = () => {
  if (!tag.value) {
    go(url('tags.index'))
    return
  }

  fetchItems()
}

eventBus.on('TAGS_UPDATED', refetchItems)

onBeforeUnmount(() => eventBus.off('TAGS_UPDATED', refetchItems))
</script>
