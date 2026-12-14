<template>
  <ul>
    <MenuItem v-if="downloadable" @click="download">Download</MenuItem>
    <ContextMenuOfflineItem :playables collection-name="Favorites" />
    <Separator />
    <MenuItem v-if="allowEmbedding" @click="showEmbedModal">Embed…</MenuItem>
    <MenuItem v-if="isOnAir" @click="copyRadioLink">Copy Radio Link</MenuItem>
    <MenuItem v-else @click="broadcast">Broadcast as Radio</MenuItem>
  </ul>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { commonStore } from '@/stores/commonStore'
import { userStore } from '@/stores/userStore'
import { playlistRadioService } from '@/services/playlistRadioService'
import { copyText, defineAsyncComponent } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useDownload } from '@/composables/useDownload'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useMessageToaster } from '@/composables/useMessageToaster'
import { useModal } from '@/composables/useModal'
import { usePolicies } from '@/composables/usePolicies'

import ContextMenuOfflineItem from '@/components/ui/context-menu/ContextMenuOfflineItem.vue'

const props = defineProps<{ playables: Playable[] }>()

const CreateEmbedForm = defineAsyncComponent(() => import('@/components/embed/CreateEmbedForm.vue'))

const { MenuItem, Separator, trigger } = useContextMenu()
const { fromFavorites } = useDownload()
const { openModal } = useModal()
const { currentUserCan } = usePolicies()
const { toastSuccess } = useMessageToaster()

const allowEmbedding = computed(() => commonStore.state.allows_embedding && currentUserCan.createEmbeds())

const downloadable = computed(
  () =>
    commonStore.state.allows_download &&
    props.playables.length > 0 &&
    (props.playables.length === 1 || commonStore.state.supports_batch_downloading),
)

const isOnAir = computed(() => playlistRadioService.isOnAir('favorites'))

const download = () => trigger(() => fromFavorites())

const broadcast = () =>
  trigger(async () => {
    try {
      await copyText(await playlistRadioService.start('favorites'))
      toastSuccess('Radio link copied.')
    } catch (error: unknown) {
      useErrorHandler().handleHttpError(error)
    }
  })

const copyRadioLink = () =>
  trigger(async () => {
    await copyText(playlistRadioService.linkOf('favorites')!)
    toastSuccess('Radio link copied.')
  })

const showEmbedModal = () =>
  trigger(() =>
    openModal<'CREATE_EMBED_FORM'>(CreateEmbedForm, {
      embeddable: { type: 'favorites', owner_name: userStore.current.name },
    }),
  )
</script>
