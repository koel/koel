<template>
  <nav v-if="links.length" class="flex flex-wrap items-center gap-2" data-testid="lyrics-search-links">
    <span class="text-k-fg-70">Search lyrics on</span>
    <Btn
      v-for="link in links"
      :key="link.id"
      :data-service="link.id"
      :href="link.url"
      class="lyrics-link inline-flex items-center gap-2"
      rel="noopener noreferrer"
      size="small"
      tag="a"
      target="_blank"
      variant="neutral"
    >
      <img :src="link.logo" alt="" class="size-4 rounded-sm" />
      {{ link.name }}
    </Btn>
  </nav>
</template>

<script lang="ts" setup>
import { computed, toRef } from 'vue'
import { commonStore } from '@/stores/commonStore'

import geniusLogo from '@/../img/logos/genius.svg'
import azlyricsLogo from '@/../img/logos/azlyrics.svg'
import musixmatchLogo from '@/../img/logos/musixmatch.svg'
import lrclibLogo from '@/../img/logos/lrclib.svg'

import Btn from '@/components/ui/form/Btn.vue'

const props = defineProps<{ title: string; artist: string }>()

type SongNames = { artist: string; title: string }

const searchQuery = ({ artist, title }: SongNames) => encodeURIComponent(`${artist} ${title}`.trim())

const toAzLyricsSlug = (name: string) =>
  name
    .normalize('NFD')
    .toLowerCase()
    .replace(/[^a-z0-9]/g, '')

const services: Record<
  string,
  { name: string; logo: string; requiresArtist?: boolean; url: (names: SongNames) => string }
> = {
  genius: { name: 'Genius', logo: geniusLogo, url: names => `https://genius.com/search?q=${searchQuery(names)}` },
  azlyrics: {
    name: 'AZLyrics',
    logo: azlyricsLogo,
    requiresArtist: true,
    url: ({ artist, title }) =>
      `https://www.azlyrics.com/lyrics/${toAzLyricsSlug(artist.replace(/^the\s+/i, ''))}/${toAzLyricsSlug(title)}.html`,
  },
  musixmatch: {
    name: 'Musixmatch',
    logo: musixmatchLogo,
    url: names => `https://www.musixmatch.com/search?query=${searchQuery(names)}`,
  },
  lrclib: { name: 'LRCLIB', logo: lrclibLogo, url: names => `https://lrclib.net/search/${searchQuery(names)}` },
}

const enabledServiceIds = toRef(commonStore.state, 'lyrics_services')

const links = computed(() => {
  const title = props.title.trim()

  if (!title) {
    return []
  }

  const names = { artist: props.artist.trim(), title }

  return enabledServiceIds.value
    .filter(id => id in services && (names.artist || !services[id].requiresArtist))
    .map(id => ({ id, name: services[id].name, logo: services[id].logo, url: services[id].url(names) }))
})
</script>

<style lang="postcss" scoped>
@reference '@css/app.pcss';

.lyrics-link:hover {
  @apply bg-k-fg-20;
}
</style>
