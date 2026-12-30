<script setup lang="ts">
// A ranking: a name and how often, with a bar for the share of the largest.
const props = defineProps<{
  title: string
  items: { key: string, name: string, count: number }[]
}>()

const { t } = useI18n()
const max = computed(() => Math.max(1, ...props.items.map(item => item.count)))
</script>

<template>
  <UCard>
    <h2 class="pb-2 font-medium text-highlighted">
      {{ title }}
    </h2>
    <p
      v-if="items.length === 0"
      class="text-sm text-muted"
    >
      {{ t('app.analytics.nothing') }}
    </p>
    <ul
      v-else
      class="space-y-2 text-sm"
    >
      <li
        v-for="item in items.slice(0, 10)"
        :key="item.key"
      >
        <div class="flex justify-between gap-3">
          <span class="truncate">{{ item.name }}</span>
          <span class="tabular-nums">{{ item.count }}</span>
        </div>
        <div
          class="h-1 rounded-full bg-primary"
          :style="{ width: `${(item.count / max) * 100}%` }"
        />
      </li>
    </ul>
  </UCard>
</template>
