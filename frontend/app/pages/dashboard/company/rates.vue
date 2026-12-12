<script setup lang="ts">
import {
  ArrowRight,
  ChevronDown,
  ChevronUp,
  CircleAlert,
  Download,
  Loader2,
  MapPin,
  Pencil,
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
  service_options: RouteServiceOption[]
  status: 'active' | 'inactive'
}

interface RouteServiceOption {
  id: string
  speed: 'instant' | 'same_day' | 'standard'
  price_minor: number
  delivery_hours: number | null
  cutoff_time: string | null
  status: 'active' | 'inactive'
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
  // Number inputs bind values as numbers, not strings.
  pickupHours: '' as string | number,
  deliveryHours: '' as string | number,
  branchId: '',
  status: 'active' as 'active' | 'inactive',
  sameDayEnabled: false,
  sameDaySurcharge: '',
  sameDayHours: '' as string | number,
  sameDayCutoff: '',
  instantEnabled: false,
  instantSurcharge: '',
  instantHours: '' as string | number,
  instantCutoff: '',
  standardCutoff: '',
  maxWeight: '' as string | number,
  capacity: '' as string | number,
  restricted: '',
})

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
const fieldClass =
  'w-full rounded-xl border border-ink-900/12 bg-canvas px-3.5 py-2.5 text-[13px] font-medium text-ink-900 transition placeholder:text-ink-900/35 hover:border-ink-900/25 focus:border-accent-500 disabled:cursor-not-allowed disabled:opacity-60'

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
  const pickupHours = parseOptionalHours(values.pickup_hours ?? '', 720)
  const deliveryHours = parseOptionalHours(values.delivery_hours ?? '', 2160)
  const status = (values.status || 'active').toLowerCase()
  if (status !== 'active' && status !== 'inactive') {
    throw new Error('status must be active or inactive.')
  }
  let branchId: string | null = null
  const branchName = values.dropoff_branch ?? ''
  if (branchName) {
    const branch = branches.value.find(
      (item) => normalizeName(item.name).toLowerCase() === branchName.toLowerCase(),
    )
    if (branch) branchId = branch.id
    else problems.push(`Row ${line}: drop-off branch "${branchName}" was not found; imported without a hub.`)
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
    notice.value = `Import finished: ${summary.join(' · ')}.`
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
      '',
      '',
      '',
      '',
      '',
      '',
      '',
      '',
      '',
      '',
      '',
      '',
    ])
  }
  for (const route of sortedRoutes.value) {
    const from = zones.value.find((zone) => zone.id === route.from_zone_id)
    const to = zones.value.find((zone) => zone.id === route.to_zone_id)
    if (!from || !to) continue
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
    dropoffAvailable: true,
    pickupHours: '',
    deliveryHours: '',
    branchId: '',
    status: 'active',
    sameDayEnabled: false,
    sameDaySurcharge: '',
    sameDayHours: '',
    sameDayCutoff: '',
    instantEnabled: false,
    instantSurcharge: '',
    instantHours: '',
    instantCutoff: '',
    standardCutoff: '',
    maxWeight: '',
    capacity: '',
    restricted: '',
  })
}

function editRoute(route: ZoneRoute) {
  Object.assign(routeForm, {
    id: route.id,
    from: route.from_zone_id,
    to: route.to_zone_id,
    basePrice: minorToNaira(route.price_minor),
    includedWeight: String(route.included_weight_kg),
    additionalFee: minorToNaira(route.additional_weight_fee_minor),
    pickupAvailable: route.pickup_available,
    dropoffAvailable: route.dropoff_available,
    pickupHours: route.estimated_pickup_hours ? String(route.estimated_pickup_hours) : '',
    deliveryHours: route.estimated_delivery_hours ? String(route.estimated_delivery_hours) : '',
    branchId: route.dropoff_branch_id ?? '',
    status: route.status,
    sameDayEnabled: route.service_options.some((option) => option.speed === 'same_day'),
    sameDaySurcharge: minorToNaira(
      (route.service_options.find((option) => option.speed === 'same_day')?.price_minor ?? route.price_minor) - route.price_minor,
    ),
    sameDayHours: route.service_options.find((option) => option.speed === 'same_day')?.delivery_hours ?? '',
    sameDayCutoff: route.service_options.find((option) => option.speed === 'same_day')?.cutoff_time ?? '',
    instantEnabled: route.service_options.some((option) => option.speed === 'instant'),
    instantSurcharge: minorToNaira(
      (route.service_options.find((option) => option.speed === 'instant')?.price_minor ?? route.price_minor) - route.price_minor,
    ),
    instantHours: route.service_options.find((option) => option.speed === 'instant')?.delivery_hours ?? '',
    instantCutoff: route.service_options.find((option) => option.speed === 'instant')?.cutoff_time ?? '',
    standardCutoff: route.service_options.find((option) => option.speed === 'standard')?.cutoff_time ?? '',
    maxWeight: route.max_weight_kg ?? '',
    capacity: route.capacity_per_day || '',
    restricted: (route.restricted_items ?? []).join(', '),
  })
  notice.value = ''
  error.value = ''
}

async function saveRoute() {
  error.value = ''
  notice.value = ''
  const price = nairaToMinor(routeForm.basePrice)
  const additional = nairaToMinor(routeForm.additionalFee || 0)
  const included = Number(routeForm.includedWeight)
  const pickupHours = routeForm.pickupHours === '' ? null : Number(routeForm.pickupHours)
  const deliveryHours = routeForm.deliveryHours === '' ? null : Number(routeForm.deliveryHours)
  if (!routeForm.from || !routeForm.to) {
    error.value = 'Choose both the from and to zones.'
    return
  }
  if (price === null || additional === null || !Number.isFinite(included) || included < 0) {
    error.value = 'Enter a valid route price, included weight and additional weight fee.'
    return
  }
    if (!routeForm.pickupAvailable && !routeForm.dropoffAvailable) {
    error.value = 'Enable pickup, drop-off, or both for this route.'
    return
  }
  const sameDaySurcharge = nairaToMinor(routeForm.sameDaySurcharge || 0)
  const instantSurcharge = nairaToMinor(routeForm.instantSurcharge || 0)
  if (sameDaySurcharge === null || instantSurcharge === null || (routeForm.instantEnabled && !isIntracity.value)) {
    error.value = routeForm.instantEnabled && !isIntracity.value
      ? 'Instant is only available when both zones are in the same city.'
      : 'Enter valid surcharges for the faster options.'
    return
  }
  const serviceOptions = [{
    speed: 'standard',
    price_minor: price,
    delivery_hours: deliveryHours,
    cutoff_time: routeForm.standardCutoff.trim() || null,
    status: 'active',
  }]
  if (routeForm.sameDayEnabled) {
    serviceOptions.push({
      speed: 'same_day',
      price_minor: price + sameDaySurcharge,
      delivery_hours: routeForm.sameDayHours === '' ? null : Number(routeForm.sameDayHours),
      cutoff_time: routeForm.sameDayCutoff.trim() || null,
      status: 'active',
    })
  }
  if (routeForm.instantEnabled && isIntracity.value) {
    serviceOptions.push({
      speed: 'instant',
      price_minor: price + instantSurcharge,
      delivery_hours: routeForm.instantHours === '' ? null : Number(routeForm.instantHours),
      cutoff_time: routeForm.instantCutoff.trim() || null,
      status: 'active',
    })
  }
  const maxWeight = routeForm.maxWeight === '' ? null : Number(routeForm.maxWeight)
  const capacity = routeForm.capacity === '' ? 0 : Math.round(Number(routeForm.capacity))
  if (
    (pickupHours !== null && (!Number.isFinite(pickupHours) || pickupHours < 0)) ||
    (deliveryHours !== null && (!Number.isFinite(deliveryHours) || deliveryHours < 0))
  ) {
    error.value = 'Pickup and delivery windows must be zero or more hours.'
    return
  }
  savingRoute.value = true
  try {
    const body = {
      from_zone_id: routeForm.from,
      to_zone_id: routeForm.to,
      price_minor: price,
      included_weight_kg: included,
      additional_weight_fee_minor: additional,
      pickup_available: routeForm.pickupAvailable,
      dropoff_available: routeForm.dropoffAvailable,
      estimated_pickup_hours: pickupHours,
      estimated_delivery_hours: deliveryHours,
      dropoff_branch_id: routeForm.branchId || null,
      status: routeForm.status,
      max_weight_kg: maxWeight,
      capacity_per_day: capacity,
      restricted_items: routeForm.restricted.split(',').map((item) => item.trim()).filter(Boolean),
      service_options: serviceOptions,
    }
    if (routeForm.id) {
      await api(`/companies/me/zone-routes/${routeForm.id}`, { method: 'PUT', body })
      notice.value = 'Route updated.'
    } else {
      await api('/companies/me/zone-routes', { method: 'POST', body })
      notice.value = 'Route added.'
    }
    const response = await api<{ routes: ZoneRoute[] }>('/companies/me/zone-routes')
    routes.value = response.routes ?? []
    resetRouteForm()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not save that route.')
  } finally {
    savingRoute.value = false
  }
}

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
        <p class="text-[10px] font-bold tracking-[0.18em] text-accent-700 uppercase dark:text-accent-400">Coverage & pricing</p>
        <h1 class="mt-1 text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-[-0.04em]">Zones & Routes</h1>
        <p class="mt-1 max-w-[640px] text-[12.5px] text-ink-900/60">
          Add the LGAs you serve, then publish a price for each direction you cover. The marketplace only matches these active routes.
          You can also bulk-load coverage from a CSV, or export everything as a backup.
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-[11px] font-semibold">
        <span class="rounded-full border border-ink-900/10 bg-white px-3 py-1.5">{{ zones.length }} zones</span>
        <span class="rounded-full border border-ink-900/10 bg-white px-3 py-1.5">{{ activeRoutes }} active routes</span>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-full border border-ink-900/12 bg-white px-3 py-1.5 text-ink-900/70 transition hover:border-ink-900/25 hover:text-ink-900 disabled:opacity-50"
          :disabled="!canCreate || importing"
          title="Import zones and routes from a CSV file"
          @click="importInput?.click()"
        >
          <Loader2 v-if="importing" :size="13" class="animate-spin" />
          <Upload v-else :size="13" />
          {{ importing ? 'Importing…' : 'Import CSV' }}
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-full border border-ink-900/12 bg-white px-3 py-1.5 text-ink-900/70 transition hover:border-ink-900/25 hover:text-ink-900 disabled:opacity-50"
          :disabled="loading"
          title="Download your zones and routes as a CSV file"
          @click="exportCsv"
        >
          <Download :size="13" />
          Export CSV
        </button>
        <input
          ref="importInput"
          type="file"
          accept=".csv,text/csv"
          class="hidden"
          @change="onImportFile"
        />
      </div>
    </header>

    <p v-if="error" class="flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12.5px] font-medium text-red-700">
      <CircleAlert :size="15" class="mt-0.5 shrink-0" /> {{ error }}
    </p>
    <p v-if="notice" class="rounded-xl border border-success-200 bg-success-50 px-3.5 py-2.5 text-[12.5px] font-medium text-success-700">
      {{ notice }}
    </p>

    <div class="flex items-center gap-2 py-10 text-[13px] text-ink-900/50" v-if="loading">
      <Loader2 :size="16" class="animate-spin" /> Loading your coverage…
    </div>

    <div v-else class="grid gap-4 lg:grid-cols-[0.9fr_1.1fr]">
      <section class="rounded-2xl border border-ink-900/10 bg-white p-4">
        <div class="flex items-center gap-2">
          <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700"><MapPin :size="15" /></span>
          <div>
            <h2 class="text-[14px] font-semibold">Service zones</h2>
            <p class="text-[11px] text-ink-900/50">LGAs where you pick up or deliver.</p>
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
        <label class="mt-2 block">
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
          <span class="mt-1 block text-[10px] leading-snug text-ink-900/40">
            Leave blank to cover the whole LGA, or add a neighbourhood to price only that area.
          </span>
        </label>
        <button
          type="button"
          class="mt-3 inline-flex w-full items-center justify-center gap-1.5 rounded-xl bg-accent-500 px-3.5 py-2.5 text-[12px] font-semibold text-white transition hover:bg-accent-400 disabled:opacity-50"
          :disabled="!canCreate || savingZone || !zoneForm.geoZoneId"
          @click="addZone"
        >
          <Loader2 v-if="savingZone" :size="14" class="animate-spin" />
          <Plus v-else :size="14" />
          Add zone
        </button>

        <div v-if="!zones.length" class="mt-4 rounded-xl border border-dashed border-ink-900/15 px-3 py-6 text-center text-[12px] text-ink-900/45">
          No zones yet. Add your first LGA to start publishing routes.
        </div>
        <ul v-else class="mt-4 space-y-2">
          <li v-for="zone in visibleZones" :key="zone.id" class="flex items-center justify-between gap-2 rounded-xl border border-ink-900/8 bg-canvas/60 px-3 py-2.5">
            <div class="min-w-0">
              <p class="truncate text-[12.5px] font-semibold">{{ zone.geo_name || zone.lga }}</p>
              <p class="text-[10.5px] text-ink-900/45">
                {{ zone.geo_name && zone.geo_name !== zone.lga ? `${zone.lga} · ` : '' }}{{ zone.state }}
              </p>
            </div>
            <button
              type="button"
              class="flex size-7 shrink-0 items-center justify-center rounded-lg text-ink-900/40 transition hover:bg-red-50 hover:text-red-600 disabled:opacity-30"
              :disabled="!canUpdate"
              aria-label="Remove zone"
              @click="removeZone(zone)"
            >
              <Trash2 :size="13" />
            </button>
          </li>
        </ul>
        <button
          v-if="hiddenZoneCount"
          type="button"
          class="mt-2 flex w-full items-center justify-center gap-1 rounded-xl border border-ink-900/10 bg-canvas/60 px-3 py-2 text-[11.5px] font-semibold text-ink-900/60 transition hover:border-ink-900/20 hover:text-ink-900"
          :aria-expanded="zonesExpanded"
          @click="zonesExpanded = !zonesExpanded"
        >
          <ChevronUp v-if="zonesExpanded" :size="14" />
          <ChevronDown v-else :size="14" />
          {{ zonesExpanded ? 'Show fewer zones' : `Show all ${zoneOptions.length} zones (+${hiddenZoneCount})` }}
        </button>
      </section>

      <section class="rounded-2xl border border-ink-900/10 bg-white p-4">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="flex size-8 items-center justify-center rounded-xl bg-accent-100 text-accent-800"><Route :size="15" /></span>
            <div>
              <h2 class="text-[14px] font-semibold">{{ routeForm.id ? 'Edit route' : 'New directional route' }}</h2>
              <p class="text-[11px] text-ink-900/50">Reverse routes are priced separately.</p>
            </div>
          </div>
          <button v-if="routeForm.id" type="button" class="flex size-7 items-center justify-center rounded-lg text-ink-900/45 hover:bg-canvas" aria-label="Cancel editing" @click="resetRouteForm">
            <X :size="14" />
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
          <span class="hidden pb-2.5 text-ink-900/30 sm:block"><ArrowRight :size="15" /></span>
          <label>
            <span :class="labelClass">To zone</span>
            <select v-model="routeForm.to" :class="fieldClass">
              <option value="" disabled>To</option>
              <option v-for="zone in zoneOptions" :key="zone.id" :value="zone.id">{{ zoneLabel(zone) }}</option>
            </select>
          </label>
        </div>

        <div class="mt-2.5 grid gap-2.5 sm:grid-cols-3">
          <label>
            <span :class="labelClass">Base price (₦)</span>
            <input v-model="routeForm.basePrice" :class="fieldClass" type="number" min="0" step="0.01" placeholder="5000" />
          </label>
          <label>
            <span :class="labelClass">Included weight (kg)</span>
            <input v-model="routeForm.includedWeight" :class="fieldClass" type="number" min="0" max="500" step="0.1" placeholder="5" />
          </label>
          <label>
            <span :class="labelClass">Extra per kg (₦)</span>
            <input v-model="routeForm.additionalFee" :class="fieldClass" type="number" min="0" step="0.01" placeholder="250" />
          </label>
        </div>

        <div class="mt-2.5 grid gap-2 rounded-xl border border-ink-900/8 bg-canvas/60 p-2.5 sm:grid-cols-2">
          <label class="flex cursor-pointer items-start gap-2">
            <input v-model="routeForm.pickupAvailable" type="checkbox" class="mt-0.5 size-3.5 accent-accent-500" />
            <span>
              <span class="block text-[11px] font-semibold text-ink-900">Pick up from customer</span>
              <span class="block text-[10px] leading-snug text-ink-900/45">Rider collects at the sender’s verified pin.</span>
            </span>
          </label>
          <label class="flex cursor-pointer items-start gap-2">
            <input v-model="routeForm.dropoffAvailable" type="checkbox" class="mt-0.5 size-3.5 accent-accent-500" />
            <span>
              <span class="block text-[11px] font-semibold text-ink-900">Accept drop-off at hub</span>
              <span class="block text-[10px] leading-snug text-ink-900/45">Sender brings it to this zone’s hub.</span>
            </span>
          </label>
        </div>

        <div class="mt-2.5 grid gap-2.5 sm:grid-cols-2">
          <label>
            <span :class="labelClass">Pickup window (hours)</span>
            <input v-model="routeForm.pickupHours" :class="fieldClass" type="number" min="0" max="720" step="0.5" placeholder="e.g. 2" />
          </label>
          <label>
            <span :class="labelClass">Delivery window (hours)</span>
            <input v-model="routeForm.deliveryHours" :class="fieldClass" type="number" min="0" max="2160" step="0.5" placeholder="e.g. 48" />
          </label>
        </div>
        <p class="mt-1 text-[10px] leading-relaxed text-ink-900/40">
          These windows power the “pickup soonest” and “fastest delivery” sorts. Leave blank if you do not want to promise one.
        </p>

        <div class="mt-3 rounded-xl border border-ink-900/8 bg-canvas/50 p-3">
          <div class="flex items-center justify-between gap-2">
            <div>
              <p class="text-[11.5px] font-semibold text-ink-900">Service options</p>
              <p class="text-[10px] leading-snug text-ink-900/45">Standard uses the base price. Faster options add a surcharge.</p>
            </div>
            <span v-if="!isIntracity" class="rounded-full bg-ink-900/5 px-2 py-0.5 text-[9px] font-semibold text-ink-900/50">Instant is same-city only</span>
          </div>

          <div class="mt-2.5 grid gap-2 sm:grid-cols-2">
            <label>
              <span :class="labelClass">Standard cutoff (optional)</span>
              <input v-model="routeForm.standardCutoff" :class="fieldClass" type="time" />
            </label>
            <p class="self-end pb-2.5 text-[10.5px] text-ink-900/50">Standard price: {{ routeForm.basePrice ? `₦${routeForm.basePrice}` : 'base price' }}</p>
          </div>

          <div class="mt-2.5 rounded-lg border border-ink-900/8 bg-white p-2.5">
            <label class="flex cursor-pointer items-start gap-2">
              <input v-model="routeForm.sameDayEnabled" type="checkbox" class="mt-0.5 size-3.5 accent-accent-500" />
              <span>
                <span class="block text-[11px] font-semibold text-ink-900">Same-day</span>
                <span class="block text-[10px] leading-snug text-ink-900/45">Faster than standard, for parcels that must move today.</span>
              </span>
            </label>
            <div v-if="routeForm.sameDayEnabled" class="mt-2 grid gap-2 sm:grid-cols-3">
              <label>
                <span :class="labelClass">Surcharge (₦)</span>
                <input v-model="routeForm.sameDaySurcharge" :class="fieldClass" type="number" min="0" step="0.01" placeholder="500" />
              </label>
              <label>
                <span :class="labelClass">Delivery (hours)</span>
                <input v-model="routeForm.sameDayHours" :class="fieldClass" type="number" min="0" max="2160" step="0.5" placeholder="e.g. 12" />
              </label>
              <label>
                <span :class="labelClass">Booking cutoff</span>
                <input v-model="routeForm.sameDayCutoff" :class="fieldClass" type="time" />
              </label>
            </div>
          </div>

          <div v-if="isIntracity" class="mt-2 rounded-lg border border-ink-900/8 bg-white p-2.5">
            <label class="flex cursor-pointer items-start gap-2">
              <input v-model="routeForm.instantEnabled" type="checkbox" class="mt-0.5 size-3.5 accent-accent-500" />
              <span>
                <span class="block text-[11px] font-semibold text-ink-900">Instant</span>
                <span class="block text-[10px] leading-snug text-ink-900/45">Same-city delivery within hours.</span>
              </span>
            </label>
            <div v-if="routeForm.instantEnabled" class="mt-2 grid gap-2 sm:grid-cols-3">
              <label>
                <span :class="labelClass">Surcharge (₦)</span>
                <input v-model="routeForm.instantSurcharge" :class="fieldClass" type="number" min="0" step="0.01" placeholder="1000" />
              </label>
              <label>
                <span :class="labelClass">Delivery (hours)</span>
                <input v-model="routeForm.instantHours" :class="fieldClass" type="number" min="0" max="24" step="0.5" placeholder="e.g. 3" />
              </label>
              <label>
                <span :class="labelClass">Booking cutoff</span>
                <input v-model="routeForm.instantCutoff" :class="fieldClass" type="time" />
              </label>
            </div>
          </div>
        </div>

        <div class="mt-2.5 grid gap-2.5 sm:grid-cols-3">
          <label>
            <span :class="labelClass">Max package weight (kg)</span>
            <input v-model="routeForm.maxWeight" :class="fieldClass" type="number" min="0" max="500" step="0.1" placeholder="No limit" />
          </label>
          <label>
            <span :class="labelClass">Bookings per day</span>
            <input v-model="routeForm.capacity" :class="fieldClass" type="number" min="0" step="1" placeholder="No limit" />
          </label>
          <label>
            <span :class="labelClass">Restricted items</span>
            <input v-model="routeForm.restricted" :class="fieldClass" type="text" placeholder="e.g. food, jewelry" />
          </label>
        </div>
        <p class="mt-1 text-[10px] leading-relaxed text-ink-900/40">
          Leave weight or bookings per day at zero for no limit. Restricted items use the package categories, separated by commas.
        </p>

        <label v-if="branches.length" class="mt-2.5 block">
          <span :class="labelClass">Drop-off branch (optional)</span>
          <select v-model="routeForm.branchId" :class="fieldClass">
            <option value="">No specific branch</option>
            <option v-for="branch in branches" :key="branch.id" :value="branch.id">
              {{ branch.name }} — {{ branch.address }}, {{ branch.city }}
            </option>
          </select>
          <span class="mt-1 block text-[10px] leading-snug text-ink-900/40">
            Shown to customers on drop-off quotes as the exact hub where they hand the parcel over.
          </span>
        </label>

        <div class="mt-2.5 flex flex-wrap items-end gap-2.5">
          <label class="min-w-[140px] flex-1">
            <span :class="labelClass">Status</span>
            <select v-model="routeForm.status" :class="fieldClass">
              <option value="active">Active</option>
              <option value="inactive">Inactive</option>
            </select>
          </label>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 rounded-xl bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-white transition hover:bg-accent-400 disabled:opacity-50"
            :disabled="!canCreate || savingRoute"
            @click="saveRoute"
          >
            <Loader2 v-if="savingRoute" :size="14" class="animate-spin" />
            <Save v-else :size="14" />
            {{ routeForm.id ? 'Update route' : 'Add route' }}
          </button>
        </div>
      </section>
    </div>

    <section v-if="!loading" class="overflow-hidden rounded-2xl border border-ink-900/10 bg-white">
      <div class="flex items-center justify-between gap-2 border-b border-ink-900/8 px-4 py-3">
        <div>
          <h2 class="text-[14px] font-semibold">Your routes</h2>
          <p class="text-[11px] text-ink-900/50">Customers see only active routes in the matching direction.</p>
        </div>
        <span class="rounded-full bg-canvas px-2.5 py-1 text-[10.5px] font-semibold text-ink-900/55">{{ routes.length }}</span>
      </div>

      <div v-if="!sortedRoutes.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/45">
        No routes yet. Add at least one direction to appear in marketplace searches.
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[680px] text-left text-[12px]">
          <thead class="bg-canvas/60 text-[10px] font-bold tracking-[0.08em] text-ink-900/45 uppercase">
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
                <p class="font-semibold">{{ routePlace(route.from_zone_name, route.from_lga) }} <span class="px-1 text-ink-900/30">→</span> {{ routePlace(route.to_zone_name, route.to_lga) }}</p>
                <p class="text-[10.5px] text-ink-900/45">{{ route.from_state }} → {{ route.to_state }}</p>
                <p v-if="route.dropoff_branch_name" class="mt-0.5 text-[9.5px] text-ink-900/40">
                  Drop-off hub: {{ route.dropoff_branch_name }}<template v-if="route.dropoff_branch_address"> — {{ route.dropoff_branch_address }}</template>
                </p>
                <p class="mt-1 flex flex-wrap items-center gap-1 text-[9.5px] font-semibold">
                  <span v-if="route.pickup_available" class="rounded-full bg-success-50 px-1.5 py-0.5 text-success-700">Pickup</span>
                  <span v-if="route.dropoff_available" class="rounded-full bg-brand-50 px-1.5 py-0.5 text-brand-700">Drop-off</span>
                  <span v-if="!route.pickup_available && !route.dropoff_available" class="text-red-600">No service mode</span>
                </p>
                <p v-if="route.estimated_pickup_hours || route.estimated_delivery_hours" class="mt-0.5 text-[9.5px] text-ink-900/40">
                  {{ [hoursLabel(route.estimated_pickup_hours) && `${hoursLabel(route.estimated_pickup_hours)} pickup`, hoursLabel(route.estimated_delivery_hours) && `${hoursLabel(route.estimated_delivery_hours)} delivery`].filter(Boolean).join(' · ') }}
                </p>
                <p v-if="route.service_options?.length" class="mt-1 flex flex-wrap gap-1 text-[9.5px] font-semibold">
                  <span v-for="option in route.service_options" :key="option.id" class="rounded-full bg-ink-900/5 px-1.5 py-0.5 text-ink-900/60">
                    {{ option.speed.replace('_', '-') }} {{ formatMinor(option.price_minor) }}
                    <template v-if="option.cutoff_time"> · by {{ option.cutoff_time }}</template>
                  </span>
                </p>
                <p v-if="route.capacity_per_day || route.max_weight_kg" class="mt-0.5 text-[9.5px] text-ink-900/40">
                  <template v-if="route.max_weight_kg">Up to {{ route.max_weight_kg }} kg</template>
                  <template v-if="route.capacity_per_day"> · {{ route.capacity_per_day }}/day</template>
                </p>
              </td>
              <td class="px-4 py-3 font-semibold tabular-nums">{{ formatMinor(route.price_minor) }}</td>
              <td class="px-4 py-3 text-ink-900/65">
                {{ route.included_weight_kg }} kg included
                <span class="block text-[10.5px] text-ink-900/45">{{ formatMinor(route.additional_weight_fee_minor) }}/extra kg</span>
              </td>
              <td class="px-4 py-3">
                <button
                  type="button"
                  class="rounded-full px-2 py-0.5 text-[10px] font-semibold disabled:opacity-50"
                  :class="route.status === 'active' ? 'bg-success-100 text-success-700' : 'bg-canvas text-ink-900/50'"
                  :disabled="!canUpdate"
                  @click="toggleRoute(route)"
                >
                  {{ route.status }}
                </button>
              </td>
              <td class="px-4 py-3">
                <div class="flex items-center justify-end gap-1">
                  <button type="button" class="flex size-7 items-center justify-center rounded-lg text-ink-900/45 hover:bg-canvas hover:text-ink-900 disabled:opacity-30" :disabled="!canUpdate" aria-label="Edit route" @click="editRoute(route)">
                    <Pencil :size="13" />
                  </button>
                  <button type="button" class="flex size-7 items-center justify-center rounded-lg text-ink-900/40 hover:bg-red-50 hover:text-red-600 disabled:opacity-30" :disabled="!canUpdate" aria-label="Delete route" @click="removeRoute(route)">
                    <Trash2 :size="13" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
