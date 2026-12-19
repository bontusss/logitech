<script setup lang="ts">
import {
  ArrowLeftRight,
  ArrowRight,
  Check,
  ChevronDown,
  ChevronUp,
  CircleAlert,
  Copy,
  Download,
  Grid3x3,
  List,
  Loader2,
  MapPin,
  Plus,
  Route,
  Save,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Zones & Routes' })

interface GeoZone {
  id: string
  state: string
  lga: string
  name: string
  parent_id?: string | null
}

interface RouteBranch {
  id: string
  name: string
  address: string
  city: string
  state: string
}

interface ServiceZone {
  id: string
  name: string
  geo_zone_id: string
  state: string
  lga: string
  geo_name: string
  parent_zone_id: string | null
}

interface ZoneRoute {
  id: string
  from_zone_id: string
  from_zone_name: string
  from_state: string
  from_lga: string
  to_zone_id: string
  to_zone_name: string
  to_state: string
  to_lga: string
  price_minor: number
  included_weight_kg: number
  additional_weight_fee_minor: number
  pickup_available: boolean
  dropoff_available: boolean
  estimated_pickup_hours: number | null
  estimated_delivery_hours: number | null
  dropoff_branch_id: string | null
  dropoff_branch_name: string | null
  dropoff_branch_address: string | null
  max_weight_kg: number | null
  max_length_cm: number | null
  max_width_cm: number | null
  max_height_cm: number | null
  restricted_items: string[]
  capacity_per_day: number
  pickup_fee_minor: number
  hub_dropoff_discount_minor: number
  size_tiers: SizeTier[]
  volumetric_weight_enabled: boolean
  distance_km: number | null
  pickup_window_unit: WindowUnit
  delivery_window_unit: WindowUnit
  cod_fee_type: 'flat' | 'percent'
  cod_fee_minor: number
  cod_fee_percent: number
  return_fee_minor: number
  effective_from: string | null
  service_options: RouteServiceOption[]
  status: 'active' | 'inactive'
}

type WindowUnit = 'hours' | 'days' | 'business_days'

interface SizeTier {
  label: string
  extra_charge_minor: number
  max_length_cm?: number | null
  max_width_cm?: number | null
  max_height_cm?: number | null
}

interface SizeTierForm {
  label: string
  enabled: boolean
  extraCharge: string
  maxLength: string
  maxWidth: string
  maxHeight: string
}

interface RouteServiceOption {
  id: string
  speed: 'instant' | 'same_day' | 'standard'
  price_minor: number
  surcharge_type?: 'flat' | 'percent'
  surcharge_value?: number
  delivery_hours: number | null
  cutoff_time: string | null
  status: 'active' | 'inactive'
}

function blankTiers(): SizeTierForm[] {
  return ['Small', 'Medium', 'Large'].map((label) => ({
    label,
    enabled: false,
    extraCharge: '',
    maxLength: '',
    maxWidth: '',
    maxHeight: '',
  }))
}

const { api } = useApi()
const { can, confirm } = useWorkspace()

const loading = ref(true)
const savingZone = ref(false)
const savingRoute = ref(false)
const importing = ref(false)
const importInput = ref<HTMLInputElement | null>(null)
const zonesExpanded = ref(false)
const ZONE_PREVIEW_COUNT = 5
const error = ref('')
const notice = ref('')
const states = ref<string[]>([])
const lgas = ref<string[]>([])
const geoZones = ref<GeoZone[]>([])
const zones = ref<ServiceZone[]>([])
const routes = ref<ZoneRoute[]>([])
const branches = ref<RouteBranch[]>([])
const viewMode = ref<'list' | 'matrix'>('list')
const summaryOpen = ref(false)
const pendingRouteBody = ref<Record<string, unknown> | null>(null)
const pendingRouteSummary = ref<Record<string, string>>({})
const bulkOpen = ref(false)
const bulkSaving = ref(false)
const bulkForm = reactive({ originId: '', price: '', pickupAvailable: true, dropoffAvailable: true })
const bulkSelected = ref<string[]>([])

const zoneForm = reactive({ state: '', lga: '', geoZoneId: '', areaName: '' })
const routeForm = reactive({
  id: '',
  from: '',
  to: '',
  basePrice: '',
  includedWeight: '5',
  additionalFee: '',
  pickupAvailable: true,
  dropoffAvailable: true,
  pickupFee: '',
  dropoffDiscount: '',
  pickupHours: '' as string | number,
  deliveryHours: '' as string | number,
  pickupUnit: 'hours' as WindowUnit,
  deliveryUnit: 'hours' as WindowUnit,
  branchId: '',
  status: 'active' as 'active' | 'inactive',
  sameDayEnabled: false,
  sameDaySurchargeType: 'flat' as 'flat' | 'percent',
  sameDaySurcharge: '',
  sameDayHours: '' as string | number,
  sameDayCutoff: '',
  instantEnabled: false,
  instantSurchargeType: 'flat' as 'flat' | 'percent',
  instantSurcharge: '',
  instantHours: '' as string | number,
  instantCutoff: '',
  standardCutoff: '',
  maxWeight: '' as string | number,
  capacity: '' as string | number,
  restricted: '',
  sizeTiers: blankTiers(),
  volumetricWeight: false,
  distanceKm: '' as string | number,
  codFeeType: 'flat' as 'flat' | 'percent',
  codFee: '',
  returnFee: '',
  effectiveFrom: '',
})

interface PartnerOption {
  id: string
  name: string
  partner_type: string
  status: 'active' | 'inactive'
  handover_address: string
  handover_hours: string
}

interface RouteLegForm {
  operator_type: 'self' | 'partner'
  partner_id: string
  to_state: string
  to_geo_zone_id: string
  to_label: string
  agreed_cost: string
  duration_hours: string
  buffer_hours: string
  tracking_mode: 'reference_only' | 'provider_reported'
  pickup_address: string
  pickup_hours: string
}

interface RouteLegsMeta {
  originGeo: string
  destGeo: string
  originLabel: string
  destLabel: string
  margins: Array<{ speed: string; sell_price_minor: number; total_leg_cost_minor: number; margin_minor: number; negative: boolean }>
  warnings: string[]
  total_leg_cost_minor: number
  delivery_window_hours: number
}

const partners = ref<PartnerOption[]>([])
const partnersAvailable = ref(true)
const legsEnabled = ref(false)
const hadLegs = ref(false)
const routeLegs = ref<RouteLegForm[]>([])
const legsMeta = ref<RouteLegsMeta | null>(null)
const pendingLegsBody = ref<Record<string, unknown> | null>(null)
const legZonesByState = ref<Record<string, GeoZone[]>>({})
const activePartners = computed(() => partners.value.filter((partner) => partner.status === 'active'))

function blankLeg(overrides: Partial<RouteLegForm> = {}): RouteLegForm {
  return {
    operator_type: 'partner',
    partner_id: '',
    to_state: '',
    to_geo_zone_id: '',
    to_label: '',
    agreed_cost: '',
    duration_hours: '',
    buffer_hours: '',
    tracking_mode: 'provider_reported',
    pickup_address: '',
    pickup_hours: '',
    ...overrides,
  }
}

function originZoneForForm() {
  return zones.value.find((zone) => zone.id === routeForm.from)
}

function destinationZoneForForm() {
  return zones.value.find((zone) => zone.id === routeForm.to)
}

function originGeoId() {
  return originZoneForForm()?.geo_zone_id ?? ''
}

function destGeoId() {
  return destinationZoneForForm()?.geo_zone_id ?? ''
}

function destLabelForForm() {
  const zone = destinationZoneForForm()
  return zone ? `${zone.lga}, ${zone.state}` : 'Route destination'
}

function legStartLabel(index: number) {
  if (index === 0) {
    const origin = originZoneForForm()
    return origin ? `${origin.lga}, ${origin.state}` : 'Route origin'
  }
  return routeLegs.value[index - 1]?.to_label || 'Previous leg end'
}

function legIsLast(index: number) {
  return index === routeLegs.value.length - 1
}

async function fetchPartners() {
  if (!can('partners.view')) {
    partnersAvailable.value = false
    return
  }
  try {
    const response = await api<{ partners: PartnerOption[] }>('/companies/me/partners')
    partners.value = response.partners ?? []
    partnersAvailable.value = true
  } catch (err) {
    const message = apiErrorMessage(err, '')
    if (/not enabled|permission/i.test(message)) partnersAvailable.value = false
  }
}

async function ensureLegZones(state: string) {
  if (!state || legZonesByState.value[state]) return
  try {
    const list = await geoZonesForState(state)
    legZonesByState.value = { ...legZonesByState.value, [state]: list.filter((zone) => !zone.parent_id) }
  } catch {
    // Leave the list empty; the provider can pick another state.
  }
}

function onLegStateSelect(index: number, event: Event) {
  const leg = routeLegs.value[index]
  if (!leg) return
  leg.to_state = (event.target as HTMLSelectElement).value
  leg.to_geo_zone_id = ''
  leg.to_label = ''
  void ensureLegZones(leg.to_state)
}

function onLegZoneChange(index: number) {
  const leg = routeLegs.value[index]
  if (!leg) return
  const zone = (legZonesByState.value[leg.to_state] ?? []).find((item) => item.id === leg.to_geo_zone_id)
  leg.to_label = zone ? `${zone.lga}, ${zone.state}` : ''
}

function syncLastLegDestination() {
  const dest = destinationZoneForForm()
  const last = routeLegs.value[routeLegs.value.length - 1]
  if (last && dest) {
    last.to_geo_zone_id = dest.geo_zone_id
    last.to_label = `${dest.lga}, ${dest.state}`
  }
}

function resetLegs() {
  legsEnabled.value = false
  hadLegs.value = false
  routeLegs.value = []
  legsMeta.value = null
  pendingLegsBody.value = null
}

function enableLegs() {
  const dest = destinationZoneForForm()
  routeLegs.value = [
    blankLeg({ operator_type: 'self', to_state: dest?.state ?? '', to_geo_zone_id: dest?.geo_zone_id ?? '', to_label: destLabelForForm() }),
    blankLeg({ operator_type: 'partner', to_state: dest?.state ?? '', to_geo_zone_id: dest?.geo_zone_id ?? '', to_label: destLabelForForm() }),
  ]
  if (dest?.state) void ensureLegZones(dest.state)
  legsEnabled.value = true
  legsMeta.value = null
}

function toggleLegs(event: Event) {
  const checked = (event.target as HTMLInputElement).checked
  if (checked) enableLegs()
  else {
    legsEnabled.value = false
    pendingLegsBody.value = null
  }
}

function addLeg() {
  const insertAt = Math.max(routeLegs.value.length - 1, 0)
  const next = blankLeg({ operator_type: 'partner' })
  routeLegs.value = [...routeLegs.value.slice(0, insertAt), next, ...routeLegs.value.slice(insertAt)]
  syncLastLegDestination()
}

function removeLeg(index: number) {
  if (routeLegs.value.length <= 2) return
  routeLegs.value = routeLegs.value.filter((_, i) => i !== index)
  syncLastLegDestination()
}

const legsTotalCostMinor = computed(() =>
  routeLegs.value.reduce((sum, leg) => sum + (nairaToMinor(leg.agreed_cost) ?? 0), 0),
)
const legsWindowHours = computed(() =>
  routeLegs.value.reduce((sum, leg) => {
    const duration = Math.max(Number(leg.duration_hours) || 0, 0)
    const buffer = Math.max(Number(leg.buffer_hours) || 0, 0)
    return sum + duration + buffer
  }, 0),
)
const legsBaseMarginMinor = computed(() => basePriceMinor.value - legsTotalCostMinor.value)

async function loadRouteLegs(routeId: string) {
  resetLegs()
  if (!routeId || !partnersAvailable.value) return
  try {
    const payload = await api<{
      route: { from_geo_zone_id: string; to_geo_zone_id: string; from_label: string; to_label: string }
      is_multi_leg: boolean
      legs: Array<{
        sequence: number
        operator_type: 'self' | 'partner'
        partner_id: string | null
        to_geo_zone_id: string | null
        to_label: string
        agreed_cost_minor: number
        estimated_duration_hours: number
        handover_buffer_hours: number
        tracking_mode: 'reference_only' | 'provider_reported'
        pickup_address: string
        pickup_hours: string
      }>
      margins: RouteLegsMeta['margins']
      warnings: string[]
      total_leg_cost_minor: number
      delivery_window_hours: number
    }>(`/companies/me/zone-routes/${routeId}/legs`)
    legsMeta.value = {
      originGeo: payload.route.from_geo_zone_id ?? '',
      destGeo: payload.route.to_geo_zone_id ?? '',
      originLabel: payload.route.from_label ?? '',
      destLabel: payload.route.to_label ?? '',
      margins: payload.margins ?? [],
      warnings: payload.warnings ?? [],
      total_leg_cost_minor: payload.total_leg_cost_minor ?? 0,
      delivery_window_hours: payload.delivery_window_hours ?? 0,
    }
    if (payload.is_multi_leg && (payload.legs ?? []).length) {
      hadLegs.value = true
      legsEnabled.value = true
      routeLegs.value = payload.legs.map((leg) => {
        const state = leg.to_label.includes(', ') ? (leg.to_label.split(', ').pop() ?? '') : ''
        if (state) void ensureLegZones(state)
        return blankLeg({
          operator_type: leg.operator_type,
          partner_id: leg.partner_id ?? '',
          to_state: state,
          to_geo_zone_id: leg.to_geo_zone_id ?? '',
          to_label: leg.to_label ?? '',
          agreed_cost: minorToNaira(leg.agreed_cost_minor ?? 0),
          duration_hours: leg.estimated_duration_hours ? String(leg.estimated_duration_hours) : '',
          buffer_hours: leg.handover_buffer_hours ? String(leg.handover_buffer_hours) : '',
          tracking_mode: leg.tracking_mode ?? 'provider_reported',
          pickup_address: leg.pickup_address ?? '',
          pickup_hours: leg.pickup_hours ?? '',
        })
      })
    } else if (payload.is_multi_leg) {
      // Route marked multi-leg but empty: keep the toggle on with two blank legs.
      legsEnabled.value = true
      hadLegs.value = true
      routeLegs.value = [
        blankLeg({ operator_type: 'self', to_geo_zone_id: destGeoId(), to_label: destLabelForForm() }),
        blankLeg({ operator_type: 'partner', to_geo_zone_id: destGeoId(), to_label: destLabelForForm() }),
      ]
    }
  } catch {
    // Feature disabled or no legs: the route stays a normal single-leg route.
  }
}

function buildLegsPayload() {
  if (!legsEnabled.value) return { legs: [] as Record<string, unknown>[] }
  const legs = routeLegs.value
  if (legs.length < 2) throw new Error('A multi-leg route needs at least two legs.')
  const dest = destGeoId()
  if (!dest) throw new Error('Choose the route origin and destination zones before adding legs.')
  const payload = legs.map((leg, index) => {
    const last = index === legs.length - 1
    const toGeo = last ? dest : leg.to_geo_zone_id
    if (!toGeo) throw new Error(`Choose the destination city for leg ${index + 1}.`)
    if (leg.operator_type === 'partner' && !leg.partner_id) throw new Error(`Choose a partner for leg ${index + 1}.`)
    if (last && leg.operator_type === 'self' && !leg.pickup_address.trim()) {
      throw new Error('The final leg is run by your own fleet. Add a pickup address for customer collection.')
    }
    const cost = nonNegativeMoney(leg.agreed_cost || '0', `Leg ${index + 1} cost`)
    const duration = nonNegativeNumber(leg.duration_hours || '0', `Leg ${index + 1} duration`, 0)
    const buffer = nonNegativeNumber(leg.buffer_hours || '0', `Leg ${index + 1} handover buffer`, 0)
    if (duration > 720 || buffer > 720) throw new Error(`Leg ${index + 1} time is too long.`)
    return {
      operator_type: leg.operator_type,
      partner_id: leg.operator_type === 'partner' ? leg.partner_id : null,
      to_geo_zone_id: toGeo,
      agreed_cost_minor: cost,
      estimated_duration_hours: duration,
      handover_buffer_hours: buffer,
      tracking_mode: leg.tracking_mode,
      pickup_address: last ? leg.pickup_address.trim() : '',
      pickup_hours: last ? leg.pickup_hours.trim() : '',
    }
  })
  return { legs: payload }
}

const canCreate = computed(() => can('rates.create'))
const canUpdate = computed(() => can('rates.update'))
const activeRoutes = computed(() => routes.value.filter((route) => route.status === 'active').length)
const sortedRoutes = computed(() =>
  [...routes.value].sort((a, b) =>
    `${a.from_state} ${a.from_lga} ${a.to_state} ${a.to_lga}`.localeCompare(
      `${b.from_state} ${b.from_lga} ${b.to_state} ${b.to_lga}`,
    ),
  ),
)
const zoneOptions = computed(() =>
  [...zones.value].sort((a, b) => zoneLabel(a).localeCompare(zoneLabel(b))),
)
const visibleZones = computed(() =>
  zonesExpanded.value ? zoneOptions.value : zoneOptions.value.slice(0, ZONE_PREVIEW_COUNT),
)
const hiddenZoneCount = computed(() => Math.max(0, zoneOptions.value.length - ZONE_PREVIEW_COUNT))
const areaSuggestions = computed(() =>
  geoZones.value
    .filter((zone) => zone.parent_id === zoneForm.geoZoneId)
    .sort((a, b) => a.name.localeCompare(b.name)),
)
const hasHub = computed(() => branches.value.length > 0)
watch(hasHub, (value) => {
  if (!value) routeForm.dropoffAvailable = false
}, { immediate: true })

const zoneOverlapWarning = computed(() => {
  const state = zoneForm.state.trim().toLowerCase()
  const lga = zoneForm.lga.trim().toLowerCase()
  const area = zoneForm.areaName.trim().toLowerCase()
  if (!state || !lga) return ''
  const lgaZones = zones.value.filter(
    (zone) => zone.state.toLowerCase() === state && zone.lga.toLowerCase() === lga,
  )
  const wholeLga = lgaZones.find((zone) => zone.geo_name.toLowerCase() === zone.lga.toLowerCase())
  const areas = lgaZones.filter((zone) => zone.geo_name.toLowerCase() !== zone.lga.toLowerCase())
  if (area) {
    if (wholeLga) {
      return `${zoneForm.areaName.trim()} sits inside ${zoneForm.lga}. You already cover the whole LGA, so the neighbourhood price will win inside ${zoneForm.areaName.trim()}.`
    }
    if (areas.some((zone) => zone.geo_name.toLowerCase() === area)) {
      return `${zoneForm.areaName.trim()} is already one of your zones.`
    }
    return ''
  }
  if (areas.length) {
    return `You already have neighbourhood zones in ${zoneForm.lga}. The LGA route will still apply to areas without their own zone, and the neighbourhood price wins where both exist.`
  }
  return ''
})

function surchargeMinor(baseMinor: number, type: 'flat' | 'percent', value: string | number) {
  const amount = Number(value)
  if (!Number.isFinite(amount) || amount < 0) return 0
  return type === 'percent' ? Math.round(baseMinor * amount / 100) : Math.round(amount * 100)
}

const basePriceMinor = computed(() => nairaToMinor(routeForm.basePrice) ?? 0)
const sameDayPriceMinor = computed(() =>
  basePriceMinor.value + surchargeMinor(basePriceMinor.value, routeForm.sameDaySurchargeType, routeForm.sameDaySurcharge || 0),
)
const instantPriceMinor = computed(() =>
  basePriceMinor.value + surchargeMinor(basePriceMinor.value, routeForm.instantSurchargeType, routeForm.instantSurcharge || 0),
)
const pricePerKmMinor = computed(() => {
  const distance = Number(routeForm.distanceKm)
  if (!Number.isFinite(distance) || distance <= 0 || !basePriceMinor.value) return null
  return Math.round(basePriceMinor.value / distance)
})

function inputToHours(value: string | number, unit: WindowUnit) {
  const amount = Number(value)
  if (value === '' || !Number.isFinite(amount) || amount < 0) return null
  return unit === 'hours' ? amount : amount * 24
}

function hoursToInput(hours: number | null, unit: WindowUnit) {
  if (hours === null || hours === undefined) return ''
  return unit === 'hours' ? String(hours) : String(Math.round((hours / 24) * 100) / 100)
}

function unitLabel(unit: WindowUnit) {
  return unit === 'hours' ? 'hours' : unit === 'days' ? 'days' : 'business days'
}

const bulkCandidates = computed(() => {
  const originId = bulkForm.originId
  if (!originId) return []
  return zoneOptions.value
    .filter((zone) => zone.id !== originId)
    .map((zone) => ({
      zone,
      route: routes.value.find(
        (route) => route.from_zone_id === originId && route.to_zone_id === zone.id,
      ),
    }))
})

function zoneById(id: string) {
  return zones.value.find((zone) => zone.id === id)
}
const isIntracity = computed(() => {
  const from = zoneById(routeForm.from)
  const to = zoneById(routeForm.to)
  if (!from || !to) return false
  return from.state.toLowerCase() === to.state.toLowerCase() && from.lga.toLowerCase() === to.lga.toLowerCase()
})

const labelClass = 'mb-1.5 block text-[11px] font-semibold text-ink-900/60'
const fieldBaseClass =
  'rounded-xl border border-ink-900/12 bg-canvas px-3.5 py-2.5 text-[13px] font-medium text-ink-900 transition placeholder:text-ink-900/35 hover:border-ink-900/25 focus:border-accent-500 disabled:cursor-not-allowed disabled:opacity-60'
const fieldClass = `w-full ${fieldBaseClass}`

function zoneLabel(zone: ServiceZone) {
  const place = zone.geo_name && zone.geo_name !== zone.lga ? `${zone.geo_name} (${zone.lga})` : zone.lga
  return `${place}, ${zone.state}`
}

function routePlace(name: string, lga: string) {
  return name && name !== lga ? `${name} (${lga})` : lga
}

function nairaToMinor(value: string | number) {
  const amount = Number(value)
  if (!Number.isFinite(amount) || amount < 0) return null
  return Math.round(amount * 100)
}

function minorToNaira(value: number) {
  return (value / 100).toFixed(2).replace(/\.00$/, '')
}

function hoursLabel(hours: number | null) {
  if (!hours) return ''
  if (hours < 24) return `~${Math.round(hours)}h`
  const days = Math.ceil(hours / 24)
  return `~${days} day${days === 1 ? '' : 's'}`
}

const CSV_HEADERS = [
  'type',
  'state',
  'lga',
  'area',
  'to_state',
  'to_lga',
  'to_area',
  'price',
  'extra_per_kg',
  'included_weight_kg',
  'pickup',
  'dropoff',
  'pickup_hours',
  'delivery_hours',
  'dropoff_branch',
  'status',
  'pickup_fee',
  'hub_dropoff_discount',
  'distance_km',
  'pickup_unit',
  'delivery_unit',
  'volumetric_weight',
  'size_tiers',
  'cod_fee_type',
  'cod_fee',
  'return_fee',
  'effective_from',
  'same_day_type',
  'same_day_surcharge',
  'same_day_hours',
  'instant_type',
  'instant_surcharge',
  'instant_hours',
]

function normalizeName(value?: string | null) {
  return (value ?? '').trim().replace(/\s+/g, ' ')
}

// A zone is identified by state + LGA + optional neighbourhood. Exports never
// contain ids, so files can be imported into another provider account.
function zoneKey(state: string, lga: string, area?: string | null) {
  return [state, lga, area ?? '']
    .map((part) => normalizeName(part).toLowerCase())
    .join('|')
}

function zoneArea(zone: ServiceZone) {
  return zone.geo_name && zone.geo_name.toLowerCase() !== zone.lga.toLowerCase()
    ? zone.geo_name
    : ''
}

function findZone(state: string, lga: string, area?: string | null) {
  const key = zoneKey(state, lga, area)
  return zones.value.find((zone) => zoneKey(zone.state, zone.lga, zoneArea(zone)) === key)
}

const geoZoneCache = new Map<string, GeoZone[]>()

async function geoZonesForState(state: string) {
  const cacheKey = normalizeName(state).toLowerCase()
  if (!geoZoneCache.has(cacheKey)) {
    const params = new URLSearchParams({ state: state.trim() })
    const response = await api<{ zones: GeoZone[] }>(`/companies/me/geo/zones?${params}`)
    geoZoneCache.set(cacheKey, response.zones ?? [])
  }
  return geoZoneCache.get(cacheKey) ?? []
}

async function ensureServiceZone(state: string, lga: string, area?: string): Promise<ServiceZone> {
  const existing = findZone(state, lga, area)
  if (existing) return existing
  const geoZones = await geoZonesForState(state)
  const lgaZone = geoZones.find(
    (zone) =>
      !zone.parent_id &&
      normalizeName(zone.lga).toLowerCase() === normalizeName(lga).toLowerCase(),
  )
  if (!lgaZone) throw new Error(`"${lga}" was not found in ${state}.`)
  const body: Record<string, string> = { geo_zone_id: lgaZone.id }
  if (area) body.area_name = area
  const response = await api<{ zone: { id: string; state: string; lga: string } }>(
    '/companies/me/service-zones',
    { method: 'POST', body },
  )
  const created: ServiceZone = {
    id: response.zone.id,
    name: area || lgaZone.name,
    geo_zone_id: lgaZone.id,
    state: response.zone.state ?? state,
    lga: response.zone.lga ?? lga,
    geo_name: area || lgaZone.name,
    parent_zone_id: null,
  }
  zones.value = [...zones.value, created]
  return created
}

function parseCsv(text: string): string[][] {
  const rows: string[][] = []
  let row: string[] = []
  let field = ''
  let inQuotes = false
  const source = text.replace(/^\uFEFF/, '')
  for (let i = 0; i < source.length; i++) {
    const char = source[i]
    if (inQuotes) {
      if (char === '"') {
        if (source[i + 1] === '"') {
          field += '"'
          i++
        } else {
          inQuotes = false
        }
      } else {
        field += char
      }
    } else if (char === '"') {
      inQuotes = true
    } else if (char === ',') {
      row.push(field)
      field = ''
    } else if (char === '\n') {
      row.push(field)
      rows.push(row)
      row = []
      field = ''
    } else if (char !== '\r') {
      field += char
    }
  }
  if (field !== '' || row.length) {
    row.push(field)
    rows.push(row)
  }
  return rows.filter((cells) => cells.some((cell) => cell.trim() !== ''))
}

function csvCell(value: unknown) {
  const text = value === null || value === undefined ? '' : String(value)
  return /[",\n\r]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text
}

interface ImportRow {
  line: number
  values: Record<string, string>
}

function readImportRows(text: string): ImportRow[] {
  const table = parseCsv(text)
  if (!table.length) throw new Error('The file is empty.')
  const header = table[0]!.map((cell) => cell.trim().toLowerCase())
  for (const required of ['type', 'state', 'lga']) {
    if (!header.includes(required)) {
      throw new Error(`The CSV is missing the "${required}" column. Export a file first to get the right headers.`)
    }
  }
  return table.slice(1).map((cells, index) => ({
    line: index + 2,
    values: Object.fromEntries(header.map((key, position) => [key, normalizeName(cells[position])])),
  }))
}

function parseFlag(value: string, fallback: boolean) {
  const normalized = value.trim().toLowerCase()
  if (!normalized) return fallback
  if (['true', 'yes', 'y', '1'].includes(normalized)) return true
  if (['false', 'no', 'n', '0'].includes(normalized)) return false
  throw new Error(`expected true or false, got "${value}".`)
}

function parseOptionalHours(value: string, max: number) {
  if (!value.trim()) return null
  const hours = Number(value)
  if (!Number.isFinite(hours) || hours < 0 || hours > max) {
    throw new Error(`"${value}" is not a valid number of hours.`)
  }
  return hours
}

function parseOptionalMoney(value: string | undefined, label: string) {
  if (!value || !value.trim()) return 0
  const minor = nairaToMinor(value)
  if (minor === null) throw new Error(`${label} must be a valid amount.`)
  return minor
}

function parseOptionalNumber(value: string | undefined, label: string) {
  if (!value || !value.trim()) return null
  const amount = Number(value)
  if (!Number.isFinite(amount) || amount < 0) throw new Error(`${label} must be a positive number.`)
  return amount
}

function parseWindowUnit(value: string | undefined): WindowUnit {
  return value === 'days' || value === 'business_days' ? value : 'hours'
}

function parseSizeTiersCsv(value: string | undefined): SizeTier[] {
  if (!value || !value.trim()) return []
  try {
    const parsed = JSON.parse(value)
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter((item) => item && typeof item.label === 'string')
      .map((item) => ({
        label: String(item.label),
        extra_charge_minor: Number(item.extra_charge_minor) || 0,
        max_length_cm: item.max_length_cm == null ? null : Number(item.max_length_cm),
        max_width_cm: item.max_width_cm == null ? null : Number(item.max_width_cm),
        max_height_cm: item.max_height_cm == null ? null : Number(item.max_height_cm),
      }))
  } catch {
    return []
  }
}

async function importRoute(row: ImportRow, problems: string[]): Promise<'created' | 'skipped'> {
  const { line, values } = row
  const fromState = values.state
  const fromLga = values.lga
  const fromArea = values.area
  const toState = values.to_state
  const toLga = values.to_lga
  const toArea = values.to_area
  if (!fromState || !fromLga) throw new Error('state and lga are required for the from zone.')
  if (!toState || !toLga) throw new Error('to_state and to_lga are required for the destination zone.')
  const priceValue = values.price ?? ''
  if (priceValue === '') throw new Error('price is required.')
  const price = nairaToMinor(priceValue)
  if (price === null) throw new Error('price must be a valid amount.')
  const extraValue = values.extra_per_kg ?? ''
  const extra = extraValue === '' ? 0 : nairaToMinor(extraValue)
  if (extra === null) throw new Error('extra_per_kg must be a valid amount.')
  const includedValue = values.included_weight_kg ?? ''
  const included = includedValue === '' ? 5 : Number(includedValue)
  if (!Number.isFinite(included) || included < 0) {
    throw new Error('included_weight_kg must be zero or more.')
  }
  const pickup = parseFlag(values.pickup ?? '', true)
  const dropoff = parseFlag(values.dropoff ?? '', true)
  if (!pickup && !dropoff) throw new Error('enable pickup, drop-off, or both.')
  if (dropoff && !hasHub.value) throw new Error('add a hub before accepting drop-offs.')
  const pickupHours = parseOptionalHours(values.pickup_hours ?? '', 720)
  const deliveryHours = parseOptionalHours(values.delivery_hours ?? '', 2160)
  const pickupUnit = parseWindowUnit(values.pickup_unit)
  const deliveryUnit = parseWindowUnit(values.delivery_unit)
  const pickupFee = parseOptionalMoney(values.pickup_fee, 'pickup_fee')
  const dropoffDiscount = parseOptionalMoney(values.hub_dropoff_discount, 'hub_dropoff_discount')
  const distanceKm = parseOptionalNumber(values.distance_km, 'distance_km')
  const volumetric = parseFlag(values.volumetric_weight ?? '', false)
  const sizeTiers = parseSizeTiersCsv(values.size_tiers)
  const codFeeType = values.cod_fee_type === 'percent' ? 'percent' : 'flat'
  const codFeeNumber = parseOptionalNumber(values.cod_fee, 'cod_fee')
  const codFeeMinor = codFeeType === 'flat' ? parseOptionalMoney(values.cod_fee, 'cod_fee') : 0
  const codFeePercent = codFeeType === 'percent' ? codFeeNumber ?? 0 : 0
  const returnFee = parseOptionalMoney(values.return_fee, 'return_fee')
  const effectiveFrom = (values.effective_from ?? '').trim() || null
  const status = (values.status || 'active').toLowerCase()
  if (status !== 'active' && status !== 'inactive') {
    throw new Error('status must be active or inactive.')
  }
  const serviceOptions: Array<Record<string, unknown>> = [{
    speed: 'standard',
    price_minor: price,
    delivery_hours: deliveryHours,
    cutoff_time: null,
    surcharge_type: 'flat',
    surcharge_value: 0,
    status: 'active',
  }]
  if ((values.same_day_surcharge ?? '') !== '' || (values.same_day_hours ?? '') !== '') {
    serviceOptions.push({
      speed: 'same_day',
      price_minor: price,
      surcharge_type: values.same_day_type === 'percent' ? 'percent' : 'flat',
      surcharge_value: Number(values.same_day_surcharge || 0),
      delivery_hours: values.same_day_hours === '' || values.same_day_hours === undefined ? null : Number(values.same_day_hours),
      cutoff_time: null,
      status: 'active',
    })
  }
  if ((values.instant_surcharge ?? '') !== '' || (values.instant_hours ?? '') !== '') {
    serviceOptions.push({
      speed: 'instant',
      price_minor: price,
      surcharge_type: values.instant_type === 'percent' ? 'percent' : 'flat',
      surcharge_value: Number(values.instant_surcharge || 0),
      delivery_hours: values.instant_hours === '' || values.instant_hours === undefined ? null : Number(values.instant_hours),
      cutoff_time: null,
      status: 'active',
    })
  }
  let branchId: string | null = null
  const branchName = values.dropoff_branch ?? ''
  if (branchName) {
    const branch = branches.value.find(
      (item) => normalizeName(item.name).toLowerCase() === branchName.toLowerCase(),
    )
    if (branch) branchId = branch.id
    else problems.push(`Row ${line}: drop-off hub "${branchName}" was not found; imported without a hub.`)
  }
  const fromZone = await ensureServiceZone(fromState, fromLga, fromArea)
  const toZone = await ensureServiceZone(toState, toLga, toArea)
  const exists = routes.value.some(
    (route) => route.from_zone_id === fromZone.id && route.to_zone_id === toZone.id,
  )
  if (exists) return 'skipped'
  await api('/companies/me/zone-routes', {
    method: 'POST',
    body: {
      from_zone_id: fromZone.id,
      to_zone_id: toZone.id,
      price_minor: price,
      included_weight_kg: included,
      additional_weight_fee_minor: extra,
      pickup_available: pickup,
      dropoff_available: dropoff,
      estimated_pickup_hours: pickupHours,
      estimated_delivery_hours: deliveryHours,
      dropoff_branch_id: branchId,
      status,
      pickup_fee_minor: pickupFee,
      hub_dropoff_discount_minor: dropoffDiscount,
      distance_km: distanceKm,
      pickup_window_unit: pickupUnit,
      delivery_window_unit: deliveryUnit,
      volumetric_weight_enabled: volumetric,
      size_tiers: sizeTiers,
      cod_fee_type: codFeeType,
      cod_fee_minor: codFeeMinor,
      cod_fee_percent: codFeePercent,
      return_fee_minor: returnFee,
      effective_from: effectiveFrom,
      service_options: serviceOptions,
    },
  })
  // Track the new lane so duplicate rows later in the same file are skipped.
  routes.value = [
    ...routes.value,
    {
      id: `import-${fromZone.id}-${toZone.id}`,
      from_zone_id: fromZone.id,
      from_zone_name: fromZone.name,
      from_state: fromZone.state,
      from_lga: fromZone.lga,
      to_zone_id: toZone.id,
      to_zone_name: toZone.name,
      to_state: toZone.state,
      to_lga: toZone.lga,
      price_minor: price,
      included_weight_kg: included,
      additional_weight_fee_minor: extra,
      pickup_available: pickup,
      dropoff_available: dropoff,
      estimated_pickup_hours: pickupHours,
      estimated_delivery_hours: deliveryHours,
      dropoff_branch_id: branchId,
      dropoff_branch_name: null,
      dropoff_branch_address: null,
      max_weight_kg: null,
      max_length_cm: null,
      max_width_cm: null,
      max_height_cm: null,
      restricted_items: [],
      capacity_per_day: 0,
      pickup_fee_minor: pickupFee,
      hub_dropoff_discount_minor: dropoffDiscount,
      size_tiers: sizeTiers,
      volumetric_weight_enabled: volumetric,
      distance_km: distanceKm,
      pickup_window_unit: pickupUnit,
      delivery_window_unit: deliveryUnit,
      cod_fee_type: codFeeType,
      cod_fee_minor: codFeeMinor,
      cod_fee_percent: codFeePercent,
      return_fee_minor: returnFee,
      effective_from: effectiveFrom,
      service_options: [],
      status: status as 'active' | 'inactive',
    },
  ]
  return 'created'
}

async function refreshCoverage() {
  const [zonesResponse, routesResponse] = await Promise.all([
    api<{ zones: ServiceZone[] }>('/companies/me/service-zones'),
    api<{ routes: ZoneRoute[] }>('/companies/me/zone-routes'),
  ])
  zones.value = zonesResponse.zones ?? []
  routes.value = routesResponse.routes ?? []
  if (!routeForm.from || !zones.value.some((zone) => zone.id === routeForm.from)) {
    routeForm.from = zones.value[0]?.id ?? ''
  }
  if (!routeForm.to || !zones.value.some((zone) => zone.id === routeForm.to)) {
    routeForm.to = zones.value[0]?.id ?? ''
  }
}

async function onImportFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  error.value = ''
  notice.value = ''
  let rows: ImportRow[]
  try {
    rows = readImportRows(await file.text())
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Could not read that CSV file.'
    return
  }
  if (!rows.length) {
    error.value = 'The CSV has no data rows.'
    return
  }
  const zoneRows = rows.filter((row) => row.values.type === 'zone').length
  const routeRows = rows.filter((row) => row.values.type === 'route').length
  const confirmed = await confirm({
    title: 'Import zones & routes?',
    message: `${zoneRows} zone rows and ${routeRows} route rows from ${file.name} will be added. Existing zones and routes are skipped, not overwritten.`,
    confirmLabel: 'Import file',
  })
  if (!confirmed) return

  importing.value = true
  const counts = { zonesAdded: 0, zonesSkipped: 0, routesAdded: 0, routesSkipped: 0 }
  const problems: string[] = []
  try {
    for (const row of rows) {
      const type = (row.values.type ?? '').toLowerCase()
      if (type === 'zone') {
        const { state, lga, area } = row.values
        if (!state || !lga) {
          problems.push(`Row ${row.line}: state and lga are required for a zone.`)
          continue
        }
        if (findZone(state, lga, area)) {
          counts.zonesSkipped++
          continue
        }
        try {
          await ensureServiceZone(state, lga, area)
          counts.zonesAdded++
        } catch (cause) {
          problems.push(
            `Row ${row.line}: ${cause instanceof Error ? cause.message : apiErrorMessage(cause, 'could not add that zone.')}`,
          )
        }
      } else if (type === 'route') {
        try {
          const result = await importRoute(row, problems)
          if (result === 'skipped') counts.routesSkipped++
          else counts.routesAdded++
        } catch (cause) {
          problems.push(
            `Row ${row.line}: ${cause instanceof Error ? cause.message : apiErrorMessage(cause, 'could not import that route.')}`,
          )
        }
      } else {
        problems.push(`Row ${row.line}: type must be "zone" or "route".`)
      }
    }
    await refreshCoverage()
    const summary = []
    summary.push(
      `${counts.zonesAdded} zone${counts.zonesAdded === 1 ? '' : 's'} added` +
        (counts.zonesSkipped ? ` (${counts.zonesSkipped} already existed)` : ''),
    )
    summary.push(
      `${counts.routesAdded} route${counts.routesAdded === 1 ? '' : 's'} added` +
        (counts.routesSkipped ? ` (${counts.routesSkipped} already existed)` : ''),
    )
    notice.value = `Import finished: ${summary.join(', ')}.`
    if (problems.length) {
      const shown = problems.slice(0, 4).join(' ')
      error.value = `${shown}${problems.length > 4 ? ` (+${problems.length - 4} more issue${problems.length - 4 === 1 ? '' : 's'})` : ''}`
    }
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not finish importing that file.')
  } finally {
    importing.value = false
  }
}

function exportCsv() {
  error.value = ''
  notice.value = ''
  const rows: string[][] = [CSV_HEADERS]
  for (const zone of zoneOptions.value) {
    rows.push([
      'zone',
      zone.state,
      zone.lga,
      zoneArea(zone),
      ...Array(CSV_HEADERS.length - 4).fill(''),
    ])
  }
  for (const route of sortedRoutes.value) {
    const from = zones.value.find((zone) => zone.id === route.from_zone_id)
    const to = zones.value.find((zone) => zone.id === route.to_zone_id)
    if (!from || !to) continue
    const sameDay = route.service_options.find((option) => option.speed === 'same_day')
    const instant = route.service_options.find((option) => option.speed === 'instant')
    rows.push([
      'route',
      from.state,
      from.lga,
      zoneArea(from),
      to.state,
      to.lga,
      zoneArea(to),
      minorToNaira(route.price_minor),
      minorToNaira(route.additional_weight_fee_minor),
      String(route.included_weight_kg),
      route.pickup_available ? 'true' : 'false',
      route.dropoff_available ? 'true' : 'false',
      route.estimated_pickup_hours === null ? '' : String(route.estimated_pickup_hours),
      route.estimated_delivery_hours === null ? '' : String(route.estimated_delivery_hours),
      route.dropoff_branch_name ?? '',
      route.status,
      minorToNaira(route.pickup_fee_minor ?? 0),
      minorToNaira(route.hub_dropoff_discount_minor ?? 0),
      route.distance_km == null ? '' : String(route.distance_km),
      route.pickup_window_unit ?? 'hours',
      route.delivery_window_unit ?? 'hours',
      route.volumetric_weight_enabled ? 'true' : 'false',
      JSON.stringify(route.size_tiers ?? []),
      route.cod_fee_type ?? 'flat',
      route.cod_fee_type === 'percent'
        ? String(route.cod_fee_percent ?? 0)
        : minorToNaira(route.cod_fee_minor ?? 0),
      minorToNaira(route.return_fee_minor ?? 0),
      route.effective_from ?? '',
      sameDay?.surcharge_type ?? '',
      sameDay?.surcharge_value == null ? '' : String(sameDay.surcharge_value),
      sameDay?.delivery_hours == null ? '' : String(sameDay.delivery_hours),
      instant?.surcharge_type ?? '',
      instant?.surcharge_value == null ? '' : String(instant.surcharge_value),
      instant?.delivery_hours == null ? '' : String(instant.delivery_hours),
    ])
  }
  const content = rows.map((row) => row.map(csvCell).join(',')).join('\r\n')
  const blob = new Blob([`\uFEFF${content}`], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `zones-routes-${new Date().toISOString().slice(0, 10)}.csv`
  link.click()
  URL.revokeObjectURL(url)
  notice.value = `Exported ${zoneOptions.value.length} zones and ${sortedRoutes.value.length} routes.`
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [statesResponse, zonesResponse, routesResponse, branchesResponse] = await Promise.all([
      api<{ states: string[] }>('/companies/me/geo/states'),
      api<{ zones: ServiceZone[] }>('/companies/me/service-zones'),
      api<{ routes: ZoneRoute[] }>('/companies/me/zone-routes'),
      api<{ branches: RouteBranch[] }>('/companies/me/zone-routes/branches'),
    ])
    states.value = statesResponse.states ?? []
    zoneForm.state = zoneForm.state || states.value[0] || ''
    zones.value = zonesResponse.zones ?? []
    routes.value = routesResponse.routes ?? []
    branches.value = branchesResponse.branches ?? []
    if (zoneForm.state) await loadLgas(zoneForm.state)
    await fetchPartners()
    if (!routeForm.from) routeForm.from = zones.value[0]?.id ?? ''
    if (!routeForm.to) routeForm.to = zones.value[1]?.id ?? zones.value[0]?.id ?? ''
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load your zones and routes.')
  } finally {
    loading.value = false
  }
}

async function loadLgas(state: string) {
  lgas.value = []
  geoZones.value = []
  zoneForm.lga = ''
  zoneForm.geoZoneId = ''
  zoneForm.areaName = ''
  if (!state) return
  try {
    const params = new URLSearchParams({ state })
    const response = await api<{ zones: GeoZone[] }>(`/companies/me/geo/zones?${params}`)
    geoZones.value = response.zones ?? []
    lgas.value = [
      ...new Set(geoZones.value.filter((zone) => !zone.parent_id).map((zone) => zone.lga)),
    ]
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load LGAs for that state.')
  }
}

function selectLga(lga: string) {
  zoneForm.lga = lga
  zoneForm.geoZoneId = geoZones.value.find((zone) => !zone.parent_id && zone.lga === lga)?.id ?? ''
  zoneForm.areaName = ''
}

async function addZone() {
  error.value = ''
  notice.value = ''
  if (!zoneForm.geoZoneId) {
    error.value = 'Choose a state and LGA for this zone.'
    return
  }
  savingZone.value = true
  try {
    const areaName = zoneForm.areaName.trim()
    await api('/companies/me/service-zones', {
      method: 'POST',
      body: { geo_zone_id: zoneForm.geoZoneId, ...(areaName ? { area_name: areaName } : {}) },
    })
    notice.value = areaName ? `${areaName} added as a service area.` : 'Service zone added.'
    const lga = zoneForm.lga
    zoneForm.lga = ''
    zoneForm.geoZoneId = ''
    zoneForm.areaName = ''
    const response = await api<{ zones: ServiceZone[] }>('/companies/me/service-zones')
    zones.value = response.zones ?? []
    if (!routeForm.from) routeForm.from = zones.value[0]?.id ?? ''
    if (!routeForm.to) routeForm.to = zones.value[0]?.id ?? ''
    if (!lga) await loadLgas(zoneForm.state)
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not add that zone.')
  } finally {
    savingZone.value = false
  }
}

async function removeZone(zone: ServiceZone) {
  if (!(await confirm({
    title: `Remove ${zoneLabel(zone)}?`,
    message: 'Routes that start or end in this zone will also be removed.',
    confirmLabel: 'Remove zone',
    danger: true,
  }))) return
  error.value = ''
  try {
    await api(`/companies/me/service-zones/${zone.id}`, { method: 'DELETE' })
    zones.value = zones.value.filter((item) => item.id !== zone.id)
    routes.value = routes.value.filter(
      (route) => route.from_zone_id !== zone.id && route.to_zone_id !== zone.id,
    )
    if (routeForm.from === zone.id) routeForm.from = zones.value[0]?.id ?? ''
    if (routeForm.to === zone.id) routeForm.to = zones.value[0]?.id ?? ''
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not remove that zone.')
  }
}

function resetRouteForm() {
  Object.assign(routeForm, {
    id: '',
    from: zones.value[0]?.id ?? '',
    to: zones.value[0]?.id ?? '',
    basePrice: '',
    includedWeight: '5',
    additionalFee: '',
    pickupAvailable: true,
    dropoffAvailable: hasHub.value,
    pickupFee: '',
    dropoffDiscount: '',
    pickupHours: '',
    deliveryHours: '',
    pickupUnit: 'hours',
    deliveryUnit: 'hours',
    branchId: '',
    status: 'active',
    sameDayEnabled: false,
    sameDaySurchargeType: 'flat',
    sameDaySurcharge: '',
    sameDayHours: '',
    sameDayCutoff: '',
    instantEnabled: false,
    instantSurchargeType: 'flat',
    instantSurcharge: '',
    instantHours: '',
    instantCutoff: '',
    standardCutoff: '',
    maxWeight: '',
    capacity: '',
    restricted: '',
    sizeTiers: blankTiers(),
    volumetricWeight: false,
    distanceKm: '',
    codFeeType: 'flat',
    codFee: '',
    returnFee: '',
    effectiveFrom: '',
  })
  resetLegs()
}

function applyRouteToForm(route: ZoneRoute, mode: 'edit' | 'duplicate' | 'reverse') {
  const sameDay = route.service_options.find((option) => option.speed === 'same_day')
  const instant = route.service_options.find((option) => option.speed === 'instant')
  const pickupUnit = route.pickup_window_unit ?? 'hours'
  const deliveryUnit = route.delivery_window_unit ?? 'hours'
  const tiers = blankTiers().map((blank) => {
    const saved = (route.size_tiers ?? []).find((tier) => tier.label === blank.label)
    if (!saved) return blank
    return {
      ...blank,
      enabled: true,
      extraCharge: minorToNaira(saved.extra_charge_minor ?? 0),
      maxLength: saved.max_length_cm == null ? '' : String(saved.max_length_cm),
      maxWidth: saved.max_width_cm == null ? '' : String(saved.max_width_cm),
      maxHeight: saved.max_height_cm == null ? '' : String(saved.max_height_cm),
    }
  })
  const surchargeValue = (option?: RouteServiceOption) => {
    if (!option) return { type: 'flat' as 'flat' | 'percent', value: '' }
    if (option.surcharge_type && option.surcharge_value != null) {
      const value = option.surcharge_type === 'percent'
        ? String(option.surcharge_value)
        : minorToNaira(Math.round(option.surcharge_value * 100))
      return { type: option.surcharge_type, value }
    }
    return {
      type: 'flat' as 'flat' | 'percent',
      value: minorToNaira(Math.max(0, option.price_minor - route.price_minor)),
    }
  }
  const sameDaySurcharge = surchargeValue(sameDay)
  const instantSurcharge = surchargeValue(instant)
  Object.assign(routeForm, {
    id: mode === 'edit' ? route.id : '',
    from: mode === 'reverse' ? route.to_zone_id : route.from_zone_id,
    to: mode === 'reverse' ? route.from_zone_id : route.to_zone_id,
    basePrice: minorToNaira(route.price_minor),
    includedWeight: String(route.included_weight_kg),
    additionalFee: minorToNaira(route.additional_weight_fee_minor),
    pickupAvailable: route.pickup_available,
    dropoffAvailable: hasHub.value && route.dropoff_available,
    pickupFee: minorToNaira(route.pickup_fee_minor ?? 0),
    dropoffDiscount: minorToNaira(route.hub_dropoff_discount_minor ?? 0),
    pickupHours: hoursToInput(route.estimated_pickup_hours, pickupUnit),
    deliveryHours: hoursToInput(route.estimated_delivery_hours, deliveryUnit),
    pickupUnit,
    deliveryUnit,
    branchId: route.dropoff_branch_id ?? '',
    status: route.status,
    sameDayEnabled: Boolean(sameDay),
    sameDaySurchargeType: sameDaySurcharge.type,
    sameDaySurcharge: sameDaySurcharge.value,
    sameDayHours: sameDay?.delivery_hours ?? '',
    sameDayCutoff: sameDay?.cutoff_time ?? '',
    instantEnabled: Boolean(instant),
    instantSurchargeType: instantSurcharge.type,
    instantSurcharge: instantSurcharge.value,
    instantHours: instant?.delivery_hours ?? '',
    instantCutoff: instant?.cutoff_time ?? '',
    standardCutoff: route.service_options.find((option) => option.speed === 'standard')?.cutoff_time ?? '',
    maxWeight: route.max_weight_kg ?? '',
    capacity: route.capacity_per_day || '',
    restricted: (route.restricted_items ?? []).join(', '),
    sizeTiers: tiers,
    volumetricWeight: route.volumetric_weight_enabled ?? false,
    distanceKm: route.distance_km == null ? '' : String(route.distance_km),
    codFeeType: route.cod_fee_type ?? 'flat',
    codFee: route.cod_fee_type === 'percent'
      ? String(route.cod_fee_percent ?? 0)
      : minorToNaira(route.cod_fee_minor ?? 0),
    returnFee: minorToNaira(route.return_fee_minor ?? 0),
    effectiveFrom: route.effective_from ? route.effective_from.slice(0, 10) : '',
  })
  notice.value = ''
  error.value = ''
}

function editRoute(route: ZoneRoute) {
  applyRouteToForm(route, 'edit')
  void loadRouteLegs(route.id)
}

function startNewRoute(fromId = zones.value[0]?.id ?? '', toId = zones.value[0]?.id ?? '') {
  resetRouteForm()
  routeForm.from = fromId
  routeForm.to = toId
  error.value = ''
  notice.value = ''
}

function duplicateRoute(route: ZoneRoute) {
  applyRouteToForm(route, 'duplicate')
  resetLegs()
  notice.value = 'Route copied. Change the zones or price, then review and save.'
}

function reverseRoute(route: ZoneRoute) {
  applyRouteToForm(route, 'reverse')
  resetLegs()
  notice.value = 'Reverse route prepared. Review the price and save.'
}

function positiveMoney(value: string | number, label: string) {
  const minor = nairaToMinor(value)
  if (minor === null || minor <= 0) throw new Error(`${label} must be a positive amount.`)
  return minor
}

function nonNegativeMoney(value: string | number, label: string) {
  const minor = nairaToMinor(value === '' ? 0 : value)
  if (minor === null) throw new Error(`${label} must be zero or a positive amount.`)
  return minor
}

function nonNegativeNumber(value: string | number, label: string, fallback: number) {
  if (value === '' || value === null || value === undefined) return fallback
  const amount = Number(value)
  if (!Number.isFinite(amount) || amount < 0) throw new Error(`${label} must be zero or more.`)
  return amount
}

function buildRoutePayload() {
  if (!routeForm.from || !routeForm.to) throw new Error('Choose both the from and to zones.')
  if (routeForm.from === routeForm.to) throw new Error('Choose two different zones for this route.')
  const duplicate = routes.value.some(
    (route) =>
      route.id !== routeForm.id &&
      route.from_zone_id === routeForm.from &&
      route.to_zone_id === routeForm.to,
  )
  if (duplicate) {
    const from = zoneById(routeForm.from)
    const to = zoneById(routeForm.to)
    throw new Error(`A route from ${from ? zoneLabel(from) : 'that zone'} to ${to ? zoneLabel(to) : 'that zone'} already exists. Edit it instead.`)
  }
  const price = positiveMoney(routeForm.basePrice, 'Base price')
  const additional = nonNegativeMoney(routeForm.additionalFee, 'Extra per kg')
  const included = nonNegativeNumber(routeForm.includedWeight, 'Included weight', 0)
  if (included > 500) throw new Error('Included weight cannot be more than 500 kg.')
  if (!routeForm.pickupAvailable && !routeForm.dropoffAvailable) {
    throw new Error('Enable pickup, drop-off, or both for this route.')
  }
  if (routeForm.dropoffAvailable && !hasHub.value) {
    throw new Error('Add a hub before accepting drop-offs on this route.')
  }
  const pickupHours = inputToHours(routeForm.pickupHours, routeForm.pickupUnit)
  const deliveryHours = inputToHours(routeForm.deliveryHours, routeForm.deliveryUnit)
  if (pickupHours !== null && pickupHours > 720) throw new Error('Pickup window cannot be more than 720 hours.')
  if (deliveryHours !== null && deliveryHours > 2160) throw new Error('Delivery window cannot be more than 2160 hours.')
  if (routeForm.instantEnabled && !isIntracity.value) {
    throw new Error('Instant is only available when both zones are in the same city.')
  }
  const surchargeInput = (value: string, label: string) => {
    if (value === '') return 0
    const amount = Number(value)
    if (!Number.isFinite(amount) || amount < 0) throw new Error(`${label} must be zero or more.`)
    return amount
  }
  const sameDaySurchargeValue = surchargeInput(routeForm.sameDaySurcharge, 'Same-day surcharge')
  const instantSurchargeValue = surchargeInput(routeForm.instantSurcharge, 'Instant surcharge')
  if (routeForm.sameDaySurchargeType === 'percent' && sameDaySurchargeValue > 100) {
    throw new Error('Same-day percent surcharge cannot be more than 100%.')
  }
  if (routeForm.instantSurchargeType === 'percent' && instantSurchargeValue > 100) {
    throw new Error('Instant percent surcharge cannot be more than 100%.')
  }
  const sameDayPrice = price + surchargeMinor(price, routeForm.sameDaySurchargeType, sameDaySurchargeValue)
  const instantPrice = price + surchargeMinor(price, routeForm.instantSurchargeType, instantSurchargeValue)
  const serviceOptions: Array<Record<string, unknown>> = [{
    speed: 'standard',
    price_minor: price,
    surcharge_type: 'flat',
    surcharge_value: 0,
    delivery_hours: deliveryHours,
    cutoff_time: routeForm.standardCutoff.trim() || null,
    status: 'active',
  }]
  if (routeForm.sameDayEnabled) {
    serviceOptions.push({
      speed: 'same_day',
      price_minor: sameDayPrice,
      surcharge_type: routeForm.sameDaySurchargeType,
      surcharge_value: sameDaySurchargeValue,
      delivery_hours: nonNegativeNumber(routeForm.sameDayHours, 'Same-day hours', 0) || null,
      cutoff_time: routeForm.sameDayCutoff.trim() || null,
      status: 'active',
    })
  }
  if (routeForm.instantEnabled) {
    serviceOptions.push({
      speed: 'instant',
      price_minor: instantPrice,
      surcharge_type: routeForm.instantSurchargeType,
      surcharge_value: instantSurchargeValue,
      delivery_hours: nonNegativeNumber(routeForm.instantHours, 'Instant hours', 0) || null,
      cutoff_time: routeForm.instantCutoff.trim() || null,
      status: 'active',
    })
  }
  const sizeTiers = routeForm.sizeTiers
    .filter((tier) => tier.enabled)
    .map((tier) => {
      const extra = nonNegativeMoney(tier.extraCharge, `${tier.label} extra charge`)
      const dimension = (value: string, label: string) => {
        if (value === '') return null
        const amount = Number(value)
        if (!Number.isFinite(amount) || amount <= 0) throw new Error(`${tier.label} ${label} must be a positive number.`)
        return amount
      }
      return {
        label: tier.label,
        extra_charge_minor: extra,
        max_length_cm: dimension(tier.maxLength, 'max length'),
        max_width_cm: dimension(tier.maxWidth, 'max width'),
        max_height_cm: dimension(tier.maxHeight, 'max height'),
      }
    })
  const distanceKm = routeForm.distanceKm === '' ? null : nonNegativeNumber(routeForm.distanceKm, 'Distance', 0)
  if (distanceKm !== null && distanceKm <= 0) throw new Error('Distance must be a positive number when filled.')
  const codFeeType = routeForm.codFeeType
  let codFeeMinor = 0
  let codFeePercent = 0
  if (routeForm.codFee !== '') {
    if (codFeeType === 'percent') {
      codFeePercent = nonNegativeNumber(routeForm.codFee, 'Cash on delivery percent', 0)
      if (codFeePercent > 100) throw new Error('Cash on delivery percent cannot be more than 100%.')
    } else {
      codFeeMinor = nonNegativeMoney(routeForm.codFee, 'Cash on delivery fee')
    }
  }
  const returnFeeMinor = nonNegativeMoney(routeForm.returnFee, 'Return fee')
  const pickupFeeMinor = routeForm.pickupAvailable ? nonNegativeMoney(routeForm.pickupFee, 'Pickup fee') : 0
  const dropoffDiscountMinor = routeForm.dropoffAvailable
    ? nonNegativeMoney(routeForm.dropoffDiscount, 'Hub drop-off discount')
    : 0
  const maxWeight = routeForm.maxWeight === '' ? null : nonNegativeNumber(routeForm.maxWeight, 'Max weight', 0)
  const capacity = Math.round(nonNegativeNumber(routeForm.capacity, 'Bookings per day', 0))
  const body = {
    from_zone_id: routeForm.from,
    to_zone_id: routeForm.to,
    price_minor: price,
    included_weight_kg: included,
    additional_weight_fee_minor: additional,
    pickup_available: routeForm.pickupAvailable,
    dropoff_available: routeForm.dropoffAvailable,
    pickup_fee_minor: pickupFeeMinor,
    hub_dropoff_discount_minor: dropoffDiscountMinor,
    estimated_pickup_hours: pickupHours,
    estimated_delivery_hours: deliveryHours,
    pickup_window_unit: routeForm.pickupUnit,
    delivery_window_unit: routeForm.deliveryUnit,
    dropoff_branch_id: routeForm.branchId || null,
    status: routeForm.status,
    max_weight_kg: maxWeight,
    capacity_per_day: capacity,
    restricted_items: routeForm.restricted.split(',').map((item) => item.trim()).filter(Boolean),
    size_tiers: sizeTiers,
    volumetric_weight_enabled: routeForm.volumetricWeight,
    distance_km: distanceKm,
    cod_fee_type: codFeeType,
    cod_fee_minor: codFeeMinor,
    cod_fee_percent: codFeePercent,
    return_fee_minor: returnFeeMinor,
    effective_from: routeForm.effectiveFrom || null,
    service_options: serviceOptions,
  }
  const fromZone = zoneById(routeForm.from)
  const toZone = zoneById(routeForm.to)
  const summary = {
    title: `${fromZone ? zoneLabel(fromZone) : 'From'} → ${toZone ? zoneLabel(toZone) : 'To'}`,
    base: formatMinor(price),
    included: `${included} kg included`,
    extra: `${formatMinor(additional)} per extra kg`,
    pickup: pickupHours === null ? 'No pickup window set' : `Pickup ${routeForm.pickupHours} ${unitLabel(routeForm.pickupUnit)}`,
    delivery: deliveryHours === null ? 'No delivery window set' : `Delivery ${routeForm.deliveryHours} ${unitLabel(routeForm.deliveryUnit)}`,
    speed: [
      routeForm.sameDayEnabled ? `Same-day: ${formatMinor(sameDayPrice)}` : '',
      routeForm.instantEnabled ? `Instant: ${formatMinor(instantPrice)}` : '',
    ].filter(Boolean).join(', ') || 'Standard only',
    modes: [
      routeForm.pickupAvailable ? 'Pickup from customer' : '',
      routeForm.dropoffAvailable ? 'Drop-off at hub' : '',
    ].filter(Boolean).join(' and '),
    extras: [
      routeForm.pickupAvailable && pickupFeeMinor ? `Pickup fee ${formatMinor(pickupFeeMinor)}` : '',
      routeForm.dropoffAvailable && dropoffDiscountMinor ? `Hub discount ${formatMinor(dropoffDiscountMinor)}` : '',
      distanceKm ? `${distanceKm} km` : '',
      sizeTiers.length ? `${sizeTiers.length} size tier${sizeTiers.length === 1 ? '' : 's'}` : '',
      routeForm.volumetricWeight ? 'Volumetric weight on' : '',
    ].filter(Boolean).join(', ') || 'No extra fees',
  }
  return { body, summary }
}

function saveRoute() {
  error.value = ''
  notice.value = ''
  try {
    const { body, summary } = buildRoutePayload()
    pendingLegsBody.value = buildLegsPayload()
    pendingRouteBody.value = body
    pendingRouteSummary.value = summary
    summaryOpen.value = true
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Check the route details.'
  }
}

async function confirmSaveRoute() {
  if (!pendingRouteBody.value) return
  savingRoute.value = true
  error.value = ''
  const wasEditing = Boolean(routeForm.id)
  try {
    let savedId = routeForm.id
    if (routeForm.id) {
      await api(`/companies/me/zone-routes/${routeForm.id}`, { method: 'PUT', body: pendingRouteBody.value })
    } else {
      const created = await api<{ route: { id: string } }>('/companies/me/zone-routes', { method: 'POST', body: pendingRouteBody.value })
      savedId = created.route?.id ?? ''
    }
    // Legs are saved after the route exists. Turning the toggle off on a route
    // that had legs clears them and returns it to a normal single-leg route.
    const shouldSaveLegs = (legsEnabled.value || hadLegs.value) && savedId && partnersAvailable.value
    if (shouldSaveLegs) {
      try {
        await api(`/companies/me/zone-routes/${savedId}/legs`, {
          method: 'PUT',
          body: pendingLegsBody.value ?? { legs: [] },
        })
      } catch (legCause) {
        summaryOpen.value = false
        pendingRouteBody.value = null
        pendingLegsBody.value = null
        if (!wasEditing) routeForm.id = savedId
        const response = await api<{ routes: ZoneRoute[] }>('/companies/me/zone-routes')
        routes.value = response.routes ?? []
        await loadRouteLegs(savedId)
        const savedRouteID = savedId
        routeForm.id = savedRouteID
        error.value = `The route was saved, but the legs were not: ${apiErrorMessage(legCause, 'check the legs and save again.')}`
        return
      }
    }
    if (legsEnabled.value && savedId) await loadRouteLegs(savedId)
    notice.value = wasEditing ? 'Route updated.' : 'Route added.'
    summaryOpen.value = false
    pendingRouteBody.value = null
    pendingLegsBody.value = null
    const response = await api<{ routes: ZoneRoute[] }>('/companies/me/zone-routes')
    routes.value = response.routes ?? []
    if (wasEditing) resetRouteForm()
  } catch (cause) {
    summaryOpen.value = false
    error.value = apiErrorMessage(cause, 'Could not save that route.')
  } finally {
    savingRoute.value = false
  }
}

function openBulkSetup() {
  bulkForm.originId = routeForm.from || zones.value[0]?.id || ''
  bulkForm.price = routeForm.basePrice || ''
  bulkForm.pickupAvailable = true
  bulkForm.dropoffAvailable = hasHub.value
  bulkOpen.value = true
  selectBulkCandidates()
}

function selectBulkCandidates() {
  bulkSelected.value = bulkCandidates.value.filter((item) => !item.route).map((item) => item.zone.id)
}

function toggleBulkZone(zoneId: string) {
  bulkSelected.value = bulkSelected.value.includes(zoneId)
    ? bulkSelected.value.filter((id) => id !== zoneId)
    : [...bulkSelected.value, zoneId]
}

async function createBulkRoutes() {
  error.value = ''
  notice.value = ''
  if (!bulkForm.originId) {
    error.value = 'Choose the origin zone.'
    return
  }
  let price: number | null
  try {
    price = positiveMoney(bulkForm.price, 'Default price')
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Enter a default price.'
    return
  }
  if (!bulkSelected.value.length) {
    error.value = 'Pick at least one destination zone.'
    return
  }
  if (bulkForm.dropoffAvailable && !hasHub.value) {
    error.value = 'Add a hub before accepting drop-offs.'
    return
  }
  bulkSaving.value = true
  const problems: string[] = []
  let created = 0
  try {
    for (const zoneId of bulkSelected.value) {
      const zone = zoneById(zoneId)
      try {
        await api('/companies/me/zone-routes', {
          method: 'POST',
          body: {
            from_zone_id: bulkForm.originId,
            to_zone_id: zoneId,
            price_minor: price,
            included_weight_kg: 5,
            additional_weight_fee_minor: 0,
            pickup_available: bulkForm.pickupAvailable,
            dropoff_available: bulkForm.dropoffAvailable,
            status: 'active',
          },
        })
        created++
      } catch (cause) {
        problems.push(`${zone ? zoneLabel(zone) : 'Zone'}: ${apiErrorMessage(cause, 'could not be added')}`)
      }
    }
    const response = await api<{ routes: ZoneRoute[] }>('/companies/me/zone-routes')
    routes.value = response.routes ?? []
    notice.value = `${created} route${created === 1 ? '' : 's'} added.`
    if (problems.length) error.value = problems.slice(0, 3).join(' ')
    else bulkOpen.value = false
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not create those routes.')
  } finally {
    bulkSaving.value = false
  }
}

function routeForCell(fromId: string, toId: string) {
  return routes.value.find((route) => route.from_zone_id === fromId && route.to_zone_id === toId)
}

function openMatrixCell(fromId: string, toId: string) {
  if (fromId === toId) return
  const existing = routeForCell(fromId, toId)
  if (existing) editRoute(existing)
  else startNewRoute(fromId, toId)
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

watch(() => bulkForm.originId, () => selectBulkCandidates())

async function toggleRoute(route: ZoneRoute) {
  error.value = ''
  try {
    const status = route.status === 'active' ? 'inactive' : 'active'
    await api(`/companies/me/zone-routes/${route.id}/status`, {
      method: 'PATCH',
      body: { status },
    })
    route.status = status
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not update that route.')
  }
}

async function removeRoute(route: ZoneRoute) {
  if (!(await confirm({
    title: 'Delete this route?',
    message: `${route.from_lga}, ${route.from_state} → ${route.to_lga}, ${route.to_state} will stop appearing in the marketplace.`,
    confirmLabel: 'Delete route',
    danger: true,
  }))) return
  error.value = ''
  try {
    await api(`/companies/me/zone-routes/${route.id}`, { method: 'DELETE' })
    routes.value = routes.value.filter((item) => item.id !== route.id)
    if (routeForm.id === route.id) resetRouteForm()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not delete that route.')
  }
}

onMounted(load)
</script>

<template>
  <div class="dash-page space-y-5">
    <header class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-[-0.04em]">Zones & Routes</h1>
        <p class="mt-1 max-w-[640px] text-[12.5px] text-ink-900/65">
          Add the LGAs you serve and publish a price for each direction. The marketplace only matches active routes.
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-[11px] font-semibold">
        <span class="text-ink-900/55">{{ zones.length }} zones</span>
        <span class="text-ink-900/55">{{ activeRoutes }} active routes</span>
        <button
          type="button"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/12 bg-white px-3 text-ink-900/75 transition hover:border-ink-900/25 hover:text-ink-900 disabled:opacity-50"
          :disabled="!canCreate || !zones.length"
          @click="openBulkSetup"
        >
          <Plus :size="14" /> Routes from a zone
        </button>
        <button
          type="button"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/12 bg-white px-3 text-ink-900/75 transition hover:border-ink-900/25 hover:text-ink-900 disabled:opacity-50"
          :disabled="!canCreate || importing"
          @click="importInput?.click()"
        >
          <Loader2 v-if="importing" :size="14" class="animate-spin" />
          <Upload v-else :size="14" />
          {{ importing ? 'Importing…' : 'Import CSV' }}
        </button>
        <button
          type="button"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/12 bg-white px-3 text-ink-900/75 transition hover:border-ink-900/25 hover:text-ink-900 disabled:opacity-50"
          :disabled="loading"
          @click="exportCsv"
        >
          <Download :size="14" /> Export CSV
        </button>
        <input ref="importInput" type="file" accept=".csv,text/csv" class="hidden" @change="onImportFile" />
      </div>
    </header>

    <p v-if="error" role="alert" class="flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12.5px] font-medium text-red-700">
      <CircleAlert :size="15" class="mt-0.5 shrink-0" /> {{ error }}
    </p>
    <p v-if="notice" class="rounded-xl border border-success-200 bg-success-50 px-3.5 py-2.5 text-[12.5px] font-medium text-success-700">
      {{ notice }}
    </p>

    <div v-if="loading" class="flex items-center gap-2 py-10 text-[13px] text-ink-900/50">
      <Loader2 :size="16" class="animate-spin" /> Loading your coverage…
    </div>

    <div v-else class="grid gap-4 lg:grid-cols-[0.9fr_1.1fr]">
      <section class="rounded-xl border border-ink-900/10 bg-white p-4">
        <div class="flex items-center gap-2">
          <span class="flex size-9 items-center justify-center rounded-xl bg-brand-50 text-brand-700"><MapPin :size="16" /></span>
          <div>
            <h2 class="text-[14px] font-semibold">Service zones</h2>
            <p class="text-[11px] text-ink-900/55">LGAs where you pick up or deliver.</p>
          </div>
        </div>

        <div class="mt-4 grid gap-2 sm:grid-cols-2">
          <label>
            <span :class="labelClass">State</span>
            <select v-model="zoneForm.state" :class="fieldClass" @change="loadLgas(zoneForm.state)">
              <option value="" disabled>Choose a state</option>
              <option v-for="state in states" :key="state" :value="state">{{ state }}</option>
            </select>
          </label>
          <label>
            <span :class="labelClass">LGA</span>
            <select :value="zoneForm.lga" :class="fieldClass" :disabled="!lgas.length" @change="selectLga(($event.target as HTMLSelectElement).value)">
              <option value="" disabled>Choose an LGA</option>
              <option v-for="lga in lgas" :key="lga" :value="lga">{{ lga }}</option>
            </select>
          </label>
        </div>
        <label class="mt-3 block">
          <span :class="labelClass">Neighbourhood (optional)</span>
          <input
            v-model="zoneForm.areaName"
            :class="fieldClass"
            list="provider-area-options"
            maxlength="120"
            placeholder="e.g. Ariaria"
            :disabled="!zoneForm.geoZoneId"
          />
          <datalist id="provider-area-options">
            <option v-for="area in areaSuggestions" :key="area.id" :value="area.name" />
          </datalist>
          <span class="mt-1.5 block text-[11px] leading-snug text-ink-900/60">
            Leave blank to cover the whole LGA. A neighbourhood zone is more specific than its LGA, so when both exist the neighbourhood price wins for parcels in that neighbourhood.
          </span>
        </label>
        <p v-if="zoneOverlapWarning" class="mt-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-[11.5px] leading-snug text-amber-900">
          {{ zoneOverlapWarning }}
        </p>
        <button
          type="button"
          class="mt-3 inline-flex min-h-11 w-full items-center justify-center gap-1.5 rounded-full bg-accent-500 px-3.5 py-2.5 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
          :disabled="!canCreate || savingZone || !zoneForm.geoZoneId"
          @click="addZone"
        >
          <Loader2 v-if="savingZone" :size="14" class="animate-spin" />
          <Plus v-else :size="14" />
          Add zone
        </button>

        <div v-if="!zones.length" class="mt-4 rounded-xl border border-dashed border-ink-900/15 px-3 py-6 text-center text-[12px] text-ink-900/50">
          No zones yet. Add your first LGA to start publishing routes.
        </div>
        <ul v-else class="mt-4 space-y-2">
          <li v-for="zone in visibleZones" :key="zone.id" class="flex items-center justify-between gap-2 rounded-xl border border-ink-900/8 bg-canvas/60 px-3 py-2.5">
            <div class="min-w-0">
              <p class="truncate text-[12.5px] font-semibold">{{ zone.geo_name || zone.lga }}</p>
              <p class="text-[11px] text-ink-900/55">
                {{ zone.geo_name && zone.geo_name !== zone.lga ? `${zone.lga}, ` : '' }}{{ zone.state }}
              </p>
            </div>
            <button
              type="button"
              class="flex size-11 shrink-0 items-center justify-center rounded-lg text-ink-900/45 transition hover:bg-red-50 hover:text-red-600 disabled:opacity-30"
              :disabled="!canUpdate"
              aria-label="Remove zone"
              @click="removeZone(zone)"
            >
              <Trash2 :size="14" />
            </button>
          </li>
        </ul>
        <button
          v-if="hiddenZoneCount"
          type="button"
          class="mt-2 flex min-h-11 w-full items-center justify-center gap-1 rounded-xl border border-ink-900/10 bg-canvas/60 px-3 text-[11.5px] font-semibold text-ink-900/65 transition hover:border-ink-900/20 hover:text-ink-900"
          :aria-expanded="zonesExpanded"
          @click="zonesExpanded = !zonesExpanded"
        >
          <ChevronUp v-if="zonesExpanded" :size="14" />
          <ChevronDown v-else :size="14" />
          {{ zonesExpanded ? 'Show fewer zones' : `Show all ${zoneOptions.length} zones (+${hiddenZoneCount})` }}
        </button>
      </section>

      <section class="rounded-xl border border-ink-900/10 bg-white p-4">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="flex size-9 items-center justify-center rounded-xl bg-accent-50 text-accent-800"><Route :size="16" /></span>
            <div>
              <h2 class="text-[14px] font-semibold">{{ routeForm.id ? 'Edit route' : 'New directional route' }}</h2>
              <p class="text-[11px] text-ink-900/55">Reverse routes are priced separately.</p>
            </div>
          </div>
          <button v-if="routeForm.id" type="button" class="flex size-11 items-center justify-center rounded-lg text-ink-900/50 hover:bg-canvas" aria-label="Cancel editing" @click="resetRouteForm">
            <X :size="16" />
          </button>
        </div>

        <div class="mt-4 grid gap-2.5 sm:grid-cols-[1fr_auto_1fr] sm:items-end">
          <label>
            <span :class="labelClass">From zone</span>
            <select v-model="routeForm.from" :class="fieldClass">
              <option value="" disabled>From</option>
              <option v-for="zone in zoneOptions" :key="zone.id" :value="zone.id">{{ zoneLabel(zone) }}</option>
            </select>
          </label>
          <span class="hidden pb-2.5 text-ink-900/35 sm:block"><ArrowRight :size="15" /></span>
          <label>
            <span :class="labelClass">To zone</span>
            <select v-model="routeForm.to" :class="fieldClass">
              <option value="" disabled>To</option>
              <option v-for="zone in zoneOptions" :key="zone.id" :value="zone.id">{{ zoneLabel(zone) }}</option>
            </select>
          </label>
        </div>

        <div class="mt-2.5 grid gap-2.5 sm:grid-cols-2">
          <label>
            <span :class="labelClass">Base price (₦)</span>
            <input v-model="routeForm.basePrice" :class="fieldClass" type="number" min="0" step="0.01" placeholder="5000" inputmode="decimal" />
          </label>
          <label>
            <span :class="labelClass">Distance (km, optional)</span>
            <input v-model="routeForm.distanceKm" :class="fieldClass" type="number" min="0" step="0.1" placeholder="e.g. 12" inputmode="decimal" />
          </label>
        </div>
        <p v-if="pricePerKmMinor !== null" class="mt-1.5 text-[11.5px] text-ink-900/60">
          Base price is {{ formatMinor(pricePerKmMinor) }} per km.
        </p>

        <div class="mt-2.5 grid gap-2.5 sm:grid-cols-2">
          <label>
            <span :class="labelClass">Included weight (kg)</span>
            <input v-model="routeForm.includedWeight" :class="fieldClass" type="number" min="0" max="500" step="0.1" placeholder="5" inputmode="decimal" />
          </label>
          <label>
            <span :class="labelClass">Extra per kg (₦)</span>
            <input v-model="routeForm.additionalFee" :class="fieldClass" type="number" min="0" step="0.01" placeholder="250" inputmode="decimal" />
          </label>
        </div>

        <div class="mt-3 grid gap-2 rounded-xl border border-ink-900/8 bg-canvas/60 p-3">
          <label class="flex cursor-pointer items-start gap-2.5">
            <input v-model="routeForm.pickupAvailable" type="checkbox" class="mt-1 size-4 accent-accent-500" />
            <span>
              <span class="block text-[12px] font-semibold text-ink-900">Pick up from customer</span>
              <span class="block text-[11px] leading-snug text-ink-900/60">Rider collects at the sender’s verified pin.</span>
            </span>
          </label>
          <label v-if="routeForm.pickupAvailable" class="block">
            <span :class="labelClass">Pickup fee (₦)</span>
            <input v-model="routeForm.pickupFee" :class="fieldClass" type="number" min="0" step="0.01" placeholder="0" inputmode="decimal" />
            <span class="mt-1 block text-[11px] leading-snug text-ink-900/55">Added only when the rider collects from the customer.</span>
          </label>

          <label class="flex items-start gap-2.5" :class="hasHub ? 'cursor-pointer' : 'cursor-not-allowed opacity-60'">
            <input
              v-model="routeForm.dropoffAvailable"
              type="checkbox"
              class="mt-1 size-4 accent-accent-500"
              :disabled="!hasHub"
            />
            <span>
              <span class="block text-[12px] font-semibold text-ink-900">Accept drop-off at hub</span>
              <span class="block text-[11px] leading-snug text-ink-900/60">
                <template v-if="hasHub">Sender brings the parcel to your hub.</template>
                <template v-else>
                  Add a hub first.
                  <NuxtLink to="/dashboard/company/branches" class="font-semibold text-accent-700 underline dark:text-accent-400">Go to hubs</NuxtLink>
                </template>
              </span>
            </span>
          </label>
          <label v-if="routeForm.dropoffAvailable && hasHub" class="block">
            <span :class="labelClass">Hub drop-off discount (₦)</span>
            <input v-model="routeForm.dropoffDiscount" :class="fieldClass" type="number" min="0" step="0.01" placeholder="0" inputmode="decimal" />
            <span class="mt-1 block text-[11px] leading-snug text-ink-900/55">Taken off the route price when the sender brings the parcel to the hub.</span>
          </label>
        </div>

        <div class="mt-3 grid gap-2.5 sm:grid-cols-2">
          <div class="min-w-0">
            <label for="route-pickup-window" :class="labelClass">Pickup window</label>
            <div class="flex min-w-0 items-center gap-2">
              <input
                id="route-pickup-window"
                v-model="routeForm.pickupHours"
                :class="fieldBaseClass + ' min-w-0 flex-1'"
                type="number"
                min="0"
                step="0.5"
                placeholder="e.g. 2"
                inputmode="decimal"
              />
              <select v-model="routeForm.pickupUnit" :class="fieldBaseClass + ' shrink-0'" aria-label="Pickup window unit">
                <option value="hours">Hours</option>
                <option value="days">Days</option>
                <option value="business_days">Business days</option>
              </select>
            </div>
          </div>
          <div class="min-w-0">
            <label for="route-delivery-window" :class="labelClass">Delivery window</label>
            <div class="flex min-w-0 items-center gap-2">
              <input
                id="route-delivery-window"
                v-model="routeForm.deliveryHours"
                :class="fieldBaseClass + ' min-w-0 flex-1'"
                type="number"
                min="0"
                step="0.5"
                placeholder="e.g. 48"
                inputmode="decimal"
              />
              <select v-model="routeForm.deliveryUnit" :class="fieldBaseClass + ' shrink-0'" aria-label="Delivery window unit">
                <option value="hours">Hours</option>
                <option value="days">Days</option>
                <option value="business_days">Business days</option>
              </select>
            </div>
          </div>
        </div>
        <p class="mt-1.5 text-[11px] leading-relaxed text-ink-900/55">
          Windows are saved in hours so sorting works the same across units. Leave blank if you do not want to promise one.
        </p>

        <div class="mt-3 rounded-xl border border-ink-900/8 bg-canvas/50 p-3">
          <div>
            <p class="text-[12px] font-semibold text-ink-900">Service options</p>
            <p class="text-[11px] leading-snug text-ink-900/60">Standard uses the base price. Faster options add a flat fee or a percent of the base price.</p>
          </div>

          <div class="mt-2.5 grid gap-2 sm:grid-cols-2">
            <label>
              <span :class="labelClass">Standard cutoff (optional)</span>
              <input v-model="routeForm.standardCutoff" :class="fieldClass" type="time" />
            </label>
            <p class="self-end pb-2.5 text-[11.5px] text-ink-900/65">Standard: {{ routeForm.basePrice ? formatMinor(basePriceMinor) : 'base price' }}</p>
          </div>

          <div class="mt-2.5 space-y-2">
            <div class="rounded-lg border border-ink-900/8 bg-white p-3">
              <label class="flex cursor-pointer items-start gap-2.5">
                <input v-model="routeForm.sameDayEnabled" type="checkbox" class="mt-1 size-4 accent-accent-500" />
                <span>
                  <span class="block text-[12px] font-semibold text-ink-900">Same-day</span>
                  <span class="block text-[11px] leading-snug text-ink-900/60">Faster than standard, for parcels that must move today.</span>
                </span>
              </label>
              <div v-if="routeForm.sameDayEnabled" class="mt-2.5 grid gap-2 sm:grid-cols-2">
                <label>
                  <span :class="labelClass">Surcharge type</span>
                  <select v-model="routeForm.sameDaySurchargeType" :class="fieldClass">
                    <option value="flat">Flat ₦</option>
                    <option value="percent">% of base price</option>
                  </select>
                </label>
                <label>
                  <span :class="labelClass">{{ routeForm.sameDaySurchargeType === 'percent' ? 'Surcharge (%)' : 'Surcharge (₦)' }}</span>
                  <input v-model="routeForm.sameDaySurcharge" :class="fieldClass" type="number" min="0" step="0.01" placeholder="500" inputmode="decimal" />
                </label>
                <label>
                  <span :class="labelClass">Delivery (hours)</span>
                  <input v-model="routeForm.sameDayHours" :class="fieldClass" type="number" min="0" max="2160" step="0.5" placeholder="e.g. 12" inputmode="decimal" />
                </label>
                <label>
                  <span :class="labelClass">Booking cutoff</span>
                  <input v-model="routeForm.sameDayCutoff" :class="fieldClass" type="time" />
                </label>
              </div>
              <p v-if="routeForm.sameDayEnabled" class="mt-2 text-[12px] font-semibold text-ink-900">
                Same-day: {{ formatMinor(sameDayPriceMinor) }}
              </p>
            </div>

            <div v-if="isIntracity" class="rounded-lg border border-ink-900/8 bg-white p-3">
              <label class="flex cursor-pointer items-start gap-2.5">
                <input v-model="routeForm.instantEnabled" type="checkbox" class="mt-1 size-4 accent-accent-500" />
                <span>
                  <span class="block text-[12px] font-semibold text-ink-900">Instant</span>
                  <span class="block text-[11px] leading-snug text-ink-900/60">Same-city delivery within hours.</span>
                </span>
              </label>
              <div v-if="routeForm.instantEnabled" class="mt-2.5 grid gap-2 sm:grid-cols-2">
                <label>
                  <span :class="labelClass">Surcharge type</span>
                  <select v-model="routeForm.instantSurchargeType" :class="fieldClass">
                    <option value="flat">Flat ₦</option>
                    <option value="percent">% of base price</option>
                  </select>
                </label>
                <label>
                  <span :class="labelClass">{{ routeForm.instantSurchargeType === 'percent' ? 'Surcharge (%)' : 'Surcharge (₦)' }}</span>
                  <input v-model="routeForm.instantSurcharge" :class="fieldClass" type="number" min="0" step="0.01" placeholder="1000" inputmode="decimal" />
                </label>
                <label>
                  <span :class="labelClass">Delivery (hours)</span>
                  <input v-model="routeForm.instantHours" :class="fieldClass" type="number" min="0" max="24" step="0.5" placeholder="e.g. 3" inputmode="decimal" />
                </label>
                <label>
                  <span :class="labelClass">Booking cutoff</span>
                  <input v-model="routeForm.instantCutoff" :class="fieldClass" type="time" />
                </label>
              </div>
              <p v-if="routeForm.instantEnabled" class="mt-2 text-[12px] font-semibold text-ink-900">
                Instant: {{ formatMinor(instantPriceMinor) }}
              </p>
            </div>
            <p v-else class="text-[11px] text-ink-900/55">Instant is available when both zones are in the same LGA.</p>
          </div>
        </div>

        <div class="mt-2.5 grid gap-2.5 sm:grid-cols-3">
          <label>
            <span :class="labelClass">Max package weight (kg)</span>
            <input v-model="routeForm.maxWeight" :class="fieldClass" type="number" min="0" max="500" step="0.1" placeholder="No limit" inputmode="decimal" />
          </label>
          <label>
            <span :class="labelClass">Bookings per day</span>
            <input v-model="routeForm.capacity" :class="fieldClass" type="number" min="0" step="1" placeholder="No limit" inputmode="numeric" />
          </label>
          <label>
            <span :class="labelClass">Restricted items</span>
            <input v-model="routeForm.restricted" :class="fieldClass" type="text" placeholder="e.g. food, jewelry" />
          </label>
        </div>

        <label v-if="branches.length" class="mt-2.5 block">
          <span :class="labelClass">Drop-off hub (optional)</span>
          <select v-model="routeForm.branchId" :class="fieldClass">
            <option value="">No specific hub</option>
            <option v-for="branch in branches" :key="branch.id" :value="branch.id">
              {{ branch.name }}: {{ branch.address }}, {{ branch.city }}
            </option>
          </select>
          <span class="mt-1 block text-[11px] leading-snug text-ink-900/55">
            Shown to customers on drop-off quotes as the exact hub where they hand the parcel over.
          </span>
        </label>

        <details class="mt-3 rounded-xl border border-ink-900/8 bg-canvas/50 p-3">
          <summary class="flex min-h-11 cursor-pointer list-none items-center justify-between gap-2 text-[12px] font-semibold text-ink-900">
            More options
            <span class="text-[11px] font-normal text-ink-900/55">Size tiers, COD, returns, price date</span>
          </summary>
          <div class="mt-2 space-y-3">
            <div>
              <p class="text-[12px] font-semibold text-ink-900">Size tiers</p>
              <p class="mt-1 text-[11px] leading-snug text-ink-900/55">Turn on a tier to add its charge when the package fits its maximum dimensions. Leave dimensions blank to match any size.</p>
              <div class="mt-2 space-y-2">
                <div v-for="tier in routeForm.sizeTiers" :key="tier.label" class="rounded-lg border border-ink-900/8 bg-white p-2.5">
                  <label class="flex cursor-pointer items-center gap-2.5">
                    <input v-model="tier.enabled" type="checkbox" class="size-4 accent-accent-500" />
                    <span class="text-[12px] font-semibold text-ink-900">{{ tier.label }}</span>
                  </label>
                  <div v-if="tier.enabled" class="mt-2 grid gap-2 sm:grid-cols-2">
                    <label>
                      <span :class="labelClass">Extra charge (₦)</span>
                      <input v-model="tier.extraCharge" :class="fieldClass" type="number" min="0" step="0.01" placeholder="0" inputmode="decimal" />
                    </label>
                    <label>
                      <span :class="labelClass">Max L × W × H (cm)</span>
                      <div class="grid grid-cols-3 gap-1.5">
                        <input v-model="tier.maxLength" :class="fieldClass" type="number" min="0" step="0.1" placeholder="L" aria-label="Max length cm" inputmode="decimal" />
                        <input v-model="tier.maxWidth" :class="fieldClass" type="number" min="0" step="0.1" placeholder="W" aria-label="Max width cm" inputmode="decimal" />
                        <input v-model="tier.maxHeight" :class="fieldClass" type="number" min="0" step="0.1" placeholder="H" aria-label="Max height cm" inputmode="decimal" />
                      </div>
                    </label>
                  </div>
                </div>
              </div>
              <label class="mt-2 flex cursor-pointer items-start gap-2.5">
                <input v-model="routeForm.volumetricWeight" type="checkbox" class="mt-1 size-4 accent-accent-500" />
                <span>
                  <span class="block text-[12px] font-semibold text-ink-900">Use volumetric weight</span>
                  <span class="block text-[11px] leading-snug text-ink-900/60">Compare actual weight with L × W × H ÷ 5000 and charge the higher weight.</span>
                </span>
              </label>
            </div>

            <div class="grid gap-2 sm:grid-cols-2">
              <label>
                <span :class="labelClass">Cash on delivery fee</span>
                <div class="flex gap-2">
                  <select v-model="routeForm.codFeeType" :class="fieldClass + ' w-[110px] shrink-0'">
                    <option value="flat">Flat ₦</option>
                    <option value="percent">% of base</option>
                  </select>
                  <input v-model="routeForm.codFee" :class="fieldClass" type="number" min="0" step="0.01" :placeholder="routeForm.codFeeType === 'percent' ? 'e.g. 2' : '0'" inputmode="decimal" />
                </div>
              </label>
              <label>
                <span :class="labelClass">Failed delivery / return fee (₦)</span>
                <input v-model="routeForm.returnFee" :class="fieldClass" type="number" min="0" step="0.01" placeholder="0" inputmode="decimal" />
              </label>
              <label>
                <span :class="labelClass">Insurance / declared value fee</span>
                <input :class="fieldClass" type="text" disabled placeholder="Coming soon" />
                <span class="mt-1 block text-[11px] text-ink-900/55">Coming soon.</span>
              </label>
              <label>
                <span :class="labelClass">Effective date for price changes</span>
                <input v-model="routeForm.effectiveFrom" :class="fieldClass" type="date" />
                <span class="mt-1 block text-[11px] leading-snug text-ink-900/55">Existing bookings keep the price they were quoted.</span>
              </label>
            </div>
          </div>
        </details>

        <div class="mt-3 rounded-xl border border-ink-900/10 bg-canvas/40 p-3">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <p class="text-[12px] font-semibold">Multi-leg route</p>
              <p class="text-[11px] leading-relaxed text-ink-900/55">Hand parts of this route to partner carriers. Partner costs never change the customer price. After booking, the shipment keeps its own copy of these legs.</p>
            </div>
            <label v-if="partnersAvailable" class="inline-flex shrink-0 items-center gap-2 text-[11.5px] font-semibold">
              <input type="checkbox" :checked="legsEnabled" class="size-4 accent-accent-500" @change="toggleLegs" />
              Multi-leg
            </label>
            <span v-else class="shrink-0 text-[10.5px] text-ink-900/45">Partner carriers are not enabled.</span>
          </div>

          <template v-if="legsEnabled && partnersAvailable">
            <p v-if="!routeForm.from || !routeForm.to" class="mt-2 rounded-lg border border-accent-200 bg-accent-50 px-2.5 py-2 text-[11px] text-accent-800">Choose the from and to zones first. Legs start at the origin and end at the destination.</p>
            <div v-else class="mt-3 space-y-2.5">
              <div v-for="(leg, index) in routeLegs" :key="index" class="rounded-lg border border-ink-900/10 bg-white p-3">
                <div class="flex items-start justify-between gap-2">
                  <p class="text-[11.5px] font-semibold">
                    Leg {{ index + 1 }}
                    <span class="font-normal text-ink-900/50">· {{ legStartLabel(index) }} → {{ legIsLast(index) ? destLabelForForm() : (leg.to_label || 'Choose city') }}</span>
                  </p>
                  <button v-if="routeLegs.length > 2" type="button" class="flex size-8 shrink-0 items-center justify-center rounded-md text-ink-900/45 hover:bg-canvas" aria-label="Remove leg" @click="removeLeg(index)">
                    <X :size="14" />
                  </button>
                </div>
                <div class="mt-2 grid gap-2 sm:grid-cols-2">
                  <label>
                    <span :class="labelClass">Starts at</span>
                    <input :value="legStartLabel(index)" :class="fieldClass" type="text" disabled />
                  </label>
                  <label v-if="!legIsLast(index)">
                    <span :class="labelClass">Destination state</span>
                    <select :value="leg.to_state" :class="fieldClass" @change="onLegStateSelect(index, $event)">
                      <option value="" disabled>State</option>
                      <option v-for="state in states" :key="state" :value="state">{{ state }}</option>
                    </select>
                  </label>
                  <label v-if="!legIsLast(index)">
                    <span :class="labelClass">Destination city (LGA)</span>
                    <select v-model="leg.to_geo_zone_id" :class="fieldClass" @change="onLegZoneChange(index)">
                      <option value="" disabled>LGA</option>
                      <option v-for="zone in (legZonesByState[leg.to_state] || [])" :key="zone.id" :value="zone.id">{{ zone.lga }}</option>
                    </select>
                  </label>
                  <label v-else>
                    <span :class="labelClass">Ends at</span>
                    <input :value="destLabelForForm()" :class="fieldClass" type="text" disabled />
                  </label>
                  <label>
                    <span :class="labelClass">Operator</span>
                    <select v-model="leg.operator_type" :class="fieldClass" @change="leg.operator_type === 'self' ? (leg.partner_id = '') : null">
                      <option value="self">Own fleet</option>
                      <option value="partner">Partner carrier</option>
                    </select>
                  </label>
                  <label v-if="leg.operator_type === 'partner'">
                    <span :class="labelClass">Partner</span>
                    <select v-model="leg.partner_id" :class="fieldClass">
                      <option value="" disabled>Choose partner</option>
                      <option v-for="partner in activePartners" :key="partner.id" :value="partner.id">{{ partner.name }}</option>
                    </select>
                    <span v-if="!activePartners.length" class="mt-1 block text-[10.5px] text-accent-700">No active partners yet. Add one on the Partners page first.</span>
                  </label>
                  <label>
                    <span :class="labelClass">Agreed leg cost (₦)</span>
                    <input v-model="leg.agreed_cost" :class="fieldClass" type="number" min="0" step="0.01" placeholder="0" inputmode="decimal" />
                  </label>
                  <label>
                    <span :class="labelClass">Estimated duration (hours)</span>
                    <input v-model="leg.duration_hours" :class="fieldClass" type="number" min="0" max="720" step="0.25" placeholder="e.g. 10" inputmode="decimal" />
                  </label>
                  <label>
                    <span :class="labelClass">Handover buffer (hours)</span>
                    <input v-model="leg.buffer_hours" :class="fieldClass" type="number" min="0" max="720" step="0.25" placeholder="e.g. 2" inputmode="decimal" />
                  </label>
                  <label>
                    <span :class="labelClass">Tracking mode</span>
                    <select v-model="leg.tracking_mode" :class="fieldClass">
                      <option value="provider_reported">Provider reported (you enter updates)</option>
                      <option value="reference_only">Reference only (partner waybill + link)</option>
                    </select>
                  </label>
                  <template v-if="legIsLast(index)">
                    <label>
                      <span :class="labelClass">Pickup address (optional)</span>
                      <input v-model="leg.pickup_address" :class="fieldClass" type="text" maxlength="300" placeholder="Leave blank to use the partner's handover address" />
                    </label>
                    <label>
                      <span :class="labelClass">Pickup hours (optional)</span>
                      <input v-model="leg.pickup_hours" :class="fieldClass" type="text" maxlength="120" placeholder="e.g. Mon–Sat, 8:00–18:00" />
                    </label>
                    <p class="text-[10.5px] leading-relaxed text-ink-900/50 sm:col-span-2">
                      <template v-if="leg.operator_type === 'partner'">Collection point for this partner: its handover address, or the manual address above. A manual address is required for your own fleet on the final leg.</template>
                      <template v-else>Your own fleet runs the final leg, so a pickup address is required.</template>
                    </p>
                  </template>
                </div>
              </div>

              <button type="button" class="inline-flex min-h-10 items-center gap-1.5 rounded-lg border border-ink-900/12 bg-white px-3 py-2 text-[11px] font-semibold text-ink-900/70 hover:border-ink-900/25 hover:text-ink-900" @click="addLeg">
                <Plus :size="13" /> Add leg before the final leg
              </button>

              <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-ink-900/10 bg-white px-3 py-2.5 text-[11.5px]">
                <span>Total leg cost: <b>{{ formatMinor(legsTotalCostMinor) }}</b> · Delivery window: <b>{{ hoursLabel(legsWindowHours) }}</b></span>
                <span :class="legsBaseMarginMinor < 0 ? 'font-semibold text-red-600' : 'text-ink-900/60'">Base price margin: {{ formatMinor(legsBaseMarginMinor) }}</span>
              </div>
              <p v-if="legsBaseMarginMinor < 0" class="flex items-start gap-1.5 rounded-lg border border-red-200 bg-red-50 px-2.5 py-2 text-[11px] text-red-700">
                <CircleAlert :size="13" class="mt-0.5 shrink-0" />
                Warning: negative margin. The base price is lower than the total leg cost. You can still save the route.
              </p>
              <p v-if="(legsMeta?.warnings || []).includes('negative_margin')" class="flex items-start gap-1.5 rounded-lg border border-accent-200 bg-accent-50 px-2.5 py-2 text-[11px] text-accent-800">
                <CircleAlert :size="13" class="mt-0.5 shrink-0" />
                Saved route warning: one or more service options sell for less than the total leg cost.
              </p>
              <div v-if="legsMeta?.margins?.length" class="overflow-hidden rounded-lg border border-ink-900/10 bg-white">
                <div v-for="margin in legsMeta.margins" :key="margin.speed" class="flex items-center justify-between gap-2 border-b border-ink-900/8 px-3 py-1.5 text-[11px] last:border-b-0">
                  <span class="capitalize">{{ margin.speed.replace('_', ' ') }}</span>
                  <span :class="margin.negative ? 'font-semibold text-red-600' : 'font-medium'">Sell {{ formatMinor(margin.sell_price_minor) }} · Margin {{ formatMinor(margin.margin_minor) }}</span>
                </div>
              </div>
            </div>
          </template>
        </div>

        <div class="mt-3 flex flex-wrap items-end gap-2.5">
          <label class="min-w-[140px] flex-1">
            <span :class="labelClass">Status</span>
            <select v-model="routeForm.status" :class="fieldClass">
              <option value="active">Active</option>
              <option value="inactive">Inactive</option>
            </select>
          </label>
          <button
            type="button"
            class="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-full bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
            :disabled="!canCreate || savingRoute"
            @click="saveRoute"
          >
            <Save :size="14" />
            {{ routeForm.id ? 'Review changes' : 'Review route' }}
          </button>
        </div>
      </section>
    </div>

    <section v-if="!loading" class="overflow-hidden rounded-xl border border-ink-900/10 bg-white">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-ink-900/8 px-4 py-3">
        <div>
          <h2 class="text-[14px] font-semibold">Your routes</h2>
          <p class="text-[11px] text-ink-900/55">Customers see only active routes in the matching direction.</p>
        </div>
        <div class="flex items-center gap-2">
          <div class="flex rounded-lg border border-ink-900/10 bg-canvas p-0.5 text-[11px] font-semibold">
            <button
              type="button"
              class="inline-flex min-h-11 items-center gap-1.5 rounded-md px-3 transition"
              :class="viewMode === 'list' ? 'bg-white text-ink-900 shadow-sm' : 'text-ink-900/55 hover:text-ink-900'"
              @click="viewMode = 'list'"
            >
              <List :size="13" /> List
            </button>
            <button
              type="button"
              class="inline-flex min-h-11 items-center gap-1.5 rounded-md px-3 transition"
              :class="viewMode === 'matrix' ? 'bg-white text-ink-900 shadow-sm' : 'text-ink-900/55 hover:text-ink-900'"
              @click="viewMode = 'matrix'"
            >
              <Grid3x3 :size="13" /> Price matrix
            </button>
          </div>
          <span class="text-[11px] font-semibold text-ink-900/55">{{ routes.length }} routes</span>
        </div>
      </div>

      <div v-if="!sortedRoutes.length && viewMode === 'list'" class="px-4 py-10 text-center text-[12.5px] text-ink-900/55">
        No routes yet. Add at least one direction to appear in marketplace searches.
      </div>

      <div v-if="sortedRoutes.length && viewMode === 'list'" class="overflow-x-auto">
        <table class="w-full min-w-[720px] text-left text-[12px]">
          <thead class="bg-canvas/60 text-[10px] font-bold text-ink-900/55">
            <tr>
              <th class="px-4 py-2.5">Direction</th>
              <th class="px-4 py-2.5">Base price</th>
              <th class="px-4 py-2.5">Weight</th>
              <th class="px-4 py-2.5">Status</th>
              <th class="px-4 py-2.5 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-ink-900/6">
            <tr v-for="route in sortedRoutes" :key="route.id" class="align-middle">
              <td class="px-4 py-3">
                <p class="font-semibold">{{ routePlace(route.from_zone_name, route.from_lga) }} <span class="px-1 text-ink-900/35">→</span> {{ routePlace(route.to_zone_name, route.to_lga) }}</p>
                <p class="text-[11px] text-ink-900/55">{{ route.from_state }} → {{ route.to_state }}</p>
                <p v-if="route.dropoff_branch_name" class="mt-0.5 text-[10.5px] text-ink-900/55">
                  Drop-off hub: {{ route.dropoff_branch_name }}<template v-if="route.dropoff_branch_address">, {{ route.dropoff_branch_address }}</template>
                </p>
                <p class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] font-semibold">
                  <span v-if="route.pickup_available" class="text-success-700">Pickup</span>
                  <span v-if="route.dropoff_available" class="text-brand-700">Drop-off</span>
                  <span v-if="!route.pickup_available && !route.dropoff_available" class="text-red-600">No service mode</span>
                </p>
                <p v-if="route.estimated_pickup_hours || route.estimated_delivery_hours" class="mt-0.5 text-[10.5px] text-ink-900/55">
                  {{ [hoursLabel(route.estimated_pickup_hours) && `${hoursLabel(route.estimated_pickup_hours)} pickup`, hoursLabel(route.estimated_delivery_hours) && `${hoursLabel(route.estimated_delivery_hours)} delivery`].filter(Boolean).join(', ') }}
                </p>
                <p v-if="route.service_options?.length" class="mt-1 flex flex-wrap gap-1 text-[10px] font-semibold">
                  <span v-for="option in route.service_options" :key="option.id" class="rounded-md bg-ink-900/5 px-1.5 py-0.5 text-ink-900/65">
                    {{ option.speed.replace('_', '-') }} {{ formatMinor(option.price_minor) }}<template v-if="option.cutoff_time">, by {{ option.cutoff_time }}</template>
                  </span>
                </p>
                <p v-if="route.pickup_fee_minor || route.hub_dropoff_discount_minor || route.distance_km" class="mt-0.5 text-[10.5px] text-ink-900/55">
                  {{ [route.pickup_fee_minor ? `Pickup fee ${formatMinor(route.pickup_fee_minor)}` : '', route.hub_dropoff_discount_minor ? `Hub discount ${formatMinor(route.hub_dropoff_discount_minor)}` : '', route.distance_km ? `${route.distance_km} km` : ''].filter(Boolean).join(', ') }}
                </p>
                <p v-if="route.capacity_per_day || route.max_weight_kg" class="mt-0.5 text-[10.5px] text-ink-900/55">
                  <template v-if="route.max_weight_kg">Up to {{ route.max_weight_kg }} kg</template>
                  <template v-if="route.capacity_per_day">, {{ route.capacity_per_day }}/day</template>
                </p>
              </td>
              <td class="px-4 py-3 font-semibold tabular-nums">{{ formatMinor(route.price_minor) }}</td>
              <td class="px-4 py-3 text-ink-900/70">
                {{ route.included_weight_kg }} kg included
                <span class="block text-[11px] text-ink-900/55">{{ formatMinor(route.additional_weight_fee_minor) }}/extra kg</span>
              </td>
              <td class="px-4 py-3">
                <button
                  type="button"
                  class="min-h-9 rounded-md px-2.5 py-0.5 text-[10.5px] font-semibold disabled:opacity-50"
                  :class="route.status === 'active' ? 'bg-success-100 text-success-700' : 'bg-canvas text-ink-900/55'"
                  :disabled="!canUpdate"
                  @click="toggleRoute(route)"
                >
                  {{ route.status }}
                </button>
              </td>
              <td class="px-4 py-3">
                <div class="flex items-center justify-end gap-1">
                  <button type="button" class="flex size-11 items-center justify-center rounded-lg text-ink-900/50 hover:bg-canvas hover:text-ink-900 disabled:opacity-30" :disabled="!canCreate" :aria-label="`Duplicate route`" title="Duplicate route" @click="duplicateRoute(route)">
                    <Copy :size="14" />
                  </button>
                  <button type="button" class="flex size-11 items-center justify-center rounded-lg text-ink-900/50 hover:bg-canvas hover:text-ink-900 disabled:opacity-30" :disabled="!canCreate" :aria-label="`Create reverse route`" title="Create reverse route" @click="reverseRoute(route)">
                    <ArrowLeftRight :size="14" />
                  </button>
                  <button type="button" class="flex size-11 items-center justify-center rounded-lg text-ink-900/50 hover:bg-canvas hover:text-ink-900 disabled:opacity-30" :disabled="!canUpdate" aria-label="Edit route" title="Edit route" @click="editRoute(route)">
                    <Pencil :size="14" />
                  </button>
                  <button type="button" class="flex size-11 items-center justify-center rounded-lg text-ink-900/45 hover:bg-red-50 hover:text-red-600 disabled:opacity-30" :disabled="!canUpdate" aria-label="Delete route" title="Delete route" @click="removeRoute(route)">
                    <Trash2 :size="14" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="viewMode === 'matrix'" class="overflow-x-auto">
        <div v-if="!zoneOptions.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/55">
          Add zones first to see the price matrix.
        </div>
        <table v-else class="border-separate border-spacing-0 text-[11.5px]">
          <thead>
            <tr>
              <th class="sticky left-0 z-10 border-b border-r border-ink-900/10 bg-white px-3 py-2 text-left font-semibold text-ink-900/65">From \ To</th>
              <th v-for="zone in zoneOptions" :key="zone.id" class="border-b border-ink-900/10 bg-canvas/60 px-3 py-2 text-left font-semibold text-ink-900/65">
                {{ zoneLabel(zone) }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="from in zoneOptions" :key="from.id">
              <th class="sticky left-0 z-10 border-b border-r border-ink-900/10 bg-white px-3 py-2 text-left font-semibold text-ink-900/70">
                {{ zoneLabel(from) }}
              </th>
              <td v-for="to in zoneOptions" :key="to.id" class="border-b border-ink-900/8 p-1">
                <button
                  v-if="from.id !== to.id"
                  type="button"
                  class="flex min-h-11 w-full min-w-[112px] items-center justify-between gap-1 rounded-lg px-2.5 text-left transition hover:border-accent-400 disabled:cursor-not-allowed disabled:opacity-40"
                  :class="routeForCell(from.id, to.id) ? 'border border-ink-900/10 bg-white' : 'border border-dashed border-ink-900/15 bg-canvas/40 text-ink-900/55'"
                  :disabled="!canCreate && !canUpdate"
                  @click="openMatrixCell(from.id, to.id)"
                >
                  <template v-if="routeForCell(from.id, to.id)">
                    <span class="font-semibold tabular-nums text-ink-900">{{ formatMinor(routeForCell(from.id, to.id)!.price_minor) }}</span>
                    <span v-if="routeForCell(from.id, to.id)!.status === 'inactive'" class="text-[10px] text-ink-900/50">inactive</span>
                  </template>
                  <span v-else class="font-semibold text-accent-700">Add</span>
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="summaryOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-ink-950/45 p-4" role="dialog" aria-modal="true" aria-labelledby="route-summary-title" @click.self="summaryOpen = false">
      <div class="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-xl border border-ink-900/10 bg-white p-5 shadow-xl">
        <h2 id="route-summary-title" class="text-[16px] font-semibold tracking-tight">Check this route before saving</h2>
        <p class="mt-1 text-[12px] text-ink-900/60">Confirm the details below, or go back and edit.</p>
        <div class="mt-4 rounded-xl border border-ink-900/8 bg-canvas/60 p-4">
          <p class="text-[14px] font-semibold">{{ pendingRouteSummary.title }}</p>
          <dl class="mt-3 space-y-2 text-[12px]">
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Base price</dt><dd class="font-semibold tabular-nums">{{ pendingRouteSummary.base }}</dd></div>
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Weight</dt><dd class="font-medium">{{ pendingRouteSummary.included }}, {{ pendingRouteSummary.extra }}</dd></div>
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Modes</dt><dd class="text-right font-medium">{{ pendingRouteSummary.modes }}</dd></div>
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Pickup</dt><dd class="text-right font-medium">{{ pendingRouteSummary.pickup }}</dd></div>
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Delivery</dt><dd class="text-right font-medium">{{ pendingRouteSummary.delivery }}</dd></div>
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Service options</dt><dd class="text-right font-medium">{{ pendingRouteSummary.speed }}</dd></div>
            <div class="flex justify-between gap-3"><dt class="text-ink-900/55">Extra fees</dt><dd class="text-right font-medium">{{ pendingRouteSummary.extras }}</dd></div>
          </dl>
        </div>
        <div class="mt-4 flex flex-col gap-2 sm:flex-row sm:justify-end">
          <button type="button" class="inline-flex min-h-11 items-center justify-center rounded-xl border border-ink-900/12 bg-white px-4 text-[12.5px] font-semibold text-ink-900 transition hover:border-ink-900/25" @click="summaryOpen = false">
            Go back and edit
          </button>
          <button type="button" class="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-full bg-accent-500 px-4 text-[12.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50" :disabled="savingRoute" @click="confirmSaveRoute">
            <Loader2 v-if="savingRoute" :size="14" class="animate-spin" />
            <Check v-else :size="14" />
            {{ savingRoute ? 'Saving…' : 'Confirm and save' }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="bulkOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-ink-950/45 p-4" role="dialog" aria-modal="true" aria-labelledby="bulk-title" @click.self="bulkOpen = false">
      <div class="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-xl border border-ink-900/10 bg-white p-5 shadow-xl">
        <h2 id="bulk-title" class="text-[16px] font-semibold tracking-tight">Create routes from one zone</h2>
        <p class="mt-1 text-[12px] text-ink-900/60">Pick the origin and a default price, review the destinations, then create the routes.</p>
        <div class="mt-4 grid gap-2.5 sm:grid-cols-2">
          <label>
            <span :class="labelClass">Origin zone</span>
            <select v-model="bulkForm.originId" :class="fieldClass">
              <option value="" disabled>Choose a zone</option>
              <option v-for="zone in zoneOptions" :key="zone.id" :value="zone.id">{{ zoneLabel(zone) }}</option>
            </select>
          </label>
          <label>
            <span :class="labelClass">Default price (₦)</span>
            <input v-model="bulkForm.price" :class="fieldClass" type="number" min="0" step="0.01" placeholder="5000" inputmode="decimal" />
          </label>
        </div>
        <div class="mt-3 flex flex-wrap gap-4 text-[12px] font-medium">
          <label class="flex cursor-pointer items-center gap-2">
            <input v-model="bulkForm.pickupAvailable" type="checkbox" class="size-4 accent-accent-500" /> Pickup
          </label>
          <label class="flex items-center gap-2" :class="hasHub ? 'cursor-pointer' : 'cursor-not-allowed opacity-60'">
            <input v-model="bulkForm.dropoffAvailable" type="checkbox" class="size-4 accent-accent-500" :disabled="!hasHub" /> Drop-off at hub
          </label>
        </div>
        <div class="mt-3 max-h-64 overflow-y-auto rounded-xl border border-ink-900/8">
          <p v-if="!bulkForm.originId" class="px-3 py-6 text-center text-[12px] text-ink-900/55">Choose an origin zone first.</p>
          <p v-else-if="!bulkCandidates.length" class="px-3 py-6 text-center text-[12px] text-ink-900/55">There are no other zones yet.</p>
          <ul v-else class="divide-y divide-ink-900/8">
            <li v-for="item in bulkCandidates" :key="item.zone.id">
              <label class="flex min-h-11 cursor-pointer items-center gap-3 px-3 py-2 text-[12px]">
                <input type="checkbox" class="size-4 accent-accent-500" :checked="bulkSelected.includes(item.zone.id)" :disabled="Boolean(item.route)" @change="toggleBulkZone(item.zone.id)" />
                <span class="min-w-0 flex-1 truncate">{{ zoneLabel(item.zone) }}</span>
                <span v-if="item.route" class="text-[10.5px] font-semibold text-ink-900/45">Already exists</span>
                <span v-else-if="bulkForm.price" class="text-[10.5px] font-semibold tabular-nums text-ink-900/65">{{ formatMinor(nairaToMinor(bulkForm.price) ?? 0) }}</span>
              </label>
            </li>
          </ul>
        </div>
        <div class="mt-4 flex flex-col gap-2 sm:flex-row sm:justify-end">
          <button type="button" class="inline-flex min-h-11 items-center justify-center rounded-xl border border-ink-900/12 bg-white px-4 text-[12.5px] font-semibold text-ink-900 transition hover:border-ink-900/25" @click="bulkOpen = false">
            Cancel
          </button>
          <button type="button" class="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-full bg-accent-500 px-4 text-[12.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50" :disabled="bulkSaving || !bulkSelected.length" @click="createBulkRoutes">
            <Loader2 v-if="bulkSaving" :size="14" class="animate-spin" />
            <Plus v-else :size="14" />
            {{ bulkSaving ? 'Creating…' : `Create ${bulkSelected.length} route${bulkSelected.length === 1 ? '' : 's'}` }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
