<template>
  <ul>
    <MenuItem @click="play">Play</MenuItem>
    <MenuItem @click="shuffle">Shuffle</MenuItem>
    <MenuItem @click="addToQueue">Add to Queue</MenuItem>
    <MenuItem v-if="canShare">
      Share
      <template #subMenuItems>
        <MenuItem v-if="allowEmbedding" @click="showEmbedModal">Embed…</MenuItem>
        <MenuItem v-if="canShowCollaboration" @click="showCollaborationModal">Collaborate…</MenuItem>
        <MenuItem v-if="canBroadcast" @click="broadcast">Broadcast as Radio</MenuItem>
        <MenuItem v-if="canCopyRadioLink" @click="copyRadioLink">Copy Radio Link</MenuItem>
      </template>
    </MenuItem>
    <template v-if="allowDownload">
      <Separator />
      <MenuItem @click="download">Download</MenuItem>
    </template>
    <ContextMenuOfflineItem :playables="playlistSongs" :collection-name="playlist.name" />
    <template v-if="canMoveOutOfFolder">
      <Separator />
      <MenuItem @click="moveOutOfFolder">Move Out of Folder</MenuItem>
    </template>
    <template v-if="canEditPlaylist || canDeletePlaylist">
      <Separator />
      <MenuItem v-if="canEditPlaylist" @click="edit">Edit…</MenuItem>
      <MenuItem v-if="canDeletePlaylist" @click="destroy">Delete</MenuItem>
    </template>
  </ul>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, toRef, toRefs } from 'vue'
import { eventBus } from '@/utils/eventBus'
import { useContextMenu } from '@/composables/useContextMenu'
import { useModal } from '@/composables/useModal'
import { useMessageToaster } from '@/composables/useMessageToaster'
import { usePolicies } from '@/composables/usePolicies'
import { useKoelPlus } from '@/composables/useKoelPlus'
import { useAuthorization } from '@/composables/useAuthorization'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { playlistFolderStore } from '@/stores/playlistFolderStore'
import { playlistStore } from '@/stores/playlistStore'
import { useDialogBox } from '@/composables/useDialogBox'
import { commonStore } from '@/stores/commonStore'
import { useDownload } from '@/composables/useDownload'
import { usePlayCollection } from '@/composables/usePlayCollection'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { playlistRadioService } from '@/services/playlistRadioService'
import { copyText, defineAsyncComponent } from '@/utils/helpers'

import ContextMenuOfflineItem from '@/components/ui/context-menu/ContextMenuOfflineItem.vue'

const props = defineProps<{ playlist: Playlist }>()
const { playlist } = toRefs(props)

const EditPlaylistForm = defineAsyncComponent(() => import('@/components/playlist/EditPlaylistForm.vue'))
const EditSmartPlaylistForm = defineAsyncComponent(
  () => import('@/components/playlist/smart-playlist/EditSmartPlaylistForm.vue'),
)
const PlaylistCollaborationModal = defineAsyncComponent(
  () => import('@/components/playlist/PlaylistCollaborationModal.vue'),
)
const CreateEmbedForm = defineAsyncComponent(() => import('@/components/embed/CreateEmbedForm.vue'))

const { MenuItem, Separator, trigger } = useContextMenu()
const { openModal } = useModal()
const { toastWarning, toastSuccess } = useMessageToaster()
const { isPlus } = useKoelPlus()
const { currentUserCan } = usePolicies()
const { showConfirmDialog } = useDialogBox()
const { currentUser } = useAuthorization()

const allowDownload = toRef(commonStore.state, 'allows_download')
const allowEmbedding = computed(() => commonStore.state.allows_embedding && currentUserCan.createEmbeds())

const canEditPlaylist = computed(() => currentUserCan.editPlaylist(playlist.value))
const canDeletePlaylist = computed(() => currentUserCan.deletePlaylist(playlist.value))
const canMoveOutOfFolder = computed(() => playlist.value.folder_id !== null && canEditPlaylist.value)
const canShowCollaboration = computed(() => isPlus.value && !playlist.value?.is_smart)
const ownsPlaylist = computed(() => currentUser.value?.id === playlist.value.owner_id)
const canBroadcast = computed(() => ownsPlaylist.value && !playlistRadioService.isOnAir(playlist.value))
const canCopyRadioLink = computed(() => ownsPlaylist.value && playlistRadioService.isOnAir(playlist.value))
const canShare = computed(
  () => allowEmbedding.value || canShowCollaboration.value || canBroadcast.value || canCopyRadioLink.value,
)

const edit = () =>
  trigger(() => {
    const p = playlist.value
    p.is_smart
      ? openModal<'EDIT_SMART_PLAYLIST_FORM'>(EditSmartPlaylistForm, { playlist: p })
      : openModal<'EDIT_PLAYLIST_FORM'>(EditPlaylistForm, { playlist: p })
  })

const destroy = () =>
  trigger(async () => {
    if (await showConfirmDialog(`Delete the playlist "${playlist.value.name}"?`)) {
      await playlistStore.delete(playlist.value)
      toastSuccess(`Playlist "${playlist.value.name}" deleted.`)
      eventBus.emit('PLAYLIST_DELETED', playlist.value)
    }
  })

const { fromPlaylist } = useDownload()
const download = () => trigger(() => fromPlaylist(playlist.value))

const { playCollection } = usePlayCollection()

const playSongs = (shuffle: boolean) =>
  trigger(() =>
    playCollection(() => playableStore.fetchForPlaylist(playlist.value), {
      shuffle,
      emptyMessage: 'The playlist is empty.',
    }),
  )

const play = () => playSongs(false)
const shuffle = () => playSongs(true)

const addToQueue = () =>
  trigger(async () => {
    const songs = await playableStore.fetchForPlaylist(playlist.value)

    if (songs.length) {
      queueStore.queueAfterCurrent(songs)
      toastSuccess('Playlist added to queue.')
    } else {
      toastWarning('The playlist is empty.')
    }
  })

const moveOutOfFolder = () => trigger(() => playlistFolderStore.movePlaylistToFolder(playlist.value, null))

const showCollaborationModal = () =>
  trigger(() => openModal<'PLAYLIST_COLLABORATION'>(PlaylistCollaborationModal, { playlist: playlist.value }))
const broadcast = () =>
  trigger(async () => {
    try {
      await copyText(await playlistRadioService.start(playlist.value))
      toastSuccess('Radio link copied.')
    } catch (error: unknown) {
      useErrorHandler().handleHttpError(error)
    }
  })
const copyRadioLink = () =>
  trigger(async () => {
    await copyText(playlistRadioService.linkOf(playlist.value)!)
    toastSuccess('Radio link copied.')
  })

const showEmbedModal = () =>
  trigger(() => openModal<'CREATE_EMBED_FORM'>(CreateEmbedForm, { embeddable: playlist.value }))

const playlistSongs = ref<Playable[]>([])

onMounted(async () => {
  if (ownsPlaylist.value && !playlistRadioService.hasFetchedLink(playlist.value)) {
    playlistRadioService.fetchLink(playlist.value).catch(useErrorHandler().handleHttpError)
  }

  playlistSongs.value = await playableStore.fetchForPlaylist(playlist.value)
})
</script>
