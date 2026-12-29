<script setup lang="ts">
const props = defineProps<{
  links?: Record<string, string>
  size?: 'sm' | 'md'
}>()

const { t } = useI18n()
const entries = computed(() => socialEntries(props.links))
</script>

<template>
  <ul
    v-if="entries.length"
    class="flex flex-wrap items-center justify-center gap-4"
  >
    <li
      v-for="entry in entries"
      :key="entry.key"
      class="flex"
    >
      <a
        :href="entry.href"
        target="_blank"
        rel="noopener noreferrer me"
        class="flex opacity-70 hover:opacity-100 transition-opacity"
        :aria-label="entry.label ?? t(`app.shelf.social.${entry.key}`)"
        :title="entry.label ?? t(`app.shelf.social.${entry.key}`)"
      >
        <UIcon
          :name="entry.icon"
          :class="size === 'sm' ? 'size-4' : 'size-6'"
        />
      </a>
    </li>
  </ul>
</template>
