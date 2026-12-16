<template>
  <div class="inline-block align-middle">
    <ul class="inline-block align-middle -space-x-2">
      <li
        v-for="user in displayedUsers"
        :key="user.id"
        :class="{ 'rounded-full bg-k-bg': isAway(user) }"
        class="inline-block align-baseline"
      >
        <UserAvatar
          v-koel-tooltip="user.name"
          :class="{ 'opacity-40': isAway(user) }"
          :user
          class="border border-white/30"
          width="24"
        />
      </li>
    </ul>
    <span v-if="remainderCount" class="ml-2"> +{{ remainderCount }} more </span>
  </div>
</template>

<script lang="ts" setup>
import { computed, toRefs } from 'vue'

import UserAvatar from '@/components/user/UserAvatar.vue'

const props = withDefaults(
  defineProps<{ users: Pick<User, 'id' | 'name' | 'avatar'>[]; awayUserIds?: User['id'][] }>(),
  { awayUserIds: () => [] },
)
const { users, awayUserIds } = toRefs(props)

const isAway = (user: Pick<User, 'id'>) => awayUserIds.value.includes(user.id)

const displayedUsers = computed(() => users.value.slice(0, 3))
const remainderCount = computed(() => users.value.length - displayedUsers.value.length)
</script>
