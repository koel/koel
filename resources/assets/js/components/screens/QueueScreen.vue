<template>
  <ScreenBase>
    <template #header>
      <ScreenHeader :layout="playables.length === 0 ? 'collapsed' : 'expanded'">
        Current Queue

        <template #thumbnail>
          <ThumbnailStack :thumbnails />
        </template>

        <template v-if="playables.length" #meta>
          <span>{{ pluralize(playables, 'item') }}</span>
          <span>{{ duration }}</span>
        </template>

        <template #controls>
          <PlayableListControls
            v-if="playables.length"
            :config
            @filter="applyFilter"
            @clear-queue="clearQueue"
            @play-all="playAll"
            @play-selected="playSelected"
          >
            <template #after-play>
              <ListenTogetherButton />
            </template>
          </PlayableListControls>
          <ListenTogetherButton v-else />
        </template>
      </ScreenHeader>
    </template>

    <PlayableListSkeleton v-if="loading" class="-m-6" role="status" aria-busy="true" aria-label="Loading" />
    <PlayableList
      v-else-if="playables.length"
      ref="playableList"
      class="-m-6"
      @reorder="onReorder"
      @press:delete="removeSelected"
      @press:enter="onPressEnter"
    />

    <ScreenEmptyState v-else>
      <template #icon>
        <Icon :icon="faCoffee" />
      </template>

      No songs queued.
      <span v-if="libraryNotEmpty" class="block secondary">
        How about
        <LinkButton class="start" variant="highlight" @click.prevent="shuffleSome">
          playing some random songs</LinkButton
        >?
      </span>
    </ScreenEmptyState>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faCoffee } from '@fortawesome/free-solid-svg-icons'
import { computed, nextTick, ref, toRef } from 'vue'
import { pluralize } from '@/utils/formatters'
import { commonStore } from '@/stores/commonStore'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { cache } from '@/services/cache'
import { useRouter } from '@/composables/useRouter'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { usePlayableList } from '@/composables/usePlayableList'
import { usePlayableListControls } from '@/composables/usePlayableListControls'
import { playback } from '@/services/playbackManager'
import { playbackService as queuePlayback } from '@/services/QueuePlaybackService'

import ScreenHeader from '@/components/ui/ScreenHeader.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import PlayableListSkeleton from '@/components/playable/playable-list/PlayableListSkeleton.vue'
import LinkButton from '@/components/ui/form/LinkButton.vue'
import ListenTogetherButton from '@/components/listen-together/ListenTogetherButton.vue'

const { go, onScreenActivated, url } = useRouter()

const {
  PlayableList,
  ThumbnailStack,
  playables,
  playableList,
  duration,
  thumbnails,
  selectedPlayables,
  playSelected,
  applyFilter,
} = usePlayableList(toRef(queueStore.state, 'playables'), { type: 'Queue' }, { reorderable: true, sortable: false })

const { PlayableListControls, config } = usePlayableListControls('Queue')

const loading = ref(false)
const libraryNotEmpty = computed(() => commonStore.state.song_count > 0)

const playAll = async (shuffle = true) => {
  playback().queueAndPlay(playables.value, shuffle)
  go(url('queue'))
}

const shuffleSome = async () => {
  try {
    loading.value = true
    await queueStore.fetchRandom()
    await playback().playFirstInQueue()
  } catch (error: unknown) {
    useErrorHandler('dialog').handleHttpError(error)
  } finally {
    loading.value = false
  }
}

const clearQueue = () => {
  playback().stop()
  queueStore.clear()
}

const removeSelected = async () => {
  if (!selectedPlayables.value.length) {
    return
  }

  await queuePlayback.removeFromQueue(selectedPlayables.value)
}

const onPressEnter = () => selectedPlayables.value.length && playback().play(selectedPlayables.value[0])

const onReorder = (target: Playable, placement: Placement) =>
  queueStore.move(selectedPlayables.value, target, placement)

onScreenActivated('Queue', async () => {
  if (!cache.get('playable-to-queue')) {
    return
  }

  let playable: Playable | undefined

  try {
    loading.value = true
    playable = await playableStore.resolve(cache.get('playable-to-queue')!)

    if (!playable) {
      throw new Error('Song not found')
    }
  } catch (error: unknown) {
    useErrorHandler('dialog').handleHttpError(error)
    return
  } finally {
    cache.remove('playable-to-queue')
    loading.value = false
  }

  queueStore.clearSilently()
  queueStore.queue(playable!)
})

onScreenActivated('Queue', async () => {
  if (!cache.hit('scroll-to-current-in-queue')) {
    return
  }

  cache.remove('scroll-to-current-in-queue')
  const current = queueStore.current

  if (!current) {
    return
  }

  await nextTick()
  playableList.value?.scrollToPlayable(current)
})
</script>
