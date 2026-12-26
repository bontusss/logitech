<script setup lang="ts">
import { ArrowDown, ArrowRight } from 'lucide-vue-next'
import type {
  MarketplaceRouteCoverage,
  MarketplaceRoutePreview,
  MarketplaceSearchPayload,
  MarketplaceSearchResponse,
} from '~/types/marketplace'
import { apiErrorMessage } from '~/composables/useApi'
import { marketplaceSearchRequestBody } from '~/utils/marketplaceSearch'

const { api } = useApi()
const searchLoading = ref(false)
const searchError = ref('')
const searchResponse = ref<MarketplaceSearchResponse | null>(null)
const searchPayload = ref<MarketplaceSearchPayload | null>(null)
const routePreview = ref<MarketplaceRoutePreview | null>(null)
const coverage = ref<MarketplaceRouteCoverage | null>(null)
const coverageLoading = ref(false)
const coverageError = ref('')
const coverageWeight = ref<number | null>(null)
let requestId = 0
let routeRequestId = 0

const searchStage = computed<'intro' | 'route' | 'results'>(() => {
  if (searchResponse.value || searchLoading.value || searchError.value) return 'results'
  if (routePreview.value) return 'route'
  return 'intro'
})

function coverageUrl(route: MarketplaceRoutePreview) {
  const params = new URLSearchParams({
    origin_zone_id: route.origin_zone_id,
    destination_zone_id: route.destination_zone_id,
  })
  if (coverageWeight.value) params.set('weight_kg', String(coverageWeight.value))
  return `/public/marketplace/coverage?${params.toString()}`
}

function handleWeight(weight: number) {
  if (coverageWeight.value === weight) return
  coverageWeight.value = weight
  const route = routePreview.value
  if (!route) return
  const currentRequest = ++routeRequestId
  api<MarketplaceRouteCoverage>(coverageUrl(route))
    .then((response) => {
      if (currentRequest === routeRequestId) coverage.value = response
    })
    .catch(() => {
      // A background price refresh must not replace prices already on screen.
    })
}

async function loadCoverage(route: MarketplaceRoutePreview) {
  const currentRequest = ++routeRequestId
  coverageLoading.value = true
  coverageError.value = ''
  coverage.value = null
  searchResponse.value = null
  searchError.value = ''
  try {
    const response = await api<MarketplaceRouteCoverage>(coverageUrl(route))
    if (currentRequest === routeRequestId) coverage.value = response
  } catch (error: unknown) {
    if (currentRequest === routeRequestId) {
      coverageError.value = apiErrorMessage(error, 'We couldn’t check who goes there.')
    }
  } finally {
    if (currentRequest === routeRequestId) coverageLoading.value = false
  }
}

function handleRoute(route: MarketplaceRoutePreview | null) {
  routePreview.value = route
  routeRequestId++
  coverageLoading.value = false
  coverage.value = null
  coverageError.value = ''
  searchResponse.value = null
  searchPayload.value = null
  searchError.value = ''
  searchLoading.value = false
  requestId++
  if (route) void loadCoverage(route)
}

async function runSearch(payload: MarketplaceSearchPayload) {
  const currentRequest = ++requestId
  searchPayload.value = payload
  searchLoading.value = true
  searchError.value = ''
  searchResponse.value = null

  try {
    const response = await api<MarketplaceSearchResponse>('/marketplace/search', {
      method: 'POST',
      body: JSON.stringify(marketplaceSearchRequestBody(payload)),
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

// Her phone in the hero photo (895 x 1120), and where the line to the notification ends
const shopPhone = { x: 570, y: 680, endX: 650, endY: 210, width: 895, height: 1120 }
</script>

<template>
  <div>
    <!-- Hero: words on the left, photo on the right (like the logistics page). -->
    <section id="top" class="marketing-hero relative overflow-hidden">
      <div class="pointer-events-none absolute inset-y-0 right-0 hidden w-[48vw] max-w-[780px] lg:block">
        <HeroPhoto :phone="shopPhone" note-class="top-[4cqw] right-[4%] lg:top-[20cqw]" />
      </div>

      <div class="relative mx-auto max-w-[1200px] px-5 pt-10 sm:px-8 sm:pt-14 lg:flex lg:min-h-[620px] lg:items-center lg:pt-0">
        <div class="max-w-[560px] lg:py-20">
          <h1 class="reveal display reveal-1 text-[clamp(2.6rem,5.2vw,4.2rem)] text-ink-900">
            Find the right logistics company
            <span class="relative inline-block whitespace-nowrap">
              for your goods.
              <svg
                class="absolute -bottom-[0.08em] left-0 h-[0.22em] w-full text-accent-500"
                viewBox="0 0 300 16"
                preserveAspectRatio="none"
                aria-hidden="true"
              >
                <path d="M3 11C62 4 196 2 297 7" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" />
              </svg>
            </span>
          </h1>
          <p class="reveal reveal-2 mt-5 max-w-[46ch] text-[17px] leading-[1.6] text-ink-900/70 text-pretty">
            See what each company charges, pick one, and track your goods till they reach.
          </p>
          <p class="mt-3 text-[14px] text-ink-900/60">No account needed to check a price.</p>

          <a
            href="#check-price"
            class="mt-8 hidden size-12 items-center justify-center rounded-full bg-accent-500 text-ink-950 shadow-lg shadow-accent-500/25 transition hover:bg-accent-400 lg:inline-flex hero-bob"
            aria-label="Go to the price check"
          >
            <ArrowDown :size="20" />
          </a>
        </div>
      </div>

      <!-- Phone: photo runs the full width, no frame. -->
      <div class="relative mt-6 h-[440px] sm:h-[520px] lg:hidden">
        <HeroPhoto :phone="shopPhone" note-class="top-[4cqw] right-[4%] lg:top-[20cqw]" />
        <div class="absolute inset-x-0 bottom-5 flex justify-center">
          <a
            href="#check-price"
            class="hero-bob inline-flex size-12 items-center justify-center rounded-full bg-accent-500 text-ink-950 shadow-lg shadow-accent-500/25"
            aria-label="Go to the price check"
          >
            <ArrowDown :size="20" />
          </a>
        </div>
      </div>
    </section>

    <!-- Price check: its own section, right under the hero. -->
    <section id="check-price" class="scroll-mt-20 border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-12 sm:px-8 sm:py-16">
        <div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,520px)_minmax(0,520px)] lg:justify-between">
          <ShippingRateSearch
            :loading="searchLoading"
            @route="handleRoute"
            @weight="handleWeight"
            @search="runSearch"
          />
          <div>
            <LiveRateComparison
              :loading="searchLoading"
              :error="searchError"
              :response="searchResponse"
              :search="searchPayload"
              :stage="searchStage"
              :route="routePreview"
              :coverage="coverage"
              :coverage-loading="coverageLoading"
              :coverage-error="coverageError"
            />
            <div class="mt-3 flex flex-col items-start gap-2 text-[13.5px] font-semibold">
              <NuxtLink to="/#how-it-works" class="inline-flex min-h-11 items-center gap-1.5 text-ink-900/70 transition hover:text-ink-900">
                How it works
                <ArrowRight :size="14" class="text-accent-600 dark:text-accent-400" />
              </NuxtLink>
              <NuxtLink to="/#routes" class="inline-flex min-h-11 items-center gap-1.5 text-ink-900/70 transition hover:text-ink-900">
                Do you send to the same places every week?
                <ArrowRight :size="14" class="text-accent-600 dark:text-accent-400" />
              </NuxtLink>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Who supports BOL -->
    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-8 sm:px-8 sm:py-9">
        <SupportedBy />
      </div>
    </section>
  </div>
</template>

<style scoped>
.hero-bob { animation: hero-bob 2.2s ease-in-out infinite; }
@keyframes hero-bob { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(6px); } }
@media (prefers-reduced-motion: reduce) { .hero-bob { animation: none; } }
</style>
