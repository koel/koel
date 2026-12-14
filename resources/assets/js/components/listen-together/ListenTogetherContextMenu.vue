<template>
  <ul>
    <MenuItem @click="copyInviteLink">Copy Invite Link</MenuItem>
    <Separator />
    <MenuItem @click="leave">Leave</MenuItem>
    <template v-if="listenTogetherService.isHost()">
      <Separator />
      <MenuItem class="text-k-danger" @click="endForEveryone">End for Everyone</MenuItem>
    </template>
  </ul>
</template>

<script lang="ts" setup>
import { listenTogetherService } from '@/services/listenTogetherService'
import { copyText } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useDialogBox } from '@/composables/useDialogBox'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useMessageToaster } from '@/composables/useMessageToaster'

const { MenuItem, Separator, trigger } = useContextMenu()
const { showConfirmDialog } = useDialogBox()
const { toastSuccess } = useMessageToaster()
const { handleHttpError } = useErrorHandler()

const copyInviteLink = () =>
  trigger(async () => {
    await copyText(listenTogetherService.inviteLink())
    toastSuccess('Invite link copied.')
  })

const leave = () => trigger(() => listenTogetherService.leave())

const endForEveryone = () =>
  trigger(async () => {
    if (!(await showConfirmDialog('End the session for everyone?'))) {
      return
    }

    try {
      await listenTogetherService.endForEveryone()
    } catch (error: unknown) {
      handleHttpError(error)
    }
  })
</script>
