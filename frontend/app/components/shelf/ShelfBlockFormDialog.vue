<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import * as v from 'valibot'
import type { Link, LinkBase, SpacerLineStyleEnum, SpacerOrientationEnum, SpacerSizeUnitEnum, SpacerVariantEnum } from '~~/api'
import { useLinkStore } from '~/stores/link'

// Creates and edits text and spacer blocks; links have ShelfLinkFormDialog.
const props = withDefaults(defineProps<{
  type: 'text' | 'spacer'
  mode?: 'create' | 'edit'
  sectionId: string
  block?: Link
}>(), {
  mode: 'create'
})

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const open = defineModel<boolean>('open', { default: false })

const { t } = useI18n()
const linkStore = useLinkStore()
const saving = ref(false)

const MAX_TEXT = 2000

function initial() {
  const spacer = props.block?.spacer
  return {
    content: props.block?.content ?? '',
    variant: (spacer?.variant ?? 'line') as SpacerVariantEnum,
    orientation: (spacer?.orientation ?? 'horizontal') as SpacerOrientationEnum,
    lineStyle: (spacer?.lineStyle ?? 'solid') as SpacerLineStyleEnum,
    thickness: spacer?.thickness ?? 1,
    size: spacer?.size ?? 48,
    sizeUnit: (spacer?.sizeUnit ?? 'px') as SpacerSizeUnitEnum,
    color: storedColor(props.block?.color)
  }
}

const form = reactive(initial())

watch([open, () => props.block, () => props.type], () => {
  if (open.value) Object.assign(form, initial())
})

// Only a horizontal line has a width that can follow the page.
const isHorizontalLine = computed(() => form.variant === 'line' && form.orientation === 'horizontal')
const unit = computed<SpacerSizeUnitEnum>(() => isHorizontalLine.value ? form.sizeUnit : 'px')
const sizeRange = computed(() => unit.value === 'percent' ? { min: 1, max: 100 } : { min: 8, max: 320 })
const unitItems: { label: string, value: SpacerSizeUnitEnum }[] = [{ label: 'px', value: 'px' }, { label: '%', value: 'percent' }]

// A number of the other unit means something else, so start from that unit's default.
function changeUnit(next: SpacerSizeUnitEnum) {
  if (next === form.sizeUnit) return
  form.sizeUnit = next
  form.size = next === 'percent' ? 50 : 48
}

watch(isHorizontalLine, (horizontal) => {
  if (!horizontal) changeUnit('px')
})

const wholeNumber = (min: number, max: number) => {
  const message = t('validation.range', { min, max })
  return v.pipe(v.number(message), v.integer(message), v.minValue(min, message), v.maxValue(max, message))
}

const schema = computed(() => props.type === 'text'
  ? v.object({
      content: v.pipe(
        v.string(),
        v.check(value => value.trim() !== '', t('validation.required')),
        v.maxLength(MAX_TEXT, t('validation.maxLength', { max: MAX_TEXT }))
      )
    })
  : v.object({
      size: wholeNumber(sizeRange.value.min, sizeRange.value.max),
      thickness: form.variant === 'line' ? wholeNumber(1, 16) : v.any(),
      color: v.pipe(
        v.string(),
        v.check(value => value === '' || /^#[0-9a-fA-F]{6}$/.test(value), t('validation.hexColor'))
      )
    }))

const sizeLabel = computed(() => {
  if (form.variant !== 'line') return 'app.block.spacer.height'
  return isHorizontalLine.value ? 'app.block.spacer.width' : 'app.block.spacer.length'
})

const variantItems = computed(() => [
  { label: t('app.block.spacer.variants.line'), value: 'line' },
  { label: t('app.block.spacer.variants.empty'), value: 'empty' }
])
const orientationItems = computed(() => [
  { label: t('app.block.spacer.orientations.horizontal'), value: 'horizontal' },
  { label: t('app.block.spacer.orientations.vertical'), value: 'vertical' }
])
const lineStyleItems = computed(() => [
  { label: t('app.block.spacer.lineStyles.solid'), value: 'solid' },
  { label: t('app.block.spacer.lineStyles.dotted'), value: 'dotted' }
])

const spacer = computed(() => form.variant === 'line'
  ? {
      variant: form.variant,
      orientation: form.orientation,
      lineStyle: form.lineStyle,
      thickness: form.thickness,
      size: form.size,
      sizeUnit: unit.value
    }
  : { variant: form.variant, size: form.size })

const formRef = ref<{
  validate: () => Promise<unknown>
  setErrors: (errs: { name?: string, message: string }[]) => void
} | null>(null)

async function save(close: () => void) {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }

  saving.value = true
  try {
    const base = { title: '', link: '', icon: '', sectionId: props.sectionId }
    const linkBase: LinkBase = props.type === 'text'
      ? { ...base, type: 'text', content: form.content, color: '' }
      : { ...base, type: 'spacer', spacer: spacer.value, color: form.variant === 'line' ? form.color : '' }

    if (props.mode === 'edit' && props.block) {
      await linkStore.update(props.block.id, linkBase)
    } else {
      await linkStore.create(linkBase)
    }

    emit('saved')
    close()
  } catch (err) {
    await handleApiError(err, formRef.value)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="t(type === 'text' ? 'app.block.text.title' : 'app.block.spacer.title')"
    :ui="{ footer: 'justify-end' }"
  >
    <template #body>
      <UForm
        ref="formRef"
        :schema="schema"
        :state="form"
        class="flex flex-col gap-4"
      >
        <UFormField
          v-if="type === 'text'"
          :label="t('app.block.text.content')"
          name="content"
          :help="t('app.block.text.help')"
          required
        >
          <UTextarea
            v-model="form.content"
            class="w-full"
            :rows="5"
          />
        </UFormField>

        <template v-else>
          <UFormField
            :label="t('app.block.spacer.variant')"
            name="variant"
          >
            <USelect
              v-model="form.variant"
              :items="variantItems"
              class="w-full"
            />
          </UFormField>

          <template v-if="form.variant === 'line'">
            <UFormField
              :label="t('app.block.spacer.orientation')"
              name="orientation"
            >
              <USelect
                v-model="form.orientation"
                :items="orientationItems"
                class="w-full"
              />
            </UFormField>
            <UFormField
              :label="t('app.block.spacer.lineStyle')"
              name="lineStyle"
            >
              <USelect
                v-model="form.lineStyle"
                :items="lineStyleItems"
                class="w-full"
              />
            </UFormField>
            <UFormField
              :label="t('app.block.spacer.thickness')"
              name="thickness"
            >
              <UInput
                v-model.number="form.thickness"
                type="number"
                min="1"
                max="16"
                class="w-full"
              />
            </UFormField>
          </template>

          <UFormField
            :label="t(sizeLabel)"
            name="size"
          >
            <div class="flex gap-2">
              <UInput
                v-model.number="form.size"
                type="number"
                :min="sizeRange.min"
                :max="sizeRange.max"
                class="w-full"
              />
              <USelect
                v-if="isHorizontalLine"
                :model-value="form.sizeUnit"
                :items="unitItems"
                :aria-label="t('app.block.spacer.unit')"
                class="w-24 shrink-0"
                @update:model-value="changeUnit"
              />
            </div>
          </UFormField>

          <UFormField
            v-if="form.variant === 'line'"
            :label="t('app.link.form.color')"
            name="color"
            :help="t('app.block.spacer.colorHelp')"
          >
            <div
              v-if="form.color"
              class="flex items-center gap-2"
            >
              <UColorPicker
                :model-value="storedColor(form.color) || '#888888'"
                format="hex"
                @update:model-value="form.color = $event ?? ''"
              />
              <UInput
                v-model="form.color"
                class="w-full"
                placeholder="#000000"
              />
              <UButton
                icon="i-lucide-x"
                size="sm"
                color="neutral"
                variant="ghost"
                :aria-label="t('app.link.form.clearColor')"
                @click="form.color = ''"
              />
            </div>
            <UButton
              v-else
              :label="t('app.link.form.setColor')"
              icon="i-lucide-palette"
              color="neutral"
              variant="outline"
              @click="form.color = '#888888'"
            />
          </UFormField>

          <div class="rounded-md border border-default p-3">
            <ShelfSpacer
              :spacer="spacer"
              :color="form.color"
              class="max-h-40 overflow-hidden"
            />
          </div>
        </template>
      </UForm>
    </template>

    <template #footer="{ close }">
      <UButton
        :label="t('common.cancel')"
        color="neutral"
        variant="outline"
        @click="close"
      />
      <UButton
        :label="t('common.submit')"
        color="neutral"
        :loading="saving"
        @click="save(close)"
      />
    </template>
  </UModal>
</template>
