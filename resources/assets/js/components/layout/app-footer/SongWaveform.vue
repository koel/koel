<template>
  <div v-if="waveform.length" class="song-waveform" data-testid="song-waveform">
    <canvas ref="canvas" class="block w-full h-full" />
  </div>
</template>

<script lang="ts" setup>
import { usePreferredReducedMotion, useRafFn, useResizeObserver } from '@vueuse/core'
import { ref, watch } from 'vue'
import { preferenceStore } from '@/stores/preferenceStore'
import { waveformService } from '@/services/waveformService'
import { useKoelPlus } from '@/composables/useKoelPlus'
import { KAMELEON_THEME_ID } from '@/config/themes'
import { cssColorToRgb } from '@/utils/color'
import type { Rgb } from '@/utils/color'
import { getCoverColor } from '@/utils/coverColor'
import { countWaveformPoints, drawWaveform, GLOW_ROOM, shapeLevels } from '@/utils/waveformCanvas'

const props = defineProps<{ song: Song; progress: number }>()

const SINK_DURATION = 180
const RISE_STAGGER = 320
const RISE_DURATION = 220

const glowRoom = `${GLOW_ROOM}px`

const { isPlus } = useKoelPlus()
const reducedMotion = usePreferredReducedMotion()

const canvas = ref<HTMLCanvasElement>()
const waveform = ref<number[]>([])

let cachedLevels: number[] = []
let levelsSource: number[] | null = null
let levelsCount = 0
let shownProgress = 0
let pausedness = 0
let sinkStartedAt: number | null = null
let riseStartedAt: number | null = null
const BLACK: Rgb = [0, 0, 0]

interface DrawnFrame {
  levels: number[]
  colors: { accent: Rgb; line: Rgb }
  width: number
  height: number
  pixelRatio: number
  dotX: number
  playedOpacity: number
}

let lastDrawnFrame: DrawnFrame | null = null

let colors: { accent: Rgb; line: Rgb } | null = null
let coverColor: string | null = null
let colorsReadAt = 0

const isPlaying = () => props.song.playback_state === 'Playing'
const easeTowards = (current: number, target: number, rate: number, seconds: number) =>
  current + (target - current) * Math.min(1, seconds * rate)

/**
 * The progress prop only updates a few times a second. While playing, move forward on our own by the
 * elapsed time and only nudge towards the prop, so the line fills smoothly; a seek still jumps quickly.
 */
const advanceProgress = (target: number, seconds: number) => {
  const drift = target - shownProgress

  if (Math.abs(drift) > 0.5) {
    return target
  }

  if (!isPlaying() || !props.song.length) {
    return easeTowards(shownProgress, target, 14, seconds)
  }

  const advanced = Math.min(1, shownProgress + seconds / props.song.length)

  return Math.abs(target - advanced) > 0.02
    ? easeTowards(advanced, target, 14, seconds)
    : easeTowards(advanced, target, 1.5, seconds)
}

const levelsForWidth = (width: number) => {
  const count = countWaveformPoints(width)

  if (waveform.value !== levelsSource || count !== levelsCount) {
    cachedLevels = waveformService.toBarLevels(waveform.value, count)
    levelsSource = waveform.value
    levelsCount = count
  }

  return cachedLevels
}

const growthAt = (now: number, count: number) => (bar: number) => {
  if (sinkStartedAt !== null) {
    return Math.max(0, 1 - (now - sinkStartedAt) / SINK_DURATION)
  }

  if (riseStartedAt === null) {
    return 1
  }

  const delay = (bar / count) * RISE_STAGGER
  const t = Math.min(1, Math.max(0, (now - riseStartedAt - delay) / RISE_DURATION))

  return 1 - Math.pow(1 - t, 3)
}

const refreshColors = (element: HTMLCanvasElement, now: number) => {
  if (colors && now - colorsReadAt < 1000) {
    return colors
  }

  const style = getComputedStyle(element)
  const accent = coverColor ?? style.getPropertyValue('--color-highlight').trim()
  const line = coverColor ?? style.getPropertyValue('--color-fg').trim()

  const readColors = { accent: cssColorToRgb(accent) ?? BLACK, line: cssColorToRgb(line) ?? BLACK }

  if (!colors || String([colors.accent, colors.line]) !== String([readColors.accent, readColors.line])) {
    colors = readColors
  }

  colorsReadAt = now

  return colors
}

const forgetColors = () => {
  colors = null
}

const isAnimatingLevels = (now: number) =>
  sinkStartedAt !== null || (riseStartedAt !== null && now - riseStartedAt < RISE_STAGGER + RISE_DURATION)

const isSettled = (now: number, target: number) =>
  !isPlaying() && pausedness > 0.999 && Math.abs(shownProgress - target) < 0.0001 && !isAnimatingLevels(now)

const looksLikeLastDrawnFrame = (frame: DrawnFrame) =>
  lastDrawnFrame !== null &&
  frame.levels === lastDrawnFrame.levels &&
  frame.colors === lastDrawnFrame.colors &&
  frame.width === lastDrawnFrame.width &&
  frame.height === lastDrawnFrame.height &&
  frame.pixelRatio === lastDrawnFrame.pixelRatio &&
  Math.abs(frame.dotX - lastDrawnFrame.dotX) < 0.5 &&
  Math.abs(frame.playedOpacity - lastDrawnFrame.playedOpacity) < 0.002

const render = (now: number, seconds: number) => {
  if (!canvas.value) {
    pause()
    return
  }

  const animated = reducedMotion.value !== 'reduce'

  const target = props.progress / 100

  if (animated) {
    shownProgress = advanceProgress(target, seconds)
    pausedness = easeTowards(pausedness, isPlaying() ? 0 : 1, 6, seconds)
  } else {
    shownProgress = target
    pausedness = isPlaying() ? 0 : 1
  }

  const width = canvas.value.clientWidth
  const pixelRatio = window.devicePixelRatio || 1

  const frame: DrawnFrame = {
    levels: levelsForWidth(width),
    colors: refreshColors(canvas.value, now),
    width,
    height: canvas.value.clientHeight,
    pixelRatio,
    dotX: shownProgress * width * pixelRatio,
    playedOpacity: 0.8 * (1 - pausedness * 0.55),
  }

  const levelsMoving = animated && isAnimatingLevels(now)

  if (!animated || levelsMoving || !looksLikeLastDrawnFrame(frame)) {
    drawWaveform(canvas.value, {
      levels: shapeLevels({
        levels: frame.levels,
        growth: animated ? growthAt(now, frame.levels.length) : () => 1,
      }),
      progress: shownProgress,
      playedOpacity: frame.playedOpacity,
      colors: frame.colors,
    })

    lastDrawnFrame = levelsMoving ? null : frame
  }

  if (!animated || isSettled(now, target)) {
    pause()
  }
}

const { pause, resume } = useRafFn(({ delta, timestamp }) => render(timestamp, Math.min(0.1, delta / 1000)), {
  immediate: false,
})

watch(canvas, element => {
  lastDrawnFrame = null

  if (element) {
    resume()
  } else {
    pause()
  }
})

useResizeObserver(canvas, resume)

watch([() => props.progress, () => props.song.playback_state, waveform], resume)

watch(
  () => preferenceStore.theme,
  () => {
    forgetColors()
    resume()
  },
)

watch(
  [() => props.song, () => preferenceStore.show_waveform],
  async ([song, showWaveform]) => {
    if (!isPlus.value || !showWaveform || song.loudness == null) {
      waveform.value = []
      return
    }

    sinkStartedAt = waveform.value.length ? performance.now() : null
    riseStartedAt = null
    resume()

    const fetchedWaveform = await waveformService.fetchWaveform(song).catch(() => [])

    if (props.song !== song || !preferenceStore.show_waveform) {
      return
    }

    waveform.value = fetchedWaveform
    shownProgress = props.progress / 100
    sinkStartedAt = null
    riseStartedAt = performance.now()
  },
  { immediate: true },
)

const usesKameleonTheme = () => preferenceStore.theme === KAMELEON_THEME_ID

watch(
  [() => props.song.album_cover, usesKameleonTheme],
  async ([cover, onKameleonTheme]) => {
    coverColor = null
    forgetColors()
    resume()

    if (!cover || !onKameleonTheme) {
      return
    }

    const color = await getCoverColor(cover)

    if (props.song.album_cover === cover && usesKameleonTheme()) {
      coverColor = color
      forgetColors()
      resume()
    }
  },
  { immediate: true },
)
</script>

<style scoped>
@reference '@css/app.css';
.song-waveform {
  @apply absolute inset-x-0 bottom-0 pointer-events-none;
  height: calc(80% + v-bind(glowRoom));
}

:fullscreen .song-waveform {
  @apply hidden;
}
</style>
