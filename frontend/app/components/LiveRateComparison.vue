<script setup lang="ts">
import {
  ArrowUpRight,
  Check,
  Clock3,
  MapPin,
  PackageCheck,
  Route,
  Search,
  ShieldCheck,
  SlidersHorizontal,
  Star,
  Wifi,
} from 'lucide-vue-next'
import type {
  MarketplaceCoverageProvider,
  MarketplaceCoverageSuggestion,
  MarketplaceOption,
  MarketplaceProviderResult,
  MarketplaceRouteCoverage,
  MarketplaceRoutePreview,
  MarketplaceSearchPayload,
  MarketplaceSearchResponse,
} from '~/types/marketplace'
import {
  DELIVERY_LABELS,
  HANDOVER_LABELS,
  optionMatchesServiceFilter,
  providerServiceBadges,
  serviceLevelLabel,
} from '~/utils/serviceLabels'

const props = withDefaults(
  defineProps<{
    loading: boolean
    error: string
    response: MarketplaceSearchResponse | null
    search: MarketplaceSearchPayload | null
    stage: 'intro' | 'route' | 'results'
    route: MarketplaceRoutePreview | null
    coverage: MarketplaceRouteCoverage | null
    coverageLoading: boolean
    coverageError: string
    embedded?: boolean
  }>(),
  { embedded: false },
)

const routeQuery = useRoute()
const router = useRouter()

type SortMode = 'cheapest' | 'recommended' | 'fastest' | 'pickup' | 'rating'

const sortMode = ref<SortMode>('cheapest')
const selectedOverrides = ref<Record<string, string>>({})
const chosenFacilities = ref<Record<string, string>>({})
const expanded = ref<Record<string, boolean>>({})

const filters = reactive({
  handover: '',
  service: '',
  delivery: '',
  minPrice: '',
  maxPrice: '',
  provider: '',
  multiLeg: false,
  confirmedOnly: false,
  minRating: '',
  maxDeliveryHours: '',
})

function queryValue(value: unknown) {
  const raw = Array.isArray(value) ? value[0] : value
  return typeof raw === 'string' ? raw : ''
}

function applyQueryFilters() {
  const q = routeQuery.query
  filters.handover = queryValue(q.handover)
  filters.service = queryValue(q.service)
  filters.delivery = queryValue(q.delivery)
  filters.minPrice = queryValue(q.min)
  filters.maxPrice = queryValue(q.max)
  filters.provider = queryValue(q.provider)
  filters.multiLeg = queryValue(q.multi_leg) === '1'
  filters.confirmedOnly = queryValue(q.confirmed) === '1'
  filters.minRating = queryValue(q.rating)
  filters.maxDeliveryHours = queryValue(q.max_delivery)
  const sort = queryValue(q.sort)
  if (['cheapest', 'recommended', 'fastest', 'pickup', 'rating'].includes(sort)) {
    sortMode.value = sort as SortMode
  }
}

function syncQueryFilters() {
  const query: Record<string, string> = { ...routeQuery.query as Record<string, string> }
  for (const key of ['handover', 'service', 'delivery', 'min', 'max', 'provider', 'multi_leg', 'confirmed', 'rating', 'max_delivery', 'sort']) {
    delete query[key]
  }
  if (filters.handover) query.handover = filters.handover
  if (filters.service) query.service = filters.service
  if (filters.delivery) query.delivery = filters.delivery
  if (filters.minPrice) query.min = filters.minPrice
  if (filters.maxPrice) query.max = filters.maxPrice
  if (filters.provider) query.provider = filters.provider
  if (filters.multiLeg) query.multi_leg = '1'
  if (filters.confirmedOnly) query.confirmed = '1'
  if (filters.minRating) query.rating = filters.minRating
  if (filters.maxDeliveryHours) query.max_delivery = filters.maxDeliveryHours
  if (sortMode.value !== 'cheapest') query.sort = sortMode.value
  void router.replace({ query })
}

watch(filters, () => {
  selectedOverrides.value = {}
  syncQueryFilters()
})
watch(sortMode, () => {
  selectedOverrides.value = {}
  syncQueryFilters()
})

function availableOptions(provider: MarketplaceProviderResult) {
  return (provider.options ?? []).filter((option) => option.available)
}

function optionMatchesFilters(option: MarketplaceOption) {
  if (filters.handover && option.handover_method !== filters.handover) return false
  if (filters.service && !optionMatchesServiceFilter(option.service_level, filters.service)) return false
  if (filters.delivery && (option.delivery_type || '') !== filters.delivery) return false
  const min = Number(filters.minPrice)
  if (filters.minPrice && Number.isFinite(min) && option.total_price_minor < min * 100) return false
  const max = Number(filters.maxPrice)
  if (filters.maxPrice && Number.isFinite(max) && option.total_price_minor > max * 100) return false
  if (filters.confirmedOnly && option.price_confirmation_type !== 'confirmed') return false
  if (filters.maxDeliveryHours) {
    const limit = Number(filters.maxDeliveryHours)
    const hours = option.estimated_delivery_hours ?? option.estimated_duration_days * 24
    if (Number.isFinite(limit) && limit > 0 && hours > limit) return false
  }
  return true
}

function providerPassesBase(provider: MarketplaceProviderResult) {
  if (filters.provider && provider.provider_slug !== filters.provider) return false
  if (filters.multiLeg && !provider.is_multi_leg) return false
  if (filters.minRating) {
    const min = Number(filters.minRating)
    if (Number.isFinite(min) && provider.provider_rating < min) return false
  }
  return true
}

function matchingOptions(provider: MarketplaceProviderResult) {
  if (!providerPassesBase(provider)) return []
  return availableOptions(provider).filter(optionMatchesFilters)
}

function hoursOf(option: MarketplaceOption, kind: 'pickup' | 'delivery') {
  if (kind === 'pickup') {
    return option.estimated_pickup_hours ?? Number.POSITIVE_INFINITY
  }
  return option.estimated_delivery_hours ?? option.estimated_duration_days * 24
}

function bestOption(provider: MarketplaceProviderResult, options: MarketplaceOption[]): MarketplaceOption | undefined {
  if (!options.length) return undefined
  if (sortMode.value === 'fastest') {
    return [...options].sort((a, b) => hoursOf(a, 'delivery') - hoursOf(b, 'delivery') || a.total_price_minor - b.total_price_minor)[0]
  }
  if (sortMode.value === 'pickup') {
    return [...options].sort((a, b) => hoursOf(a, 'pickup') - hoursOf(b, 'pickup') || a.total_price_minor - b.total_price_minor)[0]
  }
  const standard = options.filter((option) => option.service_level === 'standard')
  const pool = standard.length ? standard : options
  return [...pool].sort((a, b) => a.total_price_minor - b.total_price_minor)[0]
}

function selectedOption(provider: MarketplaceProviderResult, options: MarketplaceOption[]): MarketplaceOption | undefined {
  const overrideId = selectedOverrides.value[provider.provider_id]
  if (overrideId) {
    const found = options.find((option) => option.option_reference === overrideId)
    if (found) return found
  }
  return bestOption(provider, options)
}

// Counts for each filter value across providers matching all other filters.
function countForFacet(cleared: Partial<typeof filters>, apply: Partial<typeof filters>) {
  const test = { ...filters, ...cleared, ...apply } as typeof filters
  let count = 0
  for (const provider of props.response?.providers ?? []) {
    if (availableOptions(provider).some((option) => passesWith(option, provider, test))) count++
  }
  return count
}

const filterOptionsWithCounts = computed(() => ({
  pickup: countForFacet({ handover: '' }, { handover: 'rider_pickup' }),
  dropoff: countForFacet({ handover: '' }, { handover: 'hub_dropoff' }),
  standard: countForFacet({ service: '' }, { service: 'standard' }),
  same_day: countForFacet({ service: '' }, { service: 'same_day' }),
  express: countForFacet({ service: '' }, { service: 'express' }),
  doorstep: countForFacet({ delivery: '' }, { delivery: 'doorstep' }),
  collection_point: countForFacet({ delivery: '' }, { delivery: 'collection_point' }),
}))

const hasDeliveryData = computed(() =>
  (props.response?.providers ?? []).some((provider) =>
    availableOptions(provider).some((option) => Boolean(option.delivery_type)),
  ),
)

const providerOptionsList = computed(() => {
  const seen = new Map<string, string>()
  for (const provider of props.response?.providers ?? []) {
    seen.set(provider.provider_slug, provider.provider_name)
  }
  return [...seen.entries()].map(([slug, name]) => ({ slug, name })).sort((a, b) => a.name.localeCompare(b.name))
})

interface VisibleProvider {
  provider: MarketplaceProviderResult
  options: MarketplaceOption[]
  selected: MarketplaceOption
}

const visibleProviders = computed<VisibleProvider[]>(() => {
  const items: VisibleProvider[] = []
  for (const provider of props.response?.providers ?? []) {
    const options = matchingOptions(provider)
    if (!options.length) continue
    const selected = selectedOption(provider, options)
    if (!selected) continue
    items.push({ provider, options, selected })
  }
  const sorted = [...items]
  sorted.sort((a, b) => {
    if (sortMode.value === 'rating') {
      return b.provider.provider_rating - a.provider.provider_rating || a.selected.total_price_minor - b.selected.total_price_minor
    }
    if (sortMode.value === 'fastest') {
      return hoursOf(a.selected, 'delivery') - hoursOf(b.selected, 'delivery') || a.selected.total_price_minor - b.selected.total_price_minor
    }
    if (sortMode.value === 'pickup') {
      return hoursOf(a.selected, 'pickup') - hoursOf(b.selected, 'pickup') || hoursOf(a.selected, 'delivery') - hoursOf(b.selected, 'delivery') || a.selected.total_price_minor - b.selected.total_price_minor
    }
    if (sortMode.value === 'recommended') {
      const ca = a.selected.price_confirmation_type === 'confirmed'
      const cb = b.selected.price_confirmation_type === 'confirmed'
      if (ca !== cb) return ca ? -1 : 1
      const la = (a.provider.provider_response_minutes ?? 0) > 20
      const lb = (b.provider.provider_response_minutes ?? 0) > 20
      if (la !== lb) return la ? 1 : -1
      if (a.selected.estimated_duration_days !== b.selected.estimated_duration_days) {
        return a.selected.estimated_duration_days - b.selected.estimated_duration_days
      }
      return a.selected.total_price_minor - b.selected.total_price_minor
    }
    return a.selected.total_price_minor - b.selected.total_price_minor
  })
  return sorted
})

const totalProviders = computed(() => props.response?.providers?.length ?? 0)

const activeFilterNames = computed(() => {
  const names: string[] = []
  if (filters.handover) names.push('Handover')
  if (filters.service) names.push('Service')
  if (filters.delivery) names.push('Delivery')
  if (filters.minPrice || filters.maxPrice) names.push('Price range')
  if (filters.provider) names.push('Provider')
  if (filters.multiLeg) names.push('Multi-leg')
  if (filters.confirmedOnly) names.push('Confirmed price only')
  if (filters.minRating) names.push('Rating')
  if (filters.maxDeliveryHours) names.push('Fastest delivery window')
  return names
})

function clearFilter(key: keyof typeof filters) {
  const current = filters[key]
  if (typeof current === 'boolean') {
    filters[key] = false as never
  } else {
    filters[key] = '' as never
  }
}

function clearAllFilters() {
  filters.handover = ''
  filters.service = ''
  filters.delivery = ''
  filters.minPrice = ''
  filters.maxPrice = ''
  filters.provider = ''
  filters.multiLeg = false
  filters.confirmedOnly = false
  filters.minRating = ''
  filters.maxDeliveryHours = ''
}

function resetFacets() {
  clearAllFilters()
  selectedOverrides.value = {}
}

function passesWith(option: MarketplaceOption, provider: MarketplaceProviderResult, f: typeof filters) {
  if (f.provider && provider.provider_slug !== f.provider) return false
  if (f.multiLeg && !provider.is_multi_leg) return false
  if (f.minRating && provider.provider_rating < Number(f.minRating)) return false
  if (f.handover && option.handover_method !== f.handover) return false
  if (f.service && !optionMatchesServiceFilter(option.service_level, f.service)) return false
  if (f.delivery && (option.delivery_type || '') !== f.delivery) return false
  if (f.minPrice && option.total_price_minor < Number(f.minPrice) * 100) return false
  if (f.maxPrice && option.total_price_minor > Number(f.maxPrice) * 100) return false
  if (f.confirmedOnly && option.price_confirmation_type !== 'confirmed') return false
  if (f.maxDeliveryHours) {
    const hours = option.estimated_delivery_hours ?? option.estimated_duration_days * 24
    if (hours > Number(f.maxDeliveryHours)) return false
  }
  return true
}

// Name the filter that hides everything by checking which single filter, if cleared, restores a result.
const emptyFilterCulprit = computed(() => {
  if (!props.response || visibleProviders.value.length > 0 || !activeFilterNames.value.length) return ''
  const candidates: { name: string; cleared: Partial<typeof filters> }[] = [
    { name: 'Handover', cleared: { handover: '' } },
    { name: 'Service', cleared: { service: '' } },
    { name: 'Delivery', cleared: { delivery: '' } },
    { name: 'Price range', cleared: { minPrice: '', maxPrice: '' } },
    { name: 'Provider', cleared: { provider: '' } },
    { name: 'Multi-leg', cleared: { multiLeg: false } },
    { name: 'Confirmed price only', cleared: { confirmedOnly: false } },
    { name: 'Rating', cleared: { minRating: '' } },
    { name: 'Fastest delivery window', cleared: { maxDeliveryHours: '' } },
  ]
  for (const candidate of candidates) {
    const test = { ...filters, ...candidate.cleared }
    const restored = (props.response.providers ?? []).some((provider) =>
      availableOptions(provider).some((option) => passesWith(option, provider, test as typeof filters)),
    )
    if (restored) return candidate.name
  }
  return activeFilterNames.value[0] || ''
})

function chooseOption(provider: MarketplaceProviderResult, option: MarketplaceOption) {
  if (!option.available) return
  selectedOverrides.value[provider.provider_id] = option.option_reference
}

function toggleExpanded(providerId: string) {
  expanded.value[providerId] = !expanded.value[providerId]
}

function facilityFor(providerId: string, option: MarketplaceOption) {
  const facilities = option.facilities ?? []
  const chosen = chosenFacilities.value[providerId]
  return facilities.find((item) => item.id === chosen) ?? facilities[0]
}

function chooseFacility(providerId: string, facilityId: string) {
  chosenFacilities.value[providerId] = facilityId
}

function etaLabel(option: MarketplaceOption) {
  if (option.estimated_delivery) return option.estimated_delivery
  return option.estimated_duration_days
    ? `${option.estimated_duration_days} day${option.estimated_duration_days === 1 ? '' : 's'}`
    : 'Delivery time shown at booking'
}

function pickupLabel(option: MarketplaceOption) {
  return option.estimated_pickup || ''
}

function optionHoursLabel(option: MarketplaceOption) {
  if (!option.estimated_delivery_hours) return ''
  if (option.estimated_delivery_hours < 24) return `Delivery in ~${Math.round(option.estimated_delivery_hours)}h`
  const days = Math.ceil(option.estimated_delivery_hours / 24)
  return `Delivery in ~${days} day${days === 1 ? '' : 's'}`
}

function optionLabel(option: MarketplaceOption) {
  const parts = [HANDOVER_LABELS[option.handover_method], serviceLevelLabel(option.service_level)]
  if (option.delivery_type) parts.push(DELIVERY_LABELS[option.delivery_type])
  return parts.join(' · ')
}

function responseLabel(minutes?: number) {
  if (!minutes || minutes <= 0) return ''
  if (minutes < 60) return `Replies in ~${Math.max(1, Math.round(minutes))} min`
  return `Replies in ~${Math.round(minutes / 60)}h`
}

function providerInitial(provider: MarketplaceProviderResult) {
  return provider.provider_name?.charAt(0)?.toUpperCase() || 'P'
}

const categories: Record<string, string> = {
  document: 'Documents',
  cloth: 'Clothing',
  electronics: 'Electronics',
  food: 'Food',
  jewelry: 'Jewelry',
  other: 'Other',
}

function bookingHref(provider: MarketplaceProviderResult, option: MarketplaceOption) {
  if (!provider.booking_slug) return undefined
  const params = new URLSearchParams()
  const search = props.search
  if (search) {
    if (search.destination_zone_id) params.set('destination_zone_id', search.destination_zone_id)
    if (search.origin_zone_id) params.set('origin_zone_id', search.origin_zone_id)
    if (search.destination_lga) params.set('destination_lga', search.destination_lga)
    if (search.destination_state) params.set('destination_state', search.destination_state)
    if (search.origin_lga) params.set('origin_lga', search.origin_lga)
    if (search.origin_state) params.set('origin_state', search.origin_state)
    if (search.origin_address) params.set('pickup_address', search.origin_address)
    if (search.destination_address) params.set('dropoff_address', search.destination_address)
    if (search.origin_latitude != null) params.set('pickup_latitude', String(search.origin_latitude))
    if (search.origin_longitude != null) params.set('pickup_longitude', String(search.origin_longitude))
    if (search.destination_latitude != null) params.set('dropoff_latitude', String(search.destination_latitude))
    if (search.destination_longitude != null) params.set('dropoff_longitude', String(search.destination_longitude))
    if (search.weight_kg) params.set('weight_kg', String(search.weight_kg))
    if (search.category) params.set('category', search.category)
  }
  params.set('quote_reference', option.quote_reference || option.option_reference)
  params.set('handover_method', option.handover_method)
  params.set('service_level', option.service_level)
  params.set('service_mode', option.handover_method === 'hub_dropoff' ? 'dropoff' : 'pickup')
  params.set('speed', option.service_level)
  if (option.delivery_type === 'collection_point') params.set('final_delivery_mode', 'pickup_point')
  if (option.handover_method === 'hub_dropoff') {
    const facility = facilityFor(provider.provider_id, option)
    if (facility?.id) params.set('facility_id', facility.id)
  }
  return `/book/${encodeURIComponent(provider.booking_slug)}?${params.toString()}`
}

const coveredProviders = computed(() => props.coverage?.providers ?? [])
const suggestedProviders = computed<MarketplaceCoverageSuggestion[]>(
  () => props.coverage?.suggested_providers ?? [],
)
const routeLabel = computed(() => {
  const route = props.route
  if (!route) return ''
  return `${route.origin_label || 'Origin'} → ${route.destination_label || 'Destination'}`
})

function initialFor(name: string | null | undefined) {
  return name?.charAt(0)?.toUpperCase() || 'P'
}

function suggestionCoverage(provider: MarketplaceCoverageSuggestion) {
  const parts: string[] = []
  if (provider.origin_zones.length) parts.push(`Pickup: ${provider.origin_zones.join(', ')}`)
  if (provider.destination_zones.length) parts.push(`Delivery: ${provider.destination_zones.join(', ')}`)
  return parts.join(', ')
}

function suggestedPriceRange(provider: MarketplaceCoverageSuggestion) {
  if (!provider.price_min_minor) return ''
  const currency = provider.price_currency || 'NGN'
  const low = formatMinor(provider.price_min_minor, currency)
  if (!provider.price_max_minor || provider.price_max_minor <= provider.price_min_minor) return low
  return `${low} – ${formatMinor(provider.price_max_minor, currency)}`
}

function coverageModes(provider: MarketplaceCoverageProvider) {
  const options = provider.options ?? []
  const hasPickup = provider.pickup_available || options.some((option) => option.handover_method === 'rider_pickup')
  const hasDropoff = provider.dropoff_available || options.some((option) => option.handover_method === 'hub_dropoff')
  if (hasPickup && hasDropoff) return 'Pickup or drop-off'
  if (hasDropoff) return 'Drop-off at their office'
  return 'They pick it up'
}

onMounted(() => {
  applyQueryFilters()
})

watch(
  () => props.response,
  () => {
    selectedOverrides.value = {}
    chosenFacilities.value = {}
    expanded.value = {}
  },
)
</script>

<template>
  <component
    :is="embedded ? 'div' : 'div'"
    :class="embedded ? '' : 'site-panel w-full max-w-[500px] rounded-[18px] border p-5 sm:p-6'"
  >
    <template v-if="!embedded">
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
          <span class="size-1.5 rounded-full" :class="loading || coverageLoading ? 'bg-ink-900/40' : 'bg-success-500'" />
          {{ loading || coverageLoading ? 'Checking' : stage === 'route' ? (coverage && coverage.meta.provider_count === 0 ? 'None yet' : 'Found') : 'Live' }}
        </span>
      </div>
    </template>

    <template v-if="stage === 'intro'">
      <ol class="mt-4 space-y-2.5">
        <li
          v-for="(item, index) in [
            'Enter your pickup and delivery addresses.',
            'See every company that goes there, with pickup and drop-off choices.',
            'Filter by handover, service and price, then book one.',
          ]"
          :key="item"
          class="flex items-start gap-2.5 rounded-xl border border-ink-900/8 bg-canvas/60 px-3.5 py-3"
        >
          <span class="flex size-5 shrink-0 items-center justify-center rounded-full bg-brand-600 text-[9px] font-bold text-white">{{ index + 1 }}</span>
          <span class="text-[11.5px] leading-relaxed text-ink-900/60">{{ item }}</span>
        </li>
      </ol>
    </template>

    <template v-else-if="stage === 'route'">
      <div class="mt-4 flex flex-wrap items-center justify-between gap-x-3 gap-y-2 rounded-xl border border-ink-900/8 bg-canvas px-3.5 py-3 dark:border-white/10 dark:bg-white/5">
        <div class="min-w-0">
          <p class="text-[12px] text-ink-900/60">Pickup and delivery</p>
          <p class="mt-0.5 text-[14px] font-semibold break-words">{{ routeLabel }}</p>
        </div>
        <Route :size="17" class="shrink-0 text-accent-600 dark:text-accent-400" />
      </div>

      <div v-if="coverageLoading" class="flex flex-col items-center gap-3 py-10 text-center">
        <BolLoader :size="24" class="text-accent-600 dark:text-accent-400" />
        <p class="text-[13px] font-semibold">Looking for companies that go there…</p>
      </div>
      <div v-else-if="coverageError" class="flex flex-col items-center gap-3 py-9 text-center">
        <Wifi :size="18" class="text-red-600" />
        <p class="text-[13px] font-semibold">We couldn’t check this right now</p>
        <p class="max-w-[320px] text-[11.5px] leading-relaxed text-ink-900/55">{{ coverageError }}</p>
      </div>
      <template v-else-if="coverage">
        <p v-if="coverage.meta.provider_count > 0" class="mt-4 text-[10.5px] text-ink-900/50">
          <strong class="text-ink-900/75">{{ coverage.meta.provider_count }}</strong>
          {{ coverage.meta.provider_count === 1 ? 'company goes' : 'companies go' }} there
        </p>
        <ul v-if="coveredProviders.length" class="mt-3 space-y-2">
          <li v-for="provider in coveredProviders" :key="provider.id" class="rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5">
            <div class="flex items-start gap-2.5">
              <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-surface text-[12px] font-bold text-ink-900 shadow-sm ring-1 ring-ink-900/8">
                <img v-if="provider.logo_url" :src="provider.logo_url" :alt="`${provider.name} logo`" class="size-full object-cover" loading="lazy" />
                <span v-else>{{ initialFor(provider.name) }}</span>
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-x-1.5 gap-y-0.5">
                  <p class="text-[12.5px] font-semibold break-words">{{ provider.name }}</p>
                  <span v-if="provider.provider_rating > 0" class="inline-flex shrink-0 items-center gap-0.5 text-[9.5px] font-semibold text-accent-700">
                    <Star :size="9" class="fill-accent-500 text-accent-500" />
                    {{ provider.provider_rating.toFixed(1) }}
                  </span>
                </div>
                <p class="mt-0.5 text-[10.5px] text-ink-900/50">{{ coverageModes(provider) }}</p>
              </div>
            </div>
          </li>
        </ul>
        <template v-else-if="suggestedProviders.length">
          <p class="mt-4 text-[11.5px] leading-relaxed text-ink-900/55">No company goes this exact lane yet, but these cover part of your search:</p>
          <ul class="mt-3 space-y-2">
            <li v-for="provider in suggestedProviders" :key="provider.id" class="rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5">
              <p class="text-[12.5px] font-semibold">{{ provider.name }}</p>
              <p class="mt-0.5 text-[10.5px] text-ink-900/50">{{ suggestionCoverage(provider) }}</p>
              <p v-if="suggestedPriceRange(provider)" class="mt-1 text-[11.5px] font-semibold text-ink-900/80">
                {{ suggestedPriceRange(provider) }}
                <span class="ml-1 text-[9px] font-medium text-ink-900/45">indicative</span>
              </p>
            </li>
          </ul>
        </template>
        <NoCompanyHelp v-else :route-label="routeLabel" />
        <p v-if="coveredProviders.length" class="mt-4 rounded-xl border border-accent-200/70 bg-accent-50/60 px-3 py-2.5 text-[10.5px] leading-relaxed text-accent-800">
          Add the parcel details to see prices.
        </p>
      </template>
    </template>

    <template v-else>
      <div v-if="loading" class="flex flex-col items-center gap-3 py-12 text-center">
        <BolLoader :size="26" class="text-accent-600 dark:text-accent-400" />
        <p class="text-[13px] font-semibold">Getting prices…</p>
        <p v-if="search" class="max-w-[280px] text-[11.5px] leading-relaxed text-ink-900/50">
          Pricing {{ search.weight_kg }} kg on {{ search.origin_label || 'pickup' }} → {{ search.destination_label || 'delivery' }}.
        </p>
      </div>

      <div v-else-if="error" class="flex flex-col items-center gap-3 py-10 text-center">
        <Wifi :size="18" class="text-red-600" />
        <p class="text-[13px] font-semibold">Something went wrong</p>
        <p class="max-w-[320px] text-[11.5px] leading-relaxed text-ink-900/55">{{ error }}</p>
      </div>

      <template v-else-if="response && search">
        <div
          v-if="response.meta.unsupported"
          role="status"
          class="mt-4 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-3 text-[12px] text-amber-900"
        >
          <p class="font-semibold">No companies cover this area yet.</p>
          <p class="mt-1 text-[11px] leading-relaxed text-amber-800">Move the pin, try another address, or choose state and area instead.</p>
        </div>
        <template v-else>
          <div class="mt-4 flex flex-wrap items-center justify-between gap-x-3 gap-y-2 rounded-xl border border-ink-900/8 bg-canvas px-3.5 py-3">
            <div class="min-w-0">
              <p class="text-[12px] text-ink-900/60">Shipment</p>
              <p class="mt-0.5 text-[14px] font-semibold break-words">
                {{ search.origin_label || 'Pickup' }}
                <span class="px-1 text-ink-900/50">to</span>
                {{ search.destination_label || 'Delivery' }}
              </p>
            </div>
            <div class="shrink-0 sm:text-right">
              <p class="text-[12px] text-ink-900/60">Package</p>
              <p class="mt-0.5 text-[13px] font-medium text-ink-900/70 tabular-nums">
                {{ search.weight_kg }} kg, {{ categories[search.category ?? 'other'] ?? 'Other' }}
              </p>
            </div>
          </div>

          <template v-if="totalProviders > 0">
            <!-- Filters -->
            <div class="mt-3 rounded-xl border border-ink-900/8 bg-canvas p-3">
              <div class="flex items-center gap-1.5 text-[11px] font-semibold text-ink-900/70">
                <SlidersHorizontal :size="13" /> Filters
                <button
                  v-if="activeFilterNames.length"
                  type="button"
                  class="ml-auto text-[10.5px] font-semibold text-brand-700 hover:underline"
                  @click="clearAllFilters"
                >
                  Clear all
                </button>
              </div>

              <div class="mt-2.5 space-y-2.5">
                <div>
                  <p class="mb-1 text-[9.5px] font-semibold tracking-wide text-ink-900/45 uppercase">Handover</p>
                  <div class="flex flex-wrap gap-1">
                    <button
                      v-for="item in [
                        { value: '', label: 'Any' },
                        { value: 'rider_pickup', label: `Pickup (${filterOptionsWithCounts.pickup})` },
                        { value: 'hub_dropoff', label: `Drop-off (${filterOptionsWithCounts.dropoff})` },
                      ]"
                      :key="item.value"
                      type="button"
                      class="rounded-full border px-2 py-0.5 text-[10px] font-semibold"
                      :class="filters.handover === item.value ? 'border-accent-500 bg-accent-500 text-ink-950' : 'border-ink-900/12 bg-surface text-ink-900/65'"
                      @click="filters.handover = item.value"
                    >
                      {{ item.label }}
                    </button>
                  </div>
                </div>

                <div>
                  <p class="mb-1 text-[9.5px] font-semibold tracking-wide text-ink-900/45 uppercase">Service</p>
                  <div class="flex flex-wrap gap-1">
                    <button
                      v-for="item in [
                        { value: '', label: 'Any' },
                        { value: 'standard', label: `Standard (${filterOptionsWithCounts.standard})` },
                        { value: 'same_day', label: `Same-day (${filterOptionsWithCounts.same_day})` },
                        { value: 'express', label: `Express (${filterOptionsWithCounts.express})` },
                      ]"
                      :key="item.value"
                      type="button"
                      class="rounded-full border px-2 py-0.5 text-[10px] font-semibold"
                      :class="filters.service === item.value ? 'border-accent-500 bg-accent-500 text-ink-950' : 'border-ink-900/12 bg-surface text-ink-900/65'"
                      @click="filters.service = item.value"
                    >
                      {{ item.label }}
                    </button>
                  </div>
                </div>

                <div v-if="hasDeliveryData">
                  <p class="mb-1 text-[9.5px] font-semibold tracking-wide text-ink-900/45 uppercase">Delivery</p>
                  <div class="flex flex-wrap gap-1">
                    <button
                      v-for="item in [
                        { value: '', label: 'Any' },
                        { value: 'doorstep', label: `Doorstep (${filterOptionsWithCounts.doorstep})` },
                        { value: 'collection_point', label: `Collection point (${filterOptionsWithCounts.collection_point})` },
                      ]"
                      :key="item.value"
                      type="button"
                      class="rounded-full border px-2 py-0.5 text-[10px] font-semibold"
                      :class="filters.delivery === item.value ? 'border-accent-500 bg-accent-500 text-ink-950' : 'border-ink-900/12 bg-surface text-ink-900/65'"
                      @click="filters.delivery = item.value"
                    >
                      {{ item.label }}
                    </button>
                  </div>
                </div>

                <div class="grid grid-cols-2 gap-2">
                  <label class="block">
                    <span class="mb-1 block text-[9.5px] font-semibold text-ink-900/45">Min price (₦)</span>
                    <input v-model="filters.minPrice" type="number" min="0" class="h-9 w-full rounded-lg border border-ink-900/12 bg-surface px-2 text-[11px] tabular-nums" />
                  </label>
                  <label class="block">
                    <span class="mb-1 block text-[9.5px] font-semibold text-ink-900/45">Max price (₦)</span>
                    <input v-model="filters.maxPrice" type="number" min="0" class="h-9 w-full rounded-lg border border-ink-900/12 bg-surface px-2 text-[11px] tabular-nums" />
                  </label>
                  <label class="block">
                    <span class="mb-1 block text-[9.5px] font-semibold text-ink-900/45">Provider</span>
                    <select v-model="filters.provider" class="h-9 w-full rounded-lg border border-ink-900/12 bg-surface px-2 text-[11px]">
                      <option value="">Any provider</option>
                      <option v-for="provider in providerOptionsList" :key="provider.slug" :value="provider.slug">{{ provider.name }}</option>
                    </select>
                  </label>
                  <label class="block">
                    <span class="mb-1 block text-[9.5px] font-semibold text-ink-900/45">Rating</span>
                    <select v-model="filters.minRating" class="h-9 w-full rounded-lg border border-ink-900/12 bg-surface px-2 text-[11px]">
                      <option value="">Any rating</option>
                      <option value="4">4.0 and up</option>
                      <option value="3">3.0 and up</option>
                    </select>
                  </label>
                  <label class="block">
                    <span class="mb-1 block text-[9.5px] font-semibold text-ink-900/45">Fastest window</span>
                    <select v-model="filters.maxDeliveryHours" class="h-9 w-full rounded-lg border border-ink-900/12 bg-surface px-2 text-[11px]">
                      <option value="">Any window</option>
                      <option value="6">Under 6 hours</option>
                      <option value="24">Under 1 day</option>
                      <option value="72">Under 3 days</option>
                    </select>
                  </label>
                  <div class="flex flex-wrap items-end gap-1.5 pb-1">
                    <label class="inline-flex items-center gap-1 text-[10px] font-semibold text-ink-900/65">
                      <input v-model="filters.multiLeg" type="checkbox" class="size-3.5" /> Multi-leg
                    </label>
                    <label class="inline-flex items-center gap-1 text-[10px] font-semibold text-ink-900/65">
                      <input v-model="filters.confirmedOnly" type="checkbox" class="size-3.5" /> Confirmed only
                    </label>
                  </div>
                </div>
              </div>
            </div>

            <!-- Sort -->
            <div class="mt-3 flex items-center gap-0.5 overflow-x-auto rounded-xl border border-ink-900/8 bg-canvas p-1 text-[10.5px] font-semibold">
              <button
                v-for="option in ([
                  { id: 'cheapest', label: 'Cheapest' },
                  { id: 'recommended', label: 'Recommended' },
                  { id: 'fastest', label: 'Fastest' },
                  { id: 'pickup', label: 'Pickup' },
                  { id: 'rating', label: 'Top rated' },
                ] as const)"
                :key="option.id"
                type="button"
                class="flex-1 rounded-lg px-1 py-1.5 whitespace-nowrap transition"
                :class="sortMode === option.id ? 'bg-surface text-ink-900 shadow-sm' : 'text-ink-900/50'"
                @click="sortMode = option.id"
              >
                {{ option.label }}
              </button>
            </div>

            <div v-if="visibleProviders.length === 0" role="status" class="mt-4 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-3 text-[12px] text-amber-900">
              <p class="font-semibold">No company matches these filters.</p>
              <p v-if="emptyFilterCulprit" class="mt-1 text-[11px]">
                The {{ emptyFilterCulprit }} filter removes every result.
                <button type="button" class="font-semibold underline" @click="resetFacets">Clear all filters</button>
              </p>
            </div>

            <ul v-else class="mt-3 space-y-2">
              <li v-for="entry in visibleProviders" :key="entry.provider.provider_id" class="rounded-xl border border-ink-900/8 bg-canvas/60 p-3.5 transition">
                <div class="flex items-start justify-between gap-3">
                  <div class="flex min-w-0 items-start gap-2.5">
                    <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-surface text-[12px] font-bold text-ink-900 shadow-sm ring-1 ring-ink-900/8">
                      <img v-if="entry.provider.provider_logo" :src="entry.provider.provider_logo" :alt="`${entry.provider.provider_name} logo`" class="size-full object-cover" loading="lazy" />
                      <span v-else>{{ providerInitial(entry.provider) }}</span>
                    </span>
                    <div class="min-w-0">
                      <div class="flex flex-wrap items-center gap-x-1.5 gap-y-0.5">
                        <p class="text-[13px] font-semibold break-words">{{ entry.provider.provider_name }}</p>
                        <span v-if="entry.provider.provider_rating > 0" class="inline-flex shrink-0 items-center gap-0.5 text-[9.5px] font-semibold text-accent-700 dark:text-accent-400">
                          <Star :size="9" class="fill-accent-500 text-accent-500" />
                          {{ entry.provider.provider_rating.toFixed(1) }}
                        </span>
                        <span v-else class="new-provider-badge">New to BOL</span>
                      </div>
                      <div class="mt-1 flex flex-wrap gap-1">
                        <span
                          v-for="method in Array.from(new Set(entry.provider.options.filter((o) => o.available).map((o) => o.handover_method)))"
                          :key="method"
                          class="rounded-full border border-ink-900/10 bg-surface px-1.5 py-0.5 text-[9px] font-semibold text-ink-900/65"
                        >
                          {{ HANDOVER_LABELS[method] }}
                        </span>
                        <span
                          v-for="badge in providerServiceBadges(Array.from(new Set(entry.provider.options.filter((o) => o.available).map((o) => o.service_level))))"
                          :key="badge"
                          class="rounded-full bg-brand-50 px-1.5 py-0.5 text-[9px] font-semibold text-ink-900/65 dark:bg-white/8"
                        >
                          {{ badge }}
                        </span>
                        <span v-if="entry.provider.is_multi_leg" class="rounded-full border border-indigo-200 bg-indigo-50 px-1.5 py-0.5 text-[9px] font-semibold text-indigo-700">Multi-leg</span>
                        <span v-if="responseLabel(entry.provider.provider_response_minutes)" class="rounded-full border border-ink-900/10 bg-canvas px-1.5 py-0.5 text-[9px] font-semibold text-ink-900/55">
                          {{ responseLabel(entry.provider.provider_response_minutes) }}
                        </span>
                      </div>
                    </div>
                  </div>
                  <p class="whitespace-nowrap text-[15px] font-bold tracking-[-0.03em] tabular-nums">
                    {{ formatMinor(entry.selected.total_price_minor, entry.selected.currency) }}
                  </p>
                </div>

                <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] font-medium text-ink-900/65 sm:pl-[46px]">
                  <span v-if="pickupLabel(entry.selected)" class="inline-flex items-center gap-1">
                    <PackageCheck :size="11" /> {{ pickupLabel(entry.selected) }}
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <Clock3 :size="11" /> {{ etaLabel(entry.selected) }}
                  </span>
                  <span v-if="entry.selected.handover_method === 'rider_pickup'" class="inline-flex items-center gap-1">
                    <MapPin :size="11" /> Pickup at your address
                  </span>
                  <span v-else class="inline-flex min-w-0 items-center gap-1">
                    <MapPin :size="11" class="shrink-0" />
                    <span class="break-words">Drop-off: {{ facilityFor(entry.provider.provider_id, entry.selected)?.name || entry.selected.dropoff_branch_name || entry.selected.origin_zone_name }}</span>
                  </span>
                </div>

                <!-- Drop-off facility list -->
                <div v-if="entry.selected.handover_method === 'hub_dropoff' && (entry.selected.facilities?.length ?? 0) > 0" class="mt-2 rounded-lg border border-ink-900/8 bg-surface p-2.5 sm:ml-[46px]">
                  <p class="text-[10px] font-semibold text-ink-900/55">Choose a drop-off point</p>
                  <ul class="mt-1.5 space-y-1">
                    <li v-for="facility in entry.selected.facilities" :key="facility.id">
                      <button
                        type="button"
                        class="flex w-full items-start gap-2 rounded-lg border px-2 py-1.5 text-left text-[10.5px]"
                        :class="facilityFor(entry.provider.provider_id, entry.selected)?.id === facility.id ? 'border-accent-500 bg-accent-50/60' : 'border-ink-900/10'"
                        @click="chooseFacility(entry.provider.provider_id, facility.id)"
                      >
                        <Check v-if="facilityFor(entry.provider.provider_id, entry.selected)?.id === facility.id" :size="12" class="mt-0.5 shrink-0 text-accent-700" />
                        <span class="min-w-0">
                          <span class="block font-semibold">{{ facility.name }}</span>
                          <span class="block text-ink-900/60">{{ facility.address }}</span>
                          <span v-if="facility.hours" class="block text-ink-900/45">{{ facility.hours }}</span>
                        </span>
                      </button>
                    </li>
                  </ul>
                </div>

                <!-- Option expander -->
                <div class="mt-2 sm:pl-[46px]">
                  <button
                    type="button"
                    class="text-[10.5px] font-semibold text-brand-700 hover:underline dark:text-brand-200"
                    @click="toggleExpanded(entry.provider.provider_id)"
                  >
                    {{ expanded[entry.provider.provider_id] ? 'Hide options' : `See options (${entry.options.length})` }}
                  </button>
                  <div v-if="expanded[entry.provider.provider_id]" class="mt-1.5 space-y-1">
                    <button
                      v-for="option in entry.options"
                      :key="option.option_reference"
                      type="button"
                      class="flex w-full items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 text-left text-[10.5px]"
                      :class="entry.selected.option_reference === option.option_reference ? 'border-accent-500 bg-accent-50/60' : 'border-ink-900/10 bg-surface'"
                      @click="chooseOption(entry.provider, option)"
                    >
                      <span class="min-w-0">
                        <span class="block font-semibold">{{ optionLabel(option) }}</span>
                        <span class="block text-ink-900/50">{{ optionHoursLabel(option) || etaLabel(option) }}</span>
                      </span>
                      <span class="shrink-0 font-semibold tabular-nums">{{ formatMinor(option.total_price_minor, option.currency) }}</span>
                    </button>
                    <p
                      v-for="option in entry.provider.options.filter((item) => !item.available)"
                      :key="option.option_reference"
                      class="flex items-center justify-between gap-2 rounded-lg border border-dashed border-ink-900/10 px-2.5 py-1.5 text-[10.5px] text-ink-900/45"
                    >
                      <span>{{ optionLabel(option) }} — {{ option.unavailable_reason || 'Not available' }}</span>
                      <span class="tabular-nums line-through">{{ formatMinor(option.total_price_minor, option.currency) }}</span>
                    </p>
                  </div>
                </div>

                <div class="mt-2.5 flex items-center justify-between gap-2 sm:pl-[46px]">
                  <span
                    class="rounded-full border px-1.5 py-0.5 text-[9px] font-semibold"
                    :class="entry.selected.price_confirmation_type === 'estimated' ? 'border-accent-200 bg-accent-50 text-accent-800' : 'border-success-200 bg-success-50 text-success-700'"
                  >
                    {{ entry.selected.price_confirmation_type === 'estimated' ? 'Estimated price' : 'Confirmed price' }}
                  </span>
                  <component
                    :is="entry.provider.booking_slug ? 'a' : 'span'"
                    :href="bookingHref(entry.provider, entry.selected)"
                    :target="entry.provider.booking_slug ? '_blank' : undefined"
                    :rel="entry.provider.booking_slug ? 'noopener noreferrer' : undefined"
                    class="inline-flex min-h-9 items-center gap-1 rounded-full bg-accent-500 px-3.5 py-1.5 text-[11px] font-bold text-ink-950 transition hover:bg-accent-400"
                  >
                    Book {{ formatMinor(entry.selected.total_price_minor, entry.selected.currency) }}
                    <ArrowUpRight :size="12" />
                  </component>
                </div>
              </li>
            </ul>

            <div class="mt-3 text-[10px] text-ink-900/45">
              {{ visibleProviders.length }} of {{ totalProviders }} {{ totalProviders === 1 ? 'company' : 'companies' }} shown
            </div>
          </template>

          <template v-else>
            <NoCompanyHelp :route-label="search ? `${search.origin_label || 'pickup'} → ${search.destination_label || 'delivery'}` : routeLabel" />
          </template>
        </template>
      </template>

      <div v-else class="flex flex-col items-center gap-2.5 py-10 text-center">
        <IconTile tone="neutral" rounded="xl"><Search :size="18" /></IconTile>
        <p class="text-[13px] font-semibold">Add the parcel details to see prices</p>
        <p class="max-w-[280px] text-[11.5px] leading-relaxed text-ink-900/50">Enter pickup and delivery addresses to see each company’s options.</p>
      </div>
    </template>

    <p v-if="!embedded" class="mt-4 flex items-start gap-2 border-t border-ink-900/8 pt-3 text-[10px] leading-relaxed text-ink-900/50 dark:border-white/10">
      <ShieldCheck :size="13" class="mt-0.5 shrink-0 text-success-600" />
      <span>Every price comes from the company itself. Choose an option to book it.</span>
    </p>
  </component>
</template>
