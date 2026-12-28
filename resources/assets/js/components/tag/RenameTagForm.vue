<template>
  <form name="rename-tag" class="md:w-[420px] min-w-full" @submit.prevent="handleSubmit" @keydown.esc="maybeClose">
    <header>
      <h1>Rename Tag</h1>
    </header>

    <main>
      <FormRow>
        <TextInput v-model="data.name" v-koel-focus aria-label="Tag name" name="name" placeholder="Tag name" required />
      </FormRow>
    </main>

    <footer>
      <Btn :disabled="loading" type="submit">Save</Btn>
      <Btn variant="neutral" @click.prevent="maybeClose">Cancel</Btn>
    </footer>
  </form>
</template>

<script lang="ts" setup>
import { tagStore } from '@/stores/tagStore'
import { useForm } from '@/composables/useForm'
import { useRouter } from '@/composables/useRouter'

import Btn from '@/components/ui/form/Btn.vue'
import FormRow from '@/components/ui/form/FormRow.vue'
import TextInput from '@/components/ui/form/TextInput.vue'

const props = defineProps<{ tag: Tag }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const { getRouteParam, go, isCurrentScreen, url } = useRouter()

const close = () => emit('close')

const followMergedTag = (renamed: Tag) => {
  if (renamed.id !== props.tag.id && isCurrentScreen('Tag') && getRouteParam('id') === props.tag.id) {
    go(url('tags.show', { id: renamed.id }))
  }

  close()
}

const { data, loading, handleSubmit, maybeClose } = useForm<Pick<Tag, 'name'>>({
  initialValues: {
    name: props.tag.name,
  },
  toast: {
    loading: 'Renaming tag…',
    success: 'Tag renamed.',
  },
  onSubmit: async ({ name }) => await tagStore.rename(props.tag, name),
  onSuccess: followMergedTag,
  onClose: close,
})
</script>
