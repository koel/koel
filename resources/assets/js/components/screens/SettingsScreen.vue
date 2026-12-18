<template>
  <ScreenBase scrolls-itself>
    <template #header>
      <ScreenHeader>
        <span class="font-thin">Settings</span>
        <template v-if="currentSection">
          <span class="separator" aria-hidden="true" />
          <span class="sr-only">/</span>
          <span>{{ currentSection.label }}</span>
        </template>
      </ScreenHeader>
    </template>

    <div v-if="currentSection" class="flex flex-col md:flex-row flex-1 min-h-0">
      <SettingsSectionNav
        :model-value="currentSection.id"
        :panel-id="panelId"
        :section-groups
        :sections
        class="flex-none"
        @update:model-value="openSection"
      />

      <section
        :id="panelId"
        :key="currentSection.id"
        :aria-labelledby="`settingsSection-${currentSection.id}`"
        class="flex-1 min-w-0 min-h-0 overflow-auto scroll-mask-y p-6"
        role="tabpanel"
        tabindex="0"
      >
        <component :is="currentSection.component" v-bind="currentSection.props" />
      </section>
    </div>
  </ScreenBase>
</template>

<script lang="ts" setup>
import {
  BadgeCheckIcon,
  EyeOffIcon,
  CloudOffIcon,
  PaletteIcon,
  PlugIcon,
  QrCodeIcon,
  BlocksIcon,
  ShieldCheckIcon,
  SlidersHorizontalIcon,
  SparklesIcon,
  UserIcon,
  UsersIcon,
} from 'lucide-vue-next'
import type { Component } from 'vue'
import { computed, ref } from 'vue'
import { Filter } from '@/config/hooks'
import { applyFilters } from '@/hooks'
import { commonStore } from '@/stores/commonStore'
import { settingStore } from '@/stores/settingStore'
import { useBranding } from '@/composables/useBranding'
import { useKoelPlus } from '@/composables/useKoelPlus'
import { usePolicies } from '@/composables/usePolicies'
import { useRouter } from '@/composables/useRouter'
import { usePageTitle } from '@/composables/usePageTitle'
import { defineAsyncComponent } from '@/utils/helpers'

import ScreenHeader from '@/components/ui/ScreenHeader.vue'
import MusicFolderIcon from '@/components/ui/icons/MusicFolderIcon.vue'
import SubmarineIcon from '@/components/ui/icons/SubmarineIcon.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import SettingsSectionNav from '@/components/screens/settings/SettingsSectionNav.vue'
import MediaPathSettingGroup from '@/components/screens/settings/MediaPathSettingGroup.vue'
import BrandingSettingGroup from '@/components/screens/settings/BrandingSettingGroup.vue'
import AiSettingGroup from '@/components/screens/settings/AiSettingGroup.vue'
import ServicesSettingGroup from '@/components/screens/settings/ServicesSettingGroup.vue'
import UsersSettingGroup from '@/components/screens/settings/UsersSettingGroup.vue'

export interface SettingsTab {
  id: string
  label: string
  icon?: Component
  component: Component
  props?: Record<string, unknown>
}

export type ProfileTab = Omit<SettingsTab, 'props'>

export interface SettingsSectionGroup {
  id: 'account' | 'server'
  label: string
}

export interface SettingsSection extends SettingsTab {
  group: SettingsSectionGroup['id']
}

const ProfileSection = defineAsyncComponent(() => import('@/components/profile-preferences/ProfileSection.vue'))
const PreferencesForm = defineAsyncComponent(() => import('@/components/profile-preferences/PreferencesForm.vue'))
const ThemePreferences = defineAsyncComponent(
  () => import('@/components/profile-preferences/theme/ThemePreferences.vue'),
)
const Integrations = defineAsyncComponent(() => import('@/components/profile-preferences/Integrations.vue'))
const OfflineStorage = defineAsyncComponent(() => import('@/components/profile-preferences/OfflineStorage.vue'))
const HiddenSongs = defineAsyncComponent(() => import('@/components/profile-preferences/HiddenSongs.vue'))
const SubsonicCredentials = defineAsyncComponent(
  () => import('@/components/profile-preferences/SubsonicCredentials.vue'),
)
const SecuritySection = defineAsyncComponent(() => import('@/components/profile-preferences/SecuritySection.vue'))
const QRLogin = defineAsyncComponent(() => import('@/components/profile-preferences/QRLogin.vue'))

const { currentBranding } = useBranding()
const { isPlus } = useKoelPlus()
const { currentUserCan } = usePolicies()

const panelId = 'settingsPanel'

const accountSections: ProfileTab[] = [
  { id: 'profile', label: 'Profile', icon: UserIcon, component: ProfileSection },
  { id: 'preferences', label: 'Preferences', icon: SlidersHorizontalIcon, component: PreferencesForm },
  { id: 'themes', label: 'Themes', icon: PaletteIcon, component: ThemePreferences },
  { id: 'integrations', label: 'Integrations', icon: PlugIcon, component: Integrations },
  { id: 'offline', label: 'Offline', icon: CloudOffIcon, component: OfflineStorage },
  ...(isPlus.value ? [{ id: 'hidden-songs', label: 'Hidden Songs', icon: EyeOffIcon, component: HiddenSongs }] : []),
  { id: 'subsonic', label: 'Subsonic', icon: SubmarineIcon, component: SubsonicCredentials },
  { id: 'security', label: 'Security', icon: ShieldCheckIcon, component: SecuritySection },
  { id: 'qr', label: 'QR Login', icon: QrCodeIcon, component: QRLogin },
  ...applyFilters<ProfileTab[]>(Filter.ACCOUNT_SETTINGS_TABS, []),
]

const getInstallSettingSections = (): SettingsTab[] => {
  if (!currentUserCan.manageSettings()) {
    return []
  }

  const usesLocalStorage = commonStore.state.storage_driver === 'local'

  return [
    ...(usesLocalStorage
      ? [{ id: 'media-path', label: 'Media Path', icon: MusicFolderIcon, component: MediaPathSettingGroup }]
      : []),
    ...(isPlus.value
      ? [
          {
            id: 'branding',
            label: 'Branding',
            icon: BadgeCheckIcon,
            component: BrandingSettingGroup,
            props: { currentBranding },
          },
        ]
      : []),
    ...(settingStore.state.ai ? [{ id: 'ai', label: 'AI', icon: SparklesIcon, component: AiSettingGroup }] : []),
    { id: 'services', label: 'Services', icon: BlocksIcon, component: ServicesSettingGroup },
  ]
}

const getServerSections = (): SettingsTab[] =>
  applyFilters<SettingsTab[]>(Filter.SERVER_SETTINGS_TABS, [
    ...(currentUserCan.manageUsers()
      ? [{ id: 'users', label: 'Users', icon: UsersIcon, component: UsersSettingGroup }]
      : []),
    ...getInstallSettingSections(),
  ])

const sectionsInAllGroups: SettingsSection[] = [
  ...accountSections.map(section => ({ ...section, group: 'account' as const })),
  ...getServerSections().map(section => ({ ...section, group: 'server' as const })),
]

const sectionGroups = applyFilters<SettingsSectionGroup[]>(Filter.SETTINGS_SECTION_GROUPS, [
  { id: 'account', label: 'Account' },
  { id: 'server', label: 'Server' },
])

const sections = sectionGroups.flatMap(group => sectionsInAllGroups.filter(section => section.group === group.id))

const { getRouteParam, go, onScreenActivated, url } = useRouter()

const isAvailableSection = (id: string | undefined): id is string => sections.some(section => section.id === id)

const currentSectionId = ref(sections[0]?.id)

const currentSection = computed(() => sections.find(section => section.id === currentSectionId.value) ?? sections[0])

usePageTitle().useScreenTitle('Settings', () =>
  currentSection.value ? `Settings / ${currentSection.value.label}` : 'Settings',
)

const openSection = (id: string) => go(url('settings', { section: id }))

onScreenActivated('Settings', () => {
  const requestedSectionId = getRouteParam('section')
  currentSectionId.value = isAvailableSection(requestedSectionId) ? requestedSectionId : sections[0]?.id
})
</script>

<style lang="postcss" scoped>
@reference '@css/app.pcss';
.separator {
  @apply inline-block w-px h-[0.7em] mx-[0.3em] bg-k-fg-30 rotate-[18deg];
}
</style>
