<template>
  <form name="join-listening-session" class="narrow" @submit.prevent="handleSubmit" @keydown.esc="close">
    <header class="items-center gap-4">
      <h1 class="flex-1">Listen Together Code</h1>
      <button class="w-8 h-8 rounded-full text-k-fg-70 hover:text-k-fg hover:bg-k-fg-5" type="button" @click="close">
        <Icon :icon="faTimes" fixed-width />
        <span class="sr-only">Close</span>
      </button>
    </header>

    <main>
      <FormRow>
        <OneTimeCodeInput ref="codeInput" v-model="data.code" alphanumeric @complete="handleSubmit" />
      </FormRow>
    </main>
  </form>
</template>

<script lang="ts" setup>
import { faTimes } from '@fortawesome/free-solid-svg-icons'
import { onMounted, useTemplateRef } from 'vue'
import { listenTogetherService } from '@/services/listenTogetherService'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useForm } from '@/composables/useForm'
import { useRouter } from '@/composables/useRouter'

import FormRow from '@/components/ui/form/FormRow.vue'
import OneTimeCodeInput from '@/components/auth/two-factor/OneTimeCodeInput.vue'

const emit = defineEmits<{ (e: 'close'): void }>()

const { go, url } = useRouter()
const codeInput = useTemplateRef<InstanceType<typeof OneTimeCodeInput>>('codeInput')

const close = () => emit('close')

const { data, handleSubmit } = useForm<{ code: string }>({
  initialValues: { code: '' },
  onSubmit: ({ code }) => listenTogetherService.joinWithCode(code),
  onSuccess: () => {
    close()
    go(url('queue'))
  },
  onError: error => useErrorHandler('dialog').handleHttpError(error, { 404: 'Invalid code.' }),
})

onMounted(() => codeInput.value?.focus())
</script>
