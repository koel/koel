<template>
  <SidebarSection>
    <template #header>
      <SidebarSectionHeader>Your Library</SidebarSectionHeader>
    </template>

    <ul class="menu">
      <SidebarItem :href="url('songs.index')" :active="isCurrentScreen('Songs')">
        <template #icon>
          <Icon :icon="faMusic" fixed-width />
        </template>
        All Songs
      </SidebarItem>
      <SidebarItem :href="url('albums.index')" :active="isCurrentScreen('Albums', 'Album')">
        <template #icon>
          <Icon :icon="faCompactDisc" fixed-width />
        </template>
        Albums
      </SidebarItem>
      <SidebarItem :href="url('artists.index')" :active="isCurrentScreen('Artists', 'Artist')">
        <template #icon>
          <MicVocalIcon :size="16" />
        </template>
        Artists
      </SidebarItem>
      <SidebarItem :href="url('genres.index')" :active="isCurrentScreen('Genres', 'Genre')">
        <template #icon>
          <GuitarIcon :size="16" />
        </template>
        Genres
      </SidebarItem>
      <SidebarItem
        :href="url('tags.index')"
        :active="
          isCurrentScreen('Tags', 'Tag', 'Tag.Songs', 'Tag.Albums', 'Tag.Artists', 'Tag.Podcasts', 'Tag.RadioStations')
        "
      >
        <template #icon>
          <Icon :icon="faTags" fixed-width />
        </template>
        Tags
      </SidebarItem>
      <YouTubeSidebarItem v-if="youtubeVideoTitle" data-testid="youtube" :active="isCurrentScreen('YouTube')">
        {{ youtubeVideoTitle }}
      </YouTubeSidebarItem>
      <SidebarItem
        v-if="showsPodcasts"
        :href="url('podcasts.index')"
        :active="isCurrentScreen('Podcasts', 'Podcast', 'Episode')"
      >
        <template #icon>
          <Icon :icon="faPodcast" fixed-width />
        </template>
        Podcasts
      </SidebarItem>
      <SidebarItem v-if="usesRadio" :href="url('radio-stations.index')" :active="isCurrentScreen('Radio.Stations')">
        <template #icon>
          <RadioIcon :size="16" />
        </template>
        Radio
      </SidebarItem>
      <SidebarItem :href="url('statistics')" :active="isCurrentScreen('Statistics')">
        <template #icon>
          <TrendingUpIcon :size="16" />
        </template>
        Statistics
      </SidebarItem>
      <SidebarItem v-if="supportsOffline" :href="url('offline-songs')" :active="isCurrentScreen('OfflineSongs')">
        <template #icon>
          <Icon :icon="faCloudArrowDown" fixed-width />
        </template>
        Available Offline
      </SidebarItem>
      <MediaBrowserMenuItem v-if="usesMediaBrowser" :active="isCurrentScreen('MediaBrowser')" />
    </ul>
  </SidebarSection>
</template>

<script lang="ts" setup>
import { faCloudArrowDown, faCompactDisc, faMusic, faPodcast, faTags } from '@fortawesome/free-solid-svg-icons'
import { GuitarIcon, MicVocalIcon, RadioIcon, TrendingUpIcon } from 'lucide-vue-next'
import { unescape } from 'lodash-es'
import { computed, ref, toRef } from 'vue'
import { useOfflinePlayback } from '@/composables/useOfflinePlayback'
import { eventBus } from '@/utils/eventBus'
import { useRouter } from '@/composables/useRouter'
import { commonStore } from '@/stores/commonStore'
import { usePolicies } from '@/composables/usePolicies'

import SidebarSection from '@/components/layout/main-wrapper/sidebar/SidebarSection.vue'
import SidebarSectionHeader from '@/components/layout/main-wrapper/sidebar/SidebarSectionHeader.vue'
import SidebarItem from '@/components/layout/main-wrapper/sidebar/SidebarItem.vue'
import YouTubeSidebarItem from '@/components/layout/main-wrapper/sidebar/YouTubeSidebarItem.vue'
import MediaBrowserMenuItem from '@/components/layout/main-wrapper/sidebar/MediaBrowserMenuItem.vue'

const youtubeVideoTitle = ref<string | null>(null)
const { url, isCurrentScreen } = useRouter()

const usesMediaBrowser = toRef(commonStore.state, 'uses_media_browser')
const usesPodcasts = toRef(commonStore.state, 'uses_podcasts')
const usesRadio = toRef(commonStore.state, 'uses_radio')
const { swReady, cachedSongCount } = useOfflinePlayback()
const supportsOffline = computed(() => swReady.value && cachedSongCount.value > 0)
const isDemo = window.KOEL.is_demo
const { currentUserCan } = usePolicies()
const showsPodcasts = computed(() => usesPodcasts.value && !isDemo && currentUserCan.addPodcast())

eventBus.on('PLAY_YOUTUBE_VIDEO', payload => (youtubeVideoTitle.value = unescape(payload.title)))
</script>
