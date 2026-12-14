<template>
  <form name="edit-smart-playlist" class="md:w-[560px]" @submit.prevent="handleSubmit" @keydown.esc="maybeClose">
    <header>
      <h1>Edit Smart Playlist</h1>
    </header>

    <main class="flex flex-col">
      <SmartPlaylistFormTabs v-model:rule-groups="ruleGroups" v-model:limit="data.limit" v-model:order="data.order">
        <PlaylistDetailsFields
          class="flex-1"
          v-model:name="data.name"
          v-model:folder-id="data.folder_id"
          v-model:folder-name="data.folder_name"
          v-model:description="data.description"
          v-model:cover="data.cover"
        />
      </SmartPlaylistFormTabs>
    </main>

    <footer>
      <Btn :disabled="loading || !ruleGroups.length" type="submit">Save</Btn>
      <Btn variant="neutral" class="btn-cancel" @click.prevent="maybeClose">Cancel</Btn>
    </footer>
  </form>
</template>

<script lang="ts" setup>
import { isEqual, pick } from 'lodash-es'
import { ref, toRaw } from 'vue'

import type { UpdatePlaylistData } from '@/stores/playlistStore'
import { playlistStore } from '@/stores/playlistStore'
import { eventBus } from '@/utils/eventBus'
import { useForm } from '@/composables/useForm'

import Btn from '@/components/ui/form/Btn.vue'
import PlaylistDetailsFields from '@/components/playlist/PlaylistDetailsFields.vue'
import SmartPlaylistFormTabs from '@/components/playlist/smart-playlist/SmartPlaylistFormTabs.vue'

const props = defineProps<{ playlist: Playlist }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const { playlist } = props

const ruleGroups = ref<SmartPlaylistRuleGroup[]>(structuredClone(toRaw(playlist.rules)))

const close = () => emit('close')

const { data, loading, handleSubmit, maybeClose } = useForm<UpdatePlaylistData>({
  initialValues: {
    ...pick(playlist, 'name', 'folder_id', 'description', 'cover'),
    folder_name: null,
    limit: playlist.limit ? { ...playlist.limit } : null,
    order: playlist.order ?? 'title',
  },
  isPristine: (original, current) => isEqual(original, current) && isEqual(ruleGroups.value, playlist.rules),
  toast: {
    loading: 'Saving playlist…',
    success: () => `Playlist "${playlist.name}" updated.`,
  },
  onSubmit: async data => {
    const formData = {
      ...structuredClone(toRaw(data)),
      rules: ruleGroups.value,
    }

    if (formData.cover === playlist.cover) {
      delete formData.cover
    }

    await playlistStore.update(playlist, formData)
  },
  onSuccess: () => {
    eventBus.emit('PLAYLIST_UPDATED', playlist)
    close()
  },
  onClose: close,
})
</script>

<style lang="postcss" scoped>
form {
  max-height: calc(100vh - 4rem);
}
</style>
