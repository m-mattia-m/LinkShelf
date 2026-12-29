<script setup lang="ts">
// The user's menu at the foot of the sidebar. It slides open within the sidebar:
// the navigation above gives way, instead of being covered by a pop-over.
const props = defineProps<{
  collapsed?: boolean
  // Expands the sidebar, to make room for the menu.
  collapse?: (value: boolean) => void
}>()

const { t, locale, locales, setLocale } = useI18n()
const { user } = useCurrentUser()
const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

const open = ref(false)
const panelId = useId()

// @nuxt/ui has no de-CH locale pack, so only code/name are set.
const availableLocales = computed(() => {
  const mapped = locales.value.map(l => ({
    code: l.code,
    name: l.name ?? l.code
  }))
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return mapped as any
})

const userLabel = computed(() => {
  if (!user.value) return ''
  const name = `${user.value.firstName} ${user.value.lastName}`.trim()
  return name || user.value.email
})

// useColorMode holds the choice; "system" follows the operating system.
const colorMode = useColorMode()
const appearances = computed(() => [
  { value: 'light', label: t('app.nav.appearances.light'), icon: 'i-lucide-sun' },
  { value: 'dark', label: t('app.nav.appearances.dark'), icon: 'i-lucide-moon' },
  { value: 'system', label: t('app.nav.appearances.system'), icon: 'i-lucide-monitor' }
])

function toggle() {
  // The icon-only sidebar has no room for the menu, so widen it first.
  if (props.collapsed) {
    props.collapse?.(false)
    open.value = true
    return
  }
  open.value = !open.value
}

watch(() => route.fullPath, () => {
  open.value = false
})

// Stay closed when the sidebar is widened again.
watch(() => props.collapsed, (collapsed) => {
  if (collapsed) open.value = false
})

async function signOut() {
  await authStore.logout()
  await router.push('/auth/sign-in')
}
</script>

<template>
  <div
    class="flex w-full min-w-0 flex-col gap-1"
    @keydown.esc="open = false"
  >
    <div
      :id="panelId"
      class="grid transition-[grid-template-rows,opacity] duration-300 ease-out motion-reduce:transition-none"
      :class="open && !collapsed ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
      :inert="!open || collapsed"
    >
      <div class="min-h-0 overflow-hidden">
        <div class="mb-1 rounded-lg border border-default bg-elevated/50 p-1">
          <div class="min-w-0 px-2.5 py-2">
            <p class="truncate text-sm font-medium text-highlighted">
              {{ userLabel }}
            </p>
            <p
              v-if="user?.email && user.email !== userLabel"
              class="truncate text-xs text-muted"
              :title="user.email"
            >
              {{ user.email }}
            </p>
          </div>

          <USeparator class="my-1" />

          <UButton
            to="/app/profile"
            icon="i-lucide-user-cog"
            :label="t('app.nav.accountSettings')"
            color="neutral"
            variant="ghost"
            class="w-full"
          />

          <USeparator class="my-1" />

          <div class="flex flex-col gap-1.5 px-2.5 py-1.5">
            <span class="text-xs font-medium text-muted">{{ t('app.nav.language') }}</span>
            <ULocaleSelect
              :model-value="locale"
              :locales="availableLocales"
              :aria-label="t('app.nav.language')"
              class="w-full"
              @update:model-value="setLocale($event as 'en' | 'de' | 'de-CH' | 'es')"
            />
          </div>

          <div class="flex flex-col gap-1.5 px-2.5 py-1.5">
            <span class="text-xs font-medium text-muted">{{ t('app.nav.appearance') }}</span>
            <div
              role="group"
              :aria-label="t('app.nav.appearance')"
              class="grid grid-cols-3 gap-1 rounded-md bg-accented/60 p-1"
            >
              <UButton
                v-for="appearance in appearances"
                :key="appearance.value"
                :icon="appearance.icon"
                :aria-label="appearance.label"
                :title="appearance.label"
                :aria-pressed="colorMode.preference === appearance.value"
                color="neutral"
                :variant="colorMode.preference === appearance.value ? 'solid' : 'ghost'"
                size="sm"
                class="justify-center"
                @click="colorMode.preference = appearance.value"
              />
            </div>
          </div>

          <USeparator class="my-1" />

          <UButton
            icon="i-lucide-log-out"
            :label="t('auth.userMenu.signOut')"
            color="error"
            variant="ghost"
            class="w-full"
            @click="signOut"
          />
        </div>
      </div>
    </div>

    <UButton
      :avatar="{ alt: userLabel, icon: userLabel ? undefined : 'i-lucide-user' }"
      :label="collapsed ? undefined : userLabel"
      :aria-label="collapsed ? userLabel : undefined"
      :trailing-icon="collapsed ? undefined : 'i-lucide-chevrons-up-down'"
      color="neutral"
      variant="ghost"
      class="w-full"
      :block="collapsed"
      :aria-expanded="open && !collapsed"
      :aria-controls="panelId"
      :ui="{ label: 'truncate', trailingIcon: 'ms-auto' }"
      @click="toggle"
    />
  </div>
</template>
