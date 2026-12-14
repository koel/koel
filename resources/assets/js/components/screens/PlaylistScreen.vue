<template>
  <ScreenBase v-if="playlistId" :background-image="playlist?.cover || thumbnails[0]">
    <template #header>
      <ScreenHeader v-if="playlist" :disabled="loading" :layout="allPlayables.length ? 'expanded' : 'collapsed'">
        {{ playlist.name }}
        <p v-if="playlist.description" class="text-base text-k-fg-70 font-light">
          {{ playlist.description }}
        </p>

        <template #thumbnail>
          <PlaylistThumbnail :playlist>
            <ThumbnailStack v-if="!playlist.cover" :thumbnails />
          </PlaylistThumbnail>
        </template>

        <template v-if="filteredPlayables.length || playlist.is_collaborative" #meta>
          <UserAvatarStack v-if="collaborators.length" :users="collaborators" />
          <span>{{ pluralize(filteredPlayables, 'item') }}</span>
          <span v-if="showsFirstSmartPlaylistMatchesOnly" data-testid="smart-playlist-limit-notice">
            First {{ SMART_PLAYLIST_MATCH_LIMIT }} matches
          </span>
          <span>{{ duration }}</span>
        </template>

        <template #controls>
          <PlayableListControls
            :config="controlsConfig"
            @refresh="fetchDetails(true)"
            @play-all="playAll"
            @play-selected="playSelected"
          >
            <template v-if="ownsPlaylist" #after-play>
              <PlaylistRadioButton :source="playlist" />
            </template>

            <Btn variant="ghost" @click="requestContextMenu">
              <Icon :icon="faEllipsis" fixed-width />
              <span class="sr-only">More Actions</span>
            </Btn>
          </PlayableListControls>
        </template>
      </ScreenHeader>
      <ScreenHeaderSkeleton v-else role="status" aria-busy="true" aria-label="Loading" />
    </template>

    <PlayableListSkeleton v-if="loading" class="-m-6" role="status" aria-busy="true" aria-label="Loading" />
    <template v-else>
      <PlayableList
        v-if="filteredPlayables.length"
        ref="playableList"
        class="-m-6"
        @reorder="onReorder"
        @sort="sort"
        @press:delete="removeSelected"
        @press:enter="onPressEnter"
      />

      <ScreenEmptyState v-else>
        <template #icon>
          <Icon :icon="faFile" />
        </template>

        <template v-if="playlist?.is_smart">
          <p>
            No songs match the playlist's
            <LinkButton class="inline" variant="highlight" @click.prevent="editPlaylist">criteria</LinkButton>.
          </p>
        </template>
        <template v-else>
          The playlist is currently empty.
          <span class="block secondary">
            Drag content into its name in the sidebar, or right-click songs and choose Add To.
          </span>
        </template>
      </ScreenEmptyState>
    </template>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faFile } from '@fortawesome/free-regular-svg-icons'
import { faEllipsis } from '@fortawesome/free-solid-svg-icons'
import { computed, ref, watch } from 'vue'
import { eventBus } from '@/utils/eventBus'
import { pluralize } from '@/utils/formatters'
import { playlistStore } from '@/stores/playlistStore'
import { playableStore } from '@/stores/playableStore'
import { playlistCollaborationService } from '@/services/playlistCollaborationService'
import { playlistRadioService } from '@/services/playlistRadioService'
import { defineAsyncComponent } from '@/utils/helpers'
import { useRouter } from '@/composables/useRouter'
import { usePageTitle } from '@/composables/usePageTitle'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { usePlaylistContentManagement } from '@/composables/usePlaylistContentManagement'
import { usePlayableList } from '@/composables/usePlayableList'
import { usePlayableListControls } from '@/composables/usePlayableListControls'
import { usePersistedSort } from '@/composables/usePersistedSort'
import { useContextMenu } from '@/composables/useContextMenu'
import { useModal } from '@/composables/useModal'
import { useAuthorization } from '@/composables/useAuthorization'

import ScreenHeader from '@/components/ui/ScreenHeader.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import UserAvatarStack from '@/components/user/UserAvatarStack.vue'
import PlaylistThumbnail from '@/components/ui/PlaylistThumbnail.vue'
import PlaylistRadioButton from '@/components/playlist/PlaylistRadioButton.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenHeaderSkeleton from '@/components/ui/ScreenHeaderSkeleton.vue'
import PlayableListSkeleton from '@/components/playable/playable-list/PlayableListSkeleton.vue'
import Btn from '@/components/ui/form/Btn.vue'
import LinkButton from '@/components/ui/form/LinkButton.vue'

const ContextMenu = defineAsyncComponent(() => import('@/components/playlist/PlaylistContextMenu.vue'))
const EditPlaylistForm = defineAsyncComponent(() => import('@/components/playlist/EditPlaylistForm.vue'))
const EditSmartPlaylistForm = defineAsyncComponent(
  () => import('@/components/playlist/smart-playlist/EditSmartPlaylistForm.vue'),
)

// Since this component is responsible for all playlists, we keep track of the state for each,
// so that filter and sort settings are preserved when switching between them.
// Playlists and content are (re)fetched (and cached) by the stores on demand, so we don't need to keep them in state.
interface PlaylistScreenState {
  filterKeywords: string
  sortField: MaybeArray<PlayableListSortField> | null
  sortOrder: SortOrder | null
}

const { triggerNotFound, getRouteParam, isCurrentScreen, onScreenActivated, go, url } = useRouter()
const { openContextMenu } = useContextMenu()
const { openModal } = useModal()

const states = new Map<Playlist['id'], PlaylistScreenState>()

const playlistId = ref<Playlist['id']>()
let contentOutdated = false
const { getSavedSort, saveSort } = usePersistedSort(() => `playlist-${playlistId.value}`, null)

const blankState = (): PlaylistScreenState => {
  return {
    filterKeywords: '',
    sortField: null,
    sortOrder: 'asc',
  }
}

const getCurrentPlaylistState = () => {
  const id = playlistId.value!

  if (!states.has(id)) {
    states.set(id, { filterKeywords: '', ...getSavedSort() })
  }

  return states.get(id)!
}

let currentState = blankState()
const allPlayables = ref<Playable[]>([])
const collaborators = ref<PlaylistCollaborator[]>([])

const playlist = ref<Playlist>()
const loading = ref(false)

const { currentUser } = useAuthorization()
const ownsPlaylist = computed(() => playlist.value?.owner_id === currentUser.value?.id)

const SMART_PLAYLIST_MATCH_LIMIT = 500

const showsFirstSmartPlaylistMatchesOnly = computed(
  () => playlist.value?.is_smart && allPlayables.value.length >= SMART_PLAYLIST_MATCH_LIMIT,
)

usePageTitle().useScreenTitle('Playlist', () => playlist.value?.name)

const {
  PlayableList,
  ThumbnailStack,
  playables: filteredPlayables,
  playableList,
  duration,
  thumbnails,
  selectedPlayables,
  context,
  filterKeywords,
  onPressEnter,
  playAll,
  playSelected,
  sort: baseSort,
  config: listConfig,
} = usePlayableList(allPlayables, { type: 'Playlist' })

const { PlayableListControls, config: controlsConfig } = usePlayableListControls('Playlist')
const { removeFromPlaylist } = usePlaylistContentManagement()

watch(filterKeywords, keywords => {
  // keep track of the keywords in the state
  currentState.filterKeywords = keywords
})

const sort = (field: MaybeArray<PlayableListSortField> | null, order: SortOrder) => {
  listConfig.reorderable = field === 'position' && !playlist.value?.is_smart

  currentState.sortField = field
  currentState.sortOrder = order

  if (playlistId.value) {
    saveSort(field, order)
  }

  // We always call the base sort function, which will handle the actual sorting logic.
  // For the 'position' field, which actually doesn't use the base sort function, we call it anyway
  // to properly keep track of sortField and sortOrder in useSongList, ensuring the UI reflects these correctly.
  baseSort(field, order)

  if (field === 'position') {
    // To sort by position, we simply re-assign the playable array from the playlist, which maintains the original order.
    allPlayables.value = playlist.value!.playables!
  }
}

const editPlaylist = () => {
  const p = playlist.value!
  p.is_smart
    ? openModal<'EDIT_SMART_PLAYLIST_FORM'>(EditSmartPlaylistForm, { playlist: p })
    : openModal<'EDIT_PLAYLIST_FORM'>(EditPlaylistForm, { playlist: p })
}

const removeSelected = async () => await removeFromPlaylist(playlist.value!, selectedPlayables.value)

const fetchDetails = async (refresh = false) => {
  const requestedPlaylist = playlist.value!

  try {
    loading.value = true

    const [playables, playlistCollaborators] = await Promise.all([
      playableStore.fetchForPlaylist(requestedPlaylist, refresh),
      requestedPlaylist.is_collaborative
        ? playlistCollaborationService.fetchCollaborators(requestedPlaylist)
        : Promise.resolve<PlaylistCollaborator[]>([]),
    ])

    if (requestedPlaylist !== playlist.value) {
      return
    }

    allPlayables.value = playables
    collaborators.value = playlistCollaborators
  } catch (error: unknown) {
    useErrorHandler().handleHttpError(error)
  } finally {
    if (requestedPlaylist === playlist.value) {
      loading.value = false
    }
  }
}

let displayedSelectionOrder: Playlist['order'] = null

const defaultSortField = () => (playlist.value!.is_smart && !playlist.value!.order ? 'title' : 'position')

const onReorder = (target: Playable, placement: Placement) => {
  playlistStore.moveItemsInPlaylist(playlist.value!, selectedPlayables.value, target, placement)
}

watch(playlistId, async id => {
  if (!id) {
    return
  }

  playlist.value = playlistStore.byId(id)

  if (!playlist.value) {
    return triggerNotFound()
  }

  context.entity = playlist.value

  if (ownsPlaylist.value) {
    playlistRadioService.fetchLink(playlist.value).catch(useErrorHandler().handleHttpError)
  }

  // reset this config value to its default to not cause rows to be mal-rendered
  listConfig.collaborative = false

  // Make sure this value isn't shared among different playlists.
  selectedPlayables.value = []

  currentState = getCurrentPlaylistState()

  // (re)apply the filter based on the current state's keywords
  filterKeywords.value = currentState.filterKeywords

  await fetchDetails(playlist.value.is_smart)

  listConfig.reorderable = currentState.sortField === 'position' && !playlist.value.is_smart
  listConfig.collaborative = playlist.value.is_collaborative
  listConfig.hasCustomOrderSort = !playlist.value.is_smart || Boolean(playlist.value.order)
  displayedSelectionOrder = playlist.value.order

  currentState.sortField ??= defaultSortField()
  currentState.sortOrder ??= 'asc'

  sort(currentState.sortField, currentState.sortOrder)
})

const onPlaylistUpdated = async () => {
  const updatedPlaylist = playlist.value!

  await fetchDetails()

  if (updatedPlaylist !== playlist.value || updatedPlaylist.order === displayedSelectionOrder) {
    return
  }

  displayedSelectionOrder = updatedPlaylist.order
  listConfig.hasCustomOrderSort = Boolean(updatedPlaylist.order)

  sort(defaultSortField(), 'asc')
}

onScreenActivated('Playlist', () => {
  const id = getRouteParam('id')!

  if (id === playlistId.value && (playlist.value?.is_smart || contentOutdated)) {
    contentOutdated = false
    fetchDetails(true)
  }

  playlistId.value = id
})

const requestContextMenu = (event: MouseEvent) =>
  openContextMenu<'PLAYLIST'>(ContextMenu, event, {
    playlist: playlist.value!,
  })

const refreshChangedContent = async () => {
  if (isCurrentScreen('Playlist')) {
    await fetchDetails(true)
    return
  }

  contentOutdated = true
}

eventBus
  .on('PLAYLIST_UPDATED', async ({ id }) => id === playlistId.value && (await onPlaylistUpdated()))
  .on('PLAYLIST_COLLABORATOR_REMOVED', async ({ id }) => id === playlistId.value && (await onPlaylistUpdated()))
  .on('PLAYLIST_CONTENT_REMOVED', async ({ id }) => {
    if (id === playlistId.value) {
      allPlayables.value = playlist.value!.playables!
    }
  })
  .on('PLAYLIST_CONTENT_CHANGED', async id => id === playlistId.value && (await refreshChangedContent()))
  .on('LIBRARY_CHANGED', refreshChangedContent)
  .on('PLAYLIST_DELETED', async ({ id }) => id === playlistId.value && go(url('home')))
</script>

<style lang="postcss" scoped>
:deep(.meta) > *:not(:first-child)::before {
  content: '•';
  margin: 0 0.25em 0 0;
}
</style>
