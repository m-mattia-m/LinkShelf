<script setup lang="ts">
import { reactive } from 'vue'
import draggable from 'vuedraggable'
import type { Shelf, Section, Link, SettingPageBody } from '~~/api'
import { useShelfStore } from '~/stores/shelf'
import { useSectionStore } from '~/stores/section'
import { useLinkStore } from '~/stores/link'
import ShelfFormDialog from '~/components/shelf/ShelfFormDialog.vue'
import ShelfQrCodeModal from '~/components/shelf/ShelfQrCodeModal.vue'
import SectionCard from '~/components/shelf/ShelfSectionCard.vue'

definePageMeta({
  layout: 'app'
})

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const shelfId = route.params.shelfId as string

// How often a pending custom domain is looked at again.
const DOMAIN_POLL_MS = 15_000

const shelfStore = useShelfStore()
const sectionStore = useSectionStore()
const linkStore = useLinkStore()

const shelf = ref<Shelf>()
const loading = ref(true)

const websiteSettings = useState('settings') as unknown as Ref<SettingPageBody | null>
const origin = useRequestURL().origin
const publicUrl = computed(() => shelf.value
  ? publicShelfUrl(shelf.value, { userBasedPaths: websiteSettings.value?.userBasedPaths ?? false, origin })
  : '')
const notFound = ref(false)

const toast = useToast()
const qrOpen = ref(false)

async function copyPublicUrl() {
  if (!publicUrl.value) return
  try {
    await navigator.clipboard.writeText(publicUrl.value)
    toast.add({ title: t('app.shelf.detail.copiedToast'), color: 'success' })
  } catch {
    toast.add({ title: t('app.shelf.detail.copyFailedToast'), color: 'error' })
  }
}

const shareItems = computed(() => [
  [{ label: t('app.shelf.detail.open'), icon: 'i-lucide-external-link', to: publicUrl.value || undefined, target: '_blank', disabled: !publicUrl.value }],
  [{ label: t('app.shelf.detail.copyUrl'), icon: 'i-lucide-copy', disabled: !publicUrl.value, onSelect: copyPublicUrl }],
  [{ label: t('app.shelf.detail.qrCode'), icon: 'i-lucide-qr-code', disabled: !publicUrl.value, onSelect: () => { qrOpen.value = true } }]
])

// Local drag order, saved on "Save order".
const orderedSections = ref<Section[]>([])
const linkOrders = reactive<Record<string, Link[]>>({})
const orderDirty = ref(false)
const savingOrder = ref(false)

function resetLocalOrder() {
  orderedSections.value = [...sectionStore.sections].sort((a, b) => a.order - b.order)
  for (const key of Object.keys(linkOrders)) Reflect.deleteProperty(linkOrders, key)
  for (const section of orderedSections.value) {
    linkOrders[section.id] = [...(linkStore.bySectionId.get(section.id) ?? [])].sort((a, b) => a.order - b.order)
  }
  orderDirty.value = false
}

watch(() => sectionStore.sections, resetLocalOrder)
watch(() => linkStore.links, resetLocalOrder)

async function saveOrder() {
  savingOrder.value = true
  try {
    const api = useApi()
    const sections = orderedSections.value.map((s, i) => ({ id: s.id, order: i }))
    const links = orderedSections.value.flatMap(s => (linkOrders[s.id] ?? []).map((l, i) => ({ id: l.id, order: i })))

    await Promise.all([
      sections.length ? api.section.putUpdateSectionsOrder({ sectionOrderRequestBody: { sections } }) : undefined,
      links.length ? api.link.putUpdateLinksOrder({ linkOrderRequestBody: { links } }) : undefined
    ])

    await Promise.all([sectionStore.fetch(shelfId), linkStore.fetch(shelfId)])
  } catch (err) {
    await handleApiError(err)
  } finally {
    savingOrder.value = false
  }
}

// Warn before leaving with unsaved order changes.
function onBeforeUnload(e: BeforeUnloadEvent) {
  if (!orderDirty.value) return
  e.preventDefault()
  e.returnValue = ''
}
onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))
onBeforeRouteLeave(() => {
  if (!orderDirty.value) return true
  return window.confirm(t('app.shelf.detail.unsavedOrder'))
})

async function loadAll() {
  loading.value = true
  try {
    shelf.value = await shelfStore.getById(shelfId)
    await Promise.all([
      sectionStore.fetch(shelfId),
      linkStore.fetch(shelfId)
    ])
  } catch {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

onMounted(loadAll)

// The status of a custom domain is written by an external controller, a little after the shelf was saved
// and again once the DNS records are there. While it is pending the page follows along, so the user sees
// it turn ready without reloading.
const checkingDomain = ref(false)

async function checkDomain() {
  checkingDomain.value = true
  try {
    shelf.value = await shelfStore.getById(shelfId)
  } catch {
    // A failed check keeps what is shown, the next one tries again.
  } finally {
    checkingDomain.value = false
  }
}

const domainPending = computed(() => !!shelf.value?.domain && shelf.value.domainStatus?.state === 'pending')
let domainPoll: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  domainPoll = setInterval(() => {
    if (domainPending.value && !editOpen.value && !document.hidden) checkDomain()
  }, DOMAIN_POLL_MS)
})
onBeforeUnmount(() => clearInterval(domainPoll))

const editOpen = ref(false)

function onShelfSaved(updated: Shelf) {
  shelf.value = updated
}

// Changed in place: a new object would reset the open form and drop what was typed.
function onImagesChanged(images: Pick<Shelf, 'logoUrl' | 'faviconUrl'>) {
  if (shelf.value) Object.assign(shelf.value, images)
}

const deleteOpen = ref(false)
const deleting = ref(false)

async function confirmDeleteShelf() {
  if (!shelf.value) return
  deleting.value = true
  try {
    await shelfStore.remove(shelf.value.id)
    deleteOpen.value = false
    await router.push('/app/shelf')
  } catch (err) {
    await handleApiError(err)
  } finally {
    deleting.value = false
  }
}

const newSectionTitle = ref('')
const creatingSection = ref(false)

async function createSection() {
  if (!newSectionTitle.value.trim() || !shelf.value) return
  creatingSection.value = true
  try {
    await sectionStore.create({ title: newSectionTitle.value, shelfId: shelf.value.id })
    newSectionTitle.value = ''
  } catch (err) {
    await handleApiError(err)
  } finally {
    creatingSection.value = false
  }
}
</script>

<template>
  <div>
    <div
      v-if="loading"
      class="space-y-4"
    >
      <USkeleton class="h-8 w-1/3" />
      <USkeleton class="h-24 w-full" />
      <USkeleton class="h-40 w-full" />
    </div>

    <div
      v-else-if="notFound"
      class="text-center py-16"
    >
      <p class="text-muted">
        {{ t('app.shelf.detail.notFound') }}
      </p>
      <ULink
        to="/app/shelf"
        class="text-primary"
      >{{ t('app.shelf.detail.backToList') }}</ULink>
    </div>

    <template v-else-if="shelf">
      <ShelfUrlAlert
        :shelf="shelf"
        class="mb-4"
      />

      <ShelfDomainAlert
        :shelf="shelf"
        :checking="checkingDomain"
        class="mb-4"
        @check="checkDomain"
      />

      <div class="flex justify-between items-start gap-4 pb-4">
        <div>
          <h1 class="text-2xl text-highlighted">
            {{ shelf.title }}
          </h1>
          <p
            v-if="shelf.description"
            class="text-muted"
          >
            {{ shelf.description }}
          </p>
          <p
            v-if="publicUrl"
            class="text-sm text-dimmed"
          >
            {{ publicUrl }}
          </p>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <!-- Not modal: locking the page scroll would remove its scrollbar and shift the header. -->
          <UDropdownMenu
            :items="shareItems"
            :modal="false"
          >
            <UButton
              :label="t('app.shelf.detail.share')"
              icon="i-lucide-share-2"
              color="neutral"
              variant="outline"
            />
          </UDropdownMenu>
          <UButton
            :label="t('app.shelf.detail.edit')"
            icon="i-lucide-pencil"
            color="neutral"
            variant="outline"
            @click="editOpen = true"
          />
          <UButton
            :label="t('app.shelf.detail.delete')"
            icon="i-lucide-trash-2"
            color="error"
            variant="outline"
            @click="deleteOpen = true"
          />
        </div>
      </div>

      <div class="flex items-center gap-2 pb-4">
        <UInput
          v-model="newSectionTitle"
          :placeholder="t('app.section.newPlaceholder')"
          class="max-w-xs"
          @keyup.enter="createSection"
        />
        <UButton
          :label="t('app.section.new')"
          icon="i-lucide-plus"
          color="neutral"
          :loading="creatingSection"
          :disabled="!newSectionTitle.trim()"
          @click="createSection"
        />
      </div>

      <div
        v-if="sectionStore.sections.length === 0"
        class="text-center text-muted py-12"
      >
        {{ t('app.section.empty') }}
      </div>

      <template v-else>
        <div class="flex justify-end pb-2">
          <UButton
            :label="t('app.shelf.detail.saveOrder')"
            icon="i-lucide-save"
            color="primary"
            :disabled="!orderDirty"
            :loading="savingOrder"
            @click="saveOrder"
          />
        </div>

        <draggable
          v-model="orderedSections"
          item-key="id"
          handle=".drag-handle"
          tag="div"
          class="flex flex-col gap-4"
          @end="orderDirty = true"
        >
          <template #item="{ element: section }">
            <SectionCard
              v-model:links="linkOrders[section.id]!"
              :section="section"
              @reordered="orderDirty = true"
            />
          </template>
        </draggable>
      </template>

      <ShelfFormDialog
        v-model:open="editOpen"
        mode="edit"
        :shelf="shelf"
        @saved="onShelfSaved"
        @images-changed="onImagesChanged"
      />

      <ShelfQrCodeModal
        v-model:open="qrOpen"
        :url="publicUrl"
        :title="shelf.title"
      />

      <ConfirmDialog
        v-model:open="deleteOpen"
        :title="t('app.shelf.deleteConfirm.title')"
        :description="t('app.shelf.deleteConfirm.descriptionWithCounts', {
          title: shelf.title,
          sections: sectionStore.sections.length,
          links: linkStore.links.filter(l => (l.type ?? 'link') === 'link').length
        })"
        :loading="deleting"
        @confirm="confirmDeleteShelf"
      />
    </template>
  </div>
</template>
