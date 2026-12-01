<script setup lang="ts">
import { ArrowRight, ChevronDown, MessageCircle } from 'lucide-vue-next'
import {
  FAQ_CATEGORIES,
  HOME_FAQ_QUESTIONS,
  PROVIDER_FAQ_QUESTIONS,
} from '~/utils/faq'

const props = withDefaults(defineProps<{ audience?: 'shipper' | 'provider' }>(), {
  audience: 'shipper',
})

const { demoUrl } = useSiteConfig()

const allItems = FAQ_CATEGORIES.flatMap((category) => category.items)
const questions = computed(() =>
  props.audience === 'provider' ? PROVIDER_FAQ_QUESTIONS : HOME_FAQ_QUESTIONS,
)
const faqs = computed(() =>
  questions.value
    .map((question) => allItems.find((item) => item.question === question))
    .filter((item): item is { question: string; answer: string } => Boolean(item)),
)

const copy = computed(() =>
  props.audience === 'provider'
    ? {
        eyebrow: 'Provider questions',
        title: 'The details logistics teams ask first.',
        groupName: 'provider-faq',
      }
    : {
        eyebrow: 'Good to know',
        title: 'Straight answers, before you send.',
        groupName: 'shipper-faq',
      },
)
</script>

<template>
  <section
    :id="audience === 'provider' ? 'provider-faq' : 'faq'"
    class="scroll-mt-24 border-t border-ink-900/10 bg-canvas"
  >
    <div class="mx-auto max-w-[920px] px-5 py-20 sm:px-8 sm:py-24">
      <div class="mb-9">
        <SectionHeading :eyebrow="copy.eyebrow" :title="copy.title" align="center" />
      </div>

      <div class="site-panel overflow-hidden rounded-3xl border px-5 sm:px-7">
        <details
          v-for="(faq, index) in faqs"
          :key="faq.question"
          :name="copy.groupName"
          class="group border-b border-ink-900/8 py-1 last:border-0"
          :open="index === 0"
        >
          <summary
            class="flex cursor-pointer list-none items-start justify-between gap-4 py-4 text-[14px] font-semibold text-ink-900 transition marker:hidden hover:text-accent-700 [&::-webkit-details-marker]:hidden dark:hover:text-accent-400"
          >
            {{ faq.question }}
            <ChevronDown :size="16" class="mt-0.5 shrink-0 text-ink-900/40 transition group-open:rotate-180" />
          </summary>
          <p class="max-w-[740px] pr-8 pb-5 text-[13px] leading-[1.75] text-ink-900/65">
            {{ faq.answer }}
          </p>
        </details>
      </div>

      <div class="mt-6 flex flex-wrap items-center justify-center gap-x-4 gap-y-2">
        <template v-if="audience === 'provider'">
          <NuxtLink
            :to="demoUrl"
            class="inline-flex items-center gap-1.5 text-[12.5px] font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-300"
          >
            <MessageCircle :size="14" />
            Talk through your setup with the team
          </NuxtLink>
          <NuxtLink
            to="/#faq"
            class="inline-flex items-center gap-1 text-[12.5px] font-semibold text-ink-900/55 hover:text-ink-900"
          >
            Shipping questions?
            <ArrowRight :size="13" />
          </NuxtLink>
        </template>
        <template v-else>
          <NuxtLink
            to="/for-logistics-businesses#provider-faq"
            class="inline-flex items-center gap-1.5 text-[12.5px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200"
          >
            Questions about running a logistics business?
            <ArrowRight :size="13" />
          </NuxtLink>
        </template>
      </div>
    </div>
  </section>
</template>
