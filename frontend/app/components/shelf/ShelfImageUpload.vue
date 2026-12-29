<script setup lang="ts">
import type { Shelf } from '~~/api'

// Uploads are saved right away, apart from the rest of the shelf form.
const props = defineProps<{
  shelf: Shelf
}>()

const emit = defineEmits<{
  (e: 'changed', images: Pick<Shelf, 'logoUrl' | 'faviconUrl'>): void
}>()

const { t } = useI18n()
const fileUrl = useFileUrl()

// Matches the backend's default storage.maxUploadBytes, which has the last word.
const ACCEPT = 'image/png,image/jpeg,image/gif,image/webp,image/x-icon,.ico'

const busy = ref<'logo' | 'favicon' | null>(null)
const images = reactive({ logo: props.shelf.logoUrl, favicon: props.shelf.faviconUrl })

const fields = computed(() => (['logo', 'favicon'] as const).map(kind => ({
  kind,
  label: t(`app.shelf.images.${kind}`),
  help: t(`app.shelf.images.${kind}Help`),
  url: fileUrl(images[kind])
})))

function apply(shelf: Shelf) {
  images.logo = shelf.logoUrl
  images.favicon = shelf.faviconUrl
  emit('changed', { logoUrl: shelf.logoUrl, faviconUrl: shelf.faviconUrl })
}

async function run(kind: 'logo' | 'favicon', action: () => Promise<Shelf>) {
  busy.value = kind
  try {
    apply(await action())
  } catch (err) {
    await handleApiError(err)
  } finally {
    busy.value = null
  }
}

async function upload(kind: 'logo' | 'favicon', event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  // Allows picking the same file again.
  input.value = ''
  if (!file) return

  const api = useApi()
  const request = { shelfId: props.shelf.id, file }
  await run(kind, () => kind === 'logo' ? api.shelf.putShelfLogo(request) : api.shelf.putShelfFavicon(request))
}

async function remove(kind: 'logo' | 'favicon') {
  const api = useApi()
  const request = { shelfId: props.shelf.id }
  await run(kind, () => kind === 'logo' ? api.shelf.deleteShelfLogo(request) : api.shelf.deleteShelfFavicon(request))
}
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2">
    <div
      v-for="field in fields"
      :key="field.kind"
    >
      <p class="text-sm font-medium">
        {{ field.label }}
      </p>
      <div class="flex items-center gap-2 pt-1">
        <div class="size-12 shrink-0 rounded-md border border-default flex items-center justify-center overflow-hidden">
          <img
            v-if="field.url"
            :src="field.url"
            :alt="field.label"
            class="size-full object-contain"
          >
          <UIcon
            v-else
            name="i-lucide-image"
            class="size-5 text-dimmed"
          />
        </div>

        <UButton
          as="label"
          :label="t('app.shelf.images.upload')"
          icon="i-lucide-upload"
          size="sm"
          color="neutral"
          variant="outline"
          class="relative cursor-pointer"
          :loading="busy === field.kind"
        >
          <template #trailing>
            <input
              type="file"
              class="sr-only"
              :accept="ACCEPT"
              :disabled="busy !== null"
              :data-testid="`upload-${field.kind}`"
              @change="upload(field.kind, $event)"
            >
          </template>
        </UButton>
        <UButton
          v-if="field.url"
          icon="i-lucide-trash-2"
          size="sm"
          color="error"
          variant="ghost"
          :disabled="busy !== null"
          :aria-label="t('app.shelf.images.remove', { name: field.label })"
          @click="remove(field.kind)"
        />
      </div>
      <p class="pt-1 text-xs text-muted">
        {{ field.help }}
      </p>
    </div>
  </div>
</template>
