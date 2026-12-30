<script setup lang="ts">
const route = useRoute()

const docPath = computed(() => {
  if (Array.isArray(route.params.slug)) {
    return `/docs/${route.params.slug.join('/')}`
  }
  return '/docs'
})

const { data: page } = await useAsyncData(
  () => `docs:${route.path}`,
  () => queryCollection('docs').where('path', '=', docPath.value).path(route.path).first()
)

if (!page.value) {
  throw createError({ statusCode: 404, statusMessage: 'Page not found', fatal: true })
}

useSeoMeta({
  title: () => page.value ? `${page.value.title} – LinkShelf Docs` : undefined,
  ogTitle: () => page.value ? `${page.value.title} – LinkShelf Docs` : undefined,
  description: () => page.value?.description,
  ogDescription: () => page.value?.description
})

definePageMeta({
  layout: 'docs'
})

// The page may be rendered after the browser already looked for the #section of the link.
onMounted(() => {
  if (!route.hash) return
  onNuxtReady(() => document.getElementById(route.hash.slice(1))?.scrollIntoView())
})
</script>

<template>
  <UContainer class="flex gap-10 py-8">
    <UPage v-if="page">
      <UPageBody class="mt-0">
        <article
          v-if="page"
          class="flex-1 prose max-w-none"
        >
          <UPageHeader
            :title="page.title"
            class="pt-0"
          />
          <ContentRenderer
            v-if="page.body"
            :value="page"
          />
        </article>
      </UPageBody>
    </UPage>
  </UContainer>
</template>
