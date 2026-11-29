<template>
  <form name="edit-song" class="max-w-[540px]" @submit.prevent="handleSubmit" @keydown.esc="maybeClose">
    <header class="gap-4">
      <img :src="coverUrl" alt="" class="w-[84px] aspect-square object-cover object-center rounded-md" />
      <div class="flex-1 flex flex-col justify-center overflow-hidden">
        <h1 :class="{ mixed: editingMultipleSongs }">{{ displayedTitle }}</h1>
        <h2 :class="{ mixed: !allSongsAreFromSameArtist && !data.artist_name }" data-testid="displayed-artist-name">
          {{ displayedArtistName }}
        </h2>
        <h2 :class="{ mixed: !allSongsAreInSameAlbum && !data.album_name }" data-testid="displayed-album-name">
          {{ displayedAlbumName }}
        </h2>
      </div>
    </header>

    <Tabs class="flex-1 mt-4">
      <TabList v-if="editingOnlyOneSong">
        <TabButton
          id="editSongTabDetails"
          :selected="currentTab === 'details'"
          aria-controls="editSongPanelDetails"
          @click="currentTab = 'details'"
        >
          Details
        </TabButton>
        <TabButton
          id="editSongTabLyrics"
          :selected="currentTab === 'lyrics'"
          aria-controls="editSongPanelLyrics"
          data-testid="edit-song-lyrics-tab"
          @click="currentTab = 'lyrics'"
        >
          Lyrics
        </TabButton>
      </TabList>

      <TabPanelContainer class="flex-1 flex flex-col">
        <TabPanel
          v-show="currentTab === 'details'"
          id="editSongPanelDetails"
          aria-labelledby="editSongTabDetails"
          class="space-y-5"
        >
          <FormRow v-if="editingOnlyOneSong">
            <template #label>Title</template>
            <TextInput v-model="data.title" v-koel-focus data-testid="title-input" name="title" />
          </FormRow>

          <FormRow :cols="2">
            <FormRow>
              <template #label>Artist</template>
              <TextInput
                v-model="data.artist_name"
                :placeholder="inputPlaceholder"
                data-testid="artist-input"
                name="artist"
              />
            </FormRow>

            <FormRow>
              <template #label>Album Artist</template>
              <TextInput
                v-model="data.album_artist_name"
                :placeholder="inputPlaceholder"
                data-testid="albumArtist-input"
                name="album_artist"
              />
            </FormRow>
          </FormRow>

          <FormRow>
            <template #label>Album</template>
            <TextInput
              v-model="data.album_name"
              :placeholder="inputPlaceholder"
              data-testid="album-input"
              name="album"
            />
          </FormRow>

          <FormRow :cols="2">
            <FormRow>
              <template #label>Track</template>
              <TextInput
                v-model="data.track"
                :placeholder="inputPlaceholder"
                data-testid="track-input"
                min="1"
                name="track"
                type="number"
              />
            </FormRow>
            <FormRow>
              <template #label>Disc</template>
              <TextInput
                v-model="data.disc"
                :placeholder="inputPlaceholder"
                data-testid="disc-input"
                min="1"
                name="disc"
                type="number"
              />
            </FormRow>
          </FormRow>

          <FormRow :cols="2">
            <div class="flex flex-col gap-1.5 text-k-fg">
              <label for="editSongGenre">Genre</label>
              <TagInput
                id="editSongGenre"
                v-model="genreTags"
                :placeholder="inputPlaceholder"
                :suggestions="genres"
                name="genre"
              />
            </div>
            <FormRow>
              <template #label>Year</template>
              <TextInput
                v-model="data.year"
                :placeholder="inputPlaceholder"
                data-testid="year-input"
                name="year"
                type="number"
              />
            </FormRow>
          </FormRow>
        </TabPanel>

        <TabPanel
          v-if="editingOnlyOneSong"
          v-show="currentTab === 'lyrics'"
          id="editSongPanelLyrics"
          aria-labelledby="editSongTabLyrics"
          class="flex-1 flex flex-col gap-3"
        >
          <LyricsSearchLinks :artist-name="data.artist_name ?? ''" :title="data.title ?? ''" />
          <TextArea
            v-model="data.lyrics"
            v-koel-focus
            class="grow shrink-0 min-h-48"
            data-testid="lyrics-input"
            name="lyrics"
          />
        </TabPanel>
      </TabPanelContainer>
    </Tabs>

    <footer>
      <Btn :disabled="loading" type="submit">Update</Btn>
      <Btn variant="neutral" class="btn-cancel" @click.prevent="maybeClose">Cancel</Btn>
    </footer>
  </form>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import { pluralize } from '@/utils/formatters'
import { eventBus } from '@/utils/eventBus'
import type { SongUpdateData, SongUpdateResult } from '@/stores/playableStore'
import { playableStore as songStore } from '@/stores/playableStore'
import { genres } from '@/config/genres'
import { useForm } from '@/composables/useForm'
import { useBranding } from '@/composables/useBranding'

import Btn from '@/components/ui/form/Btn.vue'
import TextInput from '@/components/ui/form/TextInput.vue'
import TagInput from '@/components/ui/form/TagInput.vue'
import TextArea from '@/components/ui/form/TextArea.vue'
import FormRow from '@/components/ui/form/FormRow.vue'
import Tabs from '@/components/ui/tabs/Tabs.vue'
import TabList from '@/components/ui/tabs/TabList.vue'
import TabButton from '@/components/ui/tabs/TabButton.vue'
import TabPanel from '@/components/ui/tabs/TabPanel.vue'
import TabPanelContainer from '@/components/ui/tabs/TabPanelContainer.vue'
import LyricsSearchLinks from '@/components/playable/LyricsSearchLinks.vue'

const props = withDefaults(defineProps<{ songs: Song[]; initialTab?: EditSongFormTabName }>(), {
  initialTab: 'details',
})

const emit = defineEmits<{ (e: 'close'): void }>()
const songs = props.songs
const currentTab = ref(props.initialTab)

const close = () => emit('close')

const { cover: defaultCover } = useBranding()

const editingOnlyOneSong = songs.length === 1
const editingMultipleSongs = !editingOnlyOneSong
const inputPlaceholder = editingMultipleSongs ? 'Leave unchanged' : ''

const allSongsShareSameValue = (key: keyof Song) =>
  editingMultipleSongs ? new Set(songs.map(song => song[key])).size === 1 : true

const allSongsAreFromSameArtist = allSongsShareSameValue('artist_name')
const allSongsAreInSameAlbum = allSongsShareSameValue('album_id')
const coverUrl = allSongsAreInSameAlbum ? songs[0].album_cover || defaultCover : defaultCover

const initialValues: SongUpdateData = {
  album_name: allSongsAreInSameAlbum ? songs[0].album_name : '',
  artist_name: allSongsAreFromSameArtist ? songs[0].artist_name : '',
  album_artist_name: '',
  track: allSongsShareSameValue('track') && songs[0].track !== 0 ? songs[0].track : null,
  disc: allSongsShareSameValue('disc') && songs[0].disc !== 0 ? songs[0].disc : null,
  year: allSongsShareSameValue('year') ? songs[0].year : null,
  genre: allSongsShareSameValue('genre') ? songs[0].genre : '',
  ...(editingOnlyOneSong
    ? {
        title: allSongsShareSameValue('title') ? songs[0].title : '',
        lyrics: editingOnlyOneSong ? songs[0].lyrics : '',
      }
    : {}),
}

if (allSongsAreInSameAlbum && allSongsAreFromSameArtist && songs[0].album_artist_id === songs[0].artist_id) {
  // If the album artist(s) is the same as the artist(s), we set the value as empty to not confuse the user
  // and make it less error-prone.
  initialValues.album_artist_name = ''
} else {
  initialValues.album_artist_name = allSongsShareSameValue('album_artist_name') ? songs[0].album_artist_name : ''
}

const initialAlbumArtistName = initialValues.album_artist_name

const withoutUntouchedAlbumArtist = ({ album_artist_name, ...otherData }: SongUpdateData): SongUpdateData =>
  album_artist_name === initialAlbumArtistName ? otherData : { ...otherData, album_artist_name }

const { data, loading, handleSubmit, maybeClose } = useForm<SongUpdateData>({
  initialValues,
  toast: {
    loading: 'Updating…',
    success: `Updated ${pluralize(songs, 'song')}.`,
  },
  onSubmit: async data => await songStore.updateSongs(songs, withoutUntouchedAlbumArtist(data)),
  onSuccess: (result: SongUpdateResult) => {
    eventBus.emit('SONGS_UPDATED', result)
    close()
  },
  onClose: close,
})

const genreTags = computed({
  get: () =>
    (data.genre ?? '')
      .split(',')
      .map(genre => genre.trim())
      .filter(Boolean),
  set: (tags: string[]) => {
    data.genre = tags.join(', ')
  },
})

const displayedTitle = computed(() => (editingOnlyOneSong ? data.title : `${songs.length} songs selected`))

const displayedArtistName = computed(() => {
  return allSongsAreFromSameArtist || data.artist_name ? data.artist_name : 'Mixed Artists'
})

const displayedAlbumName = computed(() =>
  allSongsAreInSameAlbum || data.album_name ? data.album_name : 'Mixed Albums',
)
</script>

<style lang="postcss" scoped>
@reference '@css/app.pcss';
.mixed {
  @apply text-k-fg-50;
}
</style>
