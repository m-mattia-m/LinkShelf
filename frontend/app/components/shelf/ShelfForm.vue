<script setup lang="ts">
import { reactive, watch, ref, computed, onMounted } from 'vue'
import type { SettingPageBody, Shelf, ShelfBase } from '~~/api'
import type { FormError, SelectItem } from '@nuxt/ui'
import * as v from 'valibot'
import { useDomainStore } from '~/stores/domain'
import { useThemeStore } from '~/stores/theme'

const props = defineProps<{
  modelValue?: Shelf
}>()

const { t } = useI18n()
const { user: currentUser } = useCurrentUser()
const websiteSettings = useState('settings') as unknown as Ref<SettingPageBody | null>
const userBasedPaths = computed(() => websiteSettings.value?.userBasedPaths ?? false)
const origin = useRequestURL().origin

const themeStore = useThemeStore()
onMounted(() => {
  if (!themeStore.loaded) themeStore.fetch()
})

// Reka UI's Select reserves "" for cleared, so "no theme" needs a sentinel.
const NO_THEME_VALUE = '__none__'

const themeItems = computed<SelectItem[]>(() => [
  { label: t('app.shelf.form.noTheme'), value: NO_THEME_VALUE },
  ...(themeStore.instance.length
    ? [{ type: 'label' as const, label: t('app.shelf.form.instanceThemes') }, ...themeStore.instance.map(t => ({ label: t.name, value: t.id }))]
    : []),
  ...(themeStore.mine.length
    ? [{ type: 'label' as const, label: t('app.shelf.form.yourThemes') }, ...themeStore.mine.map(t => ({ label: t.name, value: t.id }))]
    : [])
])

const emit = defineEmits<{
  (e: 'update:modelValue', value: ShelfBase): void
}>()

// The email is stored as mailto:, which nobody wants to edit.
function editableSocialLinks(links: Record<string, string> | undefined): Record<string, string> {
  const copy = { ...links }
  if (copy.email) copy.email = copy.email.replace(/^mailto:/, '')
  return copy
}

const form = reactive({
  title: props.modelValue?.title ?? '',
  description: props.modelValue?.description ?? '',
  domainId: props.modelValue?.domainId ?? '',
  path: props.modelValue?.path ?? '',
  icon: props.modelValue?.icon ?? '',
  themeId: props.modelValue?.themeId ?? '',
  noIndex: props.modelValue?.noIndex ?? false,
  // New shelves default to showing the default footer.
  footerEnabled: props.modelValue?.footerEnabled ?? true,
  footerCustomText: props.modelValue?.footerCustomText ?? '',
  socialLinks: editableSocialLinks(props.modelValue?.socialLinks),
  socialInHeader: props.modelValue?.socialInHeader ?? true,
  socialInFooter: props.modelValue?.socialInFooter ?? false
})

const domainStore = useDomainStore()
onMounted(async () => {
  // Fetched every time, a domain may just have been added.
  try {
    await domainStore.fetch()
  } catch (err) {
    await handleApiError(err)
  }
})

// Like NO_THEME_VALUE: the Select can't hold "".
const NO_DOMAIN_VALUE = '__none__'

// Only the domains of the shelf's owner, who is not the signed-in user when an admin edits.
const domainItems = computed(() => {
  const ownerId = props.modelValue?.userId || currentUser.value?.id
  const owned = domainStore.domains
    .filter(domain => domain.userId === ownerId)
    .map(domain => ({ label: domain.name, value: domain.id }))
  const current = props.modelValue?.domainId
  if (current && props.modelValue?.domain && !owned.some(item => item.value === current)) {
    owned.push({ label: props.modelValue.domain, value: current })
  }
  return [{ label: t('app.shelf.form.thisInstance'), value: NO_DOMAIN_VALUE }, ...owned]
})

const selectedDomainId = computed({
  get: () => form.domainId || NO_DOMAIN_VALUE,
  set: (value: string) => {
    form.domainId = value === NO_DOMAIN_VALUE ? '' : value
  }
})

const selectedDomain = computed(() => form.domainId
  ? domainItems.value.find(item => item.value === form.domainId)?.label ?? ''
  : '')

// Reserved words are pages of the app, which a domain serves too. A shelf keeps the one it has.
function pathAllowed(value: string): boolean {
  const unchanged = value === props.modelValue?.path && form.domainId === (props.modelValue?.domainId ?? '')
  if (unchanged || !isRouteReservedPath(value)) return true
  return !form.domainId && userBasedPaths.value
}

const schema = computed(() => v.object({
  title: v.pipe(v.string(), v.nonEmpty(t('validation.required'))),
  description: v.string(),
  domainId: v.string(),
  path: v.pipe(
    v.string(),
    // On a domain, no path means its root.
    v.check(value => form.domainId !== '' || value.trim() !== '', t('validation.path.missing')),
    v.check(value => /^[a-zA-Z0-9-]*$/.test(value), t('validation.path.invalid')),
    v.check(pathAllowed, t('validation.path.reserved'))
  ),
  icon: v.string(),
  footerCustomText: v.pipe(v.string(), v.maxLength(500, t('validation.maxLength', { max: 500 })))
}))

// The shelf's URL; keeps the owner's username when an admin edits it.
const ownerUsername = computed(() => props.modelValue?.username || currentUser.value?.username || '')
const pathHelp = computed(() => {
  if (selectedDomain.value) {
    const url = `https://${selectedDomain.value}${form.path ? `/${form.path}` : ''}`
    return t(form.path ? 'app.shelf.form.onDomainHelp' : 'app.shelf.form.rootHelp', { url })
  }
  return userBasedPaths.value
    ? `${origin}/${ownerUsername.value || '<username>'}/${form.path}`
    : `${origin}/${form.path}`
})

// The status belongs to the saved domain, another selection has its own on the Domains page.
const domainStatus = computed(() =>
  form.domainId && form.domainId === props.modelValue?.domainId ? props.modelValue.domainStatus ?? null : null)

const selectedThemeId = computed({
  get: () => form.themeId || NO_THEME_VALUE,
  set: (value: string) => {
    form.themeId = value === NO_THEME_VALUE ? '' : value
  }
})

const formRef = ref<{ validate: () => Promise<unknown>, setErrors: (errs: FormError[]) => void }>()

async function validate(): Promise<boolean> {
  try {
    await formRef.value!.validate()
    return true
  } catch {
    return false
  }
}

function setErrors(errs: FormError[]) {
  formRef.value?.setErrors(errs)
}

defineExpose({ validate, setErrors })

// Sync parent → form
watch(
  () => props.modelValue,
  (newShelf) => {
    if (!newShelf) return
    Object.assign(form, {
      title: newShelf.title,
      description: newShelf.description,
      domainId: newShelf.domainId ?? '',
      path: newShelf.path,
      icon: newShelf.icon,
      // Clear a missing theme instead of showing its stale id.
      themeId: newShelf.themeMissing ? '' : newShelf.themeId,
      // Fall back to defaults for shelves missing these fields.
      noIndex: newShelf.noIndex ?? false,
      footerEnabled: newShelf.footerEnabled ?? true,
      footerCustomText: newShelf.footerCustomText ?? '',
      socialLinks: editableSocialLinks(newShelf.socialLinks),
      socialInHeader: newShelf.socialInHeader ?? true,
      socialInFooter: newShelf.socialInFooter ?? false
    })
  },
  { immediate: true }
)

// Sync form → parent. Immediate, so that an untouched form can be submitted too.
watch(
  form,
  () => emit('update:modelValue', { ...form, path: form.path.trim() }),
  { deep: true, immediate: true }
)
</script>

<template>
  <UForm
    ref="formRef"
    :schema="schema"
    :state="form"
  >
    <UFormField
      :label="t('app.shelf.form.title')"
      name="title"
      required
    >
      <UInput
        v-model="form.title"
        class="w-full"
      />
    </UFormField>

    <UFormField
      :label="t('app.shelf.form.description')"
      name="description"
      class="pt-4"
    >
      <UTextarea
        v-model="form.description"
        class="w-full"
      />
    </UFormField>

    <UFormField
      :label="t('app.shelf.form.icon')"
      name="icon"
      class="pt-4"
      :help="t('app.shelf.form.iconHelp')"
    >
      <IconPicker
        v-model="form.icon"
        placeholder="i-lucide-book-open"
      />
    </UFormField>

    <UCheckbox
      v-model="form.noIndex"
      name="noIndex"
      class="pt-4"
      :label="t('app.shelf.form.noIndex')"
      :description="t('app.shelf.form.noIndexHelp')"
    />

    <UCheckbox
      v-model="form.footerEnabled"
      name="footerEnabled"
      class="pt-4"
      :label="t('app.shelf.form.showFooter')"
      :description="t('app.shelf.form.showFooterHelp')"
    />

    <UFormField
      v-if="form.footerEnabled"
      :label="t('app.shelf.form.footerText')"
      name="footerCustomText"
      class="pt-4"
      :help="t('app.shelf.form.footerTextHelp')"
    >
      <UTextarea
        v-model="form.footerCustomText"
        class="w-full"
        :rows="2"
        :placeholder="t('linkpage.poweredBy')"
      />
    </UFormField>

    <fieldset class="pt-4">
      <legend class="text-sm font-medium">
        {{ t('app.shelf.social.title') }}
      </legend>
      <p class="text-sm text-muted">
        {{ t('app.shelf.social.help') }}
      </p>
      <div class="grid gap-2 pt-2 sm:grid-cols-2">
        <UInput
          v-for="platform in SOCIAL_PLATFORMS"
          :key="platform.key"
          v-model="form.socialLinks[platform.key]"
          :icon="platform.icon"
          :placeholder="`${platform.label ?? t(`app.shelf.social.${platform.key}`)}: ${platform.placeholder}`"
          :aria-label="platform.label ?? t(`app.shelf.social.${platform.key}`)"
          class="w-full"
        />
      </div>
      <UCheckbox
        v-model="form.socialInHeader"
        name="socialInHeader"
        class="pt-2"
        :label="t('app.shelf.social.inHeader')"
      />
      <UCheckbox
        v-model="form.socialInFooter"
        name="socialInFooter"
        class="pt-2"
        :label="t('app.shelf.social.inFooter')"
      />
    </fieldset>

    <UAlert
      v-if="modelValue?.themeMissing"
      color="warning"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      :title="t('app.shelf.form.themeMissing.title')"
      :description="t('app.shelf.form.themeMissing.description')"
      class="mt-4"
    />

    <UFormField
      :label="t('app.shelf.form.theme')"
      name="themeId"
      class="pt-4"
      :help="t('app.shelf.form.themeHelp')"
    >
      <USelect
        v-model="selectedThemeId"
        :items="themeItems"
        value-key="value"
        class="w-full"
      />
    </UFormField>

    <UFormField
      :label="t('app.shelf.form.domain')"
      name="domainId"
      class="pt-4"
    >
      <USelect
        v-model="selectedDomainId"
        :items="domainItems"
        value-key="value"
        class="w-full"
      />
      <template #help>
        {{ t('app.shelf.form.domainHelp') }}
        <ULink
          to="/app/domains"
          class="text-primary"
        >
          {{ t('app.shelf.form.manageDomains') }}
        </ULink>
      </template>
    </UFormField>
    <ShelfDomainStatus
      v-if="domainStatus"
      :status="domainStatus"
    />

    <UFormField
      :label="t('app.shelf.form.path')"
      name="path"
      class="pt-4"
      :help="pathHelp"
      :required="!form.domainId"
    >
      <UInput
        v-model="form.path"
        class="w-full"
      />
    </UFormField>
  </UForm>
</template>
