<template>
  <MenuItem @click="openTagsForm">Tags…</MenuItem>
</template>

<script lang="ts" setup>
import { defineAsyncComponent } from '@/utils/helpers'
import { tagStore } from '@/stores/tagStore'
import { useContextMenu } from '@/composables/useContextMenu'
import { useModal } from '@/composables/useModal'

const props = defineProps<{ taggables: Taggable[] }>()

const EditTagsForm = defineAsyncComponent(() => import('@/components/tag/EditTagsForm.vue'))

const { MenuItem, trigger } = useContextMenu()
const { openModal } = useModal()

const openTagsForm = () =>
  trigger(async () =>
    openModal<'EDIT_TAGS_FORM'>(EditTagsForm, {
      taggables: props.taggables,
      tags: await tagStore.fetchShared(props.taggables),
    }),
  )
</script>
