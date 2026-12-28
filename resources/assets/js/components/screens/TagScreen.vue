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
      <PlayableExcerptResultsBlock
        v-if="loading || songs.length"
        :playables="songs.slice(0, excerptLimit)"
        :searching="loading"
        data-testid="tagged-songs"
      >
        <template #actions>
          <Btn :href="url('tags.songs', { id })" rounded size="small" tag="a" variant="highlight">View All</Btn>
        </template>
      </PlayableExcerptResultsBlock>

      <AlbumExcerptResultsBlock
        v-if="loading || albums.length"
        :albums="albums.slice(0, excerptLimit)"
        :searching="loading"
        data-testid="tagged-albums"
      >
        <template #actions>
          <Btn :href="url('tags.albums', { id })" rounded size="small" tag="a" variant="highlight">View All</Btn>
        </template>
      </AlbumExcerptResultsBlock>

      <ArtistExcerptResultsBlock
        v-if="loading || artists.length"
        :artists="artists.slice(0, excerptLimit)"
        :searching="loading"
        data-testid="tagged-artists"
      >
        <template #actions>
          <Btn :href="url('tags.artists', { id })" rounded size="small" tag="a" variant="highlight">View All</Btn>
        </template>
      </ArtistExcerptResultsBlock>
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
import { computed, ref } from 'vue'
import { defineAsyncComponent } from '@/utils/helpers'
import { tagStore } from '@/stores/tagStore'
import { useContextMenu } from '@/composables/useContextMenu'
import { useRouter } from '@/composables/useRouter'
import { useTagScreen } from '@/composables/useTagScreen'

import AlbumExcerptResultsBlock from '@/components/screens/search/AlbumExcerptResultsBlock.vue'
import ArtistExcerptResultsBlock from '@/components/screens/search/ArtistExcerptResultsBlock.vue'
import Btn from '@/components/ui/form/Btn.vue'
import PlayableExcerptResultsBlock from '@/components/screens/search/PlayableExcerptResultsBlock.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenHeader from '@/components/ui/ScreenHeader.vue'

const TagContextMenu = defineAsyncComponent(() => import('@/components/tag/TagContextMenu.vue'))

const excerptLimit = 6

const { url } = useRouter()
const { id, tag, handleFetchError, onTagShown } = useTagScreen('Tag')
const { openContextMenu } = useContextMenu()

const loading = ref(false)
const songs = ref<Song[]>([])
const albums = ref<Album[]>([])
const artists = ref<Artist[]>([])

const isEmpty = computed(() => !songs.value.length && !albums.value.length && !artists.value.length)

const fetchExcerpts = async () => {
  const requestedId = id.value
  loading.value = true

  try {
    const [songPage, albumPage, artistPage] = await Promise.all([
      tagStore.paginateSongs(requestedId, { sort: 'title', order: 'asc', cursor: '' }),
      tagStore.paginateAlbums(requestedId, ''),
      tagStore.paginateArtists(requestedId, ''),
    ])

    if (id.value === requestedId) {
      songs.value = songPage.items
      albums.value = albumPage.items
      artists.value = artistPage.items
    }
  } catch (error: unknown) {
    handleFetchError(error)
  } finally {
    loading.value = false
  }
}

onTagShown(fetchExcerpts)

const requestContextMenu = (event: MouseEvent) => openContextMenu<'TAG'>(TagContextMenu, event, { tag: tag.value! })
</script>
