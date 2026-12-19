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

const authActions = new Set(['login', 'register_customer', 'register_company', 'forgot_password'])
const isAuthAction = computed(() => authActions.has(props.action))
const authTurnstileEnabled = useState<boolean>('turnstile-auth-enabled', () => true)
const authSettingLoaded = useState<boolean>('turnstile-auth-setting-loaded', () => false)

const siteKey = computed(
  () => props.siteKey || (config.public.turnstileSiteKey as string) || '',
)
const active = computed(() => Boolean(siteKey.value) && (!isAuthAction.value || authTurnstileEnabled.value))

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
  if (isAuthAction.value && !authSettingLoaded.value) {
    try {
      const baseURL = (config.public.apiBase as string) || '/api/v1'
      const result = await $fetch<{ turnstile?: { enabled?: boolean } }>('/public/config', { baseURL })
      authTurnstileEnabled.value = result.turnstile?.enabled !== false
    } catch {
      authTurnstileEnabled.value = true
    }
    authSettingLoaded.value = true
  }
  if (!active.value) return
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
  <div v-if="active" class="min-h-[65px]">
    <div ref="container" />
    <p v-if="failed" class="mt-1 text-[11px] text-red-600">
      Verification could not load. Refresh the page and try again.
    </p>
  </div>
</template>
