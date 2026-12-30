<script setup lang="ts">
definePageMeta({
  layout: 'links'
})

const route = useRoute()
// On a custom domain the path belongs to that domain.
const shelfHost = useState<string | null | undefined>('shelf-host')
</script>

<template>
  <ShelfPublicView
    :path="route.params.linkpath as string"
    :domain="shelfHost ?? undefined"
  />
</template>
