<script setup lang="ts">
import { MessageCircle } from 'lucide-vue-next'

const year = new Date().getFullYear()
const { whatsappUrl, socialLinks } = useSiteConfig()

const columns = computed(() => [
  {
    title: 'Send goods',
    links: [
      { label: 'Check price', to: '/#rate-search' },
      { label: 'How it works', to: '/#how-it-works' },
      { label: 'FAQs', to: '/#faq' },
      { label: 'Create a free account', to: '/register' },
    ],
  },
  {
    title: 'Logistics companies',
    links: [
      { label: 'List your company on BOL', to: '/for-logistics-businesses' },
      { label: 'Questions from companies', to: '/for-logistics-businesses#provider-faq' },
    ],
  },
  {
    title: 'Company',
    links: [
      { label: 'About us', to: '/about' },
      { label: 'Contact us', to: 'mailto:hello@basedonlogistics.com' },
      ...(whatsappUrl.value ? [{ label: 'Chat on WhatsApp', to: whatsappUrl.value }] : []),
      { label: 'Sign in', to: '/login' },
    ],
  },
  {
    title: 'Legal',
    links: [
      { label: 'Terms of Use', to: '/terms' },
      { label: 'Privacy Policy', to: '/privacy' },
    ],
  },
])
</script>

<template>
  <footer id="contact" class="relative border-t border-white/10 bg-ink-950 text-white">
    <div aria-hidden="true" class="h-px w-full bg-gradient-to-r from-transparent via-accent-500/70 to-transparent" />
    <div aria-hidden="true" class="pointer-events-none absolute -top-24 right-10 size-72 rounded-full bg-accent-500/10 blur-3xl" />

    <div class="relative mx-auto max-w-[1200px] px-5 py-14 sm:px-8">
      <div class="grid gap-12 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,2.1fr)]">
        <div>
          <AppLogo :size="36" tone="light" />
          <p class="mt-5 max-w-[340px] text-[14.5px] leading-[1.65] text-white/45">
            Anything based on logistics, sort it on BOL.
          </p>

          <div class="mt-6 space-y-1.5 text-[13.5px] text-white/45">
            <p>
              <a href="mailto:hello@basedonlogistics.com" class="transition hover:text-white">
                hello@basedonlogistics.com
              </a>
            </p>
            <p>Lagos, Nigeria</p>
            <p v-if="whatsappUrl">
              <a
                :href="whatsappUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex items-center gap-1.5 transition hover:text-white"
              >
                <MessageCircle :size="13" />
                Chat with us on WhatsApp
              </a>
            </p>
          </div>

          <div class="mt-6 flex flex-wrap gap-2">
            <template v-for="social in socialLinks" :key="social.label">
              <a
                v-if="social.href"
                :href="social.href"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex items-center rounded-full border border-white/12 bg-white/5 px-3 py-1.5 text-[12px] font-semibold text-white/65 transition hover:border-accent-500/50 hover:text-white"
              >
                {{ social.label }}
              </a>
              <span
                v-else
                class="inline-flex items-center rounded-full border border-white/10 px-3 py-1.5 text-[12px] font-semibold text-white/35"
              >
                {{ social.label }}
              </span>
            </template>
          </div>
        </div>

        <div class="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <div v-for="column in columns" :key="column.title">
            <p class="flex items-center gap-2 text-[10.5px] font-semibold tracking-[0.2em] text-white/40 uppercase">
              <span class="h-px w-3 rounded-full bg-accent-500" />
              {{ column.title }}
            </p>
            <ul class="mt-4 space-y-2.5">
              <li v-for="link in column.links" :key="link.label">
                <NuxtLink
                  :to="link.to"
                  :target="link.to.startsWith('http') ? '_blank' : undefined"
                  class="text-[13px] text-white/55 transition hover:text-white"
                >
                  {{ link.label }}
                </NuxtLink>
              </li>
            </ul>
          </div>
        </div>
      </div>

      <div class="mt-12 flex flex-col gap-3 border-t border-white/10 pt-6 sm:flex-row sm:items-center sm:justify-between">
        <p class="text-[12.5px] text-white/35">
          © {{ year }} BOL. A product of Bolapp Technologies. All rights reserved.
        </p>
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-[12.5px] text-white/35">
          <NuxtLink to="/terms" class="transition hover:text-white">Terms of Use</NuxtLink>
          <NuxtLink to="/privacy" class="transition hover:text-white">Privacy Policy</NuxtLink>
        </div>
      </div>
    </div>
  </footer>
</template>
