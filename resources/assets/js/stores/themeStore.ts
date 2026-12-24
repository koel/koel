import { uniqBy } from '@/utils/helpers'
import StyleObserver from 'style-observer'
import { reactive } from 'vue'
import { preferenceStore as preferences } from '@/stores/preferenceStore'
import { http } from '@/services/http'
import themes from '@/config/themes'
import { cache } from '@/services/cache'
import { pickReadableTextColor } from '@/utils/color'

export interface ThemeData {
  name: string
  font_family: string
  font_size: number
  bg_color: string
  fg_color: string
  highlight_color: string
  bg_image: string
}

const setHighlightForeground = (highlight: string) =>
  document.body.style.setProperty('--color-highlight-fg', pickReadableTextColor(highlight))

export const themeStore = {
  defaultProperties: {
    '--color-fg': undefined,
    '--color-bg': undefined,
    '--color-highlight': undefined,
    '--bg-image': undefined,
    '--bg-position': undefined,
    '--bg-attachment': undefined,
    '--bg-size': undefined,
    '--font-family': undefined,
    '--font-size': undefined,
  } as Record<ThemeableProperty, string | undefined>,

  state: reactive({
    themes,
  }),

  init(theme: Theme | Theme['id'] = 'classic') {
    for (const key in this.defaultProperties) {
      this.defaultProperties[key] = document.body.style.getPropertyValue(key)
    }

    // calculate and set the highlight foreground color
    const observer = new StyleObserver(([{ value }]) => setHighlightForeground(value))

    observer.observe(document.body, '--color-highlight')

    if (typeof theme === 'object' && theme.is_custom) {
      // custom theme from server. Add it to the list of themes.
      this.state.themes.push(theme)
    }

    this.setTheme(theme)

    const initialHighlight = getComputedStyle(document.body).getPropertyValue('--color-highlight').trim()

    if (initialHighlight) {
      setHighlightForeground(initialHighlight)
    }
  },

  get all() {
    return this.state.themes
  },

  setTheme(theme?: Theme | Theme['id']) {
    if (theme === undefined) {
      this.setTheme(this.getCurrentTheme())
      return
    }

    if (typeof theme === 'string') {
      theme = this.getThemeById(theme) ?? this.getDefaultTheme()
    }

    document.documentElement.setAttribute('data-theme', theme.id)
    const properties = { ...this.defaultProperties, ...(theme.properties ?? {}) }

    for (const key in properties) {
      document.body.style.setProperty(key, properties[key]) // overriding :root
    }

    preferences.theme = theme.id
  },

  setCoverColors(colors: { background: string; highlight: string } | null) {
    document.body.style.setProperty('--color-bg', colors?.background ?? this.defaultProperties['--color-bg'] ?? '')
    document.body.style.setProperty(
      '--color-highlight',
      colors?.highlight ?? this.defaultProperties['--color-highlight'] ?? '',
    )
  },

  isCurrentTheme(theme: Theme | Theme['id']) {
    const currentTheme = this.getCurrentTheme()
    return typeof theme === 'string' ? currentTheme.id === theme : currentTheme.id === theme.id
  },

  getThemeById(id: Theme['id']) {
    return this.state.themes.find(theme => theme.id === id)
  },

  getDefaultTheme() {
    return this.getThemeById('classic')!
  },

  getCurrentTheme() {
    return preferences.theme ? (this.getThemeById(preferences.theme) ?? this.getDefaultTheme()) : this.getDefaultTheme()
  },

  isValidTheme(id: Theme['id']) {
    return this.getThemeById(id) !== undefined
  },

  async store(data: ThemeData) {
    const theme = await http.post<Theme>('themes', data)
    this.state.themes.unshift(theme)
    cache.remove('custom-themes')

    return theme
  },

  async fetchCustomThemes() {
    const customThemes = await cache.remember('custom-themes', async () => await http.get<Theme[]>('themes'))
    this.state.themes = uniqBy(this.state.themes.concat(customThemes), 'id')
  },

  async destroy(theme: Theme) {
    if (!theme.is_custom) {
      return
    }

    const isCurrentTheme = this.isCurrentTheme(theme)

    await http.delete(`themes/${theme.id}`)
    this.state.themes = this.state.themes.filter(({ id }) => id !== theme.id)
    cache.remove('custom-themes')

    if (isCurrentTheme) {
      this.setTheme(this.getDefaultTheme())
    }
  },
}
