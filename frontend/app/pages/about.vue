<script setup lang="ts">
import { ArrowRight, MapPin } from 'lucide-vue-next'

useSeoMeta({
  title: 'About us',
  ogUrl: 'https://bolapp.ng/about',
  description:
    'BOL helps shop owners and online sellers find a logistics company, see the price first, and track their goods till they reach.',
  ogTitle: 'Sending goods shouldn’t be this stressful.',
  ogDescription:
    'BOL helps shop owners and online sellers find a logistics company, see the price first, and track their goods till they reach.',
})

const stories = [
  {
    number: '01',
    label: 'At a business bootcamp',
    art: 'chat' as const,
    text: 'A seller we met at a business bootcamp couldn’t leave the class, so she sent someone to pick up her goods, package them and take them to the park. Then that person stopped picking her calls. The logistics company wasn’t picking either. Her customer kept asking, “Has it reached?” And if anything happened to the goods, she was the one who would answer for it.',
  },
  {
    number: '02',
    label: 'Sending to Abuja',
    art: 'offices' as const,
    text: 'Another seller, a mother running her shop on her own, wanted to send goods to Abuja. She had to leave her shop and go from one logistics office to another, asking who goes there and how much. After sending, she still had to keep calling to follow up.',
  },
  {
    number: '03',
    label: 'The other side',
    art: 'routes' as const,
    text: 'We heard this again and again. Then we spent time with logistics companies in Aba and saw their side too. They’re moving goods across cities every day, and most of that work is still done by hand. Even when they want to keep you updated, they don’t have an easy way to do it.',
  },
]

const founders = [
  { first: 'Nnana', last: 'George' },
  { first: 'Ukandu', last: 'Ikwechegh' },
]

// Which story is in the middle of the screen, so the pinned picture (desktop) can match it
const activeStory = ref(0)
const storyEls = ref<HTMLElement[]>([])
let storyObserver: IntersectionObserver | null = null
onMounted(() => {
  storyObserver = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) activeStory.value = Number((entry.target as HTMLElement).dataset.index)
      }
    },
    // A thin line 45% down the screen: a story becomes the active one when its top
    // reaches the main reading area, and its picture swaps in then.
    { rootMargin: '-45% 0px -54% 0px' },
  )
  storyEls.value.forEach((el) => storyObserver?.observe(el))
})
onBeforeUnmount(() => storyObserver?.disconnect())

const eyebrow = 'text-[12px] font-bold tracking-[0.14em] text-accent-700 uppercase dark:text-accent-300'
</script>

<template>
  <div>
    <!-- Top -->
    <section class="marketing-hero relative overflow-hidden">
      <div class="relative mx-auto grid max-w-[1200px] items-center gap-12 px-5 pt-12 pb-16 sm:px-8 lg:grid-cols-[1.2fr_0.8fr] lg:gap-16 lg:pt-20 lg:pb-24">
        <div v-reveal class="m-rise max-lg:text-center">
          <p :class="eyebrow">About BOL</p>
          <h1 class="mt-4 text-[clamp(2.6rem,6.4vw,5rem)] leading-[0.98] font-extrabold tracking-[-0.045em] text-balance">
            Sending goods shouldn’t be <span class="text-accent-500">this stressful.</span>
          </h1>
          <p class="mt-6 max-w-[560px] text-[17px] leading-[1.6] text-ink-900/60 sm:text-[21px] max-lg:mx-auto">
            BOL helps shop owners and online sellers find a logistics company, see the price first,
            and track their goods till they reach.
          </p>
        </div>
        <div class="flex justify-center">
          <AboutCallLog />
        </div>
      </div>
    </section>

    <!-- Why we started -->
    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-14 sm:px-8 lg:py-20">
        <div class="max-lg:text-center">
          <p :class="eyebrow">Why we started</p>
          <h2 class="mt-3 mb-6 text-[clamp(1.9rem,3.8vw,2.75rem)] leading-[1.1] font-extrabold tracking-[-0.03em]">
            We kept hearing the same story.
          </h2>
        </div>
        <div class="lg:grid lg:grid-cols-[1fr_320px] lg:gap-12">
          <div>
            <article
              v-for="(story, index) in stories"
              :key="story.number"
              ref="storyEls"
              :data-index="index"
              class="grid gap-4 border-t border-ink-900/10 py-8 lg:grid-cols-[200px_1fr] lg:gap-10 lg:py-14"
            >
              <div class="flex items-baseline gap-3 lg:block">
                <div
                  class="text-[40px] leading-none font-extrabold tracking-[-0.04em] transition-colors duration-300 lg:text-[56px]"
                  :class="activeStory === index ? 'text-accent-500' : 'text-accent-500 lg:text-ink-900/15'"
                >
                  {{ story.number }}
                </div>
                <div class="text-[12px] font-bold tracking-[0.12em] text-ink-900/55 uppercase lg:mt-2.5 lg:text-[13px]">{{ story.label }}</div>
              </div>
              <p
                class="text-[17px] leading-[1.7] transition-colors duration-300 lg:text-[21px]"
                :class="activeStory === index ? 'text-ink-900/80' : 'text-ink-900/80 lg:text-ink-900/40'"
              >
                {{ story.text }}
              </p>
              <AboutStoryArt :kind="story.art" class="mt-2 lg:hidden" />
            </article>
          </div>
          <div class="hidden border-t border-ink-900/10 lg:block">
            <div class="sticky top-[120px] pt-14 pb-14">
              <Transition name="story-art" mode="out-in">
                <AboutStoryArt :key="activeStory" :kind="stories[activeStory]!.art" />
              </Transition>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- The call chain -->
    <section class="bg-[#0b1f44] text-white">
      <div class="mx-auto max-w-[1000px] px-5 py-12 text-center sm:px-8 lg:py-24">
        <p v-reveal class="m-rise text-[25px] leading-[1.3] font-extrabold tracking-[-0.02em] lg:text-[38px] lg:leading-[1.25]">
          Once the goods leave the shop, nobody can see them. So the customer calls the seller, the
          seller calls the company, and everyone is waiting on a phone call.
        </p>
        <AboutCallChain />
        <p v-reveal style="--d: 2.6s" class="m-fade mt-10 text-[22px] font-extrabold text-accent-500 lg:mt-14 lg:text-[30px]">That’s why we built BOL.</p>
      </div>
    </section>

    <!-- What BOL does + how we check -->
    <section class="bg-canvas">
      <div class="mx-auto grid max-w-[1200px] items-center gap-10 px-5 py-14 sm:px-8 lg:grid-cols-2 lg:gap-16 lg:py-24">
        <div>
          <div v-reveal class="m-rise max-lg:text-center">
            <p :class="eyebrow">What BOL does</p>
            <h2 class="mt-3 text-[clamp(1.9rem,3.8vw,2.75rem)] leading-[1.1] font-extrabold tracking-[-0.03em]">One place everyone can see.</h2>
          </div>
          <p class="mt-5 text-[16.5px] leading-[1.7] text-ink-900/80 lg:text-[19px]">
            BOL brings the seller and the logistics company into one place. You see which companies
            go where you’re sending and what each one charges. Pick one, book it, and track it till it
            reaches. Your customer can track it too. The logistics company gets free tools to run their
            deliveries and keep you updated, so you always know where your goods are.
          </p>
          <AboutTrackingHub class="mt-7 lg:hidden" />
          <div class="mt-8 flex items-center gap-6 rounded-[22px] border border-ink-900/8 bg-surface p-6 max-sm:flex-col max-sm:text-center dark:border-white/10">
            <AboutCheckedStamp />
            <div>
              <p class="text-[12px] font-bold tracking-[0.14em] text-success-700 uppercase dark:text-[#6ee7b7]">How we check companies</p>
              <p class="mt-2 text-[16px] leading-[1.6] text-ink-900/80 lg:text-[17px]">
                Every logistics company on BOL is a registered business. We check and approve each one
                before it can take bookings.
              </p>
            </div>
          </div>
        </div>
        <AboutTrackingHub class="hidden lg:block" />
      </div>
    </section>

    <!-- Founders + where we are now -->
    <section class="bg-surface">
      <div class="mx-auto grid max-w-[1200px] items-end gap-10 px-5 py-14 sm:px-8 lg:grid-cols-[1.3fr_0.7fr] lg:gap-16 lg:py-20">
        <div v-reveal class="m-rise max-lg:text-center">
          <p :class="eyebrow">Who’s behind BOL</p>
          <div class="mt-6 flex flex-col lg:flex-row">
            <div
              v-for="(founder, index) in founders"
              :key="founder.first"
              class="lg:flex-1"
              :class="index === 0 ? 'lg:border-r-2 lg:border-ink-900/10 lg:pr-10 max-lg:mb-5 max-lg:border-b-2 max-lg:border-ink-900/10 max-lg:pb-5 max-lg:mx-auto max-lg:w-fit' : 'lg:pl-10'"
            >
              <div class="text-[34px] leading-[1.05] font-extrabold tracking-[-0.035em] lg:text-[46px]">
                {{ founder.first + ' ' }}<br class="max-lg:hidden" />{{ founder.last }}
              </div>
              <div class="mt-2 text-[14px] text-ink-900/55 lg:mt-3 lg:text-[15px]">Co-founder</div>
            </div>
          </div>
        </div>
        <div v-reveal style="--d: 0.2s" class="m-rise rounded-[22px] bg-accent-50 p-6 dark:bg-accent-400/10">
          <div class="flex items-center gap-2.5">
            <MapPin :size="20" class="text-accent-700 dark:text-accent-300" />
            <p :class="eyebrow">Where we are now</p>
          </div>
          <p class="mt-3 text-[16px] leading-[1.6] text-ink-900/80 lg:text-[17px]">
            We’re starting in Abia with our first businesses and logistics companies. New companies join
            every week.
          </p>
        </div>
      </div>
    </section>

    <!-- Next step -->
    <section class="bg-surface px-4 pb-14 sm:px-8 lg:pb-20">
      <div class="relative mx-auto max-w-[1200px] overflow-hidden rounded-[1.6rem] bg-gradient-to-br from-[#123560] via-[#0b1f44] to-[#07162f] px-6 py-10 text-center text-white ring-1 ring-white/10 sm:py-14">
        <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-50" />
        <div v-reveal class="m-rise relative">
          <h2 class="text-[clamp(1.75rem,4vw,2.75rem)] leading-[1.12] font-extrabold tracking-[-0.03em]">Do you have goods to send?</h2>
          <div class="mt-6 flex justify-center">
            <AppButton to="/#rate-search" size="lg" class="max-sm:w-full">
              Check price
              <ArrowRight :size="15" />
            </AppButton>
          </div>
          <NuxtLink
            to="/for-logistics-businesses"
            class="mt-5 inline-flex items-center gap-1.5 text-[14.5px] font-semibold text-accent-300 hover:text-accent-200"
          >
            Run a logistics company? List your company on BOL
            <ArrowRight :size="14" />
          </NuxtLink>
          <p class="mt-3 text-[13.5px] text-white/60">
            Have questions?
            <NuxtLink to="/#faq" class="text-white/85 underline underline-offset-2 hover:text-white">See our FAQs</NuxtLink>
          </p>
        </div>
      </div>
    </section>
  </div>
</template>
