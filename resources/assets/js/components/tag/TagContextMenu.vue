<template>
  <ul>
    <MenuItem @click="rename">Rename…</MenuItem>
    <MenuItem @click="destroy">Delete</MenuItem>
  </ul>
</template>

<script lang="ts" setup>
import { toRefs } from 'vue'
import { defineAsyncComponent } from '@/utils/helpers'
import { tagStore } from '@/stores/tagStore'
import { useContextMenu } from '@/composables/useContextMenu'
import { useDialogBox } from '@/composables/useDialogBox'
import { useMessageToaster } from '@/composables/useMessageToaster'
import { useModal } from '@/composables/useModal'
import { useRouter } from '@/composables/useRouter'

const props = defineProps<{ tag: Tag }>()
const { tag } = toRefs(props)

const RenameTagForm = defineAsyncComponent(() => import('@/components/tag/RenameTagForm.vue'))

const { MenuItem, trigger } = useContextMenu()
const { openModal } = useModal()
const { showConfirmDialog } = useDialogBox()
const { toastSuccess } = useMessageToaster()
const { getRouteParam, go, isCurrentScreen, url } = useRouter()

const rename = () => trigger(() => openModal<'RENAME_TAG_FORM'>(RenameTagForm, { tag: tag.value }))

const destroy = () =>
  trigger(async () => {
    if (!(await showConfirmDialog(`Delete the tag "${tag.value.name}"?`))) {
      return
    }

    await tagStore.delete(tag.value)
    toastSuccess(`Tag "${tag.value.name}" deleted.`)

    if (isCurrentScreen('Tag') && getRouteParam('id') === tag.value.id) {
      go(url('tags.index'))
    }
  })
</script>
