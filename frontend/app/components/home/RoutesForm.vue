<script setup lang="ts">
import { Plus, Send, X } from 'lucide-vue-next'

// For now the details are sent as a WhatsApp message to the BOL number
// (NUXT_PUBLIC_WHATSAPP_URL), or as an email if no number is set.
// Nothing is saved on the server yet.
const { whatsappUrl } = useSiteConfig()

const name = ref('')
const phone = ref('')
const email = ref('')
const routes = ref([{ from: '', to: '' }])
const error = ref('')

function addRoute() {
  routes.value.push({ from: '', to: '' })
}

function removeRoute(index: number) {
  routes.value.splice(index, 1)
}

function submit() {
  error.value = ''
  const filled = routes.value.filter((route) => route.from.trim() && route.to.trim())
  if (!name.value.trim() || !phone.value.trim() || filled.length === 0) {
    error.value = 'Add your name, your WhatsApp number and at least one place you send from and to.'
    return
  }

  const lines = [
    'Hi BOL, these are the places I send to:',
    ...filled.map((route) => `- ${route.from.trim()} to ${route.to.trim()}`),
    '',
    `Name: ${name.value.trim()}`,
    `WhatsApp: ${phone.value.trim()}`,
    ...(email.value.trim() ? [`Email: ${email.value.trim()}`] : []),
  ]
  const text = encodeURIComponent(lines.join('\n'))

  const href = whatsappUrl.value
    ? `${whatsappUrl.value}${whatsappUrl.value.includes('?') ? '&' : '?'}text=${text}`
    : `mailto:hello@basedonlogistics.com?subject=${encodeURIComponent('My routes')}&body=${text}`
  window.open(href, '_blank', 'noopener')
}

const inputClass =
  'w-full rounded-xl border border-ink-900/12 bg-surface px-3.5 py-3 text-[14px] text-ink-900 outline-none transition placeholder:text-ink-900/35 focus:border-accent-500 focus:ring-2 focus:ring-accent-500/20 dark:border-white/12'
</script>

<template>
  <section id="routes" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
    <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)] lg:items-start">
      <div class="max-lg:text-center">
        <SectionEyebrow label="For regular senders" />
        <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
          Do you send to the same places every week?
        </h2>
        <p class="mt-4 text-[16px] leading-[1.7] text-ink-900/65">
          Tell us where you send. We’ll find logistics companies that go there and keep you updated.
        </p>
      </div>

      <form class="site-panel rounded-3xl border p-5 sm:p-7" novalidate @submit.prevent="submit">
        <div class="grid gap-3 sm:grid-cols-2">
          <label class="block">
            <span class="mb-1.5 block text-[12.5px] font-semibold text-ink-900/70">Your name</span>
            <input v-model="name" type="text" autocomplete="name" :class="inputClass" placeholder="Ada Okafor" />
          </label>
          <label class="block">
            <span class="mb-1.5 block text-[12.5px] font-semibold text-ink-900/70">WhatsApp number</span>
            <input v-model="phone" type="tel" autocomplete="tel" :class="inputClass" placeholder="0803 000 0000" />
          </label>
          <label class="block sm:col-span-2">
            <span class="mb-1.5 block text-[12.5px] font-semibold text-ink-900/70">
              Email <span class="font-normal text-ink-900/45">(optional)</span>
            </span>
            <input v-model="email" type="email" autocomplete="email" :class="inputClass" placeholder="you@example.com" />
          </label>
        </div>

        <div class="mt-5 space-y-3">
          <div
            v-for="(route, index) in routes"
            :key="index"
            class="grid items-end gap-3 sm:grid-cols-[1fr_1fr_auto]"
          >
            <label class="block">
              <span class="mb-1.5 block text-[12.5px] font-semibold text-ink-900/70">Where you send from</span>
              <input v-model="route.from" type="text" :class="inputClass" placeholder="Aba" />
            </label>
            <label class="block">
              <span class="mb-1.5 block text-[12.5px] font-semibold text-ink-900/70">Where you send to</span>
              <input v-model="route.to" type="text" :class="inputClass" placeholder="Port Harcourt" />
            </label>
            <button
              v-if="routes.length > 1"
              type="button"
              class="flex size-11 items-center justify-center rounded-xl border border-ink-900/10 text-ink-900/50 transition hover:text-ink-900 max-sm:w-full"
              aria-label="Remove this place"
              @click="removeRoute(index)"
            >
              <X :size="16" />
            </button>
          </div>
        </div>

        <button
          type="button"
          class="mt-3 inline-flex items-center gap-1.5 text-[13px] font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-300"
          @click="addRoute"
        >
          <Plus :size="14" />
          Add another place
        </button>

        <p v-if="error" class="mt-4 text-[13px] text-red-600 dark:text-red-400">{{ error }}</p>

        <button
          type="submit"
          class="mt-5 inline-flex w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-5 py-3.5 text-[15px] font-semibold text-white transition hover:bg-accent-400"
        >
          Find companies for me
          <Send :size="15" />
        </button>
      </form>
    </div>
  </section>
</template>
