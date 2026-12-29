<script setup lang="ts">
import type { Spacer } from '~~/api'

const props = defineProps<{
  spacer?: Spacer
  // Empty: the line takes the text color, faded.
  color?: string
}>()

// Only a horizontal line can be sized in percent, of the page's width.
const size = computed(() => `${props.spacer?.size ?? 48}${props.spacer?.sizeUnit === 'percent' ? '%' : 'px'}`)

const lineStyle = computed(() => {
  const spacer = props.spacer
  if (!spacer || spacer.variant !== 'line') return undefined

  const border = `${spacer.thickness ?? 1}px ${spacer.lineStyle ?? 'solid'} ${props.color || 'currentColor'}`
  const style: Record<string, string> = spacer.orientation === 'vertical'
    ? { height: size.value, borderLeft: border }
    : { width: size.value, maxWidth: '100%', borderTop: border }
  if (!props.color) style.opacity = '0.35'
  return style
})
</script>

<template>
  <div
    class="flex w-full justify-center"
    aria-hidden="true"
    :style="lineStyle ? undefined : { height: size }"
  >
    <div
      v-if="lineStyle"
      data-testid="spacer-line"
      :style="lineStyle"
    />
  </div>
</template>
