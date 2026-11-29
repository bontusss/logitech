<script setup lang="ts">
import { loadTurnstile } from '~/utils/turnstile'

const props = withDefaults(
  defineProps<{
    action?: string
    siteKey?: string
  }>(),
  { action: 'submit', siteKey: '' },
)

const token = defineModel<string>({ default: '' })
const emit = defineEmits<{ error: [] }>()

const config = useRuntimeConfig()
const container = ref<HTMLElement | null>(null)
const failed = ref(false)

const siteKey = computed(
  () => props.siteKey || (config.public.turnstileSiteKey as string) || '',
)

let widgetId: string | undefined

function reset() {
  token.value = ''
  if (widgetId && window.turnstile) {
    window.turnstile.reset(widgetId)
  }
}

defineExpose({ reset })

onMounted(async () => {
  if (!siteKey.value) return
  try {
    await loadTurnstile()
    if (!container.value || !window.turnstile) return
    widgetId = window.turnstile.render(container.value, {
      sitekey: siteKey.value,
      action: props.action,
      theme: 'auto',
      callback: (value) => {
        failed.value = false
        token.value = value
      },
      'expired-callback': () => {
        token.value = ''
      },
      'timeout-callback': () => {
        token.value = ''
      },
      'error-callback': () => {
        token.value = ''
        failed.value = true
        emit('error')
      },
    })
  } catch {
    failed.value = true
    emit('error')
  }
})

onBeforeUnmount(() => {
  if (widgetId && window.turnstile) {
    window.turnstile.remove(widgetId)
  }
  widgetId = undefined
})
</script>

<template>
  <div v-if="siteKey" class="min-h-[65px]">
    <div ref="container" />
    <p v-if="failed" class="mt-1 text-[11px] text-red-600">
      Verification could not load. Refresh the page and try again.
    </p>
  </div>
</template>
