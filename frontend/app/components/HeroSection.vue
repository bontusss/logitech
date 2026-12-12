<script setup lang="ts">
import { ArrowDown, ArrowRight, BadgeCheck, ShieldCheck, Sparkles } from 'lucide-vue-next'
import type {
  MarketplaceRouteCoverage,
  MarketplaceRoutePreview,
  MarketplaceSearchPayload,
  MarketplaceSearchResponse,
} from '~/types/marketplace'
import { apiErrorMessage } from '~/composables/useApi'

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
    service_mode: route.service_mode,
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
          For shop owners and online sellers
        </p>

        <h1 class="reveal reveal-1 mt-5 text-[clamp(2.7rem,6vw,4.8rem)] leading-[0.95] font-semibold tracking-[-0.06em] text-balance">
          Find the right logistics company
          <span class="block text-accent-600 dark:text-accent-400">for your goods.</span>
        </h1>

        <p class="reveal reveal-2 mx-auto mt-6 max-w-[650px] text-[16px] leading-[1.7] text-ink-900/65 sm:text-[17px]">
          See what each company charges, pick one, and track your goods till they reach.
        </p>

        <div class="reveal reveal-3 mt-6 flex flex-wrap items-center justify-center gap-2">
          <SurfaceChip class="px-3 py-1.5 text-[12px] font-semibold text-ink-900/70">
            <BadgeCheck :size="14" class="text-accent-600" /> See the price first
          </SurfaceChip>
          <SurfaceChip class="px-3 py-1.5 text-[12px] font-semibold text-ink-900/70">
            <ShieldCheck :size="14" class="text-success-600" /> Track it till it reaches
          </SurfaceChip>
        </div>
      </div>

      <div class="reveal reveal-2 mx-auto mt-9 grid max-w-[1080px] grid-cols-1 items-start gap-4 lg:grid-cols-2">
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
          <div class="mt-4 flex flex-wrap items-center gap-2">
            <NuxtLink
              to="/#how-it-works"
              class="inline-flex items-center gap-2 rounded-full border border-ink-900/10 bg-surface/85 px-3.5 py-2 text-[12.5px] font-semibold text-ink-900/70 shadow-sm backdrop-blur-sm transition hover:-translate-y-0.5 hover:border-accent-500/40 hover:text-ink-900"
            >
              How it works
              <ArrowDown :size="14" class="text-accent-600 dark:text-accent-400" />
            </NuxtLink>
            <NuxtLink
              to="/#routes"
              class="inline-flex items-center gap-1.5 rounded-full px-3 py-2 text-[12px] font-semibold text-accent-700 transition hover:text-accent-600 dark:text-accent-300"
            >
              Do you send to the same places every week? Tell us your routes
              <ArrowRight :size="13" />
            </NuxtLink>
          </div>
        </div>
      </div>

    </div>
  </section>
</template>
