<template>
  <ScreenBase>
    <template #header>
      <ScreenHeader layout="collapsed" :disabled="loading">
        Tags

        <template #controls>
          <div class="flex gap-2">
            <ListFilter />

            <button
              v-koel-tooltip
              :disabled="loading"
              class="px-3.5 py-2 border rounded-md border-k-fg-10 disabled:opacity-50"
              title="Reload"
              type="button"
              @click.prevent="fetchTags"
            >
              <Icon :icon="faRotateRight" />
            </button>
          </div>
        </template>
      </ScreenHeader>
    </template>

    <ScreenEmptyState v-if="!loading && !tags.length">
      <template #icon>
        <Icon :icon="faTags" />
      </template>
      No tags yet.
    </ScreenEmptyState>

    <TransitionGroup v-else class="tag-list relative flex flex-wrap items-center gap-2.5" name="tag" tag="ul">
      <TagCard v-for="tag in displayedTags" :key="tag.id" :tag :size="getCountSize(tag.item_count, largestCount)" />
    </TransitionGroup>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faRotateRight, faTags } from '@fortawesome/free-solid-svg-icons'
import { computed, onMounted, provide, ref, toRef } from 'vue'
import { tagStore } from '@/stores/tagStore'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useFuzzySearch } from '@/composables/useFuzzySearch'
import { FilterKeywordsKey } from '@/config/symbols'
import { getCountSize } from '@/utils/genreSize'

import ScreenHeader from '@/components/ui/ScreenHeader.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ListFilter from '@/components/ui/ListFilter.vue'
import TagCard from '@/components/tag/TagCard.vue'

const { handleHttpError } = useErrorHandler()

const tags = toRef(tagStore.state, 'tags')
const keywords = ref('')
const loading = ref(false)

const fuzzy = useFuzzySearch<Tag>(tags, ['name'])

provide(FilterKeywordsKey, keywords)

const displayedTags = computed(() => (keywords.value ? fuzzy.search(keywords.value) : tags.value))

const largestCount = computed(() => Math.max(0, ...tags.value.map(tag => tag.item_count)))

const fetchTags = async () => {
  if (loading.value) {
    return
  }

  try {
    loading.value = true
    await tagStore.fetchAll()
  } catch (error: unknown) {
    handleHttpError(error)
  } finally {
    loading.value = false
  }
}

onMounted(fetchTags)
</script>

<style>
.tag-list {
  content-visibility: auto;
}

.tag-move,
.tag-enter-active,
.tag-leave-active {
  transition:
    transform 0.25s ease,
    opacity 0.25s ease;
}

.tag-enter-from,
.tag-leave-to {
  opacity: 0;
  transform: scale(0.8);
}

.tag-leave-active {
  position: absolute;
}

@media (prefers-reduced-motion: reduce) {
  .tag-move,
  .tag-enter-active,
  .tag-leave-active {
    transition: none;
  }
}
</style>
