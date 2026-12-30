<script setup lang="ts">
import type { Link, PublicShelf, Section } from '~~/api'

const props = defineProps<{
  // On a domain the path is optional: without one, the shelf on its root is shown.
  path?: string
  // Set for /<username>/<path> URLs (app.userBasedPaths), absent for /<path>.
  username?: string
  // Set when the page is being viewed on the shelf's own domain.
  domain?: string
}>()

const { t } = useI18n()

const loading = ref(true)
const notFound = ref(false)
const shelf = ref<PublicShelf>()
const sections = ref<Section[]>([])
const links = ref<Link[]>([])

const linksBySectionId = computed(() => {
  const map = new Map<string, Link[]>()
  for (const link of links.value) {
    const list = map.get(link.sectionId) ?? []
    list.push(link)
    map.set(link.sectionId, list)
  }
  return map
})

const visibleSections = computed(() =>
  sections.value.filter(section => (linksBySectionId.value.get(section.id)?.length ?? 0) > 0)
)

const hasAnyLinks = computed(() => links.value.length > 0)

const fileUrl = useFileUrl()

// Shared with layouts/links.vue via useState.
const themeVars = useState<Record<string, string>>('public-shelf-theme-vars', () => ({}))
const footer = useState<{ enabled: boolean, customText: string, socialLinks?: Record<string, string> }>('public-shelf-footer', () => ({ enabled: true, customText: '' }))

// Counting must never get in the visitor's way, so failures are ignored.
function track(linkId?: string) {
  if (!shelf.value?.analyticsEnabled) return
  useApi().analytics.postAnalyticsEvent(
    { analyticsEventBody: { shelfId: shelf.value.id, linkId, referrer: linkId ? undefined : document.referrer } },
    // The request survives leaving the page.
    { keepalive: true }
  ).catch(() => {})
}

// Black is the DB default, so it means "no override".
function linkBackgroundStyle(link: Link): Record<string, string> {
  if (link.color && link.color.toLowerCase() !== '#000000') {
    return { backgroundColor: link.color }
  }
  return {}
}

async function load() {
  loading.value = true
  notFound.value = false

  try {
    const api = useApi()
    const resolvedShelf = props.domain
      ? props.path
        ? await api.shelf.getPublicShelfByDomainAndPath({ domain: props.domain, path: props.path })
        : await api.shelf.getPublicShelfByDomain({ domain: props.domain })
      : props.username
        ? await api.shelf.getPublicShelfByUsernameAndPath({ username: props.username, path: props.path ?? '' })
        : await api.shelf.getPublicShelfByPath({ path: props.path ?? '' })
    shelf.value = resolvedShelf
    themeVars.value = resolvedShelf.theme ?? {}
    footer.value = {
      enabled: resolvedShelf.footerEnabled ?? true,
      customText: resolvedShelf.footerCustomText ?? '',
      socialLinks: resolvedShelf.socialInFooter ? resolvedShelf.socialLinks : undefined
    }

    const [sectionList, linkList] = await Promise.all([
      api.section.getSections({ shelfId: resolvedShelf.id }),
      api.link.getLinks({ shelfId: resolvedShelf.id })
    ])
    sections.value = sectionList ?? []
    links.value = linkList ?? []
    track()
  } catch {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)

// Nuxt reuses this component when only the route params change.
watch(() => [props.username, props.path, props.domain], load)

// The keys match app.vue, so the shelf's favicon replaces the instance's icons.
useHead({
  link: computed(() => {
    const href = fileUrl(shelf.value?.faviconUrl)
    if (!href) return []
    return [
      { key: 'icon-png', rel: 'icon' as const, href },
      { key: 'icon-svg', rel: 'icon' as const, href },
      { key: 'icon-shortcut', rel: 'icon' as const, href },
      { key: 'icon-touch', rel: 'apple-touch-icon' as const, href }
    ]
  })
})

// Only set robots when the shelf opted out of indexing.
useSeoMeta({
  title: () => shelf.value?.title,
  description: () => shelf.value?.description,
  robots: () => shelf.value?.noIndex ? 'noindex' : undefined
})
</script>

<template>
  <div class="w-full max-w-md flex flex-col items-center gap-6">
    <template v-if="loading">
      <USkeleton class="size-16 rounded-full" />
      <USkeleton class="h-5 w-40 rounded" />
      <USkeleton class="h-4 w-56 rounded" />
      <USkeleton class="h-12 w-full rounded-xl" />
      <USkeleton class="h-12 w-full rounded-xl" />
    </template>

    <template v-else-if="notFound">
      <p class="text-lg font-medium">
        {{ t('linkpage.notFound.title') }}
      </p>
      <p class="text-sm opacity-70 text-center">
        {{ t('linkpage.notFound.description') }}
      </p>
      <NuxtLink
        to="/"
        class="text-sm underline"
      >{{ t('linkpage.notFound.backHome') }}</NuxtLink>
    </template>

    <template v-else-if="shelf">
      <img
        v-if="shelf.logoUrl"
        :src="fileUrl(shelf.logoUrl)"
        :alt="shelf.title"
        class="max-h-24 max-w-48 rounded-lg object-contain"
      >
      <UIcon
        v-else-if="shelf.icon"
        :name="shelf.icon"
        class="size-12"
      />
      <h1 class="text-xl font-semibold text-center">
        {{ shelf.title }}
      </h1>
      <p
        v-if="shelf.description"
        class="text-sm text-center opacity-70"
      >
        {{ shelf.description }}
      </p>

      <ShelfSocialIcons
        v-if="shelf.socialInHeader"
        :links="shelf.socialLinks"
      />

      <template v-if="hasAnyLinks">
        <div
          v-for="section in visibleSections"
          :key="section.id"
          class="w-full flex flex-col gap-3"
        >
          <h2 class="text-xs font-semibold uppercase tracking-wide opacity-60">
            {{ section.title }}
          </h2>

          <template
            v-for="link in linksBySectionId.get(section.id)"
            :key="link.id"
          >
            <ShelfTextBlock
              v-if="link.type === 'text'"
              :content="link.content"
            />
            <ShelfSpacer
              v-else-if="link.type === 'spacer'"
              :spacer="link.spacer"
              :color="link.color"
            />
            <!-- A link that isn't a plain http(s) URL is shown, but not clickable. -->
            <component
              :is="safeHref(link.link) ? 'a' : 'div'"
              v-else
              :href="safeHref(link.link)"
              :target="safeHref(link.link) ? '_blank' : undefined"
              :rel="safeHref(link.link) ? 'noopener noreferrer' : undefined"
              class="flex items-center gap-3 rounded-[var(--shelf-link-radius,0.75rem)] px-4 py-3 font-medium text-[var(--shelf-link-text,white)] shadow-sm transition-transform hover:scale-[1.02] bg-[var(--shelf-link-bg,#000)]"
              :style="linkBackgroundStyle(link)"
              @click="safeHref(link.link) && track(link.id)"
              @auxclick="(event: MouseEvent) => event.button === 1 && safeHref(link.link) && track(link.id)"
            >
              <UIcon
                v-if="link.icon"
                :name="link.icon"
                class="size-5 shrink-0"
              />
              <span class="truncate">{{ link.title }}</span>
            </component>
          </template>
        </div>
      </template>

      <p
        v-else
        class="text-sm opacity-60"
      >
        {{ t('linkpage.empty') }}
      </p>
    </template>
  </div>
</template>
