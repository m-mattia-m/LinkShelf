<script setup lang="ts">
import type { AnalyticsDay } from '~~/api'

const props = defineProps<{
  days: AnalyticsDay[]
  metric: 'views' | 'visitors' | 'clicks'
  label: string
}>()

const { locale } = useI18n()

const max = computed(() => Math.max(1, ...props.days.map(day => day[props.metric])))

function date(day: string): string {
  return new Date(`${day}T00:00:00Z`).toLocaleDateString(locale.value, { day: 'numeric', month: 'short', timeZone: 'UTC' })
}

// The bar under the pointer or with the focus.
const active = ref<AnalyticsDay | null>(null)
</script>

<template>
  <figure>
    <figcaption class="flex justify-between text-xs text-muted pb-2">
      <span>{{ active ? `${date(active.day)}: ${active[metric]}` : label }}</span>
      <span>{{ max }}</span>
    </figcaption>
    <div
      class="flex h-40 items-end gap-px border-b border-default"
      role="list"
    >
      <div
        v-for="day in days"
        :key="day.day"
        class="flex h-full flex-1 items-end"
        role="listitem"
        tabindex="0"
        :aria-label="`${date(day.day)}: ${day[metric]}`"
        @mouseenter="active = day"
        @mouseleave="active = null"
        @focus="active = day"
        @blur="active = null"
      >
        <div
          class="mx-auto w-full max-w-6 rounded-t bg-primary"
          :class="active && active !== day ? 'opacity-50' : ''"
          :style="{ height: `${(day[metric] / max) * 100}%` }"
        />
      </div>
    </div>
    <div
      v-if="days.length"
      class="flex justify-between pt-1 text-xs text-muted"
    >
      <span>{{ date(days[0]!.day) }}</span>
      <span>{{ date(days[days.length - 1]!.day) }}</span>
    </div>
  </figure>
</template>
