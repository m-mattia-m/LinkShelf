<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui'
import type { SettingPageBody } from '~~/api'

// data-app-shell in the template: the window itself never scrolls here, see main.css.
const route = useRoute()
const { t } = useI18n()
const { ensureUser } = useCurrentUser()
const authStore = useAuthStore()
const settings = useState<SettingPageBody | null>('settings')

const items = computed<NavigationMenuItem[][]>(() => [
  [
    {
      label: t('app.dashboard.title'),
      to: '/app',
      exact: true,
      icon: 'uil-home-alt'
    },
    {
      label: t('app.shelf.title'),
      to: '/app/shelf',
      icon: 'uil-books',
      active: route.path.startsWith('/app/shelf')
    },
    {
      label: t('app.domain.title'),
      to: '/app/domains',
      icon: 'uil-globe',
      active: route.path.startsWith('/app/domains')
    },
    ...(settings.value?.analyticsDashboard
      ? [{
          label: t('app.analytics.title'),
          to: '/app/analytics',
          icon: 'uil-chart',
          active: route.path.startsWith('/app/analytics')
        }]
      : []),
    {
      label: t('app.theme.title'),
      to: '/app/themes',
      icon: 'uil-palette',
      active: route.path.startsWith('/app/themes')
    },
    // Settings are admin-only.
    ...(authStore.isAdmin
      ? [{
          label: t('app.settings.title'),
          defaultOpen: true,
          icon: 'uil-cog',
          children: [
            {
              label: t('app.nav.general'),
              to: '/app/settings',
              exact: true
            },
            {
              label: t('app.settings.configuration.title'),
              to: '/app/settings/configuration',
              exact: true
            },
            {
              label: t('app.settings.users.title'),
              to: '/app/settings/users',
              exact: true
            },
            {
              label: t('app.theme.title'),
              to: '/app/settings/themes',
              exact: true
            }
          ]
        }]
      : [])
  ],
  [
    ...(settings.value?.sidebarLinks ?? []).flatMap((link) => {
      const to = safeHref(link.url)
      return to
        ? [{ label: link.name, to, target: '_blank', icon: link.icon || 'i-lucide-external-link' }]
        : []
    }),
    {
      label: 'Discord',
      to: 'https://discord.com/linkshelf',
      target: '_blank',
      icon: 'uil-discord'
    }
  ]
])

onMounted(() => {
  ensureUser()
})
</script>

<template>
  <UDashboardGroup
    data-app-shell
    unit="rem"
    class="flex flex-col lg:flex-row"
  >
    <UDashboardNavbar class="w-full lg:hidden">
      <UDashboardSidebarToggle />
    </UDashboardNavbar>

    <UDashboardSidebar
      collapsible
      resizable
      :default-size="16"
      :min-size="15"
      :max-size="22"
      :ui="{ header: 'h-auto min-h-(--ui-header-height) py-3', footer: 'border-t border-default' }"
    >
      <template #header="{ collapsed, collapse }">
        <div
          class="flex w-full items-center gap-2"
          :class="collapsed ? 'flex-col' : 'justify-between'"
        >
          <ULink href="/">
            <AppLogo
              :class="collapsed ? 'size-8' : 'h-9 w-auto'"
              class="shrink-0"
            />
          </ULink>

          <!-- On small screens the sidebar is a slide-over with its own close button. -->
          <UButton
            :icon="collapsed ? 'i-lucide-panel-left-open' : 'i-lucide-panel-left-close'"
            :aria-label="t(collapsed ? 'app.nav.expandSidebar' : 'app.nav.collapseSidebar')"
            :title="t(collapsed ? 'app.nav.expandSidebar' : 'app.nav.collapseSidebar')"
            color="neutral"
            variant="ghost"
            class="hidden lg:inline-flex"
            @click="collapse?.(!collapsed)"
          />
        </div>
      </template>

      <template #default="{ collapsed }">
        <UNavigationMenu
          :collapsed="collapsed"
          :items="items[0]"
          orientation="vertical"
          tooltip
          popover
        />

        <UNavigationMenu
          :collapsed="collapsed"
          :items="items[1]"
          orientation="vertical"
          tooltip
          class="mt-auto"
        />
      </template>

      <template #footer="{ collapsed, collapse }">
        <AppUserMenu
          :collapsed="collapsed"
          :collapse="collapse"
        />
      </template>
    </UDashboardSidebar>

    <UDashboardPanel :ui="{ root: 'min-h-0 lg:min-h-svh', body: 'sm:py-8 sm:px-6 lg:px-8' }">
      <template #body>
        <slot />
      </template>
    </UDashboardPanel>
  </UDashboardGroup>
</template>

<style scoped>

</style>
