<template>
  <div class="flex flex-col gap-3" data-testid="smart-playlist-selection">
    <div class="flex flex-wrap items-center gap-2">
      <label class="inline-flex items-center">
        <CheckBox v-model="limited" name="limited" />
        Limit to
      </label>

      <template v-if="limit">
        <TextInput
          v-model.number="limit.value"
          aria-label="Limit"
          class="w-24!"
          min="1"
          name="limit_value"
          required
          type="number"
        />

        <SelectBox v-model="limit.unit" aria-label="Limit unit" name="limit_unit">
          <option value="songs">songs</option>
          <option value="minutes">minutes</option>
          <option value="hours">hours</option>
        </SelectBox>
      </template>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <span>Selected by</span>

      <SelectBox v-model="selectedOrder" aria-label="Selected by" name="order">
        <option v-for="option in orders" :key="option.value" :value="option.value">{{ option.label }}</option>
      </SelectBox>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue'

import CheckBox from '@/components/ui/form/CheckBox.vue'
import SelectBox from '@/components/ui/form/SelectBox.vue'
import TextInput from '@/components/ui/form/TextInput.vue'

const limit = defineModel<SmartPlaylistLimit | null | undefined>('limit')
const order = defineModel<SmartPlaylistOrder | null | undefined>('order')

const orders: { value: SmartPlaylistOrder; label: string }[] = [
  { value: 'title', label: 'title' },
  { value: 'random', label: 'random' },
  { value: 'most_played', label: 'most played' },
  { value: 'least_played', label: 'least played' },
  { value: 'recently_added', label: 'most recently added' },
  { value: 'recently_played', label: 'most recently played' },
  { value: 'least_recently_played', label: 'least recently played' },
  { value: 'highest_rated', label: 'highest rated' },
]

const selectedOrder = computed({
  get: () => order.value ?? 'title',
  set: value => {
    order.value = value
  },
})

const limited = computed({
  get: () => Boolean(limit.value),
  set: enabled => {
    limit.value = enabled ? { value: 25, unit: 'songs' } : null
  },
})
</script>
