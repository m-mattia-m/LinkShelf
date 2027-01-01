<script setup lang="ts">
import type { Domain, SettingPageBody, Shelf } from '~~/api'
import type { FormSubmitEvent } from '@nuxt/ui'
import * as v from 'valibot'
import { useDomainStore } from '~/stores/domain'
import { useShelfStore } from '~/stores/shelf'

definePageMeta({
  app: 'Domains',
  layout: 'app'
})

const { t } = useI18n()
const domainStore = useDomainStore()
const shelfStore = useShelfStore()
const { user, ensureUser } = useCurrentUser()
const websiteSettings = useState('settings') as unknown as Ref<SettingPageBody | null>
const origin = useRequestURL().origin
const loading = ref(true)

// On LinkShelf Cloud the user only sets the DNS, which has a page of its own.
const docs = isCloudSite(useRuntimeConfig().public.siteUrl)
  ? { add: '/docs/cloud/custom-domains#_1-add-the-domain', dns: '/docs/cloud/custom-domains#_2-set-the-dns-records' }
  : { add: '/docs/self-hosting/custom-domains#add-a-custom-domain', dns: '/docs/self-hosting/custom-domains#configure-the-dns' }

onMounted(async () => {
  try {
    await Promise.all([ensureUser(), domainStore.fetch(), shelfStore.fetch()])
  } catch (err) {
    await handleApiError(err)
  } finally {
    loading.value = false
  }
})

// The page is about the own account, also for admins, who are answered every domain.
const domains = computed(() => domainStore.domains.filter(domain => domain.userId === user.value?.id))

function shelvesOn(domain: Domain): Shelf[] {
  return shelfStore.shelves.filter(shelf => shelf.domainId === domain.id)
}

function shelfUrl(shelf: Shelf): string {
  return publicShelfUrl(shelf, { userBasedPaths: websiteSettings.value?.userBasedPaths ?? false, origin })
}

// The current host, which no account can claim.
const ownHost = normalizeShelfDomain(useRequestURL().host)

const form = reactive({ name: '' })

const schema = v.object({
  name: v.pipe(
    v.string(),
    v.check(value => normalizeShelfDomain(value) !== '', t('validation.domain.missing')),
    v.check(
      value => validateShelfDomain(normalizeShelfDomain(value)) === null,
      issue => t(validateShelfDomain(normalizeShelfDomain(String(issue.input))) ?? 'validation.domain.invalid')
    ),
    v.check(value => normalizeShelfDomain(value) !== ownHost, t('validation.domain.ownHost'))
  )
})

const formRef = ref<{ setErrors: (errs: { name?: string, message: string }[]) => void }>()
const adding = ref(false)

async function add(payload: FormSubmitEvent<{ name: string }>) {
  adding.value = true
  try {
    await domainStore.create(normalizeShelfDomain(payload.data.name))
    form.name = ''
  } catch (err) {
    await handleApiError(err, formRef.value)
  } finally {
    adding.value = false
  }
}

const guideOpen = ref(false)

const deleteOpen = ref(false)
const deletingDomain = ref<Domain | null>(null)
const deleting = ref(false)

function openDelete(domain: Domain) {
  deletingDomain.value = domain
  deleteOpen.value = true
}

async function confirmDelete() {
  if (!deletingDomain.value) return
  deleting.value = true
  try {
    await domainStore.remove(deletingDomain.value.id)
    deleteOpen.value = false
  } catch (err) {
    await handleApiError(err)
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="max-w-3xl">
    <h1 class="text-2xl text-highlighted pb-2">
      {{ t('app.domain.title') }}
    </h1>
    <p class="text-muted">
      {{ t('app.domain.intro') }}
    </p>
    <div class="flex flex-wrap gap-x-4 pt-1 pb-4">
      <UButton
        :to="docs.add"
        target="_blank"
        variant="link"
        icon="i-lucide-book-open"
        class="px-0"
        :label="t('app.domain.docs.add')"
      />
      <UButton
        :to="docs.dns"
        target="_blank"
        variant="link"
        icon="i-lucide-network"
        class="px-0"
        :label="t('app.domain.docs.dns')"
      />
      <UButton
        variant="link"
        icon="i-lucide-wand-sparkles"
        class="px-0"
        :label="t('app.domain.guide.button')"
        @click="guideOpen = true"
      />
    </div>

    <UForm
      ref="formRef"
      :schema="schema"
      :state="form"
      class="flex items-start gap-2 pb-6"
      @submit="add"
    >
      <UFormField
        name="name"
        class="flex-1"
      >
        <UInput
          v-model="form.name"
          class="w-full"
          placeholder="profile.example.com"
          :aria-label="t('app.domain.name')"
        />
      </UFormField>
      <UButton
        type="submit"
        icon="i-lucide-plus"
        :label="t('app.domain.add')"
        :loading="adding"
      />
    </UForm>

    <div
      v-if="loading"
      class="space-y-2"
    >
      <USkeleton
        v-for="i in 2"
        :key="i"
        class="h-20 w-full"
      />
    </div>

    <p
      v-else-if="domains.length === 0"
      class="py-12 text-center text-muted"
    >
      {{ t('app.domain.empty') }}
    </p>

    <div
      v-else
      class="space-y-4"
    >
      <UCard
        v-for="domain in domains"
        :key="domain.id"
        data-testid="domain-card"
      >
        <div class="flex items-center justify-between gap-2">
          <h2 class="font-medium text-highlighted break-all">
            {{ domain.name }}
          </h2>
          <UButton
            icon="i-lucide-trash-2"
            color="error"
            variant="ghost"
            :aria-label="`${t('app.domain.delete')}: ${domain.name}`"
            :disabled="shelvesOn(domain).length > 0"
            :title="shelvesOn(domain).length > 0 ? t('app.domain.inUse') : undefined"
            @click="openDelete(domain)"
          />
        </div>

        <ul
          v-if="shelvesOn(domain).length"
          class="pt-2 space-y-1 text-sm"
        >
          <li
            v-for="shelf in shelvesOn(domain)"
            :key="shelf.id"
            class="flex flex-wrap items-center gap-x-2"
          >
            <ULink :to="`/app/shelf/${shelf.id}`">
              {{ shelf.title }}
            </ULink>
            <ULink
              :to="shelfUrl(shelf)"
              target="_blank"
              class="text-muted break-all"
            >
              {{ shelfUrl(shelf) }}
            </ULink>
            <UBadge
              v-if="!shelf.path"
              color="neutral"
              variant="subtle"
              size="sm"
            >
              {{ t('app.domain.root') }}
            </UBadge>
          </li>
        </ul>
        <p
          v-else
          class="pt-2 text-sm text-muted"
        >
          {{ t('app.domain.unused') }}
        </p>

        <ShelfDomainStatus
          v-if="domain.status"
          :status="domain.status"
          class="pt-3"
        />
      </UCard>
    </div>

    <DomainDnsGuide
      v-model:open="guideOpen"
      :domains="domains"
    />

    <ConfirmDialog
      v-model:open="deleteOpen"
      :title="t('app.domain.deleteConfirm.title')"
      :description="t('app.domain.deleteConfirm.description', { name: deletingDomain?.name })"
      :loading="deleting"
      @confirm="confirmDelete"
    />
  </div>
</template>
