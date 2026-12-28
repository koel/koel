<template>
  <StarRating v-if="type === 'rating'" :rating="Number(value) || 0" class="self-center" @rate="value = $event" />

  <SelectBox v-else-if="type === 'boolean'" v-model="value" aria-label="Value" class="mr-5" name="value[]">
    <option :value="true">yes</option>
    <option :value="false">no</option>
  </SelectBox>

  <SelectBox v-else-if="type === 'playlist'" v-model="value" aria-label="Playlist" class="mr-5" name="value[]">
    <option v-for="playlist in standardPlaylists" :key="playlist.id" :value="playlist.id">{{ playlist.name }}</option>
  </SelectBox>

  <SelectBox v-else-if="type === 'tag'" v-model="value" aria-label="Tag" class="mr-5" name="value[]">
    <option v-for="tag in tags" :key="tag.id" :value="tag.id">{{ tag.name }}</option>
  </SelectBox>

  <TextInput v-else v-model="value" :type name="value[]" required />
</template>

<script lang="ts" setup>
import { computed, toRef, watch } from 'vue'
import type inputTypes from '@/config/smart-playlist/inputTypes'
import { playlistStore } from '@/stores/playlistStore'
import { tagStore } from '@/stores/tagStore'

import SelectBox from '@/components/ui/form/SelectBox.vue'
import StarRating from '@/components/ui/StarRating.vue'
import TextInput from '@/components/ui/form/TextInput.vue'

const props = defineProps<{ type: keyof typeof inputTypes }>()
const value = defineModel<any>()

const standardPlaylists = computed(() => playlistStore.state.playlists.filter(playlist => !playlist.is_smart))
const tags = toRef(tagStore.state, 'tags')

const defaultValueFor = (type: keyof typeof inputTypes) => {
  switch (type) {
    case 'rating':
      return 0
    case 'boolean':
      return true
    case 'playlist':
      return standardPlaylists.value[0]?.id ?? ''
    case 'tag':
      return tags.value[0]?.id ?? ''
    default:
      return ''
  }
}

watch(
  [toRef(props, 'type'), value],
  ([type]) => {
    if (value.value === '' || value.value === undefined) {
      value.value = defaultValueFor(type)
    }
  },
  { immediate: true },
)
</script>
