<script setup lang="ts">
import type { YamlTokenKind } from '~/utils/highlightYaml'

definePageMeta({
  layout: 'app',
  middleware: 'admin'
})

const { t } = useI18n()
const toast = useToast()

const yaml = ref('')
const loading = ref(true)
const failed = ref(false)

const tokens = computed(() => highlightYaml(yaml.value))
const colors: Record<YamlTokenKind, string> = {
  plain: '',
  punctuation: 'text-dimmed',
  key: 'font-semibold text-sky-800 dark:text-sky-300',
  string: 'text-green-700 dark:text-green-300',
  number: 'text-amber-700 dark:text-amber-300',
  keyword: 'text-purple-700 dark:text-purple-300',
  secret: 'text-rose-600 dark:text-rose-400'
}

onMounted(async () => {
  try {
    // The server replaces every secret, so none of them ever reaches the browser.
    yaml.value = (await useApi().setting.getConfiguration()).yaml
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
})

async function copy() {
  try {
    await navigator.clipboard.writeText(yaml.value)
    toast.add({ title: t('app.settings.configuration.copied'), color: 'success' })
  } catch {
    toast.add({ title: t('app.settings.configuration.copyFailed'), color: 'error' })
  }
}
</script>

<template>
  <div>
    <div class="flex justify-between items-center gap-4 pb-4">
      <h1 class="text-2xl text-highlighted">
        {{ t('app.settings.configuration.title') }}
      </h1>

      <UButton
        v-if="yaml"
        icon="i-lucide-copy"
        :label="t('app.settings.configuration.copy')"
        color="neutral"
        variant="outline"
        @click="copy"
      />
    </div>

    <p class="pb-4 text-muted">
      {{ t('app.settings.configuration.intro') }}
    </p>

    <USkeleton
      v-if="loading"
      class="h-96 w-full"
    />

    <UAlert
      v-else-if="failed"
      color="error"
      variant="subtle"
      :title="t('app.settings.configuration.loadFailed')"
    />

    <!-- No line breaks inside the pre: they would show up in the YAML. -->
    <pre
      v-else
      class="overflow-x-auto rounded-lg border border-default bg-elevated/50 p-4 text-sm leading-6"
    ><code><span
      v-for="(token, index) in tokens"
      :key="index"
      :class="colors[token.kind]"
    >{{ token.text }}</span></code></pre>
  </div>
</template>
