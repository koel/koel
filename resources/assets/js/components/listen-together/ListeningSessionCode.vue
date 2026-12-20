<template>
  <button
    class="flex items-center justify-center gap-2 px-3 py-1 rounded-md bg-k-highlight/15 hover:bg-k-highlight/25 text-k-highlight"
    data-testid="listen-together-code"
    title="Copy Code"
    type="button"
    @click="copy"
  >
    <span class="font-mono text-xl tracking-[0.3em]">{{ code }}</span>
    <CopyIcon :size="16" class="text-k-fg-70" />
  </button>
</template>

<script lang="ts" setup>
import { CopyIcon } from 'lucide-vue-next'
import { copyText } from '@/utils/helpers'
import { useMessageToaster } from '@/composables/useMessageToaster'

const { code } = defineProps<{ code: string }>()
const emit = defineEmits<{ (e: 'copied'): void }>()

const { toastSuccess } = useMessageToaster()

const copy = async () => {
  const copying = copyText(code)
  emit('copied')
  await copying
  toastSuccess('Code copied.')
}
</script>
