<script setup lang="ts">
import type { AnalyticsReport } from '~~/api'
import { useShelfStore } from '~/stores/shelf'

definePageMeta({
  app: 'Analytics',
  layout: 'app'
})

const { t, locale } = useI18n()
const shelfStore = useShelfStore()
const { user, ensureUser } = useCurrentUser()

const PERIODS = [7, 30, 90, 365]
const periods = computed(() => PERIODS.map(value => ({ value, label: t('app.analytics.period', { days: value }) })))
const days = ref(30)

// The select has no empty value, so "all" stands for every own shelf.
const shelfId = ref('all')
const shelfOptions = computed(() => [
  { value: 'all', label: t('app.analytics.allShelves') },
  ...shelfStore.shelves.filter(shelf => shelf.userId === user.value?.id).map(shelf => ({ value: shelf.id, label: shelf.title }))
])

const report = ref<AnalyticsReport>()
const loading = ref(true)
const metric = ref<'views' | 'visitors' | 'clicks'>('views')
const metrics = ['views', 'visitors', 'clicks'] as const

// Only the answer to the latest choice counts.
let requested = 0
async function load() {
  const request = ++requested
  loading.value = true
  try {
    const result = await useApi().analytics.getAnalyticsReport({
      days: days.value,
      shelfId: shelfId.value === 'all' ? undefined : shelfId.value
    })
    if (request === requested) report.value = result
  } catch (err) {
    if (request === requested) report.value = undefined
    await handleApiError(err)
  } finally {
    if (request === requested) loading.value = false
  }
}

onMounted(async () => {
  try {
    await Promise.all([ensureUser(), shelfStore.fetch()])
  } catch (err) {
    await handleApiError(err)
  }
  await load()
})
watch([days, shelfId], load)

const regions = computed(() => new Intl.DisplayNames([locale.value], { type: 'region' }))
function countryName(code: string): string {
  return regions.value.of(code) ?? code
}

const links = computed(() => (report.value?.links ?? []).map(link => ({
  key: link.linkId,
  name: link.title || t('app.analytics.deletedLink'),
  count: link.clicks
})))
const referrers = computed(() => (report.value?.referrers ?? []).map(item => ({
  key: item.name,
  name: item.name === '(other)' ? t('app.analytics.other') : item.name || t('app.analytics.direct'),
  count: item.count
})))
const countries = computed(() => (report.value?.countries ?? []).map(item => ({
  key: item.name,
  name: countryName(item.name),
  count: item.count
})))

function time(seconds: number): string {
  return new Date(seconds * 1000).toLocaleString(locale.value, { dateStyle: 'short', timeStyle: 'short' })
}

const empty = computed(() => report.value && !report.value.views && !report.value.clicks)
</script>

<template>
  <div class="max-w-4xl space-y-4">
    <div>
      <h1 class="text-2xl text-highlighted pb-2">
        {{ t('app.analytics.title') }}
      </h1>
      <p class="text-muted">
        {{ t('app.analytics.intro') }}
      </p>
    </div>

    <div class="flex flex-wrap gap-2">
      <USelect
        v-model="shelfId"
        :items="shelfOptions"
        class="min-w-48"
        :aria-label="t('app.analytics.shelf')"
      />
      <USelect
        v-model="days"
        :items="periods"
        class="min-w-40"
        :aria-label="t('app.analytics.range')"
      />
    </div>

    <div
      v-if="loading && !report"
      class="space-y-2"
    >
      <USkeleton class="h-20 w-full" />
      <USkeleton class="h-48 w-full" />
    </div>

    <div
      v-else-if="report"
      class="space-y-4"
      :class="loading ? 'opacity-60' : ''"
    >
      <UAlert
        v-if="report.source === 'plausible'"
        color="info"
        variant="subtle"
        icon="i-lucide-info"
        :description="t('app.analytics.fromPlausible')"
      />
      <UAlert
        v-if="report.clicksUnavailable"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        :description="t('app.analytics.clicksUnavailable')"
      />

      <div class="grid grid-cols-3 gap-2">
        <UButton
          v-for="name in metrics"
          :key="name"
          color="neutral"
          :variant="metric === name ? 'subtle' : 'outline'"
          :aria-pressed="metric === name"
          class="flex-col items-start"
          @click="metric = name"
        >
          <span class="text-xs text-muted">{{ t(`app.analytics.metric.${name}`) }}</span>
          <span
            class="text-2xl text-highlighted"
            :data-testid="`total-${name}`"
          >{{ report[name] }}</span>
        </UButton>
      </div>

      <p
        v-if="empty"
        class="py-8 text-center text-muted"
      >
        {{ t('app.analytics.empty') }}
      </p>

      <template v-else>
        <UCard>
          <AnalyticsChart
            :days="report.days ?? []"
            :metric="metric"
            :label="t(`app.analytics.metric.${metric}`)"
          />
        </UCard>

        <UCard v-if="shelfId === 'all'">
          <h2 class="pb-2 font-medium text-highlighted">
            {{ t('app.analytics.shelves') }}
          </h2>
          <table class="w-full text-sm">
            <thead class="text-muted">
              <tr>
                <th class="text-left font-normal">
                  {{ t('app.analytics.shelf') }}
                </th>
                <th
                  v-for="name in metrics"
                  :key="name"
                  class="text-right font-normal"
                >
                  {{ t(`app.analytics.metric.${name}`) }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="shelf in report.shelves"
                :key="shelf.shelfId"
                class="border-t border-default"
              >
                <td class="py-1.5">
                  <ULink
                    as="button"
                    @click="shelfId = shelf.shelfId"
                  >
                    {{ shelf.title }}
                  </ULink>
                </td>
                <td
                  v-for="name in metrics"
                  :key="name"
                  class="text-right tabular-nums"
                >
                  {{ shelf[name] }}
                </td>
              </tr>
            </tbody>
          </table>
        </UCard>

        <div class="grid gap-4 md:grid-cols-3">
          <AnalyticsList
            :title="t('app.analytics.links')"
            :items="links"
          />
          <AnalyticsList
            :title="t('app.analytics.referrers')"
            :items="referrers"
          />
          <AnalyticsList
            :title="t('app.analytics.countries')"
            :items="countries"
          />
        </div>

        <UCard v-if="shelfId !== 'all' && report.source === 'internal'">
          <h2 class="font-medium text-highlighted">
            {{ t('app.analytics.sessions.title') }}
          </h2>
          <p class="pb-2 text-sm text-muted">
            {{ t('app.analytics.sessions.intro') }}
          </p>
          <p
            v-if="!report.sessions?.length"
            class="text-sm text-muted"
          >
            {{ t('app.analytics.nothing') }}
          </p>
          <ul class="divide-y divide-default text-sm">
            <li
              v-for="session in report.sessions"
              :key="`${session.id}-${session.startedAt}`"
              class="py-2"
              data-testid="session"
            >
              <div class="flex flex-wrap gap-x-3">
                <span class="font-mono">{{ session.id }}</span>
                <span class="text-muted">{{ time(session.startedAt) }}</span>
                <span class="text-muted">{{ session.referrer || t('app.analytics.direct') }}</span>
                <span
                  v-if="session.country"
                  class="text-muted"
                >{{ countryName(session.country) }}</span>
              </div>
              <ol
                v-if="session.clicks?.length"
                class="ps-4"
              >
                <li
                  v-for="(click, index) in session.clicks"
                  :key="index"
                >
                  → {{ click.title || t('app.analytics.deletedLink') }}
                </li>
              </ol>
              <p
                v-else
                class="ps-4 text-muted"
              >
                {{ t('app.analytics.sessions.noClick') }}
              </p>
            </li>
          </ul>
        </UCard>
      </template>
    </div>
  </div>
</template>
