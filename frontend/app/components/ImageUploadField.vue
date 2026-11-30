<script setup lang="ts">
import { ImagePlus, Loader2, X } from 'lucide-vue-next'
import { UPLOAD_LIMITS } from '~/composables/useUploads'
import type { CompleteResponse } from '~/composables/useUploads'

const props = withDefaults(
  defineProps<{
    modelValue?: string
    kind: 'logo' | 'favicon' | 'banner' | 'company_photo'
    label: string
    hint?: string
    disabled?: boolean
    previewClass?: string
  }>(),
  { modelValue: '', hint: '', disabled: false, previewClass: 'size-16 rounded-xl object-cover' },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  uploaded: [payload: CompleteResponse]
}>()

const { uploadCompanyFile } = useUploads()
const uploading = ref(false)
const error = ref('')

const limit = computed(() => UPLOAD_LIMITS[props.kind] ?? UPLOAD_LIMITS.logo!)

function reset(input: HTMLInputElement) {
  input.value = ''
}

async function onFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  error.value = ''
  if (props.disabled) {
    reset(input)
    return
  }
  if (file.size > limit.value.maxBytes) {
    error.value = `That file is too large. ${limit.value.label}.`
    reset(input)
    return
  }
  uploading.value = true
  try {
    const result = await uploadCompanyFile(file, props.kind)
    if (result.file.url) emit('update:modelValue', result.file.url)
    emit('uploaded', result)
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not upload that file. Try a smaller image.')
  } finally {
    uploading.value = false
    reset(input)
  }
}

function clear() {
  error.value = ''
  emit('update:modelValue', '')
}
</script>

<template>
  <div>
    <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">{{ label }}</span>
    <div class="flex items-center gap-3">
      <img
        v-if="modelValue"
        :src="modelValue"
        alt=""
        :class="previewClass"
        class="border border-ink-900/10 bg-white object-cover"
      />
      <span
        v-else
        :class="previewClass"
        class="flex items-center justify-center border border-dashed border-ink-900/20 bg-canvas text-ink-900/30"
      >
        <ImagePlus :size="18" />
      </span>
      <div class="flex min-w-0 flex-1 flex-col gap-1.5">
        <div class="flex flex-wrap gap-2">
          <label
            class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-ink-900/15 bg-surface px-2.5 py-1.5 text-[11px] font-semibold transition hover:border-accent-500/40 hover:bg-accent-50"
            :class="disabled || uploading ? 'pointer-events-none opacity-60' : ''"
          >
            <Loader2 v-if="uploading" :size="13" class="animate-spin" />
            <ImagePlus v-else :size="13" />
            {{ uploading ? 'Uploading…' : modelValue ? 'Replace' : 'Upload' }}
            <input
              type="file"
              :accept="limit.accept"
              class="hidden"
              :disabled="disabled || uploading"
              @change="onFile"
            />
          </label>
          <button
            v-if="modelValue && !disabled"
            type="button"
            class="inline-flex items-center gap-1 rounded-lg border border-ink-900/10 px-2.5 py-1.5 text-[11px] font-medium text-ink-900/55 transition hover:bg-canvas"
            @click="clear"
          >
            <X :size="12" /> Remove
          </button>
        </div>
        <span class="text-[10px] text-ink-900/35">{{ hint || `${limit.label} · optional` }}</span>
      </div>
    </div>
    <p v-if="error" role="alert" class="mt-1.5 text-[11px] text-red-700">{{ error }}</p>
  </div>
</template>
