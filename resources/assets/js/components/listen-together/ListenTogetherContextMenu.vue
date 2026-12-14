<template>
  <ul>
    <MenuItem @click="copyInviteLink">Copy Invite Link</MenuItem>
    <Separator />
    <MenuItem @click="leave">Leave</MenuItem>
  </ul>
</template>

<script lang="ts" setup>
import { listenTogetherService } from '@/services/listenTogetherService'
import { copyText } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useMessageToaster } from '@/composables/useMessageToaster'

const { MenuItem, Separator, trigger } = useContextMenu()
const { toastSuccess } = useMessageToaster()

const copyInviteLink = () =>
  trigger(async () => {
    await copyText(listenTogetherService.inviteLink())
    toastSuccess('Invite link copied.')
  })

const leave = () => trigger(() => listenTogetherService.leave())
</script>
