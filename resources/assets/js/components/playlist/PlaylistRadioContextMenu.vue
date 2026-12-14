<template>
  <ul>
    <MenuItem @click="copyLink">Copy Link</MenuItem>
    <Separator />
    <MenuItem class="text-k-danger" @click="stop">Stop Broadcasting</MenuItem>
  </ul>
</template>

<script lang="ts" setup>
import { toRefs } from 'vue'
import { playlistRadioService } from '@/services/playlistRadioService'
import type { RadioSource } from '@/services/playlistRadioService'
import { copyText } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useDialogBox } from '@/composables/useDialogBox'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useMessageToaster } from '@/composables/useMessageToaster'

const props = defineProps<{ source: RadioSource }>()
const { source } = toRefs(props)

const { MenuItem, Separator, trigger } = useContextMenu()
const { showConfirmDialog } = useDialogBox()
const { toastSuccess } = useMessageToaster()
const { handleHttpError } = useErrorHandler()

const copyLink = () =>
  trigger(async () => {
    await copyText(playlistRadioService.linkOf(source.value)!)
    toastSuccess('Radio link copied.')
  })

const stop = () =>
  trigger(async () => {
    if (!(await showConfirmDialog('Stop broadcasting?'))) {
      return
    }

    try {
      await playlistRadioService.stop(source.value)
      toastSuccess('Radio stopped.')
    } catch (error: unknown) {
      handleHttpError(error)
    }
  })
</script>
