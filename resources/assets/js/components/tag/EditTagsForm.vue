<template>
  <form name="edit-tags" class="md:w-[480px] min-w-full" @submit.prevent="handleSubmit" @keydown.esc="maybeClose">
    <header>
      <h1>Tags</h1>
    </header>

    <main>
      <TagInput v-model="data.names" v-koel-focus :suggestions name="tags" placeholder="Add tags" />
    </main>

    <footer>
      <Btn :disabled="loading" type="submit">Save</Btn>
      <Btn variant="neutral" @click.prevent="maybeClose">Cancel</Btn>
    </footer>
  </form>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { tagStore } from '@/stores/tagStore'
import { useForm } from '@/composables/useForm'

import Btn from '@/components/ui/form/Btn.vue'
import TagInput from '@/components/ui/form/TagInput.vue'

const props = defineProps<{ taggables: Taggable[]; tags: Tag[] }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const initialNames = props.tags.map(tag => tag.name)
const suggestions = computed(() => tagStore.state.tags.map(tag => tag.name))

const lacks = (names: Tag['name'][], name: Tag['name']) =>
  !names.some(candidate => candidate.toLowerCase() === name.toLowerCase())

const close = () => emit('close')

const { data, loading, handleSubmit, maybeClose } = useForm<{ names: Tag['name'][] }>({
  initialValues: {
    names: [...initialNames],
  },
  toast: {
    loading: 'Saving tags…',
    success: 'Tags saved.',
  },
  onSubmit: async ({ names }) =>
    await tagStore.updateTaggableTags(
      props.taggables,
      names.filter(name => lacks(initialNames, name)),
      initialNames.filter(name => lacks(names, name)),
    ),
  onSuccess: close,
  onClose: close,
})
</script>
