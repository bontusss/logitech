<script setup lang="ts">
import { ArrowRight, Check, MapPin, Search } from 'lucide-vue-next'
import type {
  AddressLocationResponse,
  AddressResolvedLocation,
  AddressSuggestion,
  MarketplaceCoverageProvider,
  MarketplaceCoverageSuggestion,
  MarketplaceRoutePreview,
  MarketplaceSearchPayload,
} from '~/types/marketplace'
import type { SearchGeoZone, SearchLocationValue } from '~/components/SearchLocationPicker.vue'
import { apiErrorMessage, useApi } from '~/composables/useApi'
import { ITEM_CATEGORIES } from '~/utils/itemCategories'

type Side = 'origin' | 'destination'

interface SideState {
  query: string
  suggestions: AddressSuggestion[]
  open: boolean
  searching: boolean
  loading: boolean
  displayLabel: string
  locationToken: string
  resolved: AddressResolvedLocation | null
  requiresConfirmation: boolean
  coordinates: { latitude: number; longitude: number } | null
  error: string
  labelSource: string
  showPin: boolean
  selectedCandidateId: string
  activeIndex: number
  manual: boolean
  manualValue: SearchLocationValue
  suggestionsNoMatch: MarketplaceCoverageSuggestion[]
}

const props = withDefaults(
  defineProps<{
    loading?: boolean
    heading?: string
    provider?: string
    attribution?: string
  }>(),
  {
    loading: false,
    heading: '',
    provider: 'geoapify',
    attribution: 'Powered by Geoapify · Data © OpenStreetMap contributors',
  },
)

const emit = defineEmits<{
  search: [payload: MarketplaceSearchPayload]
  route: [payload: MarketplaceRoutePreview | null]
  weight: [weight: number]
}>()

const { api } = useApi()
const { styleUrl: mapStyleUrl, load: loadMapProvider } = useMapProvider()
const providerName = computed(() => props.provider || 'geoapify')

function blankManual(): SearchLocationValue {
  return { state: '', lgaKey: '', zoneId: '', area: '', address: '', latitude: null, longitude: null }
}

function blankSide(): SideState {
  return {
    query: '',
    suggestions: [],
    open: false,
    searching: false,
    loading: false,
    displayLabel: '',
    locationToken: '',
    resolved: null,
    requiresConfirmation: false,
    coordinates: null,
    error: '',
    labelSource: '',
    showPin: false,
    selectedCandidateId: '',
    activeIndex: -1,
    manual: false,
    manualValue: blankManual(),
    suggestionsNoMatch: [],
  }
}

const origin = reactive<SideState>(blankSide())
const destination = reactive<SideState>(blankSide())
const sessionToken = ref('')
const error = ref('')
const packageError = ref('')
const zones = ref<SearchGeoZone[]>([])
const zonesLoading = ref(false)
const form = reactive({
  weight: 2,
  length: 20,
  width: 15,
  height: 10,
  category: 'other',
})

const categories = ITEM_CATEGORIES.map((category) => ({
  value: category.value,
  label: category.label,
}))
const dimensions = [
  { key: 'length', label: 'Length' },
  { key: 'width', label: 'Width' },
  { key: 'height', label: 'Height' },
] as const

const fieldClass =
  'w-full rounded-xl border border-ink-900/12 bg-canvas px-3.5 py-3 text-[13px] font-medium text-ink-900 transition placeholder:text-ink-900/35 hover:border-ink-900/25 focus:border-accent-500 focus:bg-surface'
const labelClass = 'mb-1.5 block text-[11px] font-semibold text-ink-900/55'

const timers: Record<Side, ReturnType<typeof setTimeout> | undefined> = {
  origin: undefined,
  destination: undefined,
}
const controllers: Record<Side, AbortController | null> = {
  origin: null,
  destination: null,
}
const autocompleteSeq: Record<Side, number> = { origin: 0, destination: 0 }
const reverseSeq: Record<Side, number> = { origin: 0, destination: 0 }

function sideState(side: Side): SideState {
  return side === 'origin' ? origin : destination
}

function isEligible(resolved: AddressResolvedLocation | null) {
  if (!resolved) return false
  if (resolved.status === 'resolved') return true
  return resolved.status === 'ambiguous' && resolved.confirmed
}

function summaryLabel(resolved: AddressResolvedLocation | null) {
  if (!resolved) return ''
  const lga = resolved.lga_name
  const state = resolved.state_name
  const parts = [lga, state].filter((part): part is string => Boolean(part))
  if (parts.length) return parts.join(', ')
  const neighbourhood = resolved.neighbourhood_name
  if (neighbourhood) return [neighbourhood, state].filter(Boolean).join(', ')
  return resolved.candidates?.[0]?.label || 'Area'
}

function selectedCandidateLabel(side: Side) {
  const state = sideState(side)
  const selected = state.resolved?.candidates?.find(
    (candidate) => candidate.zone_id === state.selectedCandidateId,
  )
  return selected?.label || state.resolved?.candidates?.[0]?.label || summaryLabel(state.resolved)
}

function sideManualLabel(state: SideState) {
  const value = state.manualValue
  if (!value.zoneId) return ''
  const match = zones.value.find((zone) => zone.id === value.zoneId)
  const lga = value.lgaKey.split('|')[1] || match?.lga || ''
  return [lga, value.state].filter(Boolean).join(', ')
}

function sideReady(state: SideState) {
  if (state.manual) {
    return Boolean(state.manualValue.zoneId && state.manualValue.lgaKey && state.manualValue.state)
  }
  return Boolean(state.locationToken) && isEligible(state.resolved) && !state.requiresConfirmation
}

const originReady = computed(() => sideReady(origin))
const destinationReady = computed(() => sideReady(destination))
const bothReady = computed(() => originReady.value && destinationReady.value)

function zoneIdFor(state: SideState) {
  if (state.manual) return state.manualValue.zoneId
  if (!state.resolved) return ''
  return state.resolved.lga_id || state.resolved.resolved_zone_ids?.[0] || ''
}

function resetSelectedLocation(state: SideState) {
  state.locationToken = ''
  state.resolved = null
  state.requiresConfirmation = false
  state.displayLabel = ''
  state.coordinates = null
  state.labelSource = ''
  state.selectedCandidateId = ''
  state.showPin = false
  state.error = ''
  state.suggestionsNoMatch = []
}

function resetSide(side: Side) {
  const state = sideState(side)
  Object.assign(state, blankSide())
  if (timers[side]) clearTimeout(timers[side])
  timers[side] = undefined
  controllers[side]?.abort()
  controllers[side] = null
  autocompleteSeq[side]++
  reverseSeq[side]++
}

function onQueryInput(side: Side, event: Event) {
  const state = sideState(side)
  state.query = (event.target as HTMLInputElement).value
  resetSelectedLocation(state)
  state.open = false
  state.suggestions = []
  state.activeIndex = -1
  if (timers[side]) clearTimeout(timers[side])
  controllers[side]?.abort()
  const sequence = ++autocompleteSeq[side]
  const query = state.query.trim()
  if (query.length < 3) {
    state.searching = false
    return
  }
  timers[side] = setTimeout(() => {
    if (sequence === autocompleteSeq[side]) void loadSuggestions(side, query, sequence)
  }, 300)
}

async function loadSuggestions(side: Side, query: string, sequence: number) {
  const state = sideState(side)
  controllers[side]?.abort()
  const controller = new AbortController()
  controllers[side] = controller
  state.searching = true
  state.error = ''
  try {
    const response = await api<{
      session_token: string
      provider: string
      suggestions: AddressSuggestion[]
    }>('/marketplace/address/autocomplete', {
      method: 'POST',
      body: JSON.stringify({
        query,
        provider: providerName.value,
        session_token: sessionToken.value || undefined,
      }),
      signal: controller.signal,
    })
    if (controller.signal.aborted || sequence !== autocompleteSeq[side]) return
    sessionToken.value = response.session_token
    state.suggestions = response.suggestions ?? []
    state.open = true
    state.activeIndex = -1
    if (!state.suggestions.length) {
      state.error = 'No matching places. Try adding a city or state.'
    }
  } catch (cause) {
    if (controller.signal.aborted || sequence !== autocompleteSeq[side]) return
    state.open = false
    state.error = apiErrorMessage(
      cause,
      'Address lookup is unavailable right now. Drop a pin or choose state and area instead.',
    )
  } finally {
    if (sequence === autocompleteSeq[side]) state.searching = false
  }
}

async function loadNoMatchSuggestions(side: Side) {
  const state = sideState(side)
  if (!state.locationToken) return
  const other = side === 'origin' ? destination : origin
  const payload: Record<string, unknown> = { weight_kg: currentWeight() || 1 }
  if (side === 'origin') {
    payload.origin_location_token = state.locationToken
    if (other.locationToken) payload.destination_location_token = other.locationToken
  } else {
    payload.destination_location_token = state.locationToken
    if (other.locationToken) payload.origin_location_token = other.locationToken
  }
  if (!payload.origin_location_token || !payload.destination_location_token) return
  try {
    const response = await api<{ providers: MarketplaceCoverageProvider[] }>(
      '/marketplace/coverage',
      { method: 'POST', body: JSON.stringify(payload) },
    )
    state.suggestionsNoMatch = []
    if (response.providers.length) {
      state.suggestionsNoMatch = response.providers.map((provider) => ({
        id: provider.id,
        name: provider.name,
        slug: provider.slug,
        logo_url: provider.logo_url,
        booking_slug: provider.booking_slug,
        provider_rating: provider.provider_rating,
        pickup_available: provider.pickup_available,
        dropoff_available: provider.dropoff_available,
        origin_zones: [],
        destination_zones: [],
        price_min_minor: 0,
        price_max_minor: 0,
        price_currency: 'NGN',
      }))
    }
  } catch {
    state.suggestionsNoMatch = []
  }
}

async function selectSuggestion(side: Side, suggestion: AddressSuggestion) {
  const state = sideState(side)
  if (timers[side]) clearTimeout(timers[side])
  controllers[side]?.abort()
  autocompleteSeq[side]++
  state.query = suggestion.primary_text
  state.suggestions = []
  state.open = false
  state.activeIndex = -1
  state.error = ''
  state.loading = true
  try {
    const response = await api<AddressLocationResponse>('/marketplace/address/details', {
      method: 'POST',
      body: JSON.stringify({
        suggestion_id: suggestion.suggestion_id,
        provider: providerName.value,
        session_token: sessionToken.value,
      }),
    })
    applyLocation(side, response)
    if (response.resolved_location.status === 'unsupported') void loadNoMatchSuggestions(side)
  } catch (cause) {
    state.error = apiErrorMessage(
      cause,
      'We could not check that address. Drop a pin or choose state and area instead.',
    )
  } finally {
    state.loading = false
  }
}

function onInputKeydown(side: Side, event: KeyboardEvent) {
  const state = sideState(side)
  if (event.key === 'Escape') {
    state.open = false
    return
  }
  if (!state.open || !state.suggestions.length) return
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    state.activeIndex = (state.activeIndex + 1) % state.suggestions.length
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    state.activeIndex =
      (state.activeIndex - 1 + state.suggestions.length) % state.suggestions.length
  } else if (event.key === 'Enter' && state.activeIndex >= 0) {
    event.preventDefault()
    const suggestion = state.suggestions[state.activeIndex]
    if (suggestion) void selectSuggestion(side, suggestion)
  }
}

function applyLocation(side: Side, response: AddressLocationResponse) {
  const state = sideState(side)
  sessionToken.value = response.session_token
  state.locationToken = response.location_token
  state.resolved = response.resolved_location
  state.requiresConfirmation = response.requires_confirmation
  state.coordinates = {
    latitude: response.display.latitude,
    longitude: response.display.longitude,
  }
  state.displayLabel =
    response.display.formatted_address || summaryLabel(response.resolved_location)
  state.labelSource = response.label_source || response.display.label_source || 'provider'
  state.selectedCandidateId = response.resolved_location.candidates?.[0]?.zone_id ?? ''
  state.error = ''
  state.open = false
  state.suggestions = []
  state.manual = false
  if (response.requires_confirmation) state.showPin = true
}

async function confirmCandidate(side: Side) {
  const state = sideState(side)
  const candidateId =
    state.selectedCandidateId || state.resolved?.candidates?.[0]?.zone_id
  if (!candidateId) return
  state.loading = true
  state.error = ''
  try {
    const response = await api<AddressLocationResponse>('/marketplace/address/confirm', {
      method: 'POST',
      body: JSON.stringify({
        location_token: state.locationToken,
        candidate_id: candidateId,
        side,
      }),
    })
    applyLocation(side, response)
    state.showPin = response.requires_confirmation
  } catch (cause) {
    state.error = apiErrorMessage(cause, 'Could not confirm that area. Choose it again.')
  } finally {
    state.loading = false
  }
}

function togglePin(side: Side) {
  const state = sideState(side)
  state.showPin = !state.showPin
  if (state.showPin && !state.coordinates) {
    state.coordinates = { latitude: 9.082, longitude: 8.6753 }
  }
}

async function reversePin(
  side: Side,
  coordinates: { latitude: number; longitude: number },
) {
  const state = sideState(side)
  const sequence = ++reverseSeq[side]
  state.coordinates = coordinates
  state.locationToken = ''
  state.resolved = null
  state.requiresConfirmation = false
  state.displayLabel = ''
  state.selectedCandidateId = ''
  state.loading = true
  state.error = ''
  try {
    const response = await api<AddressLocationResponse>('/marketplace/address/reverse', {
      method: 'POST',
      body: JSON.stringify({
        latitude: coordinates.latitude,
        longitude: coordinates.longitude,
        provider: providerName.value,
        session_token: sessionToken.value || undefined,
        side,
      }),
    })
    if (sequence !== reverseSeq[side]) return
    applyLocation(side, response)
    state.query = response.display.formatted_address
    state.showPin =
      response.requires_confirmation ||
      response.resolved_location.status === 'ambiguous' ||
      state.showPin
  } catch (cause) {
    if (sequence !== reverseSeq[side]) return
    state.error = apiErrorMessage(
      cause,
      'We could not read that pin. Move it again or choose state and area instead.',
    )
  } finally {
    if (sequence === reverseSeq[side]) state.loading = false
  }
}

async function toggleManual(side: Side) {
  const state = sideState(side)
  state.manual = !state.manual
  if (state.manual) {
    resetSelectedLocation(state)
    state.query = ''
    if (!zones.value.length && !zonesLoading.value) {
      zonesLoading.value = true
      try {
        const response = await api<{ zones: SearchGeoZone[] }>('/public/zones')
        zones.value = response.zones ?? []
      } catch (cause) {
        state.error = apiErrorMessage(cause, 'We could not load the areas. Please try again.')
      } finally {
        zonesLoading.value = false
      }
    }
  } else {
    state.manualValue = blankManual()
  }
}

function newRequestId() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (char) => {
    const random = (Math.random() * 16) | 0
    const value = char === 'x' ? random : (random & 0x3) | 0x8
    return value.toString(16)
  })
}

function currentWeight() {
  const weight = Number(form.weight)
  return Number.isFinite(weight) && weight > 0 && weight <= 500 ? weight : 0
}

function routePreview(): MarketplaceRoutePreview | null {
  if (!bothReady.value) return null
  const originZone = origin.manual ? origin.manualValue.zoneId : zoneIdFor(origin)
  const destinationZone = destination.manual ? destination.manualValue.zoneId : zoneIdFor(destination)
  if (!originZone || !destinationZone) return null
  const originState = origin.manual ? origin.manualValue.state : origin.resolved?.state_name || ''
  const destinationState = destination.manual
    ? destination.manualValue.state
    : destination.resolved?.state_name || ''
  const originLga = origin.manual
    ? origin.manualValue.lgaKey.split('|')[1] || ''
    : origin.resolved?.lga_name || ''
  const destinationLga = destination.manual
    ? destination.manualValue.lgaKey.split('|')[1] || ''
    : destination.resolved?.lga_name || ''
  return {
    service_mode: 'pickup',
    origin_zone_id: originZone,
    destination_zone_id: destinationZone,
    origin_label: origin.manual ? sideManualLabel(origin) : summaryLabel(origin.resolved),
    destination_label: destination.manual
      ? sideManualLabel(destination)
      : summaryLabel(destination.resolved),
    origin_lga: originLga,
    origin_state: originState,
    destination_lga: destinationLga,
    destination_state: destinationState,
  }
}

let weightTimer: ReturnType<typeof setTimeout> | undefined
watch(
  () => [
    origin.locationToken,
    destination.locationToken,
    origin.resolved?.status,
    origin.resolved?.confirmed,
    destination.resolved?.status,
    destination.resolved?.confirmed,
    origin.resolved?.lga_id,
    destination.resolved?.lga_id,
    origin.manual,
    destination.manual,
    origin.manualValue.zoneId,
    destination.manualValue.zoneId,
  ],
  () => {
    const route = routePreview()
    emit('route', route)
    if (route && currentWeight() > 0) emit('weight', currentWeight())
  },
  { immediate: true },
)

watch(
  () => form.weight,
  () => {
    if (!routePreview()) return
    if (weightTimer) clearTimeout(weightTimer)
    weightTimer = setTimeout(() => {
      const weight = currentWeight()
      if (weight > 0) emit('weight', weight)
    }, 400)
  },
)

onMounted(() => {
  void loadMapProvider()
})

onBeforeUnmount(() => {
  for (const side of ['origin', 'destination'] as Side[]) {
    if (timers[side]) clearTimeout(timers[side])
    controllers[side]?.abort()
  }
  if (weightTimer) clearTimeout(weightTimer)
})

function validatePackage() {
  packageError.value = ''
  const weight = Number(form.weight)
  if (!Number.isFinite(weight) || weight <= 0 || weight > 500) {
    packageError.value = 'Enter a package weight between 0.1 kg and 500 kg.'
    return false
  }
  const dims = [form.length, form.width, form.height].map((value) => Number(value))
  const hasDimensions = dims.every((value) => Number.isFinite(value) && value > 0)
  if (dims.some((value) => Number.isFinite(value) && value > 0) && !hasDimensions) {
    packageError.value = 'Enter length, width and height together.'
    return false
  }
  return true
}

function submitSearch() {
  error.value = ''
  if (!originReady.value) {
    error.value = 'Choose a pickup address, drop a pin, or choose state and area.'
    return
  }
  if (!destinationReady.value) {
    error.value = 'Choose a delivery address, drop a pin, or choose state and area.'
    return
  }
  if (!validatePackage()) return
  const dims = [form.length, form.width, form.height].map((value) => Number(value))
  const hasDimensions = dims.every((value) => Number.isFinite(value) && value > 0)
  const requestId = newRequestId()
  const bothAddress = !origin.manual && !destination.manual
  const originLabel = origin.manual ? sideManualLabel(origin) : summaryLabel(origin.resolved)
  const destinationLabel = destination.manual
    ? sideManualLabel(destination)
    : summaryLabel(destination.resolved)
  const base: MarketplaceSearchPayload = {
    weight_kg: Number(form.weight),
    length_cm: hasDimensions ? dims[0] : undefined,
    width_cm: hasDimensions ? dims[1] : undefined,
    height_cm: hasDimensions ? dims[2] : undefined,
    category: form.category,
    sort: 'cheapest',
    request_id: requestId,
    origin_label: originLabel,
    destination_label: destinationLabel,
    origin_lga: origin.manual
      ? origin.manualValue.lgaKey.split('|')[1]
      : origin.resolved?.lga_name,
    origin_state: origin.manual ? origin.manualValue.state : origin.resolved?.state_name,
    destination_lga: destination.manual
      ? destination.manualValue.lgaKey.split('|')[1]
      : destination.resolved?.lga_name,
    destination_state: destination.manual
      ? destination.manualValue.state
      : destination.resolved?.state_name,
    origin_address: origin.manual ? origin.manualValue.address : origin.displayLabel,
    destination_address: destination.manual
      ? destination.manualValue.address
      : destination.displayLabel,
    origin_latitude: origin.manual
      ? origin.manualValue.latitude ?? undefined
      : origin.coordinates?.latitude,
    origin_longitude: origin.manual
      ? origin.manualValue.longitude ?? undefined
      : origin.coordinates?.longitude,
    destination_latitude: destination.manual
      ? destination.manualValue.latitude ?? undefined
      : destination.coordinates?.latitude,
    destination_longitude: destination.manual
      ? destination.manualValue.longitude ?? undefined
      : destination.coordinates?.longitude,
  }
  if (bothAddress) {
    emit('search', {
      ...base,
      origin_location_token: origin.locationToken,
      destination_location_token: destination.locationToken,
    })
    return
  }
  // Manual fallback path uses resolved zone IDs for both sides.
  emit('search', {
    ...base,
    origin_zone_id: zoneIdFor(origin),
    destination_zone_id: zoneIdFor(destination),
  })
}

function sideLabel(side: Side) {
  return side === 'origin' ? 'Pickup address' : 'Delivery address'
}
function sidePlaceholder(side: Side) {
  return side === 'origin'
    ? 'Search a pickup street, area or landmark'
    : 'Search a delivery street, area or landmark'
}
</script>

<template>
  <div id="rate-search" class="site-panel w-full max-w-[540px] scroll-mt-24 rounded-[18px] border p-5 sm:p-7">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-[19px] font-semibold tracking-[-0.01em]">{{ heading || 'Check the price' }}</h2>
        <p class="mt-1 text-[13.5px] text-ink-900/65">Enter pickup and delivery addresses. We find every company that covers the lane.</p>
      </div>
      <IconTile tone="neutral" size="lg" rounded="xl">
        <MapPin :size="20" />
      </IconTile>
    </div>

    <form class="mt-5 space-y-3.5" @submit.prevent="submitSearch">
      <div
        v-for="side in (['origin', 'destination'] as Side[])"
        :key="side"
        class="rounded-xl border border-ink-900/10 bg-canvas/50 p-3"
      >
        <div class="flex items-center justify-between gap-2">
          <label :for="`address-${side}`" :class="labelClass">{{ sideLabel(side) }}</label>
          <button
            type="button"
            class="inline-flex min-h-8 items-center text-[10.5px] font-semibold text-brand-700 hover:underline dark:text-brand-200"
            @click="toggleManual(side)"
          >
            {{ sideState(side).manual ? 'Use address search' : 'Choose state and area instead' }}
          </button>
        </div>

        <template v-if="!sideState(side).manual">
          <div class="relative">
            <MapPin :size="15" class="pointer-events-none absolute top-3.5 left-3 text-ink-900/45" />
            <input
              :id="`address-${side}`"
              :value="sideState(side).query"
              type="search"
              autocomplete="off"
              role="combobox"
              :aria-expanded="sideState(side).open"
              aria-autocomplete="list"
              :aria-controls="`address-suggestions-${side}`"
              :placeholder="sidePlaceholder(side)"
              :class="[fieldClass, 'pl-9 pr-10']"
              @input="onQueryInput(side, $event)"
              @keydown="onInputKeydown(side, $event)"
              @focus="sideState(side).open = Boolean(sideState(side).suggestions.length)"
            />
            <BolLoader
              v-if="sideState(side).searching || sideState(side).loading"
              :size="15"
              class="absolute top-3.5 right-3 text-ink-900/45"
            />
            <Check
              v-else-if="isEligible(sideState(side).resolved) && !sideState(side).requiresConfirmation"
              :size="15"
              class="absolute top-3.5 right-3 text-success-600"
            />
          </div>
          <p class="mt-1.5 text-[9.5px] leading-4 text-ink-900/45">{{ attribution }}</p>

          <ul
            v-if="sideState(side).open && sideState(side).suggestions.length"
            :id="`address-suggestions-${side}`"
            class="mt-1.5 max-h-56 w-full overflow-y-auto rounded-xl border border-ink-900/10 bg-surface p-1.5 shadow-xl"
            role="listbox"
          >
            <li v-for="(suggestion, index) in sideState(side).suggestions" :key="suggestion.suggestion_id">
              <button
                type="button"
                role="option"
                :aria-selected="sideState(side).activeIndex === index"
                class="flex w-full items-start gap-2 rounded-lg px-2.5 py-2.5 text-left text-[12px] leading-relaxed text-ink-900/80 hover:bg-canvas"
                :class="sideState(side).activeIndex === index ? 'bg-canvas' : ''"
                @click="selectSuggestion(side, suggestion)"
              >
                <MapPin :size="14" class="mt-0.5 shrink-0 text-accent-600" />
                <span>
                  <span class="block font-semibold">{{ suggestion.primary_text }}</span>
                  <span v-if="suggestion.secondary_text" class="block text-[10.5px] text-ink-900/50">{{ suggestion.secondary_text }}</span>
                </span>
              </button>
            </li>
          </ul>

          <p v-if="sideState(side).error" role="status" class="mt-1.5 text-[10.5px] leading-relaxed text-red-600">
            {{ sideState(side).error }}
          </p>

          <template v-if="sideState(side).resolved">
            <div
              v-if="isEligible(sideState(side).resolved) && !sideState(side).requiresConfirmation"
              role="status"
              class="mt-2 flex items-start gap-2 rounded-xl border border-success-200 bg-success-50 px-3 py-2.5 text-[11.5px] text-success-800"
            >
              <Check :size="15" class="mt-0.5 shrink-0" />
              <div>
                <p class="font-semibold">{{ summaryLabel(sideState(side).resolved) }}</p>
                <p class="mt-0.5 text-[10px] text-success-700">Location confirmed</p>
              </div>
            </div>

            <div
              v-else-if="sideState(side).resolved?.status === 'ambiguous'"
              role="status"
              class="mt-2 rounded-xl border border-amber-200 bg-amber-50 px-3 py-3 text-[11.5px] text-amber-900"
            >
              <p class="font-semibold">We read this as {{ selectedCandidateLabel(side) }}. Is that right?</p>
              <div v-if="(sideState(side).resolved?.candidates?.length ?? 0) > 1" class="mt-2 flex flex-wrap gap-1.5">
                <button
                  v-for="candidate in sideState(side).resolved?.candidates"
                  :key="candidate.zone_id"
                  type="button"
                  class="rounded-full border px-2.5 py-1 text-[10.5px] font-semibold"
                  :class="sideState(side).selectedCandidateId === candidate.zone_id
                    ? 'border-accent-500 bg-accent-500 text-ink-950'
                    : 'border-amber-300 bg-white/70 text-amber-900'"
                  @click="sideState(side).selectedCandidateId = candidate.zone_id"
                >
                  {{ candidate.label }}
                </button>
              </div>
              <p class="mt-1.5 text-[10px] leading-relaxed text-amber-800">Move the pin if this is wrong. The pin decides the area.</p>
              <button
                type="button"
                class="mt-2 inline-flex min-h-9 items-center rounded-full bg-ink-900 px-3.5 py-2 text-[11.5px] font-semibold text-white dark:text-ink-950"
                :disabled="sideState(side).loading"
                @click="confirmCandidate(side)"
              >
                Yes, that’s right
              </button>
            </div>

            <div
              v-else-if="sideState(side).resolved?.status === 'unsupported'"
              role="status"
              class="mt-2 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2.5 text-[11.5px] text-amber-900"
            >
              <p class="font-semibold">No companies cover this area yet.</p>
              <p class="mt-0.5 text-[10.5px] leading-relaxed text-amber-800">
                Move the pin, try another address, or choose state and area instead.
              </p>
              <ul v-if="sideState(side).suggestionsNoMatch.length" class="mt-2 space-y-1">
                <li v-for="item in sideState(side).suggestionsNoMatch" :key="item.id" class="text-[10.5px] font-semibold">
                  {{ item.name }} covers other areas
                </li>
              </ul>
            </div>

            <div
              v-else-if="sideState(side).resolved?.status === 'unresolved'"
              role="status"
              class="mt-2 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2.5 text-[11.5px] text-amber-900"
            >
              <p class="font-semibold">We couldn’t place that address.</p>
              <p class="mt-0.5 text-[10.5px] leading-relaxed text-amber-800">
                Try another address or drop a pin on the map.
              </p>
            </div>
          </template>

          <div v-if="sideState(side).showPin && sideState(side).coordinates" class="mt-2">
            <MapPinAdjuster
              v-if="mapStyleUrl"
              :latitude="sideState(side).coordinates!.latitude"
              :longitude="sideState(side).coordinates!.longitude"
              :style-url="mapStyleUrl"
              height="150px"
              @change="reversePin(side, $event)"
            />
            <p v-else class="rounded-xl border border-ink-900/10 bg-canvas px-3 py-2 text-[10.5px] leading-relaxed text-ink-900/55">
              The map is unavailable. Use “Choose state and area instead”.
            </p>
            <p v-if="sideState(side).labelSource === 'coordinates'" class="mt-1.5 text-[9.5px] leading-4 text-ink-900/50">
              Showing the pin coordinates and the area we found.
            </p>
            <p v-else class="mt-1.5 text-[9.5px] leading-4 text-ink-900/50">
              Drag the pin or tap the map to move it. The pin point decides the area.
            </p>
          </div>

          <div class="mt-2 flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="inline-flex min-h-9 items-center gap-1 rounded-full border border-ink-900/15 px-3 py-1.5 text-[10.5px] font-semibold text-ink-900/70"
              @click="togglePin(side)"
            >
              {{ sideState(side).showPin ? 'Hide map' : 'Can’t find your address? Drop a pin' }}
            </button>
          </div>
        </template>

        <template v-else>
          <SearchLocationPicker
            v-model="sideState(side).manualValue"
            :label="sideLabel(side)"
            :zones="zones"
            :loading="zonesLoading"
            :show-pin="false"
          />
          <p v-if="sideManualLabel(sideState(side))" class="mt-2 text-[11.5px] font-semibold text-success-800">
            {{ sideManualLabel(sideState(side)) }}
          </p>
        </template>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <label>
          <span :class="labelClass">How heavy is it?</span>
          <span class="relative block">
            <input
              v-model.number="form.weight"
              :class="fieldClass"
              type="number"
              name="weight"
              min="0.1"
              max="500"
              step="0.1"
              inputmode="decimal"
              required
            />
            <span class="pointer-events-none absolute top-1/2 right-3.5 -translate-y-1/2 text-[11px] text-ink-900/40">kg</span>
          </span>
        </label>
        <label>
          <span :class="labelClass">What’s inside?</span>
          <select v-model="form.category" :class="fieldClass" name="category">
            <option v-for="category in categories" :key="category.value" :value="category.value">
              {{ category.label }}
            </option>
          </select>
        </label>
      </div>

      <details class="group">
        <summary class="cursor-pointer list-none text-[11.5px] font-semibold text-ink-900/55 marker:hidden [&::-webkit-details-marker]:hidden">
          Add its size <span class="font-normal text-ink-900/35">(optional)</span>
        </summary>
        <div class="mt-3 grid grid-cols-3 gap-2">
          <label v-for="dimension in dimensions" :key="dimension.key">
            <span :class="labelClass">{{ dimension.label }} (cm)</span>
            <input
              v-model.number="form[dimension.key]"
              :class="fieldClass"
              type="number"
              min="1"
              max="300"
              step="1"
              :name="dimension.key"
            />
          </label>
        </div>
      </details>

      <p
        v-if="packageError || error"
        role="alert"
        class="rounded-xl border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] font-medium text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200"
      >
        {{ packageError || error }}
      </p>

      <button
        type="submit"
        :disabled="loading || !bothReady"
        class="flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-3.5 text-[15px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 disabled:cursor-not-allowed disabled:opacity-55"
      >
        <BolLoader v-if="loading" :size="16" />
        <Search v-else :size="16" />
        {{ loading ? 'Checking companies…' : 'Show me prices' }}
        <ArrowRight :size="15" />
      </button>
    </form>

    <p class="mt-3 text-[10.5px] leading-relaxed text-ink-900/45">
      We use your addresses to find pickup and drop-off areas. For guest searches, we keep location
      details for 90 days, then delete them or make them approximate.
      <NuxtLink to="/privacy" class="font-semibold text-brand-700 hover:underline">Privacy Policy</NuxtLink>
    </p>
  </div>
</template>
