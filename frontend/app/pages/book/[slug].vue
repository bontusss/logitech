<script setup lang="ts">
import {
  ArrowLeft,
  ArrowRight,
  BadgeCheck,
  Building2,
  Check,
  CheckCircle2,
  CircleAlert,
  Clock3,
  Copy,
  ExternalLink,
  Facebook,
  FileText,
  Gem,
  Globe,
  Headphones,
  Info,
  Instagram,
  Linkedin,
  Mail,
  MapPin,
  Package,
  Phone,
  Send,
  ShieldCheck,
  Shirt,
  Star,
  Twitter,
  Upload,
  UserPlus,
  UserRound,
  UtensilsCrossed,
  Weight,
  X,
} from 'lucide-vue-next'
import type { Component } from 'vue'
import type { BookingLocation } from '~/components/BookingLocationField.vue'
import type { OperatingHours } from '~/types/auth'

definePageMeta({ layout: false })

interface PublicBookingPage {
  booking_page: {
    slug: string
    headline: string | null
    description: string | null
  }
  company: {
    id: string
    name: string
    slug: string
    public_name: string
    business_email: string
    phone: string
    city: string | null
    state: string | null
    country: string
    currency: string
    operating_hours: OperatingHours
    description: string | null
    website_url: string | null
    instagram_url: string | null
    facebook_url: string | null
    twitter_url: string | null
    linkedin_url: string | null
    year_established: number | null
    photo_urls: string[]
    verified_at: string | null
    status: string
    founding_partner: boolean
  }
  branding: {
    logo_url: string | null
    primary_color: string
    secondary_color: string
    cover_image_url: string | null
  }
  item_categories: {
    accepted: string[]
    prohibited: string[]
  }
  subdomain: string
  branches: PublicBranch[]
  reviews: PublicReview[]
  review_summary: {
    review_count: number
    average_rating: number
  }
}

interface PublicBranch {
  id: string
  name: string
  address: string
  city: string
  state: string
  phone: string | null
  email: string
  operating_hours: OperatingHours
}

interface PublicReview {
  id: string
  reviewer_name: string
  rating: number
  comment: string
  created_at: string
}

interface RawServiceOption {
  id: string
  speed: 'instant' | 'same_day' | 'standard'
  price_minor: number
  delivery_hours: number | null
  cutoff_time: string | null
  status: 'active' | 'inactive'
}

interface RawZoneRoute {
  id: string
  service_options?: RawServiceOption[]
  price_minor: number
  included_weight_kg: number
  additional_weight_fee_minor: number
  pickup_available: boolean
  dropoff_available: boolean
  estimated_pickup_hours: number | null
  estimated_delivery_hours: number | null
  from_zone: { id: string; geo_zone_id?: string | null; name: string; state: string; lga: string }
  to_zone: { id: string; geo_zone_id?: string | null; name: string; state: string; lga: string }
  dropoff_branch_id?: string | null
  dropoff_branch_name?: string | null
  dropoff_branch_address?: string | null
  is_multi_leg?: boolean
  collection_point?: { name: string; address: string; hours?: string } | null
  legs?: { sequence: number; from: string; to: string }[]
}

interface PublicRoute {
  id: string
  origin_state: string
  origin_city: string
  origin_zone_name: string
  origin_geo_zone_id: string
  destination_state: string
  destination_city: string
  destination_zone_name: string
  destination_geo_zone_id: string
  origin_zone_id: string
  destination_zone_id: string
  dropoff_branch_name: string
  dropoff_branch_address: string
  price_minor: number
  included_weight_kg: number
  additional_weight_fee_minor: number
  pickup_available: boolean
  dropoff_available: boolean
  estimated_pickup_hours: number | null
  estimated_delivery_hours: number | null
  service_options: RawServiceOption[]
  is_multi_leg?: boolean
  collection_point?: { name: string; address: string; hours?: string } | null
  legs?: { sequence: number; from: string; to: string }[]
}

type BookingStep = 0 | 1 | 2 | 3 | 4
type PackageCategory = 'cloth' | 'electronics' | 'document' | 'food' | 'jewelry' | 'other'

const route = useRoute()
const config = useRuntimeConfig()
const origin = useRequestURL().origin
const slug = computed(() => String(route.params.slug ?? ''))
const apiBase = (config.public.apiBase as string) || '/api/v1'

function queryString(value: unknown) {
  const raw = Array.isArray(value) ? value[0] : value
  return typeof raw === 'string' ? raw.trim() : ''
}

// A quote from the landing search carries the matched zone and package so the
// booking page opens on the same route instead of starting from scratch.
const prefill = {
  destinationZoneId: queryString(route.query.destination_zone_id),
  destinationLga: queryString(route.query.destination_lga),
  destinationState: queryString(route.query.destination_state),
  originZoneId: queryString(route.query.origin_zone_id),
  originLga: queryString(route.query.origin_lga),
  originState: queryString(route.query.origin_state),
  weightKg: queryString(route.query.weight_kg),
  category: queryString(route.query.category),
  serviceMode: queryString(route.query.service_mode),
  handoverMethod: queryString(route.query.handover_method),
  serviceLevel: queryString(route.query.service_level),
  facilityId: queryString(route.query.facility_id),
  quoteReference: queryString(route.query.quote_reference),
  senderName: queryString(route.query.sender_name),
  senderPhone: queryString(route.query.sender_phone),
  receiverName: queryString(route.query.receiver_name),
  receiverPhone: queryString(route.query.receiver_phone),
  pickupAddress: queryString(route.query.pickup_address),
  pickupLatitude: queryString(route.query.pickup_latitude),
  pickupLongitude: queryString(route.query.pickup_longitude),
  dropoffAddress: queryString(route.query.dropoff_address),
  dropoffLatitude: queryString(route.query.dropoff_latitude),
  dropoffLongitude: queryString(route.query.dropoff_longitude),
  instructions: queryString(route.query.instructions),
}

const { data, error: pageLoadError, status } = await useAsyncData(
  () => `booking-page:${slug.value}`,
  () =>
    $fetch<PublicBookingPage>(`/public/book/${encodeURIComponent(slug.value)}`, {
      baseURL: apiBase,
    }),
  { watch: [slug] },
)
const { data: routeData, error: routeLoadError } = await useAsyncData(
  () => `booking-routes:${slug.value}`,
  () =>
    $fetch<{ routes: RawZoneRoute[] }>(`/public/book/${encodeURIComponent(slug.value)}/zone-routes`, {
      baseURL: apiBase,
    }),
  { watch: [slug], default: () => ({ routes: [] }) },
)

const company = computed(() => data.value?.company ?? null)
const isSuspended = computed(() => company.value?.status === 'suspended')
const branding = computed(() => data.value?.branding ?? null)
const primary = computed(() => /^#[0-9a-f]{6}$/i.test(branding.value?.primary_color ?? '')
  ? branding.value!.primary_color
  : '#2b4bff')
// White or navy text, whichever reads better on the provider's colour.
function readableOn(hex: string) {
  if (!/^#[0-9a-f]{6}$/i.test(hex)) return '#ffffff'
  const channel = (value: number) => {
    const c = value / 255
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  }
  const r = channel(parseInt(hex.slice(1, 3), 16))
  const g = channel(parseInt(hex.slice(3, 5), 16))
  const b = channel(parseInt(hex.slice(5, 7), 16))
  const luminance = 0.2126 * r + 0.7152 * g + 0.0722 * b
  return luminance > 0.4 ? '#16171a' : '#ffffff'
}

const onPrimary = computed(() => readableOn(primary.value))

const secondary = computed(() => /^#[0-9a-f]{6}$/i.test(branding.value?.secondary_color ?? '')
  ? branding.value!.secondary_color
  : '#10172b')
const displayName = computed(() => company.value?.public_name || company.value?.name || '')
const firstLetter = computed(() => Array.from(displayName.value.trim())[0]?.toLocaleUpperCase() || 'B')
const headline = computed(
  () => data.value?.booking_page.headline || `Book a delivery with ${displayName.value}`,
)
const description = computed(
  () => data.value?.booking_page.description || 'Choose a route, tell us about your package, and share where it needs to go.',
)
const location = computed(() =>
  [company.value?.city, company.value?.state, company.value?.country].filter(Boolean).join(', '),
)
const pageURL = computed(() => `${origin}/book/${data.value?.booking_page.slug || slug.value}`)
const phoneHref = computed(() => `tel:${(company.value?.phone || '').replace(/[^+\d]/g, '')}`)
const routes = computed<PublicRoute[]>(() =>
  (routeData.value?.routes ?? []).map((route) => ({
    id: route.id,
    origin_state: route.from_zone.state,
    origin_city: route.from_zone.lga,
    origin_zone_name: route.from_zone.name,
    origin_geo_zone_id: route.from_zone.geo_zone_id ?? '',
    destination_state: route.to_zone.state,
    destination_city: route.to_zone.lga,
    destination_zone_name: route.to_zone.name,
    destination_geo_zone_id: route.to_zone.geo_zone_id ?? '',
    origin_zone_id: route.from_zone.id,
    destination_zone_id: route.to_zone.id,
    dropoff_branch_name: route.dropoff_branch_name ?? '',
    dropoff_branch_address: route.dropoff_branch_address ?? '',
    price_minor: route.price_minor,
    included_weight_kg: route.included_weight_kg,
    additional_weight_fee_minor: route.additional_weight_fee_minor,
    pickup_available: route.pickup_available ?? true,
    dropoff_available: route.dropoff_available ?? true,
    estimated_pickup_hours: route.estimated_pickup_hours ?? null,
    estimated_delivery_hours: route.estimated_delivery_hours ?? null,
    service_options: route.service_options ?? [],
    is_multi_leg: route.is_multi_leg ?? false,
    collection_point: route.collection_point ?? null,
    legs: route.legs ?? [],
  })),
)
const branches = computed(() => data.value?.branches ?? [])
const reviews = ref<PublicReview[]>([])
const reviewSummary = ref({ review_count: 0, average_rating: 0 })
watch(
  data,
  (value) => {
    reviews.value = value?.reviews ?? []
    reviewSummary.value = value?.review_summary ?? { review_count: 0, average_rating: 0 }
  },
  { immediate: true },
)
const providerDescription = computed(() => company.value?.description || '')
const websiteHref = computed(() => company.value?.website_url || '')
const companyPhotos = computed(() => (company.value?.photo_urls ?? []).filter(Boolean))
const bannerImage = computed(() => branding.value?.cover_image_url || companyPhotos.value[0] || '')
const averageRating = computed(() =>
  reviewSummary.value.review_count > 0
    ? reviewSummary.value.average_rating.toFixed(1)
    : 'New',
)
const socialLinks = computed(() =>
  [
    { label: 'Instagram', href: company.value?.instagram_url ?? '', icon: Instagram },
    { label: 'Facebook', href: company.value?.facebook_url ?? '', icon: Facebook },
    { label: 'X', href: company.value?.twitter_url ?? '', icon: Twitter },
    { label: 'LinkedIn', href: company.value?.linkedin_url ?? '', icon: Linkedin },
  ].filter((link) => Boolean(link.href)),
)
const dayLabels = [
  { key: 'mon', label: 'Mon' },
  { key: 'tue', label: 'Tue' },
  { key: 'wed', label: 'Wed' },
  { key: 'thu', label: 'Thu' },
  { key: 'fri', label: 'Fri' },
  { key: 'sat', label: 'Sat' },
  { key: 'sun', label: 'Sun' },
]
const hasOperatingHours = computed(() => {
  const hours = company.value?.operating_hours
  return Boolean(hours && Object.keys(hours).length)
})
const operatingHoursRows = computed(() =>
  dayLabels
    .map((day) => {
      const entry = company.value?.operating_hours?.[day.key]
      return {
        ...day,
        closed: entry?.closed ?? !entry,
        open: entry?.open || '',
        close: entry?.close || '',
      }
    })
    .filter((row) => row.open || row.close || row.closed),
)
const serviceCoverage = computed(() => {
  const seen = new Set<string>()
  const items: string[] = []
  const add = (city: string | null | undefined, state: string | null | undefined) => {
    const label = [city, state].filter(Boolean).join(', ')
    if (!label || seen.has(label.toLowerCase())) return
    seen.add(label.toLowerCase())
    items.push(label)
  }
  for (const providerRoute of routes.value) {
    add(providerRoute.origin_city, providerRoute.origin_state)
    add(providerRoute.destination_city, providerRoute.destination_state)
  }
  for (const branch of branches.value) {
    add(branch.city, branch.state)
  }
  if (!items.length && company.value) {
    add(company.value.city, company.value.state)
  }
  return items.slice(0, 12)
})
const { user, fetchMe } = useAuth()
const signedIn = computed(() => Boolean(user.value))
const reviewOpen = ref(false)
const reviewSaving = ref(false)
const reviewError = ref('')
const reviewTurnstileToken = ref('')
const reviewTurnstile = ref<{ reset: () => void } | null>(null)
const reviewSuccess = ref(false)
const hoverRating = ref(0)
const reviewForm = reactive({ reviewerName: '', rating: 5, comment: '' })

function phoneHrefFor(value: string | null | undefined) {
  return `tel:${(value || '').replace(/[^+\d]/g, '')}`
}

function formatHour(value: string) {
  const [hourText, minuteText] = value.split(':')
  const hour = Number(hourText)
  if (!Number.isFinite(hour)) return value
  const suffix = hour >= 12 ? 'PM' : 'AM'
  const normalized = hour % 12 === 0 ? 12 : hour % 12
  return `${normalized}:${minuteText || '00'} ${suffix}`
}

function formatReviewDate(value: string) {
  return new Date(value).toLocaleDateString('en-NG', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

async function submitReview() {
  reviewError.value = ''
  reviewSuccess.value = false
  if (reviewForm.reviewerName.trim().length < 2) {
    reviewError.value = 'Add your name so the provider knows who left the review.'
    return
  }
  reviewSaving.value = true
  try {
    const response = await $fetch<{
      review: PublicReview
      review_summary: { review_count: number; average_rating: number }
    }>(`/public/book/${encodeURIComponent(slug.value)}/reviews`, {
      baseURL: apiBase,
      method: 'POST',
      credentials: 'include',
      headers: { 'X-Turnstile-Token': reviewTurnstileToken.value },
      body: {
        reviewer_name: reviewForm.reviewerName.trim(),
        rating: reviewForm.rating,
        comment: reviewForm.comment.trim(),
      },
    })
    reviews.value = [response.review, ...reviews.value].slice(0, 8)
    reviewSummary.value = response.review_summary
    reviewSuccess.value = true
    reviewForm.comment = ''
    reviewOpen.value = false
  } catch (cause) {
    reviewTurnstile.value?.reset()
    reviewError.value = apiErrorMessage(cause, 'Could not submit your review. Please try again.')
  } finally {
    reviewSaving.value = false
  }
}

const currency = computed(() => company.value?.currency || 'NGN')
const currentStep = ref<BookingStep>(0)
const trackingCode = ref('')
const trackingUrl = ref('')
const bookingSavedToAccount = ref(false)
const registering = ref(false)
const registerError = ref('')
const copyError = ref('')
const copiedTracking = ref(false)
const accountForm = reactive({
  fullName: '',
  email: '',
  phone: '',
  password: '',
})
const authRequired = ref(false)
const saving = ref(false)
const uploading = ref(false)
const error = ref('')
const bookingReference = ref('')
const submittedPriceMinor = ref<number | null>(null)
interface SubmittedPriceBreakdown {
  base: number
  weight_charge: number
  size_charge: number
  service_surcharge: number
  handover_adjustment: number
  cod_fee: number
  insurance_fee: number
  rounding: number
  total: number
  chargeable_weight: number
  price_version_used: string
  warnings: string[]
  failed_delivery_fee?: number
}
const submittedBreakdown = ref<SubmittedPriceBreakdown | null>(null)
const submittedPriceIsEstimate = ref(true)
// Uploads are presigned by the API and PUT straight to R2; the public config
// tells us whether object storage is configured.
const photoUploadsEnabled = ref(false)
const photoUploadEnabled = computed(() => photoUploadsEnabled.value)
const customerAccountRequired = ref(true)
const { uploadBookingPhoto } = useUploads()

onMounted(async () => {
  try {
    const settings = await $fetch<{
      uploads?: { enabled?: boolean }
      booking?: { customer_account_required?: boolean }
    }>('/public/config', { baseURL: apiBase })
    photoUploadsEnabled.value = Boolean(settings.uploads?.enabled)
    customerAccountRequired.value = settings.booking?.customer_account_required !== false
  } catch {
    photoUploadsEnabled.value = false
    customerAccountRequired.value = true
  }
})

const categoryOptions: { value: PackageCategory; label: string; icon: Component; hint: string }[] = [
  { value: 'cloth', label: 'Clothing', icon: Shirt, hint: 'Fashion and fabric' },
  { value: 'electronics', label: 'Electronics', icon: Headphones, hint: 'Devices and accessories' },
  { value: 'document', label: 'Documents', icon: FileText, hint: 'Paperwork and files' },
  { value: 'food', label: 'Food', icon: UtensilsCrossed, hint: 'Meals and groceries' },
  { value: 'jewelry', label: 'Jewelry', icon: Gem, hint: 'Watches and valuables' },
  { value: 'other', label: 'Other', icon: Package, hint: 'Something else' },
]

const availableCategoryOptions = computed(() => {
  const accepted = data.value?.item_categories?.accepted ?? []
  const prohibited = data.value?.item_categories?.prohibited ?? []
  return categoryOptions.filter((option) =>
    !prohibited.includes(option.value) && (accepted.length === 0 || accepted.includes(option.value)),
  )
})
const prohibitedCategoryLabels = computed(() => {
  const prohibited = data.value?.item_categories?.prohibited ?? []
  return categoryOptions.filter((option) => prohibited.includes(option.value)).map((option) => option.label)
})

watch(availableCategoryOptions, (options) => {
  if (form.category && !options.some((option) => option.value === form.category)) {
    form.category = ''
  }
})

const form = reactive({
  destinationZoneId: '',
  selectedRouteId: '',
  deliverySpeed: (['instant', 'standard', 'express', 'same_day'].includes(prefill.serviceLevel || queryString(route.query.speed))
    ? (prefill.serviceLevel || queryString(route.query.speed))
    : 'standard') as 'instant' | 'standard' | 'express' | 'same_day',
  pickup: null as BookingLocation | null,
  dropoff: null as BookingLocation | null,
  category: '' as PackageCategory | '',
  declaredValue: '',
  weightKg: '',
  instructions: '',
  photoUrl: '',
  photoFileId: '',
  senderName: '',
  senderPhone: '',
  receiverName: '',
  receiverPhone: '',
  finalDeliveryMode: 'doorstep' as 'doorstep' | 'pickup_point',
})

const prefillWeight = Number(prefill.weightKg)
if (Number.isFinite(prefillWeight) && prefillWeight > 0 && prefillWeight <= 500) {
  form.weightKg = String(prefillWeight)
}
if (
  prefill.category &&
  availableCategoryOptions.value.some((option) => option.value === prefill.category)
) {
  form.category = prefill.category as PackageCategory
}

function prefillCoordinate(latitude: string, longitude: string) {
  const lat = Number(latitude)
  const lng = Number(longitude)
  if (!latitude || !longitude || !Number.isFinite(lat) || !Number.isFinite(lng)) return null
  if (lat < -90 || lat > 90 || lng < -180 || lng > 180) return null
  return { latitude: lat, longitude: lng }
}

// A search started in the customer dashboard carries the addresses and contact
// details it already knows, so booking does not ask for them a second time.
const prefillPickupPin = prefillCoordinate(prefill.pickupLatitude, prefill.pickupLongitude)
if (prefill.pickupAddress && prefillPickupPin) {
  form.pickup = { address: prefill.pickupAddress, ...prefillPickupPin }
}
const prefillDropoffPin = prefillCoordinate(prefill.dropoffLatitude, prefill.dropoffLongitude)
if (prefill.dropoffAddress && prefillDropoffPin) {
  form.dropoff = { address: prefill.dropoffAddress, ...prefillDropoffPin }
}
if (prefill.senderName) form.senderName = prefill.senderName
if (prefill.senderPhone) form.senderPhone = prefill.senderPhone
if (prefill.receiverName) form.receiverName = prefill.receiverName
if (prefill.receiverPhone) form.receiverPhone = prefill.receiverPhone
if (prefill.instructions) form.instructions = prefill.instructions

const bookingDraftKey = computed(() => `bol-booking-draft:${slug.value}`)

// Google OAuth leaves the page, so keep the package and contact details in a
// slug-scoped draft until the customer returns or the booking is submitted.
function httpStatus(cause: unknown) {
  const error = cause as { statusCode?: number; status?: number; response?: { status?: number } }
  return error?.statusCode ?? error?.status ?? error?.response?.status
}

function saveBookingDraft() {
  if (!import.meta.client) return
  try {
    sessionStorage.setItem(bookingDraftKey.value, JSON.stringify({
      form: { ...form },
      currentStep: currentStep.value,
    }))
  } catch {
    // Private browsing can reject storage; the normal form still works.
  }
}

function restoreBookingDraft() {
  if (!import.meta.client) return
  try {
    const saved = JSON.parse(sessionStorage.getItem(bookingDraftKey.value) || 'null') as {
      form?: Partial<typeof form>
      currentStep?: BookingStep
    } | null
    if (!saved) return
    if (saved.form) Object.assign(form, saved.form)
    if (saved.currentStep !== undefined) currentStep.value = saved.currentStep
  } catch {
    // Ignore malformed drafts and start from the normal booking flow.
  }
}

function clearBookingDraft() {
  if (!import.meta.client) return
  try {
    sessionStorage.removeItem(bookingDraftKey.value)
  } catch {
    // Nothing else to clean up.
  }
}

watch(signedIn, (value) => {
  if (value && authRequired.value) {
    authRequired.value = false
    currentStep.value = 3
  }
})

const routeSelected = computed(() => routes.value.find((item) => item.id === form.selectedRouteId) ?? null)
const collectionPoint = computed(() => routeSelected.value?.collection_point ?? null)
const isCollecting = computed(() =>
  Boolean(routeSelected.value?.is_multi_leg && collectionPoint.value && form.finalDeliveryMode === 'pickup_point'),
)
watch(collectionPoint, (point) => {
  if (!point) form.finalDeliveryMode = 'doorstep'
})

// The sender first picks a destination zone the provider actively serves. Each
// destination may be reachable from more than one hub, so the matching routes
// stay available as explicit options.
const destinationZones = computed(() => {
  const seen = new Map<string, { id: string; name: string; lga: string; state: string; geoZoneId: string }>()
  for (const providerRoute of routes.value) {
    if (seen.has(providerRoute.destination_zone_id)) continue
    seen.set(providerRoute.destination_zone_id, {
      id: providerRoute.destination_zone_id,
      name: providerRoute.destination_zone_name,
      lga: providerRoute.destination_city,
      state: providerRoute.destination_state,
      geoZoneId: providerRoute.destination_geo_zone_id,
    })
  }
  return [...seen.values()].sort(
    (a, b) => `${a.state} ${a.lga} ${a.name}`.localeCompare(`${b.state} ${b.lga} ${b.name}`),
  )
})

function destinationZoneLabel(zone: { name: string; lga: string; state: string }) {
  const place = zone.name && zone.name !== zone.lga ? `${zone.name} (${zone.lga})` : zone.lga
  return `${place}, ${zone.state}`
}

function hubLabel(providerRoute: PublicRoute) {
  const place = providerRoute.origin_zone_name && providerRoute.origin_zone_name !== providerRoute.origin_city
    ? `${providerRoute.origin_zone_name}, ${providerRoute.origin_city}`
    : providerRoute.origin_city
  return `${place}, ${providerRoute.origin_state}`
}

let prefillDestinationApplied = false

function prefillDestinationMatch(zones: typeof destinationZones.value) {
  return zones.find((zone) => zone.geoZoneId && zone.geoZoneId === prefill.destinationZoneId)
    ?? (prefill.destinationLga
      ? zones.find(
          (zone) =>
            zone.lga.toLowerCase() === prefill.destinationLga.toLowerCase() &&
            zone.state.toLowerCase() === prefill.destinationState.toLowerCase(),
        )
      : undefined)
}

function prefillRouteMatch(candidates: PublicRoute[]) {
  const exact = candidates.find(
    (item) =>
      item.origin_geo_zone_id === prefill.originZoneId &&
      item.destination_geo_zone_id === prefill.destinationZoneId,
  )
  if (exact) return exact
  if (!prefill.originLga) return undefined
  return candidates.find(
    (item) =>
      item.origin_city.toLowerCase() === prefill.originLga.toLowerCase() &&
      item.origin_state.toLowerCase() === prefill.originState.toLowerCase(),
  )
}

const zoneRoutes = computed(() =>
  routes.value.filter((item) => item.destination_zone_id === form.destinationZoneId),
)

function selectCheapestRoute(candidates: PublicRoute[]) {
  return [...candidates].sort((a, b) => a.price_minor - b.price_minor)[0]?.id ?? ''
}

watch(
  destinationZones,
  (availableZones) => {
    if (!availableZones.length) {
      form.destinationZoneId = ''
      form.selectedRouteId = ''
      return
    }
    if (!prefillDestinationApplied) {
      prefillDestinationApplied = true
      const match = prefillDestinationMatch(availableZones)
      if (match) form.destinationZoneId = match.id
    }
    if (!availableZones.some((zone) => zone.id === form.destinationZoneId)) {
      form.destinationZoneId = availableZones[0]!.id
    }
  },
  { immediate: true },
)

watch(
  () => form.destinationZoneId,
  () => {
    const candidates = zoneRoutes.value
    if (!form.selectedRouteId) {
      const preferred = prefillRouteMatch(candidates)
      if (preferred) {
        form.selectedRouteId = preferred.id
        return
      }
    }
    if (!candidates.some((item) => item.id === form.selectedRouteId)) {
      form.selectedRouteId = selectCheapestRoute(candidates)
    }
  },
  { immediate: true },
)

function hoursLabel(hours: number | null) {
  if (!hours) return ''
  if (hours < 1) return 'under 1 hour'
  if (hours < 24) return `about ${Math.round(hours)} hour${Math.round(hours) === 1 ? '' : 's'}`
  const days = Math.ceil(hours / 24)
  return `about ${days} day${days === 1 ? '' : 's'}`
}

watch(
  [signedIn, () => user.value?.full_name, () => form.senderName],
  () => {
    if (!reviewForm.reviewerName) {
      reviewForm.reviewerName = user.value?.full_name || form.senderName || ''
    }
  },
  { immediate: true },
)

const faviconHref = computed(() => {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="18" fill="${primary.value}"/><text x="50%" y="54%" dominant-baseline="middle" text-anchor="middle" font-family="Arial,sans-serif" font-size="38" font-weight="700" fill="#fff">${firstLetter.value}</text></svg>`
  return `data:image/svg+xml,${encodeURIComponent(svg)}`
})

useHead(() => ({
  link: [{ key: 'booking-favicon', rel: 'icon', href: faviconHref.value }],
  htmlAttrs: { style: `--booking-primary:${primary.value};--booking-primary-soft:${primary.value}18` },
}))

useSeoMeta({
  title: () => data.value ? `${headline.value} · ${displayName.value}` : 'Book a delivery',
  description: () => description.value,
  ogTitle: () => headline.value,
  ogDescription: () => description.value,
  ogType: 'website',
  ogUrl: () => pageURL.value,
  twitterCard: 'summary',
})

function formatMoney(minor: number) {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency: currency.value,
    maximumFractionDigits: 2,
  }).format(minor / 100)
}

const declaredValueMinor = computed(() => {
  const amount = Number(form.declaredValue)
  return Number.isFinite(amount) && amount >= 0 ? Math.round(amount * 100) : 0
})
const pickedRoute = computed(() => routeSelected.value)
const pickupText = computed(() => form.pickup?.address
  || (pickedRoute.value ? `${pickedRoute.value.origin_city}, ${pickedRoute.value.origin_state}` : ''))
const dropoffText = computed(() => form.dropoff?.address
  || (pickedRoute.value ? `${pickedRoute.value.destination_city}, ${pickedRoute.value.destination_state}` : ''))
const estimatedDeliveryPrice = computed(() => {
  const providerRoute = routeSelected.value
  if (!providerRoute) return null
  const basePrice = selectedServiceOption.value?.price_minor ?? providerRoute.price_minor
  const weight = Number(form.weightKg)
  if (!Number.isFinite(weight) || weight <= 0) return basePrice
  const extraKg = Math.max(0, Math.ceil((weight - providerRoute.included_weight_kg) * 100) / 100)
  return basePrice + Math.ceil(extraKg * providerRoute.additional_weight_fee_minor)
})
const serviceLabels = {
  instant: 'Instant',
  standard: 'Standard',
  express: 'Express',
  same_day: 'Same-day',
} as const

const selectedServiceOption = computed(() => {
  const route = routeSelected.value
  if (!route) return null
  const options = route.service_options ?? []
  return options.find((option) => option.speed === form.deliverySpeed)
    ?? options.find((option) => option.speed === 'standard')
    ?? options[0]
    ?? null
})

function chooseSpeed(speed: 'instant' | 'same_day' | 'standard') {
  form.deliverySpeed = speed
}

function nextStep() {
  error.value = ''
  if (currentStep.value === 0) {
    if (routes.value.length && !form.destinationZoneId) {
      error.value = 'Choose one of the destination zones this provider serves.'
      return
    }
    if (routes.value.length && !form.selectedRouteId) {
      error.value = 'Choose the hub option for this destination zone.'
      return
    }
  } else if (currentStep.value === 1) {
    if (!form.category) {
      error.value = 'Choose a package type to continue.'
      return
    }
    if (!form.declaredValue || declaredValueMinor.value < 0) {
      error.value = 'Add the approximate value of the item.'
      return
    }
    const weight = Number(form.weightKg)
    if (!Number.isFinite(weight) || weight <= 0 || weight > 500) {
      error.value = 'Enter a package weight between 0.1 and 500 kg.'
      return
    }
    } else if (currentStep.value === 2) {
    if (form.senderName.trim().length < 2 || form.senderPhone.trim().length < 7) {
      error.value = 'Add the sender’s name and a valid phone number.'
      return
    }
    if (form.receiverName.trim().length < 2 || form.receiverPhone.trim().length < 7) {
      error.value = 'Add the receiver’s name and a valid phone number.'
      return
    }
    if (!signedIn.value && customerAccountRequired.value) {
      authRequired.value = true
      return
    }
  }

  currentStep.value = Math.min(3, currentStep.value + 1) as BookingStep
}

function previousStep() {
  error.value = ''
  currentStep.value = Math.max(0, currentStep.value - 1) as BookingStep
}

function selectRoute(providerRoute: PublicRoute) {
  form.selectedRouteId = providerRoute.id
  const speeds: string[] = (providerRoute.service_options ?? []).map((option) => option.speed)
  if (speeds.length && !speeds.includes(form.deliverySpeed)) {
    form.deliverySpeed = speeds.includes('standard') ? 'standard' : (speeds[0]! as 'instant' | 'same_day')
  }
}

async function uploadPhoto(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  error.value = ''
  if (!file.type.startsWith('image/')) {
    error.value = 'Choose an image file such as JPG, PNG or WebP.'
    return
  }
  if (file.size > 10 * 1024 * 1024) {
    error.value = 'Package photos must be 10 MB or smaller.'
    return
  }
  if (!photoUploadEnabled.value) {
    error.value = 'Package photo upload is not configured yet. You can continue without a photo.'
    return
  }
  uploading.value = true
  try {
    const stored = await uploadBookingPhoto(slug.value, file)
    if (!stored.url) throw new Error('The photo was uploaded but no link was returned.')
    form.photoFileId = stored.id
    form.photoUrl = stored.url
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not upload the photo. Try a smaller image or continue without one.')
  } finally {
    uploading.value = false
    ;(event.target as HTMLInputElement).value = ''
  }
}

function removePhoto() {
  form.photoUrl = ''
  form.photoFileId = ''
}

async function createBooking() {
  if (!signedIn.value && customerAccountRequired.value) {
    authRequired.value = true
    error.value = ''
    return
  }
  error.value = ''
  saving.value = true
  try {
    const response = await $fetch<{
      booking: {
        reference: string
        delivery_price_minor?: number
        price_is_estimate?: boolean
        price_breakdown?: SubmittedPriceBreakdown | null
        tracking_code?: string
        tracking_url?: string
        customer_linked?: boolean
      }
    }>(
      `/public/book/${encodeURIComponent(slug.value)}/bookings`,
      {
        baseURL: apiBase,
        method: 'POST',
        body: {
          sender_name: form.senderName.trim(),
          sender_phone: form.senderPhone.trim(),
          receiver_name: form.receiverName.trim(),
          receiver_phone: form.receiverPhone.trim(),
          pickup_address: pickupText.value,
          dropoff_address: isCollecting.value && collectionPoint.value ? collectionPoint.value.address : dropoffText.value,
          package_category: form.category,
          declared_value_minor: declaredValueMinor.value,
          weight_kg: Number(form.weightKg),
          additional_instructions: form.instructions.trim(),
          package_photo_file_id: form.photoFileId || null,
          pickup_latitude: form.pickup?.latitude ?? null,
          pickup_longitude: form.pickup?.longitude ?? null,
          dropoff_latitude: isCollecting.value ? null : form.dropoff?.latitude ?? null,
          dropoff_longitude: isCollecting.value ? null : form.dropoff?.longitude ?? null,
          selected_zone_route_id: routes.value.length ? form.selectedRouteId : null,
          origin_zone_id: routes.value.length ? routeSelected.value?.origin_zone_id ?? null : null,
          destination_zone_id: routes.value.length ? routeSelected.value?.destination_zone_id ?? null : null,
          // Geo zone ids let the provider save this lane as a confirmed route.
          origin_geo_zone_id: routeSelected.value?.origin_geo_zone_id || prefill.originZoneId || null,
          destination_geo_zone_id: routeSelected.value?.destination_geo_zone_id || prefill.destinationZoneId || null,
          delivery_speed: form.deliverySpeed,
          service_mode: prefill.serviceMode
            || (routeSelected.value?.pickup_available ? 'pickup' : routeSelected.value ? 'dropoff' : undefined),
          final_delivery_mode: routeSelected.value?.is_multi_leg ? form.finalDeliveryMode : undefined,
          handover_method: prefill.handoverMethod || undefined,
          service_level: form.deliverySpeed,
          facility_id: prefill.facilityId || undefined,
          quote_reference: prefill.quoteReference || undefined,
        },
      },
    )
    bookingReference.value = response.booking.reference
    submittedPriceMinor.value = response.booking.delivery_price_minor ?? null
    submittedPriceIsEstimate.value = response.booking.price_is_estimate ?? true
    submittedBreakdown.value = response.booking.price_breakdown ?? null
    trackingCode.value = response.booking.tracking_code ?? ''
    trackingUrl.value = response.booking.tracking_url
      || (trackingCode.value ? `${origin}/track/${trackingCode.value}` : '')
    bookingSavedToAccount.value = Boolean(response.booking.customer_linked)
    clearBookingDraft()
    currentStep.value = 4
    if (signedIn.value) {
      await navigateTo(`/dashboard/customer/shipments?booking=${encodeURIComponent(response.booking.reference)}`)
    }
    return
  } catch (cause) {
    if (httpStatus(cause) === 401 && customerAccountRequired.value) {
      await fetchMe()
      authRequired.value = true
      error.value = ''
    } else {
      error.value = apiErrorMessage(cause, 'Could not send this booking request. Please try again.')
    }
  } finally {
    saving.value = false
  }
}

async function claimBooking() {
  registerError.value = ''
  if (!bookingReference.value || registering.value) return
  if (!signedIn.value) {
    if (accountForm.fullName.trim().length < 2) {
      registerError.value = 'Add your full name to create an account.'
      return
    }
    if (!accountForm.email.includes('@')) {
      registerError.value = 'Enter the email address you want to use for your account.'
      return
    }
    if (accountForm.password.length < 8) {
      registerError.value = 'Choose a password of at least 8 characters.'
      return
    }
  }

  registering.value = true
  try {
    const response = await $fetch<{
      linked: boolean
      booking?: { tracking_code?: string; tracking_url?: string }
    }>(`/public/bookings/${encodeURIComponent(bookingReference.value)}/claim`, {
      baseURL: apiBase,
      method: 'POST',
      credentials: 'include',
      body: signedIn.value
        ? {}
        : {
            full_name: accountForm.fullName.trim(),
            email: accountForm.email.trim(),
            phone: accountForm.phone.trim(),
            password: accountForm.password,
          },
    })
    if (response.booking?.tracking_code) trackingCode.value = response.booking.tracking_code
    if (response.booking?.tracking_url) trackingUrl.value = response.booking.tracking_url
    bookingSavedToAccount.value = true
    await fetchMe()
  } catch (cause) {
    registerError.value = apiErrorMessage(
      cause,
      'Could not save this booking to an account. You can still use your tracking link.',
    )
  } finally {
    registering.value = false
  }
}

async function copyTrackingLink() {
  copyError.value = ''
  if (!trackingUrl.value) return
  try {
    await navigator.clipboard.writeText(trackingUrl.value)
    copiedTracking.value = true
    window.setTimeout(() => (copiedTracking.value = false), 1800)
  } catch {
    copyError.value = 'Could not copy automatically. Select the tracking link and copy it.'
  }
}

onMounted(async () => {
  restoreBookingDraft()
  // The shared session may already be hydrated from the dashboard, so do not
  // reset it to signed-out just because this public page mounts.
  if (!user.value) await fetchMe()
})

const bookingCode = computed(() => bookingReference.value
  ? `REQ-${bookingReference.value.slice(0, 8).toUpperCase()}`
  : '')
</script>

<template>
  <div
    class="public-booking booking-shell min-h-dvh text-slate-900"
    :style="{ '--booking-primary': primary, '--booking-primary-soft': `${primary}18` }"
  >
    <header class="relative isolate overflow-hidden border-b border-white/10" :style="{ backgroundColor: secondary }">
      <img
        v-if="bannerImage"
        :src="bannerImage"
        alt=""
        width="1600"
        height="420"
        class="absolute inset-0 -z-10 h-full w-full object-cover opacity-20"
      />
      <div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-5 py-5 sm:px-8 sm:py-6">
        <div class="flex min-w-0 items-center gap-3">
          <div
            class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-[6px] bg-white text-lg font-bold"
            :style="{ color: primary }"
          >
            <img
              v-if="branding?.logo_url"
              :src="branding.logo_url"
              :alt="displayName"
              width="44"
              height="44"
              class="h-full w-full object-cover"
            >
            <span v-else>{{ firstLetter }}</span>
          </div>
          <div class="min-w-0 text-white">
            <p class="flex items-center gap-1.5 truncate text-[16px] font-semibold">
              {{ displayName }}
              <BadgeCheck
                v-if="data?.company.verified_at"
                :size="15"
                class="shrink-0"
                aria-label="Verified provider"
              />
            </p>
            <p class="mt-0.5 flex items-center gap-1 truncate text-[14px] text-white/75">
              <MapPin :size="13" class="shrink-0" /> {{ location || 'Local delivery' }}
            </p>
            <p
              v-if="data?.company.founding_partner"
              class="mt-1.5 inline-flex items-center gap-1.5 rounded-full border border-white/35 bg-white/15 px-2.5 py-0.5 text-[11px] font-semibold text-white"
            >
              <ShieldCheck :size="12" /> Founding partner
            </p>
          </div>
        </div>
        <ThemeToggle class="!size-11 !rounded-[6px] !border-white/30 !text-white hover:!bg-white/15" />
      </div>
    </header>

    <main class="mx-auto max-w-6xl px-4 pb-16 sm:px-7">
      <div
        v-if="status === 'pending'"
        class="booking-panel mx-auto mt-8 flex max-w-3xl items-center gap-2.5 rounded-xl border p-8 text-[16px] text-slate-600"
      >
        <BolLoader :size="18" class="motion-reduce:animate-none" :style="{ color: primary }" />
        Loading {{ displayName || 'the booking page' }}…
      </div>
      <section
        v-else-if="pageLoadError || !data || !company"
        class="booking-panel mx-auto mt-8 max-w-2xl rounded-xl border p-6 text-center sm:p-10"
      >
        <CircleAlert :size="28" class="mx-auto text-red-600" />
        <h1 class="mt-4 text-[26px] font-bold tracking-tight">This booking page isn’t available</h1>
        <p class="mx-auto mt-2 max-w-sm text-[16px] leading-6 text-slate-600">The link may have changed. Please check with the business that shared it.</p>
        <NuxtLink to="/" class="mt-6 inline-flex min-h-11 items-center gap-1.5 rounded-[6px] px-4 text-[15px] font-semibold text-white" :style="{ backgroundColor: primary }">
          <ArrowLeft :size="15" /> Back to BOL
        </NuxtLink>
      </section>
      <template v-else>
        <div class="grid items-start gap-6 py-8 lg:grid-cols-[minmax(0,1fr)_340px] lg:gap-10 lg:py-12">
          <section class="min-w-0">
            <div class="mb-6">
              <h1 class="display max-w-2xl text-[clamp(1.9rem,4vw,2.75rem)] text-ink-900">
                {{ headline }}
              </h1>
              <p class="mt-3 max-w-[62ch] text-[16px] leading-[1.6] text-slate-600">{{ description }}</p>
            </div>

            <section class="booking-panel mb-5 overflow-hidden rounded-xl border" aria-label="About the provider">
              <div class="grid gap-6 p-4 sm:p-6 lg:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
                <div class="min-w-0">
                  <p class="flex flex-wrap items-center gap-x-4 gap-y-2 text-[14px] text-slate-600">
                    <span v-if="company.verified_at" class="inline-flex items-center gap-1.5 font-semibold text-success-700">
                      <BadgeCheck :size="15" /> Verified provider
                    </span>
                    <span v-if="company.founding_partner" class="inline-flex items-center gap-1.5 font-semibold text-brand-700">
                      <ShieldCheck :size="15" /> Founding partner
                    </span>
                    <span class="inline-flex items-center gap-1.5">
                      <Star :size="14" class="fill-accent-500 text-accent-500" aria-hidden="true" />
                      <span class="font-semibold text-ink-900">{{ averageRating }}</span>
                      <span>
                        {{ reviewSummary.review_count
                          ? `from ${reviewSummary.review_count} review${reviewSummary.review_count === 1 ? '' : 's'}`
                          : 'no reviews yet' }}
                      </span>
                    </span>
                    <span v-if="company.year_established" class="inline-flex items-center gap-1.5">
                      <Building2 :size="14" /> In business since {{ company.year_established }}
                    </span>
                  </p>

                  <p v-if="providerDescription" class="mt-4 max-w-[62ch] text-[15px] leading-[1.6] text-slate-700">
                    {{ providerDescription }}
                  </p>

                  <div class="mt-4 flex flex-wrap items-center gap-2">
                    <a
                      :href="`mailto:${company.business_email}`"
                      class="inline-flex min-h-11 max-w-full items-center gap-2 rounded-[6px] border border-slate-300 px-3 text-[14px] font-medium text-slate-700 transition hover:border-slate-400"
                    >
                      <Mail :size="15" class="shrink-0" :style="{ color: primary }" />
                      <span class="truncate">{{ company.business_email }}</span>
                    </a>
                    <a
                      :href="phoneHref"
                      class="inline-flex min-h-11 items-center gap-2 rounded-[6px] border border-slate-300 px-3 text-[14px] font-medium text-slate-700 transition hover:border-slate-400"
                    >
                      <Phone :size="15" :style="{ color: primary }" /> {{ company.phone }}
                    </a>
                    <a
                      v-if="websiteHref"
                      :href="websiteHref"
                      target="_blank"
                      rel="noopener"
                      class="inline-flex min-h-11 items-center gap-2 rounded-[6px] border border-slate-300 px-3 text-[14px] font-medium text-slate-700 transition hover:border-slate-400"
                    >
                      <Globe :size="15" :style="{ color: primary }" /> Website
                      <ExternalLink :size="12" aria-hidden="true" />
                    </a>
                  </div>

                  <div v-if="socialLinks.length" class="mt-4 flex flex-wrap items-center gap-2">
                    <span class="text-[14px] text-slate-600">Follow</span>
                    <a
                      v-for="link in socialLinks"
                      :key="link.label"
                      :href="link.href"
                      target="_blank"
                      rel="noopener"
                      :aria-label="link.label"
                      class="flex size-11 items-center justify-center rounded-[6px] border border-slate-300 text-slate-600 transition hover:text-ink-900"
                    >
                      <component :is="link.icon" :size="16" />
                    </a>
                  </div>
                </div>

                <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-1">
                  <div v-if="hasOperatingHours" class="booking-soft rounded-[6px] border p-3.5">
                    <h3 class="flex items-center gap-1.5 text-[14px] font-semibold text-ink-900">
                      <Clock3 :size="14" :style="{ color: primary }" /> Operating hours
                    </h3>
                    <dl class="mt-2 space-y-1">
                      <div v-for="row in operatingHoursRows" :key="row.key" class="flex items-center justify-between gap-2 text-[14px]">
                        <dt class="text-slate-600">{{ row.label }}</dt>
                        <dd class="font-medium text-slate-800 tabular-nums">
                          <span v-if="row.closed">Closed</span>
                          <span v-else>{{ formatHour(row.open) }} – {{ formatHour(row.close) }}</span>
                        </dd>
                      </div>
                    </dl>
                  </div>
                  <div v-if="serviceCoverage.length" class="booking-soft rounded-[6px] border p-3.5">
                    <h3 class="flex items-center gap-1.5 text-[14px] font-semibold text-ink-900">
                      <MapPin :size="14" :style="{ color: primary }" /> Service coverage
                    </h3>
                    <p class="mt-2 text-[14px] leading-[1.6] text-slate-700">
                      {{ serviceCoverage.join(', ') }}
                    </p>
                  </div>
                </div>
              </div>

              <div v-if="branches.length || companyPhotos.length" class="grid gap-6 p-4 sm:p-6 md:grid-cols-2">
                <div v-if="branches.length">
                  <h3 class="flex items-center gap-1.5 text-[16px] font-semibold text-ink-900">
                    <Building2 :size="15" :style="{ color: primary }" /> Branches
                  </h3>
                  <ul class="mt-3 space-y-3">
                    <li
                      v-for="branch in branches.slice(0, 4)"
                      :key="branch.id"
                      class="text-[14px]"
                    >
                      <p class="font-semibold text-slate-800">{{ branch.name }}</p>
                      <p class="mt-0.5 leading-[1.5] text-slate-600">{{ branch.address }}, {{ branch.city }}, {{ branch.state }}</p>
                      <a
                        v-if="branch.phone"
                        :href="phoneHrefFor(branch.phone)"
                        class="mt-1 inline-flex min-h-11 items-center gap-1.5 font-medium text-slate-700 underline underline-offset-2"
                      >
                        <Phone :size="14" /> {{ branch.phone }}
                      </a>
                    </li>
                  </ul>
                  <p v-if="branches.length > 4" class="mt-2 text-[14px] text-slate-600">
                    {{ branches.length - 4 }} more branch{{ branches.length - 4 === 1 ? '' : 'es' }}
                  </p>
                </div>
                <div v-if="companyPhotos.length">
                  <h3 class="text-[16px] font-semibold text-ink-900">Company photos</h3>
                  <div class="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-3">
                    <a
                      v-for="photo in companyPhotos.slice(0, 6)"
                      :key="photo"
                      :href="photo"
                      target="_blank"
                      rel="noopener"
                      class="relative aspect-[4/3] overflow-hidden rounded-[6px] border border-slate-300 bg-slate-100"
                    >
                      <img
                        :src="photo"
                        alt="Company photo"
                        width="400"
                        height="300"
                        loading="lazy"
                        class="size-full object-cover"
                      >
                    </a>
                  </div>
                </div>
              </div>

              <div class="border-t border-slate-200 p-4 sm:p-6 dark:border-white/10">
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <div class="min-w-0">
                    <h2 class="text-[18px] font-semibold tracking-tight">Reviews</h2>
                    <p class="mt-1 flex flex-wrap items-center gap-1.5 text-[14px] text-slate-600">
                      <template v-if="reviewSummary.review_count">
                        <span class="inline-flex items-center gap-0.5" aria-hidden="true">
                          <Star
                            v-for="index in 5"
                            :key="index"
                            :size="14"
                            :class="index <= Math.round(reviewSummary.average_rating) ? 'fill-accent-500 text-accent-500' : 'text-slate-300'"
                          />
                        </span>
                        <span class="font-semibold text-ink-900">{{ averageRating }}</span>
                        from {{ reviewSummary.review_count }} review{{ reviewSummary.review_count === 1 ? '' : 's' }}
                      </template>
                      <template v-else>No reviews yet. Be the first to share your experience.</template>
                    </p>
                  </div>
                  <button
                    type="button"
                    class="inline-flex min-h-11 items-center gap-1.5 rounded-[6px] border border-slate-300 px-3.5 text-[14px] font-semibold text-ink-900 transition hover:border-slate-400"
                    :aria-expanded="reviewOpen"
                    @click="reviewOpen = !reviewOpen"
                  >
                    <Star :size="14" /> {{ reviewOpen ? 'Close review form' : 'Leave a review' }}
                  </button>
                </div>

                <p v-if="reviewError" role="alert" class="mt-3 flex items-start gap-1.5 rounded-[6px] border border-red-200 bg-red-50 px-3 py-2 text-[14px] text-red-700">
                  <CircleAlert :size="14" class="mt-0.5 shrink-0" />{{ reviewError }}
                </p>
                <p v-if="reviewSuccess" role="status" class="mt-3 flex items-center gap-1.5 rounded-[6px] border border-success-200 bg-success-50 px-3 py-2 text-[14px] text-success-700">
                  <CheckCircle2 :size="14" /> Thanks. Your review is now live.
                </p>

                <form
                  v-if="reviewOpen"
                  class="booking-soft mt-4 grid gap-3 rounded-[6px] border p-3.5 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end"
                  @submit.prevent="submitReview"
                >
                  <label for="review-name" class="block">
                    <span class="mb-1.5 block text-[14px] font-semibold text-slate-700">Your name</span>
                    <input
                      id="review-name"
                      v-model="reviewForm.reviewerName"
                      required
                      minlength="2"
                      maxlength="120"
                      autocomplete="name"
                      placeholder="e.g. Ada O."
                      class="min-h-11 w-full rounded-[6px] border border-slate-300 bg-white px-3 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                  </label>
                  <div class="block">
                    <span id="review-rating-label" class="mb-1.5 block text-[14px] font-semibold text-slate-700">Rating</span>
                    <div
                      class="flex items-center gap-1"
                      role="radiogroup"
                      aria-labelledby="review-rating-label"
                      @mouseleave="hoverRating = 0"
                    >
                      <button
                        v-for="value in 5"
                        :key="value"
                        type="button"
                        role="radio"
                        :aria-checked="reviewForm.rating === value"
                        :aria-label="`${value} star${value === 1 ? '' : 's'}`"
                        class="flex size-11 items-center justify-center rounded-[6px] text-slate-300 hover:text-accent-500"
                        @click="reviewForm.rating = value"
                        @mouseenter="hoverRating = value"
                      >
                        <Star
                          :size="22"
                          :class="value <= (hoverRating || reviewForm.rating) ? 'fill-accent-500 text-accent-500' : ''"
                        />
                      </button>
                    </div>
                  </div>
                  <label for="review-comment" class="block sm:col-span-2">
                    <span class="mb-1.5 block text-[14px] font-semibold text-slate-700">Comment (optional)</span>
                    <textarea
                      id="review-comment"
                      v-model="reviewForm.comment"
                      rows="2"
                      maxlength="1000"
                      placeholder="How was the pickup, communication and delivery?"
                      class="w-full resize-y rounded-[6px] border border-slate-300 bg-white px-3 py-2.5 text-[15px] leading-6 focus:border-[var(--booking-primary)]"
                    />
                  </label>
                  <div class="sm:col-span-2">
                    <TurnstileWidget
                      ref="reviewTurnstile"
                      v-model="reviewTurnstileToken"
                      action="public_review"
                    />
                  </div>
                  <div class="flex justify-end sm:col-span-2">
                    <button
                      type="submit"
                      :disabled="reviewSaving"
                      class="inline-flex min-h-11 items-center gap-1.5 rounded-[6px] px-4 text-[15px] font-semibold text-white disabled:opacity-60"
                      :style="{ backgroundColor: primary }"
                    >
                      <BolLoader v-if="reviewSaving" :size="14" class="motion-reduce:animate-none" />
                      <Star v-else :size="14" />
                      {{ reviewSaving ? 'Posting…' : 'Post review' }}
                    </button>
                  </div>
                </form>

                <ul v-if="reviews.length" class="mt-4 grid gap-3 sm:grid-cols-2">
                  <li v-for="review in reviews.slice(0, 4)" :key="review.id" class="rounded-[6px] border border-slate-200 bg-white p-3.5">
                    <div class="flex items-center justify-between gap-2">
                      <p class="truncate text-[14px] font-semibold text-slate-800">{{ review.reviewer_name }}</p>
                      <span class="inline-flex shrink-0 items-center gap-0.5" aria-hidden="true">
                        <Star
                          v-for="index in 5"
                          :key="index"
                          :size="12"
                          :class="index <= review.rating ? 'fill-accent-500 text-accent-500' : 'text-slate-200'"
                        />
                      </span>
                    </div>
                    <p v-if="review.comment" class="mt-1.5 text-[14px] leading-[1.55] text-slate-600">{{ review.comment }}</p>
                    <p class="mt-1.5 text-[13px] text-slate-500">{{ formatReviewDate(review.created_at) }}</p>
                  </li>
                </ul>
              </div>
            </section>

            <template v-if="!isSuspended">
            <ol class="mb-5 grid grid-cols-5 gap-1.5 sm:gap-2" aria-label="Booking steps">
              <li
                v-for="(label, index) in ['Route', 'Package', 'People', 'Review', 'Track']"
                :key="label"
                class="booking-step min-w-0 rounded-[6px] border px-2 py-2.5 sm:px-2.5"
                :class="index === currentStep
                  ? 'border-ink-900/30 bg-white dark:border-white/25 dark:bg-white/10'
                  : index < currentStep
                    ? 'border-slate-300 bg-white/70 dark:border-white/15 dark:bg-white/5'
                    : 'border-slate-200 dark:border-white/10'"
                :aria-current="index === currentStep ? 'step' : undefined"
              >
                <div class="flex items-center gap-1.5">
                  <span
                    class="flex size-5 shrink-0 items-center justify-center rounded-[6px] text-[12px] font-semibold tabular-nums"
                    :class="index <= currentStep
                      ? 'bg-ink-900 text-white dark:bg-white dark:text-ink-900'
                      : 'bg-slate-100 text-slate-600 dark:bg-white/10 dark:text-slate-300'"
                  >
                    <Check v-if="index < currentStep" :size="12" />
                    <template v-else>{{ index + 1 }}</template>
                  </span>
                  <span
                    class="truncate text-[13px]"
                    :class="index <= currentStep ? 'font-semibold text-ink-900 dark:text-white' : 'text-slate-500'"
                  >
                    {{ label }}
                  </span>
                </div>
              </li>
            </ol>

            <div v-if="error" role="alert" class="mb-5 flex items-start gap-2 rounded-[6px] border border-red-200 bg-red-50 px-3.5 py-3 text-[14px] leading-5 text-red-700">
              <CircleAlert :size="16" class="mt-0.5 shrink-0" /> {{ error }}
            </div>

            <div v-if="currentStep === 0" class="booking-panel rounded-xl border p-4 sm:p-6">
              <h2 class="text-[20px] font-semibold tracking-tight">Where is it going?</h2>
              <p class="mt-1.5 max-w-[60ch] text-[15px] leading-[1.55] text-slate-600">
                Pick a destination zone this provider serves. You can add exact addresses in step 3.
              </p>

              <div v-if="routeLoadError" role="status" class="mt-4 rounded-[6px] bg-accent-50 px-3 py-2.5 text-[14px] leading-5 text-accent-800">
                We couldn’t load the provider’s routes. You can still enter the locations manually.
              </div>

              <template v-if="routes.length">
                <label for="destination-zone" class="mt-5 block">
                  <span class="mb-1.5 block text-[15px] font-semibold text-slate-700">Destination zone</span>
                  <select
                    id="destination-zone"
                    v-model="form.destinationZoneId"
                    class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white px-3 text-[15px] font-medium text-slate-800 focus:border-[var(--booking-primary)]"
                  >
                    <option v-for="zone in destinationZones" :key="zone.id" :value="zone.id">
                      {{ destinationZoneLabel(zone) }}
                    </option>
                  </select>
                  <span class="mt-1.5 block text-[14px] text-slate-600">Only destination zones this provider serves are shown.</span>
                </label>

                <div v-if="zoneRoutes.length > 1" class="mt-5 space-y-2">
                  <p class="text-[14px] font-semibold text-slate-700">Hub route</p>
                  <button
                    v-for="providerRoute in zoneRoutes"
                    :key="providerRoute.id"
                    type="button"
                    class="flex w-full items-center gap-3 rounded-[6px] border border-slate-300 bg-white p-3.5 text-left transition hover:border-slate-400"
                    :style="form.selectedRouteId === providerRoute.id ? { borderColor: primary, backgroundColor: `${primary}0a` } : {}"
                    :aria-pressed="form.selectedRouteId === providerRoute.id"
                    @click="selectRoute(providerRoute)"
                  >
                    <span class="min-w-0 flex-1">
                      <span class="block text-[15px] font-semibold text-slate-900">
                        {{ prefill.serviceMode === 'dropoff' ? 'Hub at' : 'Pickup from' }} {{ hubLabel(providerRoute) }}
                        <span v-if="providerRoute.is_multi_leg" class="ml-1.5 inline-flex rounded-full border border-indigo-200 bg-indigo-50 px-1.5 py-0.5 align-middle text-[11px] font-semibold text-indigo-700">Multi-leg</span>
                      </span>
                      <span v-if="providerRoute.is_multi_leg && providerRoute.legs?.length" class="mt-1 block text-[13px] text-slate-500">
                        {{ providerRoute.legs.map((leg) => `${leg.from} → ${leg.to}`).join(' · ') }}
                      </span>
                      <span v-if="providerRoute.dropoff_branch_name" class="mt-1 block text-[14px] font-medium text-slate-700">
                        {{ providerRoute.dropoff_branch_name }}<template v-if="providerRoute.dropoff_branch_address">, {{ providerRoute.dropoff_branch_address }}</template>
                      </span>
                      <span class="mt-1 block text-[14px] leading-[1.5] text-slate-600">
                        {{ formatMoney(providerRoute.price_minor) }} base. {{ providerRoute.included_weight_kg }} kg included.
                        <template v-if="providerRoute.estimated_pickup_hours">Pickup in {{ hoursLabel(providerRoute.estimated_pickup_hours) }}.</template>
                        <template v-if="providerRoute.estimated_delivery_hours">Delivery in {{ hoursLabel(providerRoute.estimated_delivery_hours) }}.</template>
                      </span>
                    </span>
                    <span v-if="form.selectedRouteId === providerRoute.id" class="flex size-5 shrink-0 items-center justify-center rounded-full text-white" :style="{ backgroundColor: primary }"><Check :size="12" /></span>
                    <span v-else class="size-5 shrink-0 rounded-full border border-slate-400" />
                  </button>
                </div>
                <div v-else-if="routeSelected" class="booking-soft mt-4 rounded-[6px] border p-3.5">
                  <p class="text-[15px] font-semibold text-slate-900">
                    {{ prefill.serviceMode === 'dropoff' ? 'Hub at' : 'Pickup from' }} {{ hubLabel(routeSelected) }}
                    <span v-if="routeSelected.is_multi_leg" class="ml-1.5 inline-flex rounded-full border border-indigo-200 bg-indigo-50 px-1.5 py-0.5 align-middle text-[11px] font-semibold text-indigo-700">Multi-leg</span>
                  </p>
                  <p v-if="routeSelected.is_multi_leg && routeSelected.legs?.length" class="mt-1 text-[13px] text-slate-500">
                    {{ routeSelected.legs.map((leg) => `${leg.from} → ${leg.to}`).join(' · ') }}
                  </p>
                  <p v-if="routeSelected.dropoff_branch_name" class="mt-1 text-[14px] font-medium text-slate-700">
                    {{ routeSelected.dropoff_branch_name }}<template v-if="routeSelected.dropoff_branch_address">, {{ routeSelected.dropoff_branch_address }}</template>
                  </p>
                  <p class="mt-1 text-[14px] leading-[1.5] text-slate-600">
                    {{ formatMoney(routeSelected.price_minor) }} base. {{ routeSelected.included_weight_kg }} kg included.
                    <template v-if="routeSelected.estimated_pickup_hours">Pickup in {{ hoursLabel(routeSelected.estimated_pickup_hours) }}.</template>
                    <template v-if="routeSelected.estimated_delivery_hours">Delivery in {{ hoursLabel(routeSelected.estimated_delivery_hours) }}.</template>
                  </p>
                </div>

                <div v-if="routeSelected" class="booking-soft mt-4 rounded-[6px] border p-3.5 sm:p-4">
                  <p class="text-[15px] font-semibold text-slate-800 dark:text-slate-100">Service option</p>
                  <div v-if="routeSelected.service_options.length" class="mt-2.5 grid gap-2 sm:grid-cols-3">
                    <button
                      v-for="option in routeSelected.service_options"
                      :key="option.id"
                      type="button"
                      class="rounded-[6px] border p-3 text-left transition"
                      :class="form.deliverySpeed === option.speed
                        ? 'border-[var(--booking-primary)] bg-white'
                        : 'border-slate-300 bg-white hover:border-slate-400'"
                      :aria-pressed="form.deliverySpeed === option.speed"
                      @click="chooseSpeed(option.speed)"
                    >
                      <span class="block text-[15px] font-semibold text-slate-900">{{ serviceLabels[option.speed] }}</span>
                      <span class="block text-[15px] text-slate-700">{{ formatMoney(option.price_minor) }}</span>
                      <span class="block text-[14px] leading-[1.5] text-slate-600">
                        <template v-if="option.delivery_hours">Delivery in {{ hoursLabel(option.delivery_hours) }}.</template>
                        <template v-if="option.cutoff_time">Book by {{ option.cutoff_time }}.</template>
                      </span>
                    </button>
                  </div>
                  <p class="mt-3 text-[14px] leading-[1.55] text-slate-600">
                    {{ formatMoney(selectedServiceOption?.price_minor ?? routeSelected.price_minor) }} covers up to {{ routeSelected.included_weight_kg }} kg.
                    Each extra kilogram is {{ formatMoney(routeSelected.additional_weight_fee_minor) }}.
                  </p>
                  <p class="mt-1.5 text-[14px] leading-[1.55] text-slate-600">
                    <template v-if="prefill.serviceMode === 'dropoff'">
                      Take the parcel to {{ routeSelected.dropoff_branch_name || hubLabel(routeSelected) }}<template v-if="routeSelected.dropoff_branch_address">, {{ routeSelected.dropoff_branch_address }}</template>.
                    </template>
                    <template v-else>
                      A rider will collect the parcel from {{ pickupText }}.
                    </template>
                  </p>
                  <p v-if="estimatedDeliveryPrice !== null" class="mt-2 text-[15px] font-semibold text-slate-900 dark:text-white">
                    Estimated for this package: {{ formatMoney(estimatedDeliveryPrice) }}
                  </p>
                </div>
              </template>

              <template v-else>
                <div v-if="!routeLoadError" class="mt-4 flex items-start gap-2 rounded-[6px] bg-brand-50 px-3 py-2.5 text-[14px] leading-5 text-brand-700">
                  <BadgeCheck :size="16" class="mt-0.5 shrink-0" /> This provider has not published zone routes yet. You can continue with the city or add an exact address in the next steps.
                </div>
              </template>
            </div>

            <div v-else-if="currentStep === 1" class="booking-panel rounded-xl border p-4 sm:p-6">
              <h2 class="text-[20px] font-semibold tracking-tight">Tell us about the package</h2>
              <p class="mt-1.5 text-[15px] leading-[1.55] text-slate-600">A little detail helps the team handle it with care.</p>
              <fieldset class="mt-5">
                <legend class="mb-2.5 text-[15px] font-semibold text-slate-700">What are you sending?</legend>
                <p v-if="prohibitedCategoryLabels.length" class="mb-2.5 rounded-[6px] bg-red-50 px-3 py-2 text-[14px] leading-5 text-red-700">
                  This provider cannot move: {{ prohibitedCategoryLabels.join(', ') }}.
                </p>
                <p v-if="!availableCategoryOptions.length" class="mb-2.5 rounded-[6px] bg-accent-50 px-3 py-2 text-[14px] leading-5 text-accent-800">
                  This provider has not published an acceptable item category. Contact them before booking.
                </p>
                <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
                  <button
                    v-for="item in availableCategoryOptions"
                    :key="item.value"
                    type="button"
                    class="rounded-[6px] border border-slate-300 bg-white p-3 text-left transition hover:border-slate-400"
                    :style="form.category === item.value ? { borderColor: primary, backgroundColor: `${primary}0a` } : {}"
                    :aria-pressed="form.category === item.value"
                    @click="form.category = item.value"
                  >
                    <component :is="item.icon" :size="18" class="text-slate-600" aria-hidden="true" />
                    <span class="mt-2 block text-[15px] font-semibold text-slate-900">{{ item.label }}</span>
                    <span class="mt-0.5 block text-[14px] text-slate-600">{{ item.hint }}</span>
                  </button>
                </div>
              </fieldset>
              <div class="mt-5 grid gap-3 sm:grid-cols-2">
                <div>
                  <label for="declared-value" class="mb-1.5 block text-[15px] font-semibold text-slate-700">Approximate item value</label>
                  <div class="relative">
                    <span class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[15px] font-medium text-slate-600">{{ currency }}</span>
                    <input
                      id="declared-value"
                      v-model="form.declaredValue"
                      type="number"
                      min="0"
                      step="0.01"
                      inputmode="decimal"
                      placeholder="0.00"
                      class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white pr-3 pl-16 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                  </div>
                  <span class="mt-1.5 block text-[14px] text-slate-600">For handling and protection. This is not the delivery fee.</span>
                </div>
                <div>
                  <label for="package-weight" class="mb-1.5 flex items-center gap-1.5 text-[15px] font-semibold text-slate-700">
                    <Weight :size="14" /> Package weight
                  </label>
                  <div class="relative">
                    <input
                      id="package-weight"
                      v-model="form.weightKg"
                      type="number"
                      min="0.1"
                      max="500"
                      step="0.1"
                      inputmode="decimal"
                      placeholder="e.g. 2.5"
                      class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white pr-10 pl-3 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                    <span class="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-[15px] text-slate-600">kg</span>
                  </div>
                </div>
              </div>
              <div class="mt-5">
                <label for="delivery-instructions" class="mb-1.5 block text-[15px] font-semibold text-slate-700">Extra delivery instructions (optional)</label>
                <textarea
                  id="delivery-instructions"
                  v-model="form.instructions"
                  maxlength="1000"
                  rows="3"
                  placeholder="Fragile, call before arrival, gate code…"
                  class="w-full resize-y rounded-[6px] border border-slate-300 bg-white px-3 py-2.5 text-[15px] leading-6 focus:border-[var(--booking-primary)]"
                />
              </div>
              <div class="mt-5">
                <p class="mb-1.5 text-[15px] font-semibold text-slate-700">Package photo (optional)</p>
                <div v-if="form.photoUrl" class="flex items-center gap-3 rounded-[6px] border border-success-200 bg-success-50 p-3">
                  <img :src="form.photoUrl" alt="Package photo preview" width="56" height="56" class="size-14 rounded-[6px] object-cover">
                  <div class="min-w-0 flex-1">
                    <p class="text-[15px] font-semibold text-success-700">Photo added</p>
                    <p class="text-[14px] text-success-700">Stored in BOL cloud storage</p>
                  </div>
                  <button type="button" aria-label="Remove photo" class="flex size-11 items-center justify-center rounded-[6px] text-slate-600 hover:bg-white" @click="removePhoto"><X :size="16" /></button>
                </div>
                <label v-else class="booking-soft flex min-h-14 cursor-pointer items-center gap-3 rounded-[6px] border border-dashed border-slate-400 px-3.5 py-3 transition hover:border-[var(--booking-primary)]">
                  <span class="flex size-10 items-center justify-center rounded-[6px] bg-white text-slate-600">
                    <BolLoader v-if="uploading" :size="18" class="motion-reduce:animate-none" />
                    <Upload v-else :size="18" />
                  </span>
                  <span class="min-w-0 flex-1">
                    <span class="block text-[15px] font-semibold text-slate-800">{{ uploading ? 'Uploading photo…' : 'Add a photo of your item' }}</span>
                    <span class="mt-0.5 block text-[14px] text-slate-600">{{ photoUploadEnabled ? 'JPG, PNG or WebP up to 10 MB' : 'Photo upload is not configured' }}</span>
                  </span>
                  <input type="file" accept="image/png,image/jpeg,image/webp" class="sr-only" :disabled="uploading || !photoUploadEnabled" @change="uploadPhoto">
                </label>
              </div>
            </div>

            <div v-else-if="currentStep === 2" class="booking-panel rounded-xl border p-4 sm:p-6">
              <h2 class="text-[20px] font-semibold tracking-tight">Who’s sending and receiving?</h2>
              <p class="mt-1.5 text-[15px] leading-[1.55] text-slate-600">We use these details to coordinate the delivery.</p>
              <div class="booking-soft mt-5 space-y-4 rounded-[6px] border p-4">
                <div>
                  <h3 class="flex items-center gap-1.5 text-[15px] font-semibold text-slate-800 dark:text-slate-100">
                    <MapPin :size="15" /> Exact addresses (optional)
                  </h3>
                  <p class="mt-1 text-[14px] leading-[1.5] text-slate-600">Add a map pin if you have one. You can continue with the route city if not.</p>
                </div>
                <BookingLocationField v-model="form.pickup" label="Pickup address" allow-free-text />
                <div v-if="routeSelected?.is_multi_leg" class="rounded-[6px] border border-slate-200 bg-white p-3">
                  <p class="text-[14px] font-semibold text-slate-800">How should we deliver it?</p>
                  <div class="mt-2 grid gap-2 sm:grid-cols-2">
                    <button
                      type="button"
                      class="rounded-[6px] border p-2.5 text-left text-[14px] transition"
                      :class="form.finalDeliveryMode === 'doorstep' ? 'border-slate-900 bg-slate-50 font-semibold' : 'border-slate-300 bg-white'"
                      :aria-pressed="form.finalDeliveryMode === 'doorstep'"
                      @click="form.finalDeliveryMode = 'doorstep'"
                    >
                      Doorstep delivery
                      <span class="mt-0.5 block text-[12.5px] font-normal text-slate-500">Bring the package to my address.</span>
                    </button>
                    <button
                      type="button"
                      class="rounded-[6px] border p-2.5 text-left text-[14px] transition disabled:opacity-50"
                      :class="form.finalDeliveryMode === 'pickup_point' ? 'border-slate-900 bg-slate-50 font-semibold' : 'border-slate-300 bg-white'"
                      :disabled="!collectionPoint"
                      :aria-pressed="form.finalDeliveryMode === 'pickup_point'"
                      @click="form.finalDeliveryMode = 'pickup_point'"
                    >
                      Collect at pickup point
                      <span class="mt-0.5 block text-[12.5px] font-normal text-slate-500">Pick up the package myself.</span>
                    </button>
                  </div>
                  <p v-if="collectionPoint" class="mt-2 text-[13px] text-slate-600">
                    Pickup point: {{ collectionPoint.address }}<template v-if="collectionPoint.hours"> · {{ collectionPoint.hours }}</template>
                  </p>
                  <p v-else class="mt-2 text-[13px] text-slate-500">This route has no pickup point. Doorstep delivery only.</p>
                </div>
                <BookingLocationField v-if="!isCollecting" v-model="form.dropoff" label="Delivery address" allow-free-text />
                <div v-else-if="collectionPoint" class="rounded-[6px] border border-slate-200 bg-white p-3 text-[14px] text-slate-700">
                  <p class="font-semibold text-slate-800">Collection point</p>
                  <p class="mt-1">{{ collectionPoint.address }}</p>
                  <p v-if="collectionPoint.hours" class="mt-1 text-slate-500">{{ collectionPoint.hours }}</p>
                </div>
              </div>

              <div class="mt-5 grid gap-4 md:grid-cols-2">
                <section class="rounded-[6px] border border-slate-300 p-4">
                  <h3 class="mb-3 flex items-center gap-1.5 text-[15px] font-semibold text-slate-900">
                    <Send :size="15" /> Sender
                  </h3>
                  <label for="sender-name" class="mb-3 block">
                    <span class="mb-1.5 block text-[14px] font-semibold text-slate-700">Full name</span>
                    <input
                      id="sender-name"
                      v-model="form.senderName"
                      maxlength="120"
                      autocomplete="name"
                      placeholder="Your name"
                      class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white px-3 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                  </label>
                  <label for="sender-phone" class="block">
                    <span class="mb-1.5 block text-[14px] font-semibold text-slate-700">Phone number</span>
                    <input
                      id="sender-phone"
                      v-model="form.senderPhone"
                      maxlength="30"
                      type="tel"
                      inputmode="tel"
                      autocomplete="tel"
                      placeholder="+234 800 000 0000"
                      class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white px-3 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                  </label>
                </section>
                <section class="booking-soft rounded-[6px] border p-4">
                  <h3 class="mb-3 flex items-center gap-1.5 text-[15px] font-semibold text-slate-900">
                    <MapPin :size="15" /> Receiver
                  </h3>
                  <label for="receiver-name" class="mb-3 block">
                    <span class="mb-1.5 block text-[14px] font-semibold text-slate-700">Full name</span>
                    <input
                      id="receiver-name"
                      v-model="form.receiverName"
                      maxlength="120"
                      autocomplete="name"
                      placeholder="Who should receive it?"
                      class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white px-3 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                  </label>
                  <label for="receiver-phone" class="block">
                    <span class="mb-1.5 block text-[14px] font-semibold text-slate-700">Phone number</span>
                    <input
                      id="receiver-phone"
                      v-model="form.receiverPhone"
                      maxlength="30"
                      type="tel"
                      inputmode="tel"
                      placeholder="+234 800 000 0000"
                      class="min-h-12 w-full rounded-[6px] border border-slate-300 bg-white px-3 text-[15px] focus:border-[var(--booking-primary)]"
                    >
                  </label>
                </section>
              </div>

              <div v-if="authRequired && !signedIn" class="mt-5 rounded-[6px] border border-slate-300 p-4">
                <h3 class="text-[16px] font-semibold text-slate-900">Sign in to finish this booking</h3>
                <p class="mt-1 text-[14px] leading-[1.55] text-slate-600">
                  Sign in or create your BOL account with Google to send this request. Your route and package details are kept.
                </p>
                <div class="mt-3" @click.capture="saveBookingDraft">
                  <GoogleAuthButton
                    intent="customer"
                    :next="route.fullPath"
                    label="Continue with Google"
                  />
                </div>
                <p class="mt-2 text-[13px] leading-[1.5] text-slate-600">
                  New to BOL? This creates your account.
                </p>
              </div>
            </div>

            <div v-else-if="currentStep === 3 && !bookingReference" class="booking-panel rounded-[18px] border p-4 sm:p-6">
              <div class="flex items-start justify-between gap-3">
                <div class="flex items-start gap-3">
                  <span class="booking-icon-tile flex size-10 shrink-0 items-center justify-center rounded-xl bg-success-50 text-success-700 dark:text-success-200"><CheckCircle2 :size="18" /></span>
                  <div><h2 class="text-[16px] font-bold tracking-tight">Everything look right?</h2><p class="mt-1 text-[11.5px] text-slate-500">Review your details before sending this booking request.</p></div>
                </div>
                <span class="hidden shrink-0 rounded-full bg-slate-100 px-2 py-1 text-[9px] font-semibold text-slate-500 sm:inline dark:bg-white/10 dark:text-slate-300">Step 4 of 5</span>
              </div>
              <div v-if="authRequired && !signedIn" class="mt-4 rounded-[18px] border border-brand-200 bg-brand-50/50 p-3.5 sm:p-4 dark:border-brand-400/20 dark:bg-brand-400/5">
                <p class="inline-flex items-center gap-1.5 text-[10px] font-bold text-brand-700 dark:text-brand-200">
                  <UserRound :size="13" /> Account required
                </p>
                <h3 class="mt-1.5 text-[14px] font-bold">Continue with Google</h3>
                <p class="mt-1 text-[10.5px] leading-5 text-slate-500">
                  Sign in or create your BOL account with Google to send this booking. Your review details are kept.
                </p>
                <div class="mt-3" @click.capture="saveBookingDraft">
                  <GoogleAuthButton
                    intent="customer"
                    :next="route.fullPath"
                    label="Continue with Google"
                  />
                </div>
                <p class="mt-2 text-center text-[9.5px] leading-4 text-slate-500">
                  New to BOL? Your account is created automatically.
                </p>
              </div>
              <div class="mt-5 space-y-3">
                <section class="rounded-[18px] border border-brand-200/60 bg-brand-50 p-3.5 dark:border-brand-400/20">
                  <p class="text-[9px] font-bold text-brand-700/70 dark:text-brand-200/70">Route</p>
                  <div class="mt-2 grid gap-2 text-[11px] sm:grid-cols-2">
                    <p class="flex gap-2"><MapPin :size="13" class="mt-0.5 shrink-0 text-success-600" /><span><b>Pickup</b><br />{{ pickupText }}</span></p>
                    <p class="flex gap-2"><MapPin :size="13" class="mt-0.5 shrink-0 text-red-600" /><span><b>{{ isCollecting ? 'Pickup point' : 'Drop-off' }}</b><br />{{ isCollecting && collectionPoint ? collectionPoint.address : dropoffText }}</span></p>
                  </div>
                  <p v-if="form.pickup && form.dropoff" class="mt-2 text-[9px] font-medium text-success-700">Both locations have verified map pins.</p>
                </section>
                <section v-if="routeSelected" class="rounded-[18px] border border-success-200/60 bg-success-50 p-3.5 dark:border-success-500/20">
                  <p class="text-[9px] font-bold text-success-700/70 dark:text-success-200/70">Service</p>
                  <div class="mt-2 grid gap-2 text-[11px] sm:grid-cols-2">
                    <p><b>{{ serviceLabels[form.deliverySpeed] }}</b><br /><span class="text-slate-500">{{ formatMoney(selectedServiceOption?.price_minor || routeSelected.price_minor) }} base</span></p>
                    <p><b>Expected delivery</b><br /><span class="text-slate-500">
                      <template v-if="selectedServiceOption?.delivery_hours">{{ hoursLabel(selectedServiceOption.delivery_hours) }} after pickup</template>
                      <template v-else>Confirmed by {{ displayName }}</template>
                    </span></p>
                  </div>
                  <p class="mt-2 text-[10.5px] leading-5 text-slate-600 dark:text-slate-300">
                    <template v-if="prefill.serviceMode === 'dropoff'">
                      Drop-off: take the parcel to {{ routeSelected.dropoff_branch_name || hubLabel(routeSelected) }}<template v-if="routeSelected.dropoff_branch_address">, {{ routeSelected.dropoff_branch_address }}</template>.
                    </template>
                    <template v-else>
                      Pickup: a rider collects from {{ pickupText }}.
                    </template>
                  </p>
                  <p v-if="estimatedDeliveryPrice !== null" class="mt-1.5 text-[12px] font-bold text-slate-900 dark:text-white">Total before payment: {{ formatMoney(estimatedDeliveryPrice) }}</p>
                </section>
                <section class="rounded-[18px] border border-accent-200/60 bg-accent-50 p-3.5 dark:border-accent-400/20">
                  <p class="text-[9px] font-bold text-accent-700/70 dark:text-accent-200/70">Package</p>
                  <div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-2 text-[11px]">
                    <span class="font-semibold">{{ availableCategoryOptions.find((item) => item.value === form.category)?.label }}</span>
                    <span>{{ form.weightKg }} kg</span>
                    <span>Item value {{ formatMoney(declaredValueMinor) }}</span>
                  </div>
                  <p v-if="form.instructions" class="mt-2 text-[10.5px] leading-5 text-slate-500">{{ form.instructions }}</p>
                  <img v-if="form.photoUrl" :src="form.photoUrl" alt="Package" class="mt-3 h-24 w-28 rounded-xl object-cover" />
                </section>
                <section class="rounded-[18px] border border-brand-200/60 bg-brand-50 p-3.5 dark:border-brand-400/20">
                  <p class="text-[9px] font-bold text-brand-700/70 dark:text-brand-200/70">People</p>
                  <div class="mt-2 grid gap-2 text-[11px] sm:grid-cols-2">
                    <p><b>{{ form.senderName }}</b><br /><span class="text-slate-500">{{ form.senderPhone }}, Sender</span></p>
                    <p><b>{{ form.receiverName }}</b><br /><span class="text-slate-500">{{ form.receiverPhone }}, Receiver</span></p>
                  </div>
                </section>
              </div>
              <div class="mt-4 flex items-start gap-2 rounded-[18px] border border-accent-200/70 bg-accent-50 p-3.5 dark:border-accent-400/20">
                <span class="flex size-6 shrink-0 items-center justify-center rounded-lg bg-white text-accent-700 shadow-sm dark:bg-white/10 dark:text-accent-200">
                  <Info :size="13" />
                </span>
                <p v-if="estimatedDeliveryPrice !== null" class="text-[10.5px] leading-5 text-success-700 dark:text-success-200">
                  <b>Zone route delivery: {{ formatMoney(estimatedDeliveryPrice) }}.</b>
                  Calculated from the provider’s base route price, included weight and extra-kilogram fee.
                </p>
                <p v-else class="text-[10.5px] leading-5 text-accent-800 dark:text-accent-200">
                  <b>Delivery fee: confirmed by {{ displayName }}.</b>
                  There isn’t a published rate for this package weight. They’ll confirm the amount with you before dispatch.
                </p>
              </div>
            </div>

            <div
              v-else-if="currentStep === 4 && bookingReference"
              class="relative overflow-hidden rounded-[18px] border border-success-200/70 bg-success-50 px-4 py-8 sm:px-8 sm:py-10 dark:border-success-500/20"
            >
              <div class="relative text-center">
                <span class="booking-icon-tile mx-auto flex size-14 items-center justify-center rounded-[18px] bg-success-500 text-white shadow-lg"><CheckCircle2 :size="27" /></span>
                <p class="mt-5 text-[10px] font-bold text-success-700 dark:text-success-200">Request received</p>
                <h2 class="mt-2 text-[clamp(1.45rem,3vw,2rem)] font-extrabold tracking-tight">You’re all set.</h2>
                <p class="mx-auto mt-2 max-w-md text-[12px] leading-6 text-slate-500">
                  {{ displayName }} has your delivery request and will coordinate the pickup.
                  <template v-if="submittedPriceIsEstimate">They’ll confirm the delivery fee with you.</template>
                  <template v-else-if="submittedPriceMinor !== null">Your published {{ serviceLabels[form.deliverySpeed] }} price is {{ formatMoney(submittedPriceMinor) }}.</template>
                </p>
                <div v-if="submittedBreakdown && submittedPriceMinor !== null" class="mx-auto mt-4 max-w-sm rounded-xl border border-success-200/70 bg-white/85 p-3 text-left text-[11.5px] text-slate-700">
                  <p class="font-semibold text-slate-900">Price breakdown</p>
                  <dl class="mt-2 space-y-1">
                    <div class="flex justify-between gap-3"><dt>Base price</dt><dd>{{ formatMoney(submittedBreakdown.base) }}</dd></div>
                    <div v-if="submittedBreakdown.weight_charge" class="flex justify-between gap-3"><dt>Extra weight</dt><dd>{{ formatMoney(submittedBreakdown.weight_charge) }}</dd></div>
                    <div v-if="submittedBreakdown.size_charge" class="flex justify-between gap-3"><dt>Size tier</dt><dd>{{ formatMoney(submittedBreakdown.size_charge) }}</dd></div>
                    <div v-if="submittedBreakdown.service_surcharge" class="flex justify-between gap-3"><dt>Service surcharge</dt><dd>{{ formatMoney(submittedBreakdown.service_surcharge) }}</dd></div>
                    <div v-if="submittedBreakdown.handover_adjustment" class="flex justify-between gap-3"><dt>{{ submittedBreakdown.handover_adjustment > 0 ? 'Pickup fee' : 'Hub discount' }}</dt><dd>{{ formatMoney(submittedBreakdown.handover_adjustment) }}</dd></div>
                    <div v-if="submittedBreakdown.cod_fee" class="flex justify-between gap-3"><dt>Cash on delivery fee</dt><dd>{{ formatMoney(submittedBreakdown.cod_fee) }}</dd></div>
                    <div v-if="submittedBreakdown.insurance_fee" class="flex justify-between gap-3"><dt>Insurance</dt><dd>{{ formatMoney(submittedBreakdown.insurance_fee) }}</dd></div>
                    <div v-if="submittedBreakdown.rounding" class="flex justify-between gap-3"><dt>Rounding</dt><dd>{{ formatMoney(submittedBreakdown.rounding) }}</dd></div>
                    <div class="flex justify-between gap-3 border-t border-success-200/70 pt-1 font-semibold text-slate-900"><dt>Total</dt><dd>{{ formatMoney(submittedBreakdown.total) }}</dd></div>
                  </dl>
                </div>
                <p class="mx-auto mt-4 inline-flex flex-wrap items-center justify-center gap-2 rounded-full border border-success-200/70 bg-white/80 px-4 py-2 font-mono text-[10.5px] font-bold text-slate-700 shadow-sm dark:border-success-500/20 dark:bg-white/10 dark:text-slate-100">
                  Booking reference <span class="text-success-700 dark:text-success-200">{{ bookingCode }}</span>
                </p>
              </div>

              <div class="relative mt-6 grid gap-3 text-left md:grid-cols-2">
                <section
                  v-if="!bookingSavedToAccount && signedIn"
                  class="rounded-[18px] border border-white/70 bg-white/85 p-4 shadow-sm dark:border-white/10 dark:bg-white/5"
                >
                  <p class="inline-flex items-center gap-1.5 text-[10px] font-bold text-success-700 dark:text-success-200">
                    <UserPlus :size="13" /> Optional
                  </p>
                  <h3 class="mt-1.5 text-[13.5px] font-bold">Save this booking</h3>
                  <p class="mt-1 text-[10.5px] leading-5 text-slate-500">
                    Create a free account to follow this parcel in your dashboard and keep bookings from every provider in one place.
                  </p>

                  <p
                    v-if="registerError"
                    role="alert"
                    class="mt-3 flex items-start gap-1.5 rounded-lg border border-red-200 bg-red-50 px-2.5 py-2 text-[10.5px] leading-4 text-red-700"
                  >
                    <CircleAlert :size="12" class="mt-0.5 shrink-0" />{{ registerError }}
                  </p>

                  <button
                    type="button"
                    :disabled="registering"
                    class="mt-3 inline-flex min-h-9 w-full items-center justify-center gap-1.5 rounded-lg px-3 text-[11px] font-bold text-white disabled:opacity-60"
                    :style="{ backgroundColor: primary }"
                    @click="claimBooking"
                  >
                    <BolLoader v-if="registering" :size="13" />
                    <UserPlus v-else :size="13" />
                    {{ registering ? 'Saving…' : 'Save to my account' }}
                  </button>
                  <p class="mt-2 text-[9.5px] text-slate-500">You can skip this and still track the parcel with the link beside it.</p>
                </section>

                <section
                  v-else-if="!signedIn"
                  class="rounded-[18px] border border-white/70 bg-white/85 p-4 shadow-sm dark:border-white/10 dark:bg-white/5"
                >
                  <p class="inline-flex items-center gap-1.5 text-[10px] font-bold text-success-700 dark:text-success-200">
                    <UserPlus :size="13" /> Optional
                  </p>
                  <h3 class="mt-1.5 text-[13.5px] font-bold">Create an account to save this booking</h3>
                  <p class="mt-1 text-[10.5px] leading-5 text-slate-500">
                    Follow this parcel in your dashboard and keep bookings from every provider in one place.
                  </p>
                  <p
                    v-if="registerError"
                    role="alert"
                    class="mt-3 flex items-start gap-1.5 rounded-lg border border-red-200 bg-red-50 px-2.5 py-2 text-[10.5px] leading-4 text-red-700"
                  >
                    <CircleAlert :size="12" class="mt-0.5 shrink-0" />{{ registerError }}
                  </p>
                  <div class="mt-3 space-y-2">
                    <input
                      v-model="accountForm.fullName"
                      type="text"
                      placeholder="Full name"
                      class="min-h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] text-slate-700"
                    >
                    <input
                      v-model="accountForm.email"
                      type="email"
                      placeholder="Email address"
                      class="min-h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] text-slate-700"
                    >
                    <input
                      v-model="accountForm.phone"
                      type="tel"
                      placeholder="Phone number (optional)"
                      class="min-h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] text-slate-700"
                    >
                    <input
                      v-model="accountForm.password"
                      type="password"
                      placeholder="Password (8+ characters)"
                      class="min-h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] text-slate-700"
                    >
                  </div>
                  <button
                    type="button"
                    :disabled="registering"
                    class="mt-3 inline-flex min-h-9 w-full items-center justify-center gap-1.5 rounded-lg px-3 text-[11px] font-bold text-white disabled:opacity-60"
                    :style="{ backgroundColor: primary }"
                    @click="claimBooking"
                  >
                    <BolLoader v-if="registering" :size="13" />
                    <UserPlus v-else :size="13" />
                    {{ registering ? 'Saving…' : 'Create account and save' }}
                  </button>
                  <p class="mt-2 text-[9.5px] text-slate-500">You can skip this and still track the parcel with the link beside it.</p>
                </section>

                <section
                  v-else
                  class="rounded-[18px] border border-success-200/70 bg-white/85 p-4 shadow-sm dark:border-success-500/20 dark:bg-white/5"
                >
                  <p class="inline-flex items-center gap-1.5 text-[10px] font-bold text-success-700 dark:text-success-200">
                    <CheckCircle2 :size="13" /> Saved
                  </p>
                  <h3 class="mt-1.5 text-[13.5px] font-bold">This booking is in your dashboard</h3>
                  <p class="mt-1 text-[10.5px] leading-5 text-slate-500">
                    Follow it any time from your account, along with every other provider you book with.
                  </p>
                  <NuxtLink
                    to="/dashboard"
                    class="mt-3 inline-flex min-h-9 w-full items-center justify-center gap-1.5 rounded-lg px-3 text-[11px] font-bold text-white"
                    :style="{ backgroundColor: primary }"
                  >
                    Open my dashboard <ArrowRight :size="13" />
                  </NuxtLink>
                </section>

                <section class="rounded-[18px] border border-brand-200/70 bg-white/85 p-4 shadow-sm dark:border-brand-400/20 dark:bg-white/5">
                  <p class="inline-flex items-center gap-1.5 text-[10px] font-bold text-brand-700 dark:text-brand-200">
                    <MapPin :size="13" /> Track without an account
                  </p>
                  <h3 class="mt-1.5 text-[13.5px] font-bold">Your tracking link</h3>
                  <p class="mt-1 text-[10.5px] leading-5 text-slate-500">
                    Copy this link or keep the code handy. It updates as {{ displayName }} moves the parcel.
                  </p>
                  <div v-if="trackingUrl" class="mt-3">
                    <p class="truncate rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-2 font-mono text-[10px] text-slate-600">
                      {{ trackingUrl }}
                    </p>
                    <div class="mt-2 flex gap-2">
                      <button
                        type="button"
                        class="inline-flex min-h-9 flex-1 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 text-[10.5px] font-semibold text-slate-700 transition hover:bg-slate-50"
                        @click="copyTrackingLink"
                      >
                        <Check v-if="copiedTracking" :size="13" class="text-success-600" />
                        <Copy v-else :size="13" />
                        {{ copiedTracking ? 'Copied' : 'Copy link' }}
                      </button>
                      <NuxtLink
                        :to="`/track/${trackingCode}`"
                        class="inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg px-2.5 text-[10.5px] font-semibold text-white"
                        :style="{ backgroundColor: primary }"
                      >
                        Open tracker <ArrowRight :size="12" />
                      </NuxtLink>
                    </div>
                    <p v-if="copyError" class="mt-1.5 text-[9.5px] text-red-600">{{ copyError }}</p>
                  </div>
                </section>
              </div>
              <p class="relative mt-4 text-center text-[10px] text-slate-500">
                Keep the reference or tracking link handy if you contact the provider.
              </p>
            </div>

            <div v-if="currentStep < 4" class="mt-4 flex items-center justify-between gap-3">
              <button
                v-if="currentStep > 0"
                type="button"
                class="inline-flex min-h-11 items-center gap-1.5 rounded-xl px-3.5 text-[11px] font-semibold text-slate-500 transition hover:bg-white hover:text-slate-900 dark:hover:bg-white/10 dark:hover:text-white"
                @click="previousStep"
              >
                <ArrowLeft :size="14" /> Back
              </button>
              <span v-else />
              <button
                v-if="currentStep < 3"
                type="button"
                class="inline-flex min-h-11 items-center gap-2 rounded-xl px-5 text-[11px] font-bold text-white shadow-lg transition hover:-translate-y-0.5 hover:shadow-xl"
                :style="{ backgroundColor: primary, color: onPrimary }"
                @click="nextStep"
              >
                Continue <ArrowRight :size="14" />
              </button>
              <button
                v-else
                type="button"
                :disabled="saving"
                class="inline-flex min-h-11 items-center gap-2 rounded-xl px-5 text-[11px] font-bold text-white shadow-lg transition hover:-translate-y-0.5 hover:shadow-xl disabled:cursor-wait disabled:opacity-70"
                :style="{ backgroundColor: primary, color: onPrimary }"
                @click="createBooking"
              >
                <BolLoader v-if="saving" :size="14" />
                <Send v-else :size="14" />
                {{ saving ? 'Sending request…' : 'Request this delivery' }}
              </button>
            </div>
            </template>
            <section v-else class="booking-panel rounded-xl border p-6 sm:p-8" aria-label="Bookings paused">
              <CircleAlert :size="24" class="text-accent-600" />
              <h2 class="mt-3 text-[20px] font-semibold tracking-tight">Not currently taking bookings</h2>
              <p class="mt-2 max-w-[55ch] text-[15px] leading-[1.6] text-slate-600">
                {{ displayName }} has paused bookings on BOL. Check back later, or contact the provider directly.
              </p>
              <a
                v-if="company.business_email"
                :href="`mailto:${company.business_email}`"
                class="mt-4 inline-flex min-h-11 items-center gap-2 rounded-[6px] border border-slate-300 px-3.5 text-[14px] font-medium text-slate-700 transition hover:border-slate-400"
              >
                <Mail :size="15" :style="{ color: primary }" /> {{ company.business_email }}
              </a>
            </section>
          </section>

          <aside v-if="!isSuspended" class="space-y-4 lg:sticky lg:top-6">
            <section class="booking-panel overflow-hidden rounded-[18px] border">
              <div
                class="px-4 py-3.5 sm:px-5"
                :style="{ backgroundColor: primary }"
              >
                <p class="text-[10px] font-bold" :style="{ color: onPrimary }">Your delivery at a glance</p>
              </div>
              <div class="p-4 sm:p-5">
                <div class="space-y-3">
                  <div class="flex gap-2.5">
                    <span class="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-full bg-success-50 text-success-700 dark:bg-success-500/15 dark:text-success-200"><MapPin :size="12" /></span>
                    <div class="min-w-0"><p class="text-[9px] font-bold text-slate-500">From</p><p class="mt-0.5 truncate text-[11px] font-semibold">{{ pickupText || 'Pickup location' }}</p></div>
                  </div>
                  <div class="ml-3 h-4 border-l border-dashed border-slate-300 dark:border-white/20" />
                  <div class="flex gap-2.5">
                    <span class="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-full bg-red-50 text-red-700 dark:bg-red-400/15 dark:text-red-200"><MapPin :size="12" /></span>
                    <div class="min-w-0"><p class="text-[9px] font-bold text-slate-500">To</p><p class="mt-0.5 truncate text-[11px] font-semibold">{{ dropoffText || 'Drop-off location' }}</p></div>
                  </div>
                </div>
                <div class="my-4 h-px bg-slate-100 dark:bg-white/10" />
                <div class="flex items-center justify-between gap-3">
                  <span class="text-[11px] text-slate-500">Estimated delivery fee</span>
                  <span v-if="estimatedDeliveryPrice !== null" class="text-[15px] font-extrabold tracking-tight">{{ formatMoney(estimatedDeliveryPrice) }}</span>
                  <span v-else class="rounded-full bg-accent-50 px-2.5 py-1 text-[9px] font-bold text-accent-700 dark:bg-accent-400/10 dark:text-accent-200">Provider confirms</span>
                </div>
                <p v-if="estimatedDeliveryPrice !== null" class="mt-1 text-[9.5px] text-slate-500">Zone route, base price plus published extra-weight fee</p>
                <p class="mt-2 text-[9.5px] leading-4 text-slate-500">The item value below is for protection and is not your delivery charge.</p>
                <div class="booking-soft mt-3 flex items-center justify-between rounded-xl border px-3 py-2.5">
                  <span class="text-[10px] text-slate-500">Item value</span>
                  <span class="text-[11px] font-bold">{{ formatMoney(declaredValueMinor) }}</span>
                </div>
              </div>
              <div class="booking-soft flex items-center gap-2 border-t px-4 py-3 text-[9.5px] text-slate-500 sm:px-5">
                <ShieldCheck :size="13" class="shrink-0 text-success-600" /> Your details go straight to {{ displayName }}.
              </div>
            </section>

            <section class="booking-soft rounded-[18px] border p-4">
              <p class="flex items-center gap-1.5 text-[10px] font-bold text-slate-800 dark:text-slate-100">
                <UserRound :size="12" :style="{ color: primary }" /> Need a hand?
              </p>
              <a v-if="company.phone" :href="phoneHref" class="mt-2 inline-flex items-center gap-1.5 text-[10.5px] font-semibold" :style="{ color: primary }">
                Contact {{ displayName }} <ArrowRight :size="12" />
              </a>
              <p v-else class="mt-1.5 text-[10px] leading-5 text-slate-500">Your booking request will be sent directly to the provider.</p>
            </section>
          </aside>
        </div>
      </template>
      <footer class="flex flex-wrap items-center justify-between gap-3 border-t border-slate-200/70 pt-5 text-[9.5px] text-slate-500 dark:border-white/10">
        <span class="inline-flex items-center gap-1.5"><ShieldCheck :size="12" class="text-success-500" /> {{ displayName }}, {{ location }}</span>
        <NuxtLink to="/" class="font-semibold text-slate-500 transition hover:text-slate-900 dark:hover:text-white">Powered by BOL</NuxtLink>
      </footer>
    </main>
  </div>
</template>
