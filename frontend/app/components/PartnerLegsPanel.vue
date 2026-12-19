<script setup lang="ts">
import { AlertTriangle, ArrowRight, Check, Loader2, PackageCheck, Pencil, RefreshCw, Truck, Upload, X } from 'lucide-vue-next'

const props = defineProps<{ deliveryId: string }>()
const emit = defineEmits<{ (event: 'changed'): void }>()

interface DeliveryLeg {
  id: string
  sequence: number
  operator_type: 'self' | 'partner'
  partner_id: string | null
  operator_name: string
  from_label: string
  to_label: string
  agreed_cost_minor: number
  estimated_duration_hours: number
  handover_buffer_hours: number
  tracking_mode: 'reference_only' | 'provider_reported'
  pickup_address: string
  pickup_hours: string
  status: string
  is_current: boolean
  started_at: string | null
  expected_by: string | null
  completed_at: string | null
  no_recent_update: boolean
  reporting_stale_flagged_at: string | null
}

interface Handover {
  id: string
  from_leg_id: string
  to_leg_id: string
  from_operator_name: string
  to_operator_name: string
  handed_over_at: string
  location: string
  waybill_reference: string
  partner_tracking_url: string
  proof_file_id: string | null
}

interface LegsPayload {
  status: string
  is_paid: boolean
  is_multi_leg: boolean
  final_delivery_mode: string | null
  current_leg_id: string | null
  no_recent_update: boolean
  legs: DeliveryLeg[]
  handovers: Handover[]
}

interface PartnerOption {
  id: string
  name: string
  status: 'active' | 'inactive'
}

const { api } = useApi()
const { notify, can } = useWorkspace()
const { uploadCompanyFile } = useUploads()

const loading = ref(true)
const busyKey = ref('')
const error = ref('')
const notice = ref('')
const disabled = ref(false)
const payload = ref<LegsPayload | null>(null)
const partners = ref<PartnerOption[]>([])
const proofNames = reactive<Record<string, string>>({})
const uploadingLeg = ref('')

const statusForms = reactive<Record<string, { status: string; note: string }>>({})
const handoverForms = reactive<Record<string, { location: string; waybill_reference: string; partner_tracking_url: string; proof_file_id: string }>>({})
const operatorForms = reactive<Record<string, { operator_type: 'self' | 'partner'; partner_id: string; cost: string; tracking_mode: string }>>({})

const statusOptions = [
  { value: 'picked_up', label: 'Picked up' },
  { value: 'in_transit', label: 'In transit' },
  { value: 'arrived_at_hub', label: 'Arrived at hub' },
  { value: 'out_for_delivery', label: 'Out for delivery' },
  { value: 'ready_for_collection', label: 'Ready for collection' },
  { value: 'exception', label: 'Exception' },
  { value: 'delivery_failed', label: 'Delivery failed' },
  { value: 'returned', label: 'Returned' },
]

const statusLabels: Record<string, string> = {
  pending: 'Pending', assigned: 'Assigned', picked_up: 'Picked up', in_transit: 'In transit',
  arrived_at_hub: 'Arrived at hub', out_for_delivery: 'Out for delivery',
  ready_for_collection: 'Ready for collection', delivered: 'Delivered', exception: 'Exception',
  delivery_failed: 'Delivery failed', returned: 'Returned', cancelled: 'Cancelled',
}

const activePartners = computed(() => partners.value.filter((partner) => partner.status === 'active'))
const canUpdate = computed(() => can('shipments.update'))
const legs = computed(() => payload.value?.legs ?? [])

function sf(legId: string) {
  if (!statusForms[legId]) statusForms[legId] = { status: 'picked_up', note: '' }
  return statusForms[legId]
}
function hf(legId: string) {
  if (!handoverForms[legId]) handoverForms[legId] = { location: '', waybill_reference: '', partner_tracking_url: '', proof_file_id: '' }
  return handoverForms[legId]
}
function of(legId: string) {
  if (!operatorForms[legId]) operatorForms[legId] = { operator_type: 'self', partner_id: '', cost: '0', tracking_mode: 'provider_reported' }
  return operatorForms[legId]
}

function formatMoney(minor: number) {
  return new Intl.NumberFormat('en-NG', { style: 'currency', currency: 'NGN', maximumFractionDigits: 0 }).format(minor / 100)
}

function formatTime(value: string | null) {
  if (!value) return ''
  return new Date(value).toLocaleString()
}

function isLast(leg: DeliveryLeg) {
  return leg.sequence === Math.max(...legs.value.map((item) => item.sequence))
}

function handoverFor(legId: string) {
  return payload.value?.handovers.find((item) => item.to_leg_id === legId) ?? null
}

function canEditOperator(leg: DeliveryLeg) {
  return canUpdate.value && !leg.started_at && !leg.completed_at && ['pending', 'assigned'].includes(leg.status) && !handoverFor(leg.id)
}

function ensureForms(list: DeliveryLeg[]) {
  for (const leg of list) {
    if (!statusForms[leg.id]) statusForms[leg.id] = { status: leg.status === 'pending' ? 'picked_up' : 'in_transit', note: '' }
    if (!handoverForms[leg.id]) {
      handoverForms[leg.id] = { location: leg.to_label || '', waybill_reference: '', partner_tracking_url: '', proof_file_id: '' }
    }
    if (!operatorForms[leg.id]) {
      operatorForms[leg.id] = {
        operator_type: leg.operator_type,
        partner_id: leg.partner_id ?? '',
        cost: String(Math.round(leg.agreed_cost_minor / 100)),
        tracking_mode: leg.tracking_mode,
      }
    }
  }
}

async function fetchAll() {
  loading.value = true
  error.value = ''
  try {
    payload.value = await api<LegsPayload>(`/companies/me/deliveries/${props.deliveryId}/legs`)
    disabled.value = false
    ensureForms(payload.value.legs ?? [])
    if (can('partners.view') && !partners.value.length) {
      try {
        partners.value = (await api<{ partners: PartnerOption[] }>('/companies/me/partners')).partners ?? []
      } catch { /* operator change select stays empty */ }
    }
  } catch (err) {
    const message = apiErrorMessage(err, 'Could not load shipment legs.')
    if (/not enabled/i.test(message)) disabled.value = true
    else error.value = message
  } finally {
    loading.value = false
  }
}

watch(() => props.deliveryId, () => { void fetchAll() }, { immediate: true })

async function reload() {
  await fetchAll()
  emit('changed')
}

async function updateStatus(leg: DeliveryLeg) {
  const form = sf(leg.id)
  if (!form.status) return
  const key = `status-${leg.id}`
  busyKey.value = key
  error.value = ''
  notice.value = ''
  try {
    await api(`/companies/me/deliveries/${props.deliveryId}/legs/${leg.id}/status`, {
      method: 'POST',
      body: { status: form.status, note: form.note.trim() },
    })
    notice.value = 'Leg status updated. The customer timeline records you as the reporter.'
    form.note = ''
    await reload()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not update this leg.')
  } finally {
    busyKey.value = ''
  }
}

async function recordHandover(leg: DeliveryLeg) {
  const form = hf(leg.id)
  if (!form) return
  if (!form.waybill_reference.trim() && !form.proof_file_id) {
    error.value = 'Add a waybill/reference number or attach a photo of the waybill or parcel.'
    return
  }
  const key = `handover-${leg.id}`
  busyKey.value = key
  error.value = ''
  notice.value = ''
  try {
    await api(`/companies/me/deliveries/${props.deliveryId}/legs/${leg.id}/handover`, {
      method: 'POST',
      body: {
        location: form.location.trim(),
        waybill_reference: form.waybill_reference.trim(),
        partner_tracking_url: form.partner_tracking_url.trim(),
        proof_file_id: form.proof_file_id || undefined,
      },
    })
    notice.value = 'Handover recorded. Custody moved to the next leg.'
    form.waybill_reference = ''
    form.partner_tracking_url = ''
    form.proof_file_id = ''
    delete proofNames[leg.id]
    await reload()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not record this handover.')
  } finally {
    busyKey.value = ''
  }
}

async function onProofFile(legId: string, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadingLeg.value = legId
  error.value = ''
  try {
    const uploaded = await uploadCompanyFile(file, 'delivery_proof')
    hf(legId).proof_file_id = uploaded.file.id
    proofNames[legId] = file.name
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not upload the proof photo.')
  } finally {
    uploadingLeg.value = ''
    input.value = ''
  }
}

function clearProof(legId: string) {
  hf(legId).proof_file_id = ''
  delete proofNames[legId]
}

async function saveOperator(leg: DeliveryLeg) {
  const form = of(leg.id)
  if (!form) return
  if (form.operator_type === 'partner' && !form.partner_id) {
    error.value = 'Choose a partner for this leg.'
    return
  }
  const cost = Number(form.cost)
  if (!Number.isFinite(cost) || cost < 0) {
    error.value = 'Enter a valid agreed leg cost.'
    return
  }
  const key = `operator-${leg.id}`
  busyKey.value = key
  error.value = ''
  notice.value = ''
  try {
    await api(`/companies/me/deliveries/${props.deliveryId}/legs/${leg.id}/operator`, {
      method: 'PATCH',
      body: {
        operator_type: form.operator_type,
        partner_id: form.operator_type === 'partner' ? form.partner_id : undefined,
        agreed_cost_minor: Math.round(cost * 100),
        tracking_mode: form.tracking_mode,
      },
    })
    notice.value = 'Carrier changed for this leg. The customer price did not change.'
    await reload()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not change the operator.')
  } finally {
    busyKey.value = ''
  }
}
</script>

<template>
  <div class="rounded-xl border border-ink-900/10 bg-white p-3 dark:bg-slate-900/60">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <span class="flex size-8 items-center justify-center rounded-lg bg-brand-50 text-brand-700"><Truck :size="15" /></span>
        <div>
          <p class="text-[11.5px] font-semibold">Shipment legs</p>
          <p class="text-[10px] text-ink-900/45">One custodian at a time. Record a handover before the next leg can update.</p>
        </div>
      </div>
      <button type="button" class="flex size-8 items-center justify-center rounded-lg text-ink-900/45 hover:bg-canvas" aria-label="Refresh legs" :disabled="loading" @click="reload">
        <Loader2 v-if="loading" :size="14" class="animate-spin" />
        <RefreshCw v-else :size="14" />
      </button>
    </div>

    <div v-if="loading && !payload" class="flex items-center gap-2 p-4 text-[11.5px] text-ink-900/50">
      <Loader2 :size="14" class="animate-spin" /> Loading legs…
    </div>
    <p v-else-if="disabled" class="mt-2 text-[11px] text-ink-900/50">Partner carriers are not enabled for your company.</p>
    <template v-else-if="payload">
      <p v-if="error" role="alert" class="mt-2 rounded-lg border border-red-200 bg-red-50 px-2.5 py-2 text-[11px] text-red-700">{{ error }}</p>
      <p v-if="notice" class="mt-2 rounded-lg border border-success-200 bg-success-50 px-2.5 py-2 text-[11px] text-success-700">{{ notice }}</p>
      <p v-if="payload.no_recent_update" class="mt-2 flex items-start gap-1.5 rounded-lg border border-accent-200 bg-accent-50 px-2.5 py-2 text-[11px] text-accent-800">
        <AlertTriangle :size="13" class="mt-0.5 shrink-0" />
        No recent update: the current leg is past its expected time. Update the leg or contact the partner.
      </p>

      <div class="mt-3 space-y-2.5">
        <div
          v-for="leg in legs"
          :key="leg.id"
          class="rounded-xl border p-3"
          :class="leg.is_current ? 'border-brand-300 bg-brand-50/30' : 'border-ink-900/10 bg-canvas/40'"
        >
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div class="min-w-0">
              <p class="text-[11.5px] font-semibold">
                Leg {{ leg.sequence }} · {{ leg.operator_name }}
                <span v-if="leg.is_current" class="ml-1 rounded-full bg-brand-100 px-1.5 py-0.5 text-[9px] font-bold text-brand-700">CURRENT CUSTODIAN</span>
              </p>
              <p class="mt-0.5 flex flex-wrap items-center gap-1 text-[10.5px] text-ink-900/50">
                <span>{{ leg.from_label || 'Start' }}</span><ArrowRight :size="11" /><span>{{ leg.to_label || 'End' }}</span>
                <span>· {{ leg.tracking_mode === 'reference_only' ? 'Reference only' : 'Provider reported' }}</span>
                <span>· cost {{ formatMoney(leg.agreed_cost_minor) }}</span>
              </p>
            </div>
            <span class="rounded-full border px-2 py-0.5 text-[9.5px] font-semibold capitalize" :class="leg.status === 'delivered' ? 'border-success-200 bg-success-50 text-success-700' : leg.status === 'exception' || leg.status === 'delivery_failed' ? 'border-red-200 bg-red-50 text-red-700' : 'border-ink-900/10 bg-white text-ink-900/60'">
              {{ statusLabels[leg.status] ?? leg.status }}
            </span>
          </div>

          <p v-if="leg.no_recent_update" class="mt-2 flex items-start gap-1.5 rounded-lg border border-accent-200 bg-accent-50 px-2 py-1.5 text-[10.5px] text-accent-800">
            <AlertTriangle :size="12" class="mt-0.5 shrink-0" /> No recent update · expected by {{ formatTime(leg.expected_by) }}
          </p>
          <p v-else-if="leg.expected_by && !leg.completed_at" class="mt-1 text-[10px] text-ink-900/45">Expected by {{ formatTime(leg.expected_by) }}</p>
          <p v-if="leg.completed_at" class="mt-1 text-[10px] text-ink-900/45">Completed {{ formatTime(leg.completed_at) }}</p>
          <p v-if="leg.pickup_address" class="mt-1 text-[10px] text-ink-900/45">Collection point: {{ leg.pickup_address }}<span v-if="leg.pickup_hours"> · {{ leg.pickup_hours }}</span></p>

          <p v-if="handoverFor(leg.id)" class="mt-2 rounded-lg border border-ink-900/8 bg-white px-2.5 py-2 text-[10.5px] text-ink-900/60">
            Received from {{ handoverFor(leg.id)?.from_operator_name }} on {{ formatTime(handoverFor(leg.id)?.handed_over_at ?? null) }}
            <span v-if="handoverFor(leg.id)?.waybill_reference"> · Waybill {{ handoverFor(leg.id)?.waybill_reference }}</span>
            <span v-if="handoverFor(leg.id)?.location"> · {{ handoverFor(leg.id)?.location }}</span>
            <a v-if="handoverFor(leg.id)?.partner_tracking_url" :href="handoverFor(leg.id)?.partner_tracking_url" target="_blank" rel="noopener noreferrer" class="ml-1 font-semibold text-brand-700 underline">Partner tracking</a>
          </p>

          <template v-if="canUpdate && leg.is_current && !leg.completed_at">
            <form class="mt-3 grid gap-2 border-t border-ink-900/8 pt-2.5 sm:grid-cols-[1fr_1fr_auto] sm:items-end" @submit.prevent="updateStatus(leg)">
              <label>
                <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Update status</span>
                <select v-model="sf(leg.id).status" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px] dark:border-slate-700 dark:bg-slate-950/40">
                  <option v-for="option in statusOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
                </select>
              </label>
              <label>
                <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Note (optional)</span>
                <input v-model="sf(leg.id).note" maxlength="500" placeholder="e.g. Left Aba park at 7am" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px] dark:border-slate-700 dark:bg-slate-950/40" />
              </label>
              <button type="submit" class="inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg bg-accent-500 px-3 py-2 text-[11px] font-semibold text-white hover:bg-accent-400 disabled:opacity-50" :disabled="busyKey === `status-${leg.id}`">
                <Loader2 v-if="busyKey === `status-${leg.id}`" :size="12" class="animate-spin" />
                <Check v-else :size="12" /> Save update
              </button>
            </form>
            <p v-if="isLast(leg)" class="mt-1.5 text-[10px] text-ink-900/45">Final delivery is completed with the receiver's delivery code, not here.</p>
          </template>

          <form
            v-if="canUpdate && leg.is_current && !leg.completed_at && !isLast(leg)"
            class="mt-3 grid gap-2 rounded-lg border border-brand-200 bg-white p-2.5 sm:grid-cols-2"
            @submit.prevent="recordHandover(leg)"
          >
            <p class="text-[10.5px] font-semibold sm:col-span-2">Record handover to leg {{ leg.sequence + 1 }} ({{ legs.find((item) => item.sequence === leg.sequence + 1)?.operator_name }})</p>
            <label>
              <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Handover location</span>
              <input v-model="hf(leg.id).location" maxlength="300" placeholder="Park or partner office" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]" />
            </label>
            <label>
              <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Waybill / partner reference</span>
              <input v-model="hf(leg.id).waybill_reference" maxlength="120" placeholder="e.g. GIG-88213" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]" />
            </label>
            <label class="sm:col-span-2">
              <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Partner tracking link (optional)</span>
              <input v-model="hf(leg.id).partner_tracking_url" maxlength="500" placeholder="https://…" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]" />
            </label>
            <div class="sm:col-span-2">
              <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Photo of the waybill or parcel (or use a waybill number above)</span>
              <div class="flex flex-wrap items-center gap-2">
                <label class="inline-flex min-h-9 cursor-pointer items-center gap-1.5 rounded-lg border border-ink-900/12 px-2.5 py-2 text-[10.5px] font-semibold hover:bg-canvas">
                  <Loader2 v-if="uploadingLeg === leg.id" :size="12" class="animate-spin" />
                  <Upload v-else :size="12" />
                  {{ uploadingLeg === leg.id ? 'Uploading…' : 'Attach photo' }}
                  <input type="file" accept="image/png,image/jpeg,image/webp,application/pdf" class="hidden" :disabled="uploadingLeg === leg.id" @change="onProofFile(leg.id, $event)" />
                </label>
                <span v-if="proofNames[leg.id]" class="inline-flex items-center gap-1 rounded-full border border-success-200 bg-success-50 px-2 py-1 text-[10px] font-medium text-success-700">
                  <PackageCheck :size="11" /> {{ proofNames[leg.id] }}
                  <button type="button" aria-label="Remove photo" @click="clearProof(leg.id)"><X :size="11" /></button>
                </span>
              </div>
            </div>
            <div class="sm:col-span-2">
              <button type="submit" class="inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg bg-brand-600 px-3 py-2 text-[11px] font-semibold text-white hover:bg-brand-500 disabled:opacity-50" :disabled="busyKey === `handover-${leg.id}` || uploadingLeg === leg.id">
                <Loader2 v-if="busyKey === `handover-${leg.id}`" :size="12" class="animate-spin" />
                <Check v-else :size="12" /> Record handover
              </button>
            </div>
          </form>

          <details v-if="canEditOperator(leg)" class="mt-2.5 rounded-lg border border-ink-900/10 bg-white p-2.5">
            <summary class="flex cursor-pointer items-center gap-1.5 text-[10.5px] font-semibold text-ink-900/65"><Pencil :size="12" /> Change carrier for this leg</summary>
            <form class="mt-2 grid gap-2 sm:grid-cols-2" @submit.prevent="saveOperator(leg)">
              <label>
                <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Operator</span>
                <select v-model="of(leg.id).operator_type" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]" @change="of(leg.id).operator_type === 'self' ? (of(leg.id).partner_id = '') : null">
                  <option value="self">Own fleet</option>
                  <option value="partner">Partner carrier</option>
                </select>
              </label>
              <label v-if="of(leg.id).operator_type === 'partner'">
                <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Partner</span>
                <select v-model="of(leg.id).partner_id" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]">
                  <option value="" disabled>Choose partner</option>
                  <option v-for="partner in activePartners" :key="partner.id" :value="partner.id">{{ partner.name }}</option>
                </select>
              </label>
              <label>
                <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Agreed leg cost (₦)</span>
                <input v-model="of(leg.id).cost" type="number" min="0" step="0.01" inputmode="decimal" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]" />
              </label>
              <label>
                <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Tracking mode</span>
                <select v-model="of(leg.id).tracking_mode" class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-[11.5px]">
                  <option value="provider_reported">Provider reported</option>
                  <option value="reference_only">Reference only</option>
                </select>
              </label>
              <div class="sm:col-span-2">
                <button type="submit" class="inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg border border-brand-200 bg-brand-50 px-3 py-2 text-[11px] font-semibold text-brand-700 hover:bg-brand-100 disabled:opacity-50" :disabled="busyKey === `operator-${leg.id}`">
                  <Loader2 v-if="busyKey === `operator-${leg.id}`" :size="12" class="animate-spin" />
                  <Check v-else :size="12" /> Save carrier
                </button>
                <span class="ml-2 text-[10px] text-ink-900/45">Only before the leg starts. The customer price does not change.</span>
              </div>
            </form>
          </details>
        </div>
      </div>
    </template>
    <PartnerLegsOps v-if="!disabled && payload" :delivery-id="deliveryId" :legs="legs" @changed="reload" />
  </div>
</template>
