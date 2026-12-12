<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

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
    label: 'At a business bootcamp',
    art: 'chat' as const,
    text: 'A seller we met at a business bootcamp couldn’t leave the class, so she sent someone to pick up her goods, package them and take them to the park. Then that person stopped picking her calls. The logistics company wasn’t picking either. Her customer kept asking, “Has it reached?” And if anything happened to the goods, she was the one who would answer for it.',
  },
  {
    label: 'Sending to Abuja',
    art: 'offices' as const,
    text: 'Another seller, a mother running her shop on her own, wanted to send goods to Abuja. She had to leave her shop and go from one logistics office to another, asking who goes there and how much. After sending, she still had to keep calling to follow up.',
  },
  {
    label: 'The other side',
    art: 'routes' as const,
    text: 'We heard this again and again. Then we spent time with logistics companies in Aba and saw their side too. They’re moving goods across cities every day, and most of that work is still done by hand. Even when they want to keep you updated, they don’t have an easy way to do it.',
  },
]

const founders = [
  { first: 'Nnana', last: 'George' },
  { first: 'Ukandu', last: 'Ikwechegh' },
]

const flyers = [
  {
    tone: 'navy' as const,
    mark: 'Why we started',
    headline: 'Sending goods shouldn’t be this stressful.',
    body: 'So we put the price, the company and the tracking in one place.',
    media: {
      description:
        'Photo: a shop owner locking her shop to go and do a waybill at the park, navy background, space above her head.',
      width: 760,
      height: 620,
    },
  },
  {
    tone: 'orange' as const,
    mark: 'Where we are',
    headline: 'We started in Abia.',
    body: 'With the first businesses and logistics companies that said yes.',
    media: {
      description:
        'Photo: a busy row of shops in Aba with a delivery van in front, cut out on the orange ground.',
      width: 760,
      height: 620,
    },
  },
  {
    tone: 'paper' as const,
    mark: 'Who’s behind BOL',
    headline: 'Two people who kept hearing the same story.',
    body: 'Nnana George and Ukandu Ikwechegh, co-founders.',
    media: {
      description:
        'Photo: the two co-founders standing together in the Aba office, plain white ground.',
      width: 620,
      height: 900,
    },
  },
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
</script>

<template>
  <div>
    <!-- Top -->
    <section class="marketing-hero">
      <div class="mx-auto grid max-w-[1200px] items-center gap-12 px-5 pt-12 pb-16 sm:px-8 lg:grid-cols-[1.2fr_0.8fr] lg:gap-16 lg:pt-20 lg:pb-24">
        <div v-reveal class="m-rise">
          <h1 class="display text-[clamp(2.5rem,6vw,4.4rem)] text-ink-900">
            Sending goods shouldn’t be
            <span class="relative inline-block whitespace-nowrap">
              this stressful.
              <svg
                class="absolute -bottom-[0.08em] left-0 h-[0.22em] w-full text-accent-500"
                viewBox="0 0 300 16"
                preserveAspectRatio="none"
                aria-hidden="true"
              >
                <path
                  d="M3 11C62 4 196 2 297 7"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="4"
                  stroke-linecap="round"
                />
              </svg>
            </span>
          </h1>
          <p class="mt-6 max-w-[52ch] text-[18px] leading-[1.6] text-ink-900/70 text-pretty sm:text-[20px]">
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
    <section class="bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-24">
        <h2 class="display max-w-[20ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
          We kept hearing the same story.
        </h2>
        <div class="mt-12 lg:grid lg:grid-cols-[1fr_320px] lg:gap-12">
          <div class="grid gap-12">
            <article
              v-for="(story, index) in stories"
              :key="story.label"
              ref="storyEls"
              :data-index="index"
              class="grid gap-3 lg:grid-cols-[180px_1fr] lg:gap-10"
            >
              <h3 class="text-[14px] font-semibold text-ink-900/60 lg:pt-1.5">{{ story.label }}</h3>
              <p class="text-[17px] leading-[1.65] text-ink-900/80 text-pretty lg:text-[20px]">
                {{ story.text }}
              </p>
              <AboutStoryArt :kind="story.art" class="mt-2 lg:hidden" />
            </article>
          </div>
          <div class="hidden lg:block">
            <div class="sticky top-[120px] pt-2 pb-14">
              <Transition name="story-art" mode="out-in">
                <AboutStoryArt :key="activeStory" :kind="stories[activeStory]!.art" />
              </Transition>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- The call chain -->
    <section class="bg-ink-950 text-white">
      <div class="mx-auto max-w-[1000px] px-5 py-16 sm:px-8 lg:py-24">
        <p v-reveal class="m-rise display text-[clamp(1.6rem,3.4vw,2.4rem)] text-white">
          Once the goods leave the shop, nobody can see them. So the customer calls the seller, the
          seller calls the company, and everyone is waiting on a phone call.
        </p>
        <AboutCallChain />
        <p v-reveal style="--d: 2.6s" class="m-fade mt-10 text-[22px] font-semibold text-accent-400 lg:mt-14 lg:text-[28px]">
          That’s why we built BOL.
        </p>
      </div>
    </section>

    <!-- What BOL does + how we check -->
    <section class="bg-canvas">
      <div class="mx-auto grid max-w-[1200px] items-center gap-10 px-5 py-16 sm:px-8 lg:grid-cols-2 lg:gap-16 lg:py-24">
        <div>
          <div v-reveal class="m-rise">
            <h2 class="display text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
              One place everyone can see.
            </h2>
          </div>
          <p class="mt-5 text-[17px] leading-[1.65] text-ink-900/80 text-pretty lg:text-[18px]">
            BOL brings the seller and the logistics company into one place. You see which companies
            go where you’re sending and what each one charges. Pick one, book it, and track it till it
            reaches. Your customer can track it too. The logistics company gets free tools to run their
            deliveries and keep you updated, so you always know where your goods are.
          </p>
          <AboutTrackingHub class="mt-7 lg:hidden" />
          <div class="mt-8 flex items-center gap-5 rounded-[18px] border border-ink-900/12 bg-surface p-6 max-sm:flex-col max-sm:text-center dark:border-white/12">
            <AboutCheckedStamp />
            <div>
              <h3 class="text-[15px] font-semibold text-ink-900">How we check companies</h3>
              <p class="mt-2 text-[16px] leading-[1.6] text-ink-900/75">
                Every logistics company on BOL is a registered business. We check and approve each one
                before it can take bookings.
              </p>
            </div>
          </div>
        </div>
        <AboutTrackingHub class="hidden lg:block" />
      </div>
    </section>

    <!-- Flyers -->
    <section class="bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-24">
        <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.72fr)] lg:items-end">
          <h2 class="display max-w-[20ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
            The posters we started with.
          </h2>
          <p class="text-[16px] leading-[1.6] text-ink-900/70 text-pretty lg:pb-1">
            Three pictures that say what we are trying to do, in the order we learned it.
          </p>
        </div>

        <div class="mt-12 grid items-start gap-5 sm:grid-cols-2 lg:grid-cols-12">
          <div class="lg:col-span-5">
            <HomeLandingFlyer v-bind="flyers[0]!" />
          </div>
          <div class="lg:col-span-4 lg:mt-14">
            <HomeLandingFlyer v-bind="flyers[1]!" />
          </div>
          <div class="lg:col-span-3 lg:mt-6">
            <HomeLandingFlyer v-bind="flyers[2]!" :swipe="false" />
          </div>
        </div>
      </div>
    </section>

    <!-- Founders -->
    <section class="bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-24">
        <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.8fr)] lg:items-end">
          <h2 class="display max-w-[18ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
            Who’s behind BOL.
          </h2>
          <p class="text-[16px] leading-[1.6] text-ink-900/70 text-pretty lg:pb-1">
            BOL is a product of Bolapp Technologies, built in Abia by two people.
          </p>
        </div>

        <div v-reveal class="m-rise mt-12 grid gap-10 sm:grid-cols-2 lg:gap-14">
          <article
            v-for="(founder, index) in founders"
            :key="founder.first"
            :class="index === 1 ? 'lg:mt-16' : ''"
          >
            <HomeMediaPlaceholder
              :description="`Portrait photo of ${founder.first} ${founder.last}, head and shoulders, plain light grey ground.`"
              :width="640"
              :height="800"
            />
            <p class="display mt-5 text-[clamp(1.7rem,2.8vw,2.3rem)] text-ink-900">
              {{ founder.first }} {{ founder.last }}
            </p>
            <p class="mt-1 text-[15px] text-ink-900/65">Co-founder</p>
          </article>
        </div>
      </div>
    </section>

    <!-- Next step -->
    <section class="bg-canvas px-5 pb-16 sm:px-8 lg:pb-24">
      <div class="mx-auto max-w-[1200px] overflow-hidden rounded-[18px] bg-ink-950 px-6 py-12 text-white sm:px-10 sm:py-16">
        <div v-reveal class="m-rise grid gap-8 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-end">
          <div>
            <h2 class="display max-w-[22ch] text-[clamp(1.9rem,4vw,2.8rem)] text-white">
              Do you have goods to send?
            </h2>
            <p class="mt-4 max-w-[48ch] text-[16px] leading-[1.6] text-white/70">
              Have questions?
              <NuxtLink to="/#faq" class="text-white underline underline-offset-2 hover:text-accent-300">See our FAQs</NuxtLink>
            </p>
          </div>
          <div class="flex flex-col gap-3 sm:flex-row lg:pb-1">
            <AppButton to="/#rate-search" size="lg" class="max-sm:w-full">
              Check the price
              <ArrowRight :size="15" />
            </AppButton>
            <AppButton to="/for-logistics-businesses" variant="outline-light" size="lg" class="max-sm:w-full">
              Run a logistics company?
            </AppButton>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
