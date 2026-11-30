<script setup lang="ts">
import { ImagePlus, Loader2, X } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    modelValue: string[]
    disabled?: boolean
    max?: number
  }>(),
  { disabled: false, max: 8 },
)

const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()

const { uploadCompanyFile } = useUploads()
const uploading = ref(false)
const error = ref('')

const photos = computed(() => props.modelValue ?? [])
const canAdd = computed(() => !props.disabled && photos.value.length < props.max)

async function onFiles(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? []).slice(0, props.max - photos.value.length)
  if (!files.length) return
  error.value = ''
  uploading.value = true
  const uploaded: string[] = []
  try {
    for (const file of files) {
      if (file.size > 8 * 1024 * 1024) {
        error.value = `${file.name} is larger than 8 MB.`
        continue
      }
      const result = await uploadCompanyFile(file, 'company_photo')
      if (result.file.url) uploaded.push(result.file.url)
    }
    if (uploaded.length) {
      emit('update:modelValue', [...photos.value, ...uploaded.filter((url) => !photos.value.includes(url))])
    }
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not upload the photos.')
  } finally {
    uploading.value = false
    input.value = ''
  }
}

function remove(url: string) {
  emit('update:modelValue', photos.value.filter((item) => item !== url))
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between gap-2">
      <span class="text-[11px] font-medium text-ink-900/55">Company photos</span>
      <span class="text-[10px] text-ink-900/35">{{ photos.length }}/{{ max }}</span>
    </div>
    <div class="mt-2 grid grid-cols-3 gap-2 sm:grid-cols-4">
      <div v-for="url in photos" :key="url" class="group relative aspect-[4/3] overflow-hidden rounded-lg border border-ink-900/10">
        <img :src="url" alt="" class="h-full w-full object-cover" />
        <button
          v-if="!disabled"
          type="button"
          aria-label="Remove photo"
          class="absolute top-1 right-1 rounded-md bg-black/55 p-1 text-white opacity-0 transition group-hover:opacity-100"
          @click="remove(url)"
        >
          <X :size="12" />
        </button>
      </div>
      <label
        v-if="canAdd"
        class="flex aspect-[4/3] cursor-pointer flex-col items-center justify-center gap-1 rounded-lg border border-dashed border-ink-900/20 text-[10px] font-medium text-ink-900/45 transition hover:border-accent-500/40 hover:bg-accent-50"
        :class="uploading ? 'pointer-events-none opacity-60' : ''"
      >
        <Loader2 v-if="uploading" :size="16" class="animate-spin" />
        <ImagePlus v-else :size="16" />
        {{ uploading ? 'Uploading…' : 'Add photo' }}
        <input
          type="file"
          multiple
          accept="image/png,image/jpeg,image/webp"
          class="hidden"
          :disabled="uploading"
          @change="onFiles"
        />
      </label>
    </div>
    <p class="mt-1 text-[10px] text-ink-900/35">PNG, JPG or WebP up to 8 MB each · optional</p>
    <p v-if="error" role="alert" class="mt-1 text-[11px] text-red-700">{{ error }}</p>
  </div>
</template>
