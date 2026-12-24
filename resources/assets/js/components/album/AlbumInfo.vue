<template>
  <AlbumArtistInfo :mode="mode" data-testid="album-info">
    <template #header>{{ album.name }}</template>

    <template #art>
      <AlbumThumbnail :entity="album" class="group" @contextmenu.prevent="requestContextMenu" />
    </template>

    <ParagraphSkeleton v-if="loading" role="status" aria-busy="true" aria-label="Loading" />

    <template v-if="!loading && info?.wiki">
      <div class="rich-text" v-html="info.wiki.full" />

      <TrackList v-if="info.tracks?.length" :album :tracks="info.tracks" class="mt-8" data-testid="album-info-tracks" />
    </template>

    <template v-if="!loading && info?.url" #footer>
      <a :href="info.url" rel="noopener" target="_blank">Source</a>
    </template>
  </AlbumArtistInfo>
</template>

<script lang="ts" setup>
import { ref, toRefs, watch } from 'vue'
import { encyclopediaService } from '@/services/encyclopediaService'
import { useThirdPartyServices } from '@/composables/useThirdPartyServices'
import { useContextMenu } from '@/composables/useContextMenu'
import { defineAsyncComponent, hasVisibleText } from '@/utils/helpers'

import AlbumThumbnail from '@/components/ui/album-artist/AlbumOrArtistThumbnail.vue'
import AlbumArtistInfo from '@/components/ui/album-artist/AlbumOrArtistInfo.vue'
import ParagraphSkeleton from '@/components/ui/ParagraphSkeleton.vue'

const props = withDefaults(defineProps<{ album: Album; mode?: EncyclopediaDisplayMode }>(), { mode: 'aside' })

const TrackList = defineAsyncComponent(() => import('@/components/album/AlbumTrackList.vue'))
const ContextMenu = defineAsyncComponent(() => import('@/components/album/AlbumContextMenu.vue'))

const { album, mode } = toRefs(props)

const emit = defineEmits<{ (e: 'empty'): void }>()

const { useMusicBrainz, useLastfm, useSpotify } = useThirdPartyServices()
const { openContextMenu } = useContextMenu()

const loading = ref(false)
const info = ref<AlbumInfo | null>(null)

watch(
  album,
  async () => {
    info.value = null

    if (useMusicBrainz.value || useLastfm.value || useSpotify.value || album.value.description) {
      loading.value = true
      info.value = await encyclopediaService.fetchForAlbum(album.value)
      loading.value = false

      if (!info.value?.wiki || (!hasVisibleText(info.value.wiki.full) && !info.value.tracks?.length)) {
        emit('empty')
      }
    }
  },
  { immediate: true, deep: true },
)

const requestContextMenu = (event: MouseEvent) =>
  openContextMenu<'ALBUM'>(ContextMenu, event, {
    album: album.value,
  })
</script>

<style lang="postcss" scoped>
@reference '@css/app.pcss';
:deep(.play-icon) {
  @apply scale-[3];
}
</style>
