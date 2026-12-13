<script setup lang="ts">
import { Check, Truck } from 'lucide-vue-next'

// Shown when no logistics company on BOL covers a route yet.
// Needs no backend: each action opens WhatsApp (or email) to BOL with a
// ready message, the same way the "same places every week" form works.
const props = defineProps<{ routeLabel: string, partial?: boolean }>()

const { whatsappUrl, socialLinks } = useSiteConfig()

const phone = ref('')
const done = ref(false)

const channelHref = computed(
  () => socialLinks.value.find((link) => link.label === 'WhatsApp channel')?.href || '',
)
const route = computed(() => props.routeLabel.replace('→', 'to'))

function send(lines: string[], subject: string) {
  const text = encodeURIComponent(lines.join('\n'))
  const href = whatsappUrl.value
    ? `${whatsappUrl.value}${whatsappUrl.value.includes('?') ? '&' : '?'}text=${text}`
    : `mailto:hello@basedonlogistics.com?subject=${encodeURIComponent(subject)}&body=${text}`
  window.open(href, '_blank', 'noopener')
}

function notifyMe() {
  if (!phone.value.trim()) return
  send(
    [`Please tell me when a company on BOL goes from ${route.value}.`, `My number: ${phone.value.trim()}`],
    'Tell me when a company goes there',
  )
  done.value = true
}


const inputClass =
  'w-full rounded-xl border border-ink-900/12 bg-surface px-3.5 py-3 text-[14px] text-ink-900 outline-none transition placeholder:text-ink-900/35 focus:border-accent-500 focus:ring-2 focus:ring-accent-500/20 dark:border-white/12'
</script>

<template>
  <div class="py-2">
    <template v-if="!done">
      <div class="flex flex-col items-center gap-2.5 pt-4 text-center">
        <IconTile v-if="!partial" tone="neutral" rounded="2xl">
          <Truck :size="18" />
        </IconTile>
        <p class="text-[13px] font-semibold">
          {{ partial ? 'Want a company that goes all the way?' : 'No company on BOL goes there yet' }}
        </p>
        <p class="max-w-[300px] text-[11.5px] leading-relaxed text-ink-900/55">
          We add companies every week. Leave your number and we’ll tell you on WhatsApp when one goes there.
        </p>
      </div>

      <form class="mt-4 flex gap-2" @submit.prevent="notifyMe">
        <input v-model="phone" type="tel" inputmode="tel" autocomplete="tel" :class="inputClass" placeholder="0803 000 0000" aria-label="Your WhatsApp number" />
        <button
          type="submit"
          class="shrink-0 rounded-xl bg-accent-500 px-4 text-[13px] font-semibold text-white transition hover:bg-accent-400 disabled:opacity-60"
          :disabled="!phone.trim()"
        >
          Tell me
        </button>
      </form>

    </template>

    <div v-else class="flex flex-col items-center gap-2.5 py-6 text-center">
      <span class="flex size-11 items-center justify-center rounded-full bg-success-100 text-success-700 dark:bg-[#064e3b] dark:text-[#a7f3d0]">
        <Check :size="20" />
      </span>
      <p class="text-[13px] font-semibold">
        You’re on the list
      </p>
      <p class="max-w-[300px] text-[11.5px] leading-relaxed text-ink-900/55">
        When a company starts going from {{ route }}, we’ll send you one message.
      </p>
      <a
        v-if="channelHref"
        :href="channelHref"
        target="_blank"
        rel="noopener"
        class="mt-1 text-[12px] font-semibold text-accent-700 hover:underline dark:text-accent-300"
      >
        Follow BOL on WhatsApp for new routes
      </a>
      <button type="button" class="text-[11.5px] font-medium text-ink-900/50 hover:underline" @click="done = false">
        Back
      </button>
    </div>
  </div>
</template>
