<script setup lang="ts">
import { Eye, EyeOff } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    modelValue: string
    required?: boolean
    minlength?: number
    autocomplete?: string
    placeholder?: string
    inputClass?: string
  }>(),
  {
    inputClass:
      'min-h-11 w-full rounded-xl border border-ink-900/15 bg-canvas px-3.5 py-2.5 text-[15px] text-ink-900 transition placeholder:text-ink-900/50 hover:border-ink-900/30 focus:border-accent-600 focus:bg-surface dark:border-white/15 dark:placeholder:text-white/50',
  },
)

defineEmits<{ 'update:modelValue': [value: string] }>()

const visible = ref(false)
</script>

<template>
  <div class="relative">
    <input
      :value="props.modelValue"
      :type="visible ? 'text' : 'password'"
      :required="props.required"
      :minlength="props.minlength"
      :autocomplete="props.autocomplete"
      :placeholder="props.placeholder"
      :class="props.inputClass"
      style="padding-right: 2.75rem"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
    <button
      type="button"
      class="absolute inset-y-0 right-0 flex w-11 items-center justify-center text-ink-900/55 transition hover:text-ink-900"
      :aria-label="visible ? 'Hide password' : 'Show password'"
      :aria-pressed="visible"
      @click="visible = !visible"
    >
      <EyeOff v-if="visible" :size="16" />
      <Eye v-else :size="16" />
    </button>
  </div>
</template>
