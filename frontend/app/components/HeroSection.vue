<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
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
  <section id="top" class="marketing-hero relative">
    <div class="mx-auto max-w-[1200px] px-5 pt-10 pb-16 sm:px-8 sm:pt-14 lg:pb-24">
      <div class="grid gap-6 lg:grid-cols-[minmax(0,1.25fr)_minmax(0,0.75fr)] lg:items-end">
        <h1 class="reveal display reveal-1 text-[clamp(2.6rem,5.6vw,4.4rem)] text-ink-900">
          Find the right logistics company
          <span class="relative inline-block whitespace-nowrap">
            for your goods.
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

        <div class="reveal reveal-2 lg:pb-3">
          <p class="max-w-[46ch] text-[17px] leading-[1.6] text-ink-900/70 text-pretty">
            See what each company charges, pick one, and track your goods till they reach.
          </p>
          <p class="mt-3 text-[14px] text-ink-900/60">
            No account needed to check a price.
          </p>
        </div>
      </div>

      <div class="mt-10 grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,520px)_minmax(0,520px)] lg:justify-between">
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
            <NuxtLink
              to="/#how-it-works"
              class="inline-flex min-h-11 items-center gap-1.5 text-ink-900/70 transition hover:text-ink-900"
            >
              How it works
              <ArrowRight :size="14" class="text-accent-600 dark:text-accent-400" />
            </NuxtLink>
            <NuxtLink
              to="/#routes"
              class="inline-flex min-h-11 items-center gap-1.5 text-ink-900/70 transition hover:text-ink-900"
            >
              Do you send to the same places every week?
              <ArrowRight :size="14" class="text-accent-600 dark:text-accent-400" />
            </NuxtLink>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
