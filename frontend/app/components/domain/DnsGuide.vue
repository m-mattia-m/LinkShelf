<script setup lang="ts">
import type { Domain, SettingPageBody } from '~~/api'
import { useDomainStore } from '~/stores/domain'

const props = defineProps<{
  // The account's domains, to pick from instead of typing.
  domains: Domain[]
}>()

const open = defineModel<boolean>('open', { default: false })

const { t, te } = useI18n()
const toast = useToast()
const domainStore = useDomainStore()
const settings = useState('settings') as unknown as Ref<SettingPageBody | null>
const instanceHost = useRequestURL().hostname
const siteUrl = useRuntimeConfig().public.siteUrl

const STEPS = ['domain', 'provider', 'open', 'record', 'check'] as const
const step = ref(0)
const current = computed(() => STEPS[step.value]!)
const isLast = computed(() => step.value === STEPS.length - 1)

const domain = ref('')
const providerId = ref('')
const provider = computed(() => DNS_PROVIDERS.find(p => p.id === providerId.value))

// Starts over each time, with the first own domain filled in.
watch(open, (isOpen) => {
  if (!isOpen) return
  step.value = 0
  providerId.value = ''
  domain.value = props.domains[0]?.name ?? ''
}, { immediate: true })

const parts = computed(() => splitDomain(domain.value))
const domainValid = computed(() => parts.value.host.includes('.') && validateShelfDomain(parts.value.host) === null)
const localOnly = computed(() => parts.value.host.endsWith('.localhost'))

const target = computed(() => ({
  cname: settings.value?.dnsCname || instanceHost,
  ipv4: settings.value?.dnsIpv4 ?? '',
  ipv6: settings.value?.dnsIpv6 ?? ''
}))

const domainName = computed(() => normalizeShelfDomain(domain.value))
const ownDomain = computed(() => props.domains.find(own => own.name === domainName.value))
const status = computed(() => ownDomain.value?.status)

// What a controller asks for, with the names as a provider expects them: without the domain itself.
const statusRecords = computed(() => (status.value?.records ?? []).map(record => ({
  type: record.type,
  name: relativeRecordName(record.name, parts.value.zone),
  value: record.value
})))
const isTraffic = (record: { type: string }) => ['CNAME', 'A', 'AAAA'].includes(record.type)

// A whole domain can't have the CNAME a controller asks for, so it gets the addresses instead.
const trafficRecords = computed(() => {
  const asked = statusRecords.value.filter(isTraffic)
  return parts.value.name && asked.length ? asked : dnsRecords(parts.value, providerId.value, target.value)
})
// Such as the TXT record which proves that the domain is the user's.
const proofRecords = computed(() => statusRecords.value.filter(record => !isTraffic(record)))
const records = computed(() => [...proofRecords.value, ...trafficRecords.value])
// LinkShelf Cloud always asks for a proof, which is there a moment after the domain was added.
const proofPending = computed(() => isCloudSite(siteUrl) && !localOnly.value && !proofRecords.value.length)
// A provider can't point anyone at "localhost" or take an address as a CNAME.
const noPublicAddress = computed(() =>
  records.value.some(record => record.type === 'CNAME' && /(^|\.)localhost$|^[\d.]+$|^\[/.test(record.value)))

const canContinue = computed(() => {
  if (current.value === 'domain') return domainValid.value
  if (current.value === 'provider') return !!provider.value
  return true
})

function providerName(id: string, name: string): string {
  return id === 'other' ? t('app.domain.guide.otherProvider') : name
}

const params = computed(() => ({ domain: parts.value.host, zone: parts.value.zone, name: parts.value.name }))

const instructions = computed(() => {
  if (!provider.value) return []
  const { id, steps, byKind } = provider.value
  const prefix = `app.domain.guide.provider.${id}`
  const list = Array.from({ length: steps }, (_, i) => t(`${prefix}.step${i + 1}`, params.value))
  if (byKind) list.push(t(`${prefix}.${parts.value.name ? 'subdomain' : 'whole'}`, params.value))
  return list
})

// A proof has a name of its own, also where the other record is opened on the subdomain itself.
function fieldsOf(record: { type: string }): ('name' | 'value')[] {
  return provider.value?.noNameField && isTraffic(record) ? ['value'] : ['name', 'value']
}

// What saving is called where it is more than a "Save" button.
const saveText = computed(() => ['hostpoint', 'strato'].includes(providerId.value)
  ? t(`app.domain.guide.provider.${providerId.value}.save`)
  : t('app.domain.guide.record.save'))

// The field as the chosen provider calls it, which is only known for the records of the traffic.
function fieldLabel(field: 'name' | 'value', record: { type: string }): string {
  const key = `app.domain.guide.provider.${providerId.value}.${field}Field`
  return te(key) && (field === 'name' || isTraffic(record)) ? t(key) : t(`app.shelf.domainStatus.${field}`)
}

function recordTitle(record: { type: string }): string {
  const key = `app.shelf.domainStatus.record.${record.type}.title`
  return te(key) ? t(key) : record.type
}

const testUrl = computed(() => `https://${normalizeShelfDomain(domain.value)}`)
const checkerUrl = computed(() => `https://dnschecker.org/#${trafficRecords.value[0]?.type ?? 'A'}/${parts.value.host}`)

// The domain is added before its records are shown: only then are all of them known.
const adding = ref(false)

async function next() {
  if (current.value === 'domain' && !ownDomain.value) {
    adding.value = true
    try {
      await domainStore.create(domainName.value)
    } catch (err) {
      await handleApiError(err)
      return
    } finally {
      adding.value = false
    }
  }
  step.value++
}

// A controller writes the records and the state a little after the domain was added.
const STATUS_POLL_MS = 5_000
let statusPoll: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  statusPoll = setInterval(() => {
    if (!open.value || !ownDomain.value || status.value?.state === 'ready' || document.hidden) return
    domainStore.fetch().catch(() => { /* The next one may work. */ })
  }, STATUS_POLL_MS)
})
onBeforeUnmount(() => clearInterval(statusPoll))

async function copy(value: string) {
  await navigator.clipboard.writeText(value)
  toast.add({ title: t('app.shelf.domainStatus.copied'), color: 'success', icon: 'i-lucide-clipboard-check' })
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="t('app.domain.guide.title')"
    :description="t('app.domain.guide.progress', { step: step + 1, total: STEPS.length })"
    :ui="{ content: 'sm:max-w-2xl', footer: 'justify-between' }"
  >
    <template #body>
      <UProgress
        :model-value="step + 1"
        :max="STEPS.length"
        size="xs"
        class="pb-4"
      />
      <h3 class="pb-3 font-medium text-highlighted">
        {{ t(`app.domain.guide.${current}.heading`) }}
      </h3>

      <div
        v-if="current === 'domain'"
        class="space-y-3"
      >
        <p class="text-sm text-muted">
          {{ t('app.domain.guide.domain.intro') }}
        </p>
        <UInput
          v-model="domain"
          class="w-full"
          placeholder="links.example.com"
          :aria-label="t('app.domain.name')"
        />
        <div
          v-if="domains.length > 1"
          class="flex flex-wrap gap-2"
        >
          <UButton
            v-for="own in domains"
            :key="own.id"
            :label="own.name"
            color="neutral"
            variant="subtle"
            size="xs"
            @click="domain = own.name"
          />
        </div>
        <p
          v-if="domainValid"
          class="text-sm"
          data-testid="domain-parts"
        >
          {{ t(parts.name ? 'app.domain.guide.domain.isSubdomain' : 'app.domain.guide.domain.isWhole', params) }}
        </p>
        <UAlert
          v-if="localOnly"
          color="info"
          variant="subtle"
          icon="i-lucide-laptop"
          :description="t('app.domain.guide.domain.local')"
        />
      </div>

      <div
        v-else-if="current === 'provider'"
        class="space-y-3"
      >
        <p class="text-sm text-muted">
          {{ t('app.domain.guide.provider.intro', params) }}
        </p>
        <div class="grid gap-2 sm:grid-cols-3">
          <UButton
            v-for="item in DNS_PROVIDERS"
            :key="item.id"
            :label="providerName(item.id, item.name)"
            :color="providerId === item.id ? 'primary' : 'neutral'"
            :variant="providerId === item.id ? 'solid' : 'outline'"
            :aria-pressed="providerId === item.id"
            block
            @click="providerId = item.id"
          />
        </div>
        <ULink
          :to="`https://lookup.icann.org/en/lookup?name=${parts.zone}`"
          target="_blank"
          class="text-sm text-primary"
        >
          {{ t('app.domain.guide.provider.lookup') }}
        </ULink>
      </div>

      <div
        v-else-if="current === 'open' && provider"
        class="space-y-3"
      >
        <ol class="list-decimal space-y-2 ps-5 text-sm">
          <li
            v-for="instruction in instructions"
            :key="instruction"
          >
            {{ instruction }}
          </li>
        </ol>
        <div class="flex flex-wrap gap-2">
          <UButton
            v-if="provider.loginUrl"
            :to="provider.loginUrl"
            target="_blank"
            icon="i-lucide-external-link"
            :label="t('app.domain.guide.open.login', { provider: provider.name })"
          />
          <UButton
            v-if="provider.helpUrl"
            :to="provider.helpUrl"
            target="_blank"
            color="neutral"
            variant="outline"
            icon="i-lucide-life-buoy"
            :label="t('app.domain.guide.open.help', { provider: provider.name })"
          />
        </div>
        <p class="text-xs text-muted">
          {{ t('app.domain.guide.open.menusChange') }}
        </p>
      </div>

      <div
        v-else-if="current === 'record'"
        class="space-y-3"
      >
        <UAlert
          v-if="!trafficRecords.length"
          color="warning"
          variant="subtle"
          icon="i-lucide-triangle-alert"
          :title="t('app.domain.guide.record.needAddress.title')"
          :description="t('app.domain.guide.record.needAddress.description', params)"
        />
        <UAlert
          v-if="proofPending"
          color="info"
          variant="subtle"
          icon="i-lucide-clock"
          :description="t('app.domain.guide.record.proofPending')"
          data-testid="proof-pending"
        />
        <template v-if="records.length">
          <p class="text-sm text-muted">
            {{ t('app.domain.guide.record.intro', { count: records.length }) }}
          </p>
          <UAlert
            v-if="noPublicAddress"
            color="warning"
            variant="subtle"
            icon="i-lucide-triangle-alert"
            :description="t('app.domain.guide.record.noPublicAddress')"
          />
          <dl
            v-for="record in records"
            :key="`${record.type} ${record.name}`"
            class="grid grid-cols-[auto_1fr_auto] items-center gap-x-3 gap-y-1 rounded-md border border-default p-3 text-sm"
            data-testid="dns-record"
          >
            <dt class="col-span-3 font-medium text-highlighted">
              {{ recordTitle(record) }}
            </dt>
            <dt class="text-muted">
              {{ t('app.shelf.domainStatus.type') }}
            </dt>
            <dd class="col-span-2 font-mono">
              {{ record.type }}
            </dd>
            <template
              v-for="field in fieldsOf(record)"
              :key="field"
            >
              <dt class="text-muted">
                {{ fieldLabel(field, record) }}
              </dt>
              <dd class="font-mono break-all">
                {{ record[field] }}
              </dd>
              <dd>
                <UButton
                  icon="i-lucide-copy"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  :aria-label="`${t('app.shelf.domainStatus.copy')}: ${fieldLabel(field, record)} ${record.type}`"
                  @click="copy(record[field])"
                />
              </dd>
            </template>
          </dl>
          <ul class="list-disc space-y-1 ps-5 text-sm">
            <li v-if="proofRecords.length">
              {{ t('app.domain.guide.record.proof', params) }}
            </li>
            <li v-if="providerId === 'cloudflare'">
              {{ t('app.domain.guide.record.cloudflareProxy') }}
            </li>
            <li v-if="records.some(record => record.name === '@' && fieldsOf(record).includes('name'))">
              {{ t('app.domain.guide.record.atSign', { sign: '@' }) }}
            </li>
            <li>{{ t('app.domain.guide.record.ttl') }}</li>
            <li>{{ t('app.domain.guide.record.conflicts') }}</li>
            <li>{{ saveText }}</li>
          </ul>
        </template>
      </div>

      <div
        v-else
        class="space-y-3 text-sm"
      >
        <ShelfDomainStatus
          v-if="status"
          :status="{ ...status, records: [] }"
        />
        <ol class="list-decimal space-y-2 ps-5">
          <li>{{ t('app.domain.guide.check.wait') }}</li>
          <li>{{ t('app.domain.guide.check.checker', params) }}</li>
          <li>{{ t('app.domain.guide.check.shelf', params) }}</li>
          <li>{{ t('app.domain.guide.check.open', params) }}</li>
        </ol>
        <div class="flex flex-wrap gap-2">
          <UButton
            :to="checkerUrl"
            target="_blank"
            color="neutral"
            variant="outline"
            icon="i-lucide-search-check"
            :label="t('app.domain.guide.check.checkDns')"
          />
          <UButton
            :to="testUrl"
            target="_blank"
            color="neutral"
            variant="outline"
            icon="i-lucide-external-link"
            :label="t('app.domain.guide.check.openDomain')"
          />
        </div>
        <p class="text-muted">
          {{ t('app.domain.guide.check.trouble') }}
        </p>
      </div>
    </template>

    <template #footer>
      <UButton
        :label="t('app.domain.guide.back')"
        color="neutral"
        variant="outline"
        icon="i-lucide-arrow-left"
        :disabled="step === 0"
        @click="step--"
      />
      <UButton
        v-if="!isLast"
        :label="current === 'domain' && !ownDomain ? t('app.domain.add') : t('app.domain.guide.next')"
        trailing-icon="i-lucide-arrow-right"
        :disabled="!canContinue"
        :loading="adding"
        @click="next"
      />
      <UButton
        v-else
        :label="t('app.domain.guide.done')"
        icon="i-lucide-check"
        @click="open = false"
      />
    </template>
  </UModal>
</template>
