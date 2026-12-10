<script setup lang="ts">
defineProps<{ founding?: boolean }>()
const agreed = defineModel<boolean>({ default: false })
const linkClass = 'font-semibold text-accent-700 underline dark:text-accent-400'
</script>

<template>
  <label class="flex items-start gap-2.5 rounded-xl border border-ink-900/10 bg-canvas p-3 text-[12.5px] leading-relaxed text-ink-900/70">
    <input v-model="agreed" type="checkbox" required class="mt-0.5 size-4 shrink-0 accent-[#e06b00]">
    <span>
      I agree to BOL’s
      <NuxtLink to="/terms" target="_blank" :class="linkClass">Terms of Use</NuxtLink>
      and
      <NuxtLink to="/privacy" target="_blank" :class="linkClass">Privacy Policy</NuxtLink><template v-if="founding">,
        including the
        <NuxtLink to="/terms#founding-partners" target="_blank" :class="linkClass">founding partner rules</NuxtLink></template>.
    </span>
  </label>
</template>
