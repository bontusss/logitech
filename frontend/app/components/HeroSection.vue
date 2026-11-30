<script setup lang="ts">
import { ArrowDown, ArrowRight, BadgeCheck, PackageSearch, ShieldCheck, Sparkles } from 'lucide-vue-next'
import type {
  MarketplaceSearchPayload,
  MarketplaceSearchResponse,
} from '~/types/marketplace'
import { apiErrorMessage } from '~/composables/useApi'

const { api } = useApi()
const searchLoading = ref(false)
const searchError = ref('')
const searchResponse = ref<MarketplaceSearchResponse | null>(null)
const searchPayload = ref<MarketplaceSearchPayload | null>(null)
let requestId = 0

async function runSearch(payload: MarketplaceSearchPayload) {
  const currentRequest = ++requestId
  searchPayload.value = payload
  searchLoading.value = true
  searchError.value = ''
  searchResponse.value = null

  try {
    const response = await api<MarketplaceSearchResponse>('/marketplace/search', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    if (currentRequest === requestId) searchResponse.value = response
  } catch (error: unknown) {
    if (currentRequest === requestId) {
      searchError.value = apiErrorMessage(
        error,
        'The search could not be completed. Please try again.',
      )
    }
  } finally {
    if (currentRequest === requestId) searchLoading.value = false
  }
}
</script>

<template>
  <section id="top" class="marketing-hero relative overflow-hidden">
    <div aria-hidden="true" class="pointer-events-none absolute inset-0">
      <div class="absolute inset-0 grid-paper opacity-45 [mask-image:linear-gradient(to_bottom,black,transparent_88%)] dark:opacity-30" />
      <div class="absolute -top-56 right-[-10rem] h-[620px] w-[620px] rounded-full bg-accent-500/12 blur-[130px]" />
      <div class="absolute top-28 left-[-14rem] h-[480px] w-[480px] rounded-full bg-brand-600/10 blur-[110px] dark:bg-brand-400/10" />
    </div>

    <div class="relative mx-auto max-w-[1200px] px-5 pt-10 pb-16 sm:px-8 sm:pt-16 lg:pt-20 lg:pb-24">
      <div class="mx-auto max-w-[880px] text-center">
        <p class="reveal inline-flex items-center gap-1.5 rounded-full border border-ink-900/10 bg-surface/80 px-3 py-1.5 text-[10px] font-bold tracking-[0.16em] text-brand-700 uppercase shadow-sm backdrop-blur-sm dark:border-white/10 dark:bg-white/5 dark:text-brand-200">
          <Sparkles :size="12" class="text-accent-500" />
          Nigeria's logistics marketplace
        </p>

        <h1 class="reveal reveal-1 mt-5 text-[clamp(2.7rem,6vw,4.8rem)] leading-[0.95] font-semibold tracking-[-0.06em] text-balance">
          Know every option
          <span class="block text-accent-600 dark:text-accent-400">before you book.</span>
        </h1>

        <p class="reveal reveal-2 mx-auto mt-6 max-w-[650px] text-[16px] leading-[1.7] text-ink-900/65 sm:text-[17px]">
          BOL puts live prices from verified Nigerian logistics providers side by side. Search your
          route, compare real pickup and delivery options, book directly with the provider, then
          track the parcel to the door.
        </p>

        <div class="reveal reveal-3 mt-6 flex flex-wrap items-center justify-center gap-2">
          <SurfaceChip class="px-3 py-1.5 text-[12px] font-semibold text-ink-900/70">
            <ShieldCheck :size="14" class="text-success-600" /> Verified providers
          </SurfaceChip>
          <SurfaceChip class="px-3 py-1.5 text-[12px] font-semibold text-ink-900/70">
            <BadgeCheck :size="14" class="text-accent-600" /> Prices from published routes
          </SurfaceChip>
          <SurfaceChip class="px-3 py-1.5 text-[12px] font-semibold text-ink-900/70">
            <PackageSearch :size="14" class="text-ink-900/60" /> Book without an account
          </SurfaceChip>
        </div>
      </div>

      <div class="reveal reveal-2 mx-auto mt-9 grid max-w-[1080px] items-start gap-4 lg:grid-cols-2">
        <ShippingRateSearch :loading="searchLoading" @search="runSearch" />
        <div>
          <LiveRateComparison
            :loading="searchLoading"
            :error="searchError"
            :response="searchResponse"
            :search="searchPayload"
          />
          <div class="mt-4 flex flex-wrap items-center gap-2">
            <NuxtLink
              to="/#how-it-works"
              class="inline-flex items-center gap-2 rounded-full border border-ink-900/10 bg-surface/85 px-3.5 py-2 text-[12.5px] font-semibold text-ink-900/70 shadow-sm backdrop-blur-sm transition hover:-translate-y-0.5 hover:border-accent-500/40 hover:text-ink-900"
            >
              How shipping with BOL works
              <ArrowDown :size="14" class="text-accent-600 dark:text-accent-400" />
            </NuxtLink>
            <NuxtLink
              to="/for-logistics-businesses"
              class="inline-flex items-center gap-1.5 rounded-full px-3 py-2 text-[12px] font-semibold text-accent-700 transition hover:text-accent-600 dark:text-accent-300"
            >
              Run a logistics business? See the provider side
              <ArrowRight :size="13" />
            </NuxtLink>
          </div>
        </div>
      </div>

      <p class="mx-auto mt-6 max-w-2xl text-center text-[11px] leading-relaxed text-ink-900/40">
        Results only include providers with an active route for your lane. If a provider has not
        published a price, BOL shows no made-up estimate.
      </p>
    </div>
  </section>
</template>
