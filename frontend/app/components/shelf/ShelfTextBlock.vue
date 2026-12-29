<script setup lang="ts">
const props = defineProps<{
  content?: string
}>()

const html = computed(() => renderRestrictedMarkdown(props.content ?? ''))
</script>

<template>
  <!-- eslint-disable vue/no-v-html -- renderRestrictedMarkdown escapes its input first -->
  <p
    class="w-full text-sm text-center break-words [&_a]:underline"
    v-html="html"
  />
  <!-- eslint-enable vue/no-v-html -->
</template>
