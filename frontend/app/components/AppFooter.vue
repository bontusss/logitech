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
  <footer id="contact" class="bg-ink-950 text-white">
    <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8">
      <div class="grid gap-12 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,2.1fr)]">
        <div>
          <AppLogo :size="36" tone="light" />
          <p class="mt-5 max-w-[34ch] text-[15px] leading-[1.6] text-white/70">
            Anything based on logistics, sort it on BOL.
          </p>

          <div class="mt-6 grid gap-2 text-[14px] text-white/70">
            <a
              href="mailto:hello@basedonlogistics.com"
              class="inline-flex min-h-11 items-center transition hover:text-white"
            >
              hello@basedonlogistics.com
            </a>
            <a
              v-if="whatsappUrl"
              :href="whatsappUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex min-h-11 items-center gap-1.5 transition hover:text-white"
            >
              <MessageCircle :size="14" />
              Chat with us on WhatsApp
            </a>
          </div>

          <div class="mt-4 flex flex-wrap gap-x-4 gap-y-2 text-[13px] text-white/50">
            <template v-for="social in socialLinks" :key="social.label">
              <a
                v-if="social.href"
                :href="social.href"
                target="_blank"
                rel="noopener noreferrer"
                class="transition hover:text-white"
              >
                {{ social.label }}
              </a>
              <span v-else>{{ social.label }}</span>
            </template>
          </div>
        </div>

        <div class="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <div v-for="column in columns" :key="column.title">
            <p class="text-[13px] font-semibold text-white/80">
              {{ column.title }}
            </p>
            <ul class="mt-3 grid gap-0.5">
              <li v-for="link in column.links" :key="link.label">
                <NuxtLink
                  :to="link.to"
                  :target="link.to.startsWith('http') ? '_blank' : undefined"
                  class="inline-flex min-h-11 items-center text-[14px] text-white/70 transition hover:text-white"
                >
                  {{ link.label }}
                </NuxtLink>
              </li>
            </ul>
          </div>
        </div>
      </div>

      <div class="mt-14 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <p class="text-[13px] text-white/55">
          © {{ year }} BOL. A product of Bolapp Technologies. All rights reserved.
        </p>
        <div class="flex flex-wrap items-center gap-x-5 gap-y-2 text-[13px] text-white/55">
          <NuxtLink to="/terms" class="inline-flex min-h-11 items-center transition hover:text-white">Terms of Use</NuxtLink>
          <NuxtLink to="/privacy" class="inline-flex min-h-11 items-center transition hover:text-white">Privacy Policy</NuxtLink>
        </div>
      </div>
    </div>
  </footer>
</template>
