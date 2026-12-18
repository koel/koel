<template>
  <div class="flex flex-wrap items-center gap-2" data-testid="smart-playlist-selection">
    <label class="inline-flex items-center gap-2">
      <input v-model="limited" class="size-4 appearance-auto accent-k-highlight" name="limited" type="checkbox" />
      Limit to
    </label>

    <fieldset :disabled="!limited" class="inline-flex flex-wrap items-center gap-2 disabled:opacity-40">
      <TextInput
        v-model.number="draft.value"
        aria-label="Limit"
        class="w-24!"
        min="1"
        name="limit_value"
        required
        type="number"
      />

      <SelectBox v-model="draft.unit" aria-label="Limit unit">
        <option value="songs">songs</option>
        <option value="minutes">minutes</option>
        <option value="hours">hours</option>
      </SelectBox>

      <span>selected by</span>

      <SelectBox v-model="draft.order" aria-label="Selected by">
        <option v-for="option in orders" :key="option.value" :value="option.value">{{ option.label }}</option>
      </SelectBox>
    </fieldset>
  </div>
</template>

<script lang="ts" setup>
import { reactive, ref, watch } from 'vue'

import SelectBox from '@/components/ui/form/SelectBox.vue'
import TextInput from '@/components/ui/form/TextInput.vue'

const limit = defineModel<SmartPlaylistLimit | null | undefined>('limit')
const order = defineModel<SmartPlaylistOrder | null | undefined>('order')

const orders: { value: SmartPlaylistOrder; label: string }[] = [
  { value: 'random', label: 'random' },
  { value: 'title', label: 'title' },
  { value: 'most_played', label: 'most played' },
  { value: 'least_played', label: 'least played' },
  { value: 'recently_added', label: 'most recently added' },
  { value: 'recently_played', label: 'most recently played' },
  { value: 'least_recently_played', label: 'least recently played' },
  { value: 'highest_rated', label: 'highest rated' },
]

const limited = ref(Boolean(limit.value))

const draft = reactive<{ value: number; unit: SmartPlaylistLimit['unit']; order: SmartPlaylistOrder }>({
  value: limit.value?.value ?? 25,
  unit: limit.value?.unit ?? 'songs',
  order: order.value ?? 'random',
})

watch([limited, draft], () => {
  limit.value = limited.value ? { value: draft.value, unit: draft.unit } : null
  order.value = limited.value ? draft.order : null
})
</script>
