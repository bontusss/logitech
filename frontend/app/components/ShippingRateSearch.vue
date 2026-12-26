<script setup lang="ts">
import { ArrowRight, Search } from 'lucide-vue-next'
import type { MarketplaceRoutePreview, MarketplaceSearchPayload } from '~/types/marketplace'
import type { CustomerSavedAddress } from '~/types/customer'
import type { SearchGeoZone, SearchLocationValue } from '~/components/SearchLocationPicker.vue'
import { ITEM_CATEGORIES } from '~/utils/itemCategories'

const props = withDefaults(
  defineProps<{
    loading?: boolean
    savedAddresses?: CustomerSavedAddress[]
    prefill?: MarketplaceSearchPayload | null
    heading?: string
  }>(),
  { loading: false, savedAddresses: () => [], prefill: null, heading: '' },
)

const emit = defineEmits<{
  search: [payload: MarketplaceSearchPayload]
  route: [payload: MarketplaceRoutePreview | null]
  weight: [weight: number]
}>()

const { api } = useApi()
const manualOnly = ref(false)
const manualLoaded = ref(false)
const addressProvider = ref('geoapify')
const addressAttribution = ref('Powered by Geoapify · Data © OpenStreetMap contributors')
const zones = ref<SearchGeoZone[]>([])
const zonesLoading = ref(false)
const error = ref('')

function blankLocation(): SearchLocationValue {
  return { state: '', lgaKey: '', zoneId: '', area: '', address: '', latitude: null, longitude: null }
}

const form = reactive({
  origin: blankLocation(),
  destination: blankLocation(),
  weight: 2,
  length: 20,
  width: 15,
  height: 10,
  category: 'other',
})

const categories = ITEM_CATEGORIES.map((category) => ({ value: category.value, label: category.label }))
const dimensions = [
  { key: 'length', label: 'Length' },
  { key: 'width', label: 'Width' },
  { key: 'height', label: 'Height' },
] as const
const fieldClass =
  'w-full rounded-xl border border-ink-900/12 bg-canvas px-3.5 py-3 text-[13px] font-medium text-ink-900 transition placeholder:text-ink-900/35 hover:border-ink-900/25 focus:border-accent-500 focus:bg-surface'
const labelClass = 'mb-1.5 block text-[11px] font-semibold text-ink-900/55'

const manualReady = computed(
  () => Boolean(form.origin.zoneId && form.destination.zoneId) && manualLoaded.value,
)

function currentWeight() {
  const weight = Number(form.weight)
  return Number.isFinite(weight) && weight > 0 && weight <= 500 ? weight : 0
}

function routePreview(): MarketplaceRoutePreview | null {
  if (!manualReady.value) return null
  const originZone = zones.value.find((zone) => zone.id === form.origin.zoneId)
  const destZone = zones.value.find((zone) => zone.id === form.destination.zoneId)
  return {
    service_mode: 'pickup',
    origin_zone_id: form.origin.zoneId,
    destination_zone_id: form.destination.zoneId,
    origin_label: [form.origin.lgaKey.split('|')[1], form.origin.state].filter(Boolean).join(', '),
    destination_label: [form.destination.lgaKey.split('|')[1], form.destination.state]
      .filter(Boolean)
      .join(', '),
    origin_lga: originZone?.lga || form.origin.lgaKey.split('|')[1] || '',
    origin_state: form.origin.state,
    destination_lga: destZone?.lga || form.destination.lgaKey.split('|')[1] || '',
    destination_state: form.destination.state,
  }
}

async function loadZones() {
  if (zones.value.length || zonesLoading.value) return
  zonesLoading.value = true
  try {
    const response = await api<{ zones: SearchGeoZone[] }>('/public/zones')
    zones.value = response.zones ?? []
    manualLoaded.value = true
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'We couldn’t load the areas. Please try again.')
  } finally {
    zonesLoading.value = false
  }
}

async function useManual() {
  manualOnly.value = true
  await loadZones()
}

watch(
  () => [manualOnly.value, form.origin.zoneId, form.destination.zoneId, form.weight],
  () => {
    if (manualOnly.value) {
      const route = routePreview()
      emit('route', route)
      if (route && currentWeight() > 0) emit('weight', currentWeight())
    }
  },
)

function validatePackage() {
  error.value = ''
  const weight = Number(form.weight)
  if (!Number.isFinite(weight) || weight <= 0 || weight > 500) {
    error.value = 'Enter a package weight between 0.1 kg and 500 kg.'
    return false
  }
  const dims = [form.length, form.width, form.height].map((value) => Number(value))
  const hasDimensions = dims.every((value) => Number.isFinite(value) && value > 0)
  if (dims.some((value) => Number.isFinite(value) && value > 0) && !hasDimensions) {
    error.value = 'Enter length, width and height together.'
    return false
  }
  return true
}

function submitManual() {
  if (!form.origin.zoneId || !form.destination.zoneId) {
    error.value = 'Choose a pickup area and a delivery area.'
    return
  }
  if (!validatePackage()) return
  const dims = [form.length, form.width, form.height].map((value) => Number(value))
  const hasDimensions = dims.every((value) => Number.isFinite(value) && value > 0)
  emit('search', {
    origin_zone_id: form.origin.zoneId,
    destination_zone_id: form.destination.zoneId,
    origin_area: form.origin.area.trim() || undefined,
    destination_area: form.destination.area.trim() || undefined,
    origin_label: [form.origin.lgaKey.split('|')[1], form.origin.state].filter(Boolean).join(', '),
    destination_label: [form.destination.lgaKey.split('|')[1], form.destination.state]
      .filter(Boolean)
      .join(', '),
    origin_lga: form.origin.lgaKey.split('|')[1],
    origin_state: form.origin.state,
    destination_lga: form.destination.lgaKey.split('|')[1],
    destination_state: form.destination.state,
    weight_kg: Number(form.weight),
    length_cm: hasDimensions ? dims[0] : undefined,
    width_cm: hasDimensions ? dims[1] : undefined,
    height_cm: hasDimensions ? dims[2] : undefined,
    category: form.category,
    sort: 'cheapest',
  })
}

onMounted(async () => {
  try {
    const config = await api<{
      address_search?: { provider?: string; attribution?: string; address_input?: string }
    }>('/public/config')
    const address = config.address_search
    if (address?.provider) addressProvider.value = address.provider
    if (address?.attribution) addressAttribution.value = address.attribution
    // Emergency kill switch: manual picker becomes the primary input.
    if (address?.address_input === 'manual') {
      manualOnly.value = true
      await loadZones()
    }
  } catch {
    // Keep address search working if the public config call fails.
  }
  void props.prefill
})
</script>

<template>
  <AddressFirstSearch
    v-if="!manualOnly"
    :loading="loading"
    :heading="heading"
    :provider="addressProvider"
    :attribution="addressAttribution"
    @search="emit('search', $event)"
    @route="emit('route', $event)"
    @weight="emit('weight', $event)"
  />
  <div v-else id="rate-search" class="site-panel w-full max-w-[540px] scroll-mt-24 rounded-[18px] border p-5 sm:p-7">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-[19px] font-semibold tracking-[-0.01em]">{{ heading || 'Check the price' }}</h2>
        <p class="mt-1 text-[13.5px] text-ink-900/65">Choose the pickup and delivery areas.</p>
      </div>
    </div>
    <form class="mt-5 space-y-3.5" @submit.prevent="submitManual">
      <SearchLocationPicker v-model="form.origin" label="Pickup" :zones="zones" :loading="zonesLoading" :show-pin="false" />
      <SearchLocationPicker v-model="form.destination" label="Delivery" :zones="zones" :loading="zonesLoading" :show-pin="false" />
      <div class="grid grid-cols-2 gap-3">
        <label>
          <span :class="labelClass">How heavy is it?</span>
          <span class="relative block">
            <input v-model.number="form.weight" :class="fieldClass" type="number" name="weight" min="0.1" max="500" step="0.1" inputmode="decimal" required />
            <span class="pointer-events-none absolute top-1/2 right-3.5 -translate-y-1/2 text-[11px] text-ink-900/40">kg</span>
          </span>
        </label>
        <label>
          <span :class="labelClass">What’s inside?</span>
          <select v-model="form.category" :class="fieldClass" name="category">
            <option v-for="category in categories" :key="category.value" :value="category.value">{{ category.label }}</option>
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
            <input v-model.number="form[dimension.key]" :class="fieldClass" type="number" min="1" max="300" step="1" :name="dimension.key" />
          </label>
        </div>
      </details>
      <p v-if="error" role="alert" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] font-medium text-red-700">
        {{ error }}
      </p>
      <button
        type="submit"
        :disabled="loading || zonesLoading || !manualReady"
        class="flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-3.5 text-[15px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 disabled:cursor-not-allowed disabled:opacity-55"
      >
        <BolLoader v-if="loading" :size="16" />
        <Search v-else :size="16" />
        {{ loading ? 'Checking companies…' : 'Show me prices' }}
        <ArrowRight :size="15" />
      </button>
    </form>
    <p class="mt-3 text-[10.5px] leading-relaxed text-ink-900/45">
      Manual area picker is active. The address search resumes when the kill switch is cleared.
    </p>
  </div>
</template>
