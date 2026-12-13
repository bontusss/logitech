<script setup lang="ts">
import {
  ArrowUpRight,
  BadgeCheck,
  Clock3,
  Loader2,
  MapPin,
  PackageCheck,
  Route,
  Search,
  ShieldCheck,
  Star,
  Truck,
  Wifi,
} from 'lucide-vue-next'
import type {
  MarketplaceCoverageProvider,
  MarketplaceCoverageSuggestion,
  	MarketplaceQuote,
	MarketplaceServiceOption,
	MarketplaceRouteCoverage,
  MarketplaceRoutePreview,
  MarketplaceSearchPayload,
  MarketplaceSearchResponse,
} from '~/types/marketplace'

const props = defineProps<{
  loading: boolean
  error: string
  response: MarketplaceSearchResponse | null
  search: MarketplaceSearchPayload | null
  stage: 'intro' | 'route' | 'results'
  route: MarketplaceRoutePreview | null
  coverage: MarketplaceRouteCoverage | null
  coverageLoading: boolean
  coverageError: string
}>()

const sortMode = ref<'cheapest' | 'rating' | 'pickup' | 'delivery'>('cheapest')
const selectedOptions = ref<Record<string, string>>({})

function availableOptions(quote: MarketplaceQuote) {
  return (quote.service_options ?? []).filter((option) => option.available)
}

function chosenOption(quote: MarketplaceQuote): MarketplaceServiceOption | undefined {
  const options = quote.service_options ?? []
  const selectedId = selectedOptions.value[quote.quote_reference]
  const selected = options.find((option) => option.id === selectedId)
  if (selected) return selected
  return options.find((option) => option.speed === 'standard' && option.available)
    ?? availableOptions(quote).sort((a, b) => a.total_price_minor - b.total_price_minor)[0]
    ?? options[0]
}

function chooseOption(quote: MarketplaceQuote, option: MarketplaceServiceOption) {
  if (!option.available) return
  selectedOptions.value[quote.quote_reference] = option.id
}

function optionPrice(quote: MarketplaceQuote) {
  return chosenOption(quote)?.total_price_minor ?? quote.total_price_minor
}

function optionEta(quote: MarketplaceQuote) {
  const hours = chosenOption(quote)?.delivery_hours
  if (!hours) return etaLabel(quote)
  if (hours < 24) return `Delivery in ~${Math.round(hours)}h`
  const days = Math.ceil(hours / 24)
  return `Delivery in ~${days} day${days === 1 ? '' : 's'}`
}

function deliveryHours(quote: MarketplaceQuote) {
  return quote.estimated_delivery_hours ?? quote.estimated_duration_days * 24
}

function pickupHours(quote: MarketplaceQuote) {
  return quote.estimated_pickup_hours ?? Number.POSITIVE_INFINITY
}

function responseLabel(minutes?: number) {
  if (!minutes || minutes <= 0) return ''
  if (minutes < 60) return `Replies in ~${Math.max(1, Math.round(minutes))} min`
  return `Replies in ~${Math.round(minutes / 60)}h`
}

const visibleQuotes = computed<MarketplaceQuote[]>(() => {
  const quotes = [...(props.response?.quotes ?? [])]
  if (sortMode.value === 'rating') {
    quotes.sort((a, b) => b.provider_rating - a.provider_rating || a.total_price_minor - b.total_price_minor)
  } else if (sortMode.value === 'pickup') {
    quotes.sort(
      (a, b) =>
        pickupHours(a) - pickupHours(b) ||
        deliveryHours(a) - deliveryHours(b) ||
        a.total_price_minor - b.total_price_minor,
    )
  } else if (sortMode.value === 'delivery') {
    quotes.sort(
      (a, b) =>
        deliveryHours(a) - deliveryHours(b) || a.total_price_minor - b.total_price_minor,
    )
  } else {
    quotes.sort((a, b) => a.total_price_minor - b.total_price_minor)
  }
  return quotes.slice(0, 3)
})
const totalQuotes = computed(() => props.response?.quotes.length ?? 0)
const coveredProviders = computed(() => props.coverage?.providers ?? [])
const suggestedProviders = computed<MarketplaceCoverageSuggestion[]>(
  () => props.coverage?.suggested_providers ?? [],
)
function suggestedPriceRange(provider: MarketplaceCoverageSuggestion) {
  if (!provider.price_min_minor) return ''
  const currency = provider.price_currency || 'NGN'
  const low = formatMinor(provider.price_min_minor, currency)
  if (!provider.price_max_minor || provider.price_max_minor <= provider.price_min_minor) return low
  return `${low} – ${formatMinor(provider.price_max_minor, currency)}`
}

function suggestionCoverage(provider: MarketplaceCoverageSuggestion) {
  const parts: string[] = []
  if (provider.origin_zones.length) parts.push(`Picks up from ${provider.origin_zones.map((z) => z.split(',').slice(0, 2).join(',')).join(' · ')}`)
  if (provider.destination_zones.length) {
    parts.push(`Delivers to ${provider.destination_zones.map((z) => z.split(',').slice(0, 2).join(',')).join(' · ')}`)
  }
  return parts.join('. ')
}
const fromName = computed(() => (props.search?.origin_label || props.route?.origin_label || 'your area').split(',')[0])
const toName = computed(() => (props.search?.destination_label || props.route?.destination_label || 'there').split(',')[0])
const routeLabel = computed(() => {
  const route = props.route
  if (!route) return ''
  return `${route.origin_label || 'Origin'} → ${route.destination_label || 'Destination'}`
})

const categories: Record<string, string> = {
  document: 'Documents',
  cloth: 'Clothing',
  electronics: 'Electronics',
  food: 'Food',
  jewelry: 'Jewelry',
  other: 'Other',
}

function bookingHref(quote: MarketplaceQuote) {
  if (!quote.booking_slug) return undefined
  const params = new URLSearchParams()
  const search = props.search
  if (search) {
    if (search.destination_zone_id) params.set('destination_zone_id', search.destination_zone_id)
    if (search.origin_zone_id) params.set('origin_zone_id', search.origin_zone_id)
    if (search.destination_lga) params.set('destination_lga', search.destination_lga)
    if (search.destination_state) params.set('destination_state', search.destination_state)
    if (search.origin_lga) params.set('origin_lga', search.origin_lga)
    if (search.origin_state) params.set('origin_state', search.origin_state)
    if (search.weight_kg) params.set('weight_kg', String(search.weight_kg))
    if (search.category) params.set('category', search.category)
    if (search.service_mode) params.set('service_mode', search.service_mode)
  }
  const option = chosenOption(quote)
  if (option) {
    params.set('speed', option.speed)
    params.set('service_option_id', option.id)
  }
  const query = params.toString()
  return `/book/${encodeURIComponent(quote.booking_slug)}${query ? `?${query}` : ''}`
}

function etaLabel(quote: MarketplaceQuote) {
  return quote.estimated_delivery || `${quote.estimated_duration_days} day(s)`
}

function handlingLabel(quote: MarketplaceQuote) {
  return quote.service_mode === 'dropoff' ? 'Drop-off at their office' : deliveryMethodLabel(quote.delivery_method)
}

function pickupLabel(quote: MarketplaceQuote) {
  return quote.estimated_pickup || ''
}

function initialFor(name: string | null | undefined) {
  return name?.charAt(0)?.toUpperCase() || 'P'
}

function providerInitial(quote: MarketplaceQuote) {
  return initialFor(quote.provider_name)
}

function coverageModes(provider: MarketplaceCoverageProvider) {
  if (provider.pickup_available && provider.dropoff_available) return 'Pickup or drop-off at their office'
  if (provider.dropoff_available) return 'Drop-off at their office'
  return 'They pick it up'
}

function coverageEta(provider: MarketplaceCoverageProvider) {
  if (provider.estimated_delivery_hours) {
    if (provider.estimated_delivery_hours < 24) return `~${Math.round(provider.estimated_delivery_hours)}h delivery`
    const days = Math.ceil(provider.estimated_delivery_hours / 24)
    return `~${days} day${days === 1 ? '' : 's'} delivery`
  }
  return 'Delivery time shown after you choose'
}

function coverageHubs(provider: MarketplaceCoverageProvider) {
  if (!provider.dropoff_branches.length) return ''
  if (provider.dropoff_branches.length === 1) return provider.dropoff_branches[0]
  return `${provider.dropoff_branches[0]} +${provider.dropoff_branches.length - 1} more`
}
</script>

<template>
  <div class="site-panel w-full max-w-[500px] rounded-[18px] border p-5 sm:p-6">
    <div class="flex items-start justify-between gap-3">
      <h2 class="text-[18px] font-semibold tracking-[-0.01em]">
        {{ stage === 'intro' ? 'How we find you a company' : stage === 'route' ? 'Companies that go there' : 'Compare prices' }}
      </h2>
      <span
        class="inline-flex items-center gap-1.5 rounded-md border px-2 py-1 text-[12px] font-semibold"
        :class="
          loading || coverageLoading
            ? 'border-ink-900/15 bg-canvas text-ink-900/70 dark:border-white/15'
            : 'border-success-200 bg-success-50 text-success-700 dark:border-success-500/30 dark:bg-success-500/10'
        "
      >
        <span
          class="size-1.5 rounded-full"
          :class="loading || coverageLoading ? 'bg-ink-900/40' : 'bg-success-500'"
        />
        {{ loading || coverageLoading ? 'Checking' : stage === 'route' ? (coverage && coverage.meta.provider_count === 0 ? 'No match yet' : 'Found') : 'Live' }}
      </span>
    </div>

    <template v-if="stage === 'intro'">
      <ol class="mt-4 space-y-2.5">
        <li
          v-for="(item, index) in [
            'Tell us where it’s going.',
            'See the companies that go there.',
            'Compare their prices and book one.',
          ]"
          :key="item"
          class="flex items-start gap-2.5 rounded-xl border border-ink-900/8 bg-canvas/60 px-3.5 py-3"
        >
          <span class="flex size-5 shrink-0 items-center justify-center rounded-full bg-brand-600 text-[9px] font-bold text-white">
            {{ index + 1 }}
          </span>
          <span class="text-[11.5px] leading-relaxed text-ink-900/60">{{ item }}</span>
        </li>
      </ol>
    </template>

    <template v-else-if="stage === 'route'">
      <div class="mt-4 flex items-center justify-between gap-3 rounded-xl border border-ink-900/8 bg-canvas px-3.5 py-3 dark:border-white/10 dark:bg-white/5">
        <div class="min-w-0">
          <p class="text-[12px] text-ink-900/60">
            {{ route?.service_mode === 'dropoff' ? 'You drop it off' : 'They pick it up' }}
          </p>
          <p class="mt-0.5 truncate text-[14px] font-semibold">{{ routeLabel }}</p>
        </div>
        <Route :size="17" class="shrink-0 text-accent-600 dark:text-accent-400" />
      </div>

      <div v-if="coverageLoading" class="flex flex-col items-center gap-3 py-10 text-center">
        <Loader2 :size="24" class="animate-spin text-accent-600 dark:text-accent-400" />
        <p class="text-[13px] font-semibold">Looking for companies that go there…</p>
        <p class="max-w-[280px] text-[11.5px] leading-relaxed text-ink-900/50">
          Looking for companies that go there.
        </p>
      </div>

      <div v-else-if="coverageError" class="flex flex-col items-center gap-3 py-9 text-center">
        <span class="flex size-10 items-center justify-center rounded-2xl border border-red-200 bg-red-50 dark:border-red-400/25 dark:bg-red-400/10">
          <Wifi :size="18" class="text-red-600 dark:text-red-300" />
        </span>
        <p class="text-[13px] font-semibold">We couldn’t check this right now</p>
        <p class="max-w-[320px] text-[11.5px] leading-relaxed text-ink-900/55">{{ coverageError }}</p>
      </div>

      <template v-else-if="coverage">
        <div v-if="coverage.meta.provider_count > 0" class="mt-4 flex items-center justify-between gap-2 text-[10.5px] text-ink-900/50">
          <span>
            <strong class="text-ink-900/75">{{ coverage.meta.provider_count }}</strong>
            {{ coverage.meta.provider_count === 1 ? 'company goes' : 'companies go' }} there
          </span>
        </div>

        <ul v-if="coveredProviders.length" class="mt-3 space-y-2">
          <li
            v-for="provider in coveredProviders"
            :key="provider.id"
            class="rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5 dark:border-white/10 dark:bg-white/[0.03]"
          >
            <div class="flex items-start gap-2.5">
              <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-surface text-[12px] font-bold text-ink-900 shadow-sm ring-1 ring-ink-900/8">
                <img
                  v-if="provider.logo_url"
                  :src="provider.logo_url"
                  :alt="`${provider.name} logo`"
                  class="size-full object-cover"
                  loading="lazy"
                />
                <span v-else>{{ initialFor(provider.name) }}</span>
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5">
                  <p class="truncate text-[12.5px] font-semibold">{{ provider.name }}</p>
                  <span
                    v-if="provider.provider_rating > 0"
                    class="inline-flex shrink-0 items-center gap-0.5 text-[9.5px] font-semibold text-accent-700 dark:text-accent-400"
                  >
                    <Star :size="9" class="fill-accent-500 text-accent-500" />
                    {{ provider.provider_rating.toFixed(1) }}
                  </span>
                  <span v-else class="new-provider-badge">New to BOL</span>
                </div>
                <p class="mt-0.5 text-[10.5px] text-ink-900/50">{{ coverageModes(provider) }}</p>
              </div>
            </div>
            <div class="mt-2.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[10px] font-medium text-ink-900/55">
              <span class="inline-flex items-center gap-1">
                <Clock3 :size="11" /> {{ coverageEta(provider) }}
              </span>
              <span v-if="coverageHubs(provider)" class="inline-flex min-w-0 items-center gap-1">
                <MapPin :size="11" class="shrink-0" />
                <span class="truncate">{{ coverageHubs(provider) }}</span>
              </span>
            </div>
          </li>
        </ul>

        <template v-else-if="suggestedProviders.length">
          <p class="mt-4 text-[13px] leading-snug font-semibold text-ink-900">
            No company goes from {{ fromName }} to {{ toName }} yet.
          </p>
          <p class="mt-1 text-[12px] leading-relaxed text-ink-900/60">
            These companies work in your area but don’t list {{ toName }}. You can still ask them.
          </p>
          <ul class="mt-3 space-y-2">
            <li
              v-for="provider in suggestedProviders"
              :key="provider.id"
              class="rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <div class="flex items-center gap-2.5">
                <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-surface text-[12px] font-bold text-ink-900 shadow-sm ring-1 ring-ink-900/8">
                  <img
                    v-if="provider.logo_url"
                    :src="provider.logo_url"
                    :alt="`${provider.name} logo`"
                    class="size-full object-cover"
                    loading="lazy"
                  />
                  <span v-else>{{ initialFor(provider.name) }}</span>
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <p class="text-[12.5px] font-semibold">{{ provider.name }}</p>
                    <span
                      v-if="provider.provider_rating > 0"
                      class="inline-flex shrink-0 items-center gap-0.5 text-[9.5px] font-semibold text-accent-700 dark:text-accent-400"
                    >
                      <Star :size="9" class="fill-accent-500 text-accent-500" />
                      {{ provider.provider_rating.toFixed(1) }}
                    </span>
                    <span v-else class="new-provider-badge">New to BOL</span>
                    <span class="suggested-badge">Works in your area</span>
                  </div>
                  <p class="mt-0.5 text-[10.5px] leading-relaxed text-ink-900/50">
                    {{ suggestionCoverage(provider) }}
                  </p>
                  <p v-if="suggestedPriceRange(provider)" class="mt-1 text-[11.5px] font-semibold text-ink-900/80">
                    {{ suggestedPriceRange(provider) }}
                    <span class="ml-1 text-[9px] font-medium tracking-[0.04em] text-ink-900/45 uppercase">
                      they’ll confirm
                    </span>
                  </p>
                </div>
              </div>
            </li>
          </ul>
          <NoCompanyHelp partial :route-label="routeLabel" />
        </template>

        <NoCompanyHelp v-else :route-label="routeLabel" />

        <p
          v-if="coveredProviders.length"
          class="mt-4 rounded-xl border border-accent-200/70 bg-accent-50/60 px-3 py-2.5 text-[10.5px] leading-relaxed text-accent-800 dark:border-accent-400/20 dark:bg-accent-400/10 dark:text-accent-200"
        >
          Add the parcel details to see prices.
        </p>
      </template>
    </template>

    <template v-else>
      <div v-if="loading" class="flex flex-col items-center gap-3 py-12 text-center">
        <Loader2 :size="26" class="animate-spin text-accent-600 dark:text-accent-400" />
        <p class="text-[13px] font-semibold">Getting prices…</p>
        <p v-if="search" class="max-w-[280px] text-[11.5px] leading-relaxed text-ink-900/50">
          Pricing {{ search.weight_kg }} kg on
          {{ search.origin_label || 'where it starts' }} → {{ search.destination_label || 'where it’s going' }}.
          This takes a few seconds.
        </p>
      </div>

      <div v-else-if="error" class="flex flex-col items-center gap-3 py-10 text-center">
        <span class="flex size-10 items-center justify-center rounded-2xl border border-red-200 bg-red-50 dark:border-red-400/25 dark:bg-red-400/10">
          <Wifi :size="18" class="text-red-600 dark:text-red-300" />
        </span>
        <p class="text-[13px] font-semibold">Something went wrong</p>
        <p class="max-w-[320px] text-[11.5px] leading-relaxed text-ink-900/55">{{ error }}</p>
      </div>

      <template v-else-if="response && search">
        <div class="mt-4 flex items-center justify-between gap-3 rounded-xl border border-ink-900/8 bg-canvas px-3.5 py-3 dark:border-white/10 dark:bg-white/5">
          <div class="min-w-0">
            <p class="text-[12px] text-ink-900/60">
              {{ search.service_mode === 'dropoff' ? 'You drop it off' : 'They pick it up' }}
            </p>
            <p class="mt-0.5 truncate text-[14px] font-semibold">
              {{ search.origin_label || (search.service_mode === 'dropoff' ? 'Drop-off area' : 'Pickup area') }}
              <span class="px-1 text-ink-900/50">to</span>
              {{ search.destination_label || 'Where it’s going' }}
            </p>
          </div>
          <div class="shrink-0 text-right">
            <p class="text-[12px] text-ink-900/60">Package</p>
            <p class="mt-0.5 text-[13px] font-medium text-ink-900/70 tabular-nums">
              {{ search.weight_kg }} kg, {{ categories[search.category ?? 'other'] ?? 'Other' }}
            </p>
          </div>
        </div>

        <div v-if="totalQuotes" class="mt-4 flex items-center gap-1 rounded-xl border border-ink-900/8 bg-canvas p-1 text-[10.5px] font-semibold">
          <button
            v-for="option in ([
              { id: 'cheapest', label: 'Cheapest' },
              { id: 'rating', label: 'Top rated' },
              { id: 'pickup', label: 'Pickup' },
              { id: 'delivery', label: 'Delivery' },
            ] as const)"
            :key="option.id"
            type="button"
            class="flex-1 rounded-lg px-2 py-1.5 transition"
            :class="sortMode === option.id ? 'bg-surface text-ink-900 shadow-sm' : 'text-ink-900/50'"
            @click="sortMode = option.id"
          >
            {{ option.label }}
          </button>
        </div>

        <template v-if="totalQuotes === 0 && suggestedProviders.length">
          <p class="mt-4 text-[13px] leading-snug font-semibold text-ink-900">
            No company goes from {{ fromName }} to {{ toName }} yet.
          </p>
          <p class="mt-1 text-[12px] leading-relaxed text-ink-900/60">
            These companies work in your area but don’t list {{ toName }}. You can still ask them.
          </p>
          <ul class="mt-3 space-y-2">
            <li
              v-for="provider in suggestedProviders"
              :key="provider.id"
              class="rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <div class="flex items-center gap-2.5">
                <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-surface text-[12px] font-bold text-ink-900 shadow-sm ring-1 ring-ink-900/8">
                  <img
                    v-if="provider.logo_url"
                    :src="provider.logo_url"
                    :alt="`${provider.name} logo`"
                    class="size-full object-cover"
                    loading="lazy"
                  />
                  <span v-else>{{ initialFor(provider.name) }}</span>
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <p class="text-[12.5px] font-semibold">{{ provider.name }}</p>
                    <span
                      v-if="provider.provider_rating > 0"
                      class="inline-flex shrink-0 items-center gap-0.5 text-[9.5px] font-semibold text-accent-700 dark:text-accent-400"
                    >
                      <Star :size="9" class="fill-accent-500 text-accent-500" />
                      {{ provider.provider_rating.toFixed(1) }}
                    </span>
                    <span v-else class="new-provider-badge">New to BOL</span>
                    <span class="suggested-badge">Works in your area</span>
                  </div>
                  <p class="mt-0.5 text-[10.5px] leading-relaxed text-ink-900/50">
                    {{ suggestionCoverage(provider) }}
                  </p>
                  <p v-if="suggestedPriceRange(provider)" class="mt-1 text-[11.5px] font-semibold text-ink-900/80">
                    {{ suggestedPriceRange(provider) }}
                    <span class="ml-1 text-[9px] font-medium tracking-[0.04em] text-ink-900/45 uppercase">
                      they’ll confirm
                    </span>
                  </p>
                </div>
              </div>
            </li>
          </ul>
          <NoCompanyHelp partial :route-label="routeLabel" />
        </template>
        <NoCompanyHelp
          v-else-if="totalQuotes === 0"
          :route-label="search ? `${search.origin_label || 'where it starts'} → ${search.destination_label || 'where it’s going'}` : routeLabel"
        />

        <template v-else>
          <ul class="mt-3 space-y-2">
            <li v-for="quote in visibleQuotes" :key="quote.quote_reference">
              <component
                :is="quote.booking_slug ? 'a' : 'div'"
                :href="bookingHref(quote)"
                :target="quote.booking_slug ? '_blank' : undefined"
                :rel="quote.booking_slug ? 'noopener noreferrer' : undefined"
                :aria-label="
                  quote.booking_slug
                    ? `Book ${quote.provider_name} in a new tab`
                    : undefined
                "
                class="block rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5 transition"
                :class="
                  quote.booking_slug
                    ? 'cursor-pointer hover:-translate-y-0.5 hover:border-accent-500/50 hover:bg-accent-50/40 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-500 dark:hover:bg-white/5'
                    : ''
                "
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="flex min-w-0 items-start gap-2.5">
                    <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-surface text-[12px] font-bold text-ink-900 shadow-sm ring-1 ring-ink-900/8">
                      <img
                        v-if="quote.provider_logo"
                        :src="quote.provider_logo"
                        :alt="`${quote.provider_name} logo`"
                        class="size-full object-cover"
                        loading="lazy"
                      />
                      <span v-else>{{ providerInitial(quote) }}</span>
                    </span>
                    <div class="min-w-0">
                      <div class="flex items-center gap-1.5">
                        <p class="truncate text-[13px] font-semibold">{{ quote.provider_name }}</p>
                        <span
                          v-if="quote.provider_rating > 0"
                          class="inline-flex shrink-0 items-center gap-0.5 text-[9.5px] font-semibold text-accent-700 dark:text-accent-400"
                        >
                          <Star :size="9" class="fill-accent-500 text-accent-500" />
                          {{ quote.provider_rating.toFixed(1) }}
                        </span>
                        <span v-else class="new-provider-badge">New to BOL</span>
                      </div>
                      <div class="mt-1 flex flex-wrap items-center gap-1.5">
                        <span
                          class="rounded-full px-1.5 py-0.5 text-[9.5px] font-semibold"
                          :class="serviceTone(quote.service_key).pill"
                        >
                          {{ quote.service_name }}
                        </span>
                        <span
                          v-if="responseLabel(quote.provider_response_minutes)"
                          class="rounded-full border border-ink-900/10 bg-canvas px-1.5 py-0.5 text-[9.5px] font-semibold text-ink-900/55"
                        >
                          {{ responseLabel(quote.provider_response_minutes) }}
                        </span>
                        <span
                          class="rounded-full border px-1.5 py-0.5 text-[9.5px] font-semibold"
                          :class="
                            quote.price_confirmation_type === 'estimated'
                              ? 'border-accent-200 bg-accent-50 text-accent-800 dark:border-accent-500/25 dark:bg-accent-500/10 dark:text-accent-300'
                              : 'border-success-200 bg-success-50 text-success-700 dark:border-success-500/25 dark:bg-success-500/10'
                          "
                        >
                          {{ quote.price_confirmation_type === 'estimated' ? 'Estimated price' : 'Confirmed price' }}
                        </span>
                      </div>
                      <div v-if="quote.service_options?.length" class="mt-1.5 flex flex-wrap gap-1">
                        <button
                          v-for="option in quote.service_options"
                          :key="option.id"
                          type="button"
                          class="rounded-full border px-2 py-0.5 text-[9.5px] font-semibold transition"
                          :class="chosenOption(quote)?.id === option.id
                            ? 'border-accent-500 bg-accent-500 text-ink-950'
                            : option.available
                              ? 'border-ink-900/15 bg-surface text-ink-900/70 hover:border-ink-900/35'
                              : 'cursor-not-allowed border-dashed border-ink-900/15 bg-ink-900/[0.03] text-ink-900/45 line-through'"
                          :disabled="!option.available"
                          :title="option.unavailable_reason || undefined"
                          @click.stop="chooseOption(quote, option)"
                        >
                          {{ option.label }} {{ formatMinor(option.total_price_minor, quote.currency) }}
                          <span v-if="option.unavailable_reason" class="no-underline">, {{ option.unavailable_reason }}</span>
                        </button>
                      </div>
                    </div>
                  </div>
                  <p class="whitespace-nowrap text-[15px] font-bold tracking-[-0.03em] tabular-nums">
                    {{ formatMinor(optionPrice(quote), quote.currency) }}
                  </p>
                </div>

                <div class="mt-2.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[12.5px] font-medium text-ink-900/65">
                  <span v-if="pickupLabel(quote)" class="inline-flex items-center gap-1">
                    <PackageCheck :size="11" /> {{ pickupLabel(quote) }}
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <Clock3 :size="11" /> {{ optionEta(quote) }}
                  </span>
                  <span v-if="quote.service_mode === 'dropoff'" class="inline-flex min-w-0 items-center gap-1">
                    <MapPin :size="11" class="shrink-0" />
                    <span class="truncate">
                      Hub:
                      {{ quote.dropoff_branch_name || quote.origin_zone_name || quote.origin_city }}, {{ quote.origin_state }}<template v-if="quote.dropoff_branch_address"> — {{ quote.dropoff_branch_address }}</template>
                    </span>
                  </span>
                  <span v-else class="inline-flex items-center gap-1">
                    <MapPin :size="11" /> {{ handlingLabel(quote) }}
                  </span>
                  <span
                    v-if="quote.booking_slug"
                    class="ml-auto inline-flex items-center gap-1 font-semibold text-accent-700 dark:text-accent-400"
                  >
                    Book
                    <ArrowUpRight :size="11" />
                  </span>
                </div>
              </component>
            </li>
          </ul>

          <div class="mt-3 flex items-center justify-between gap-2 text-[10px] text-ink-900/45">
            <span>
              {{ response.meta.providers_quoted }}
              {{ response.meta.providers_quoted === 1 ? 'company' : 'companies' }} gave a price
            </span>
            <span v-if="totalQuotes > visibleQuotes.length">
              Showing {{ visibleQuotes.length }} of {{ totalQuotes }} options
            </span>
          </div>
        </template>
      </template>

      <div v-else class="flex flex-col items-center gap-2.5 py-10 text-center">
        <IconTile tone="neutral" rounded="2xl">
          <Search :size="18" />
        </IconTile>
        <p class="text-[13px] font-semibold">Add the parcel details to see prices</p>
        <p class="max-w-[280px] text-[11.5px] leading-relaxed text-ink-900/50">
          Add the weight and what’s inside to see each company’s price.
        </p>
      </div>
    </template>

    <p class="mt-4 flex items-start gap-2 border-t border-ink-900/8 pt-3 text-[10px] leading-relaxed text-ink-900/50 dark:border-white/10">
      <ShieldCheck :size="13" class="mt-0.5 shrink-0 text-success-600" />
      <span v-if="response && totalQuotes > 0">
        Every price comes from the company itself.
        Tap a company to book it.
      </span>
      <span v-else-if="stage === 'route' && !suggestedProviders.length">
        Every price comes from the company itself.
      </span>
      <span v-else-if="suggestedProviders.length">
        Prices come from the companies. They confirm the final price before you pay.
      </span>
      <span v-else>
        Every price comes from the company itself.
      </span>
    </p>
  </div>
</template>
