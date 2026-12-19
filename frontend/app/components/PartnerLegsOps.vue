<script setup lang="ts">
import { AlertTriangle, Check, Copy, Link2, Loader2, RefreshCw, X } from 'lucide-vue-next'

const props = defineProps<{
  deliveryId: string
  legs: Array<{
    id: string
    sequence: number
    operator_type: string
    operator_name: string
    status: string
    from_label: string
    to_label: string
    is_current: boolean
    completed_at: string | null
  }>
}>()
const emit = defineEmits<{ (event: 'changed'): void }>()

interface LegException {
  id: string
  leg_id: string
  leg_sequence: number
  custodian_name: string
  exception_type: string
  note: string
  photo_file_ids: string[]
  status: 'open' | 'resolved'
  fee_minor: number
  resolved_at: string | null
  created_at: string
}

const exceptionTypes = [
  { value: 'delay', label: 'Delay' },
  { value: 'damage', label: 'Damage' },
  { value: 'loss', label: 'Loss' },
  { value: 'failed_delivery', label: 'Failed delivery' },
  { value: 'return', label: 'Return' },
]

const { api } = useApi()
const { notify, can } = useWorkspace()
const { uploadCompanyFile } = useUploads()

const canView = computed(() => can('partners.view'))
const canManage = computed(() => can('partners.manage'))
const partnerLegs = computed(() => props.legs.filter((leg) => leg.operator_type === 'partner'))

const exceptions = ref<LegException[]>([])
const loading = ref(false)
const busyKey = ref('')
const error = ref('')
const form = reactive({
  leg_id: '',
  exception_type: 'delay',
  note: '',
  photo_file_id: '',
})
const linkUrls = reactive<Record<string, string>>({})
const linkBusy = reactive<Record<string, string>>({})

function legLabel(leg: { sequence: number; from_label: string; to_label: string; operator_name: string }) {
  return `Leg ${leg.sequence}: ${leg.from_label} → ${leg.to_label} (${leg.operator_name})`
}

function formatMoney(minor: number) {
  return `₦${(minor / 100).toLocaleString('en-NG')}`
}

function formatTime(value: string | null) {
  return value ? new Date(value).toLocaleString() : ''
}

async function loadExceptions() {
  if (!canView.value) return
  loading.value = true
  error.value = ''
  try {
    const response = await api<{ exceptions: LegException[] }>(`/companies/me/deliveries/${props.deliveryId}/exceptions`)
    exceptions.value = response.exceptions ?? []
    if (!form.leg_id) {
      const current = props.legs.find((leg) => leg.is_current) ?? props.legs[0]
      if (current) form.leg_id = current.id
    }
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not load exceptions.')
  } finally {
    loading.value = false
  }
}

async function onPhoto(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  busyKey.value = 'photo'
  error.value = ''
  try {
    const uploaded = await uploadCompanyFile(file, 'delivery_proof')
    form.photo_file_id = uploaded.file.id
    notify('Photo attached.')
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not upload the photo.')
  } finally {
    busyKey.value = ''
    input.value = ''
  }
}

async function logException() {
  if (!form.leg_id) {
    error.value = 'Choose the leg with the exception.'
    return
  }
  busyKey.value = 'exception'
  error.value = ''
  try {
    await api(`/companies/me/deliveries/${props.deliveryId}/exceptions`, {
      method: 'POST',
      body: {
        leg_id: form.leg_id,
        exception_type: form.exception_type,
        note: form.note.trim(),
        photo_file_ids: form.photo_file_id ? [form.photo_file_id] : [],
      },
    })
    form.note = ''
    form.photo_file_id = ''
    notify('Exception logged.')
    await loadExceptions()
    emit('changed')
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not log the exception.')
  } finally {
    busyKey.value = ''
  }
}

async function setExceptionStatus(exception: LegException, status: 'open' | 'resolved') {
  busyKey.value = `exc-${exception.id}`
  error.value = ''
  try {
    await api(`/companies/me/deliveries/${props.deliveryId}/exceptions/${exception.id}`, {
      method: 'PATCH',
      body: { status },
    })
    notify(status === 'resolved' ? 'Exception resolved.' : 'Exception reopened.')
    await loadExceptions()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not update the exception.')
  } finally {
    busyKey.value = ''
  }
}

async function createLink(legId: string) {
  linkBusy[legId] = 'create'
  error.value = ''
  try {
    const response = await api<{ link: { url: string } }>(`/companies/me/deliveries/${props.deliveryId}/legs/${legId}/link`, {
      method: 'POST',
    })
    linkUrls[legId] = response.link.url
    notify('Partner link created. It is valid for 7 days and works once.')
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not create the partner link.')
  } finally {
    linkBusy[legId] = ''
  }
}

async function revokeLink(legId: string) {
  linkBusy[legId] = 'revoke'
  error.value = ''
  try {
    await api(`/companies/me/deliveries/${props.deliveryId}/legs/${legId}/link`, { method: 'DELETE' })
    linkUrls[legId] = ''
    notify('Partner link revoked.')
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not revoke the link.')
  } finally {
    linkBusy[legId] = ''
  }
}

async function copyLink(legId: string) {
  const url = linkUrls[legId]
  if (!url) return
  try {
    await navigator.clipboard.writeText(url)
    notify('Link copied.')
  } catch {
    notify('Could not copy the link. Select and copy it manually.', 'error')
  }
}

onMounted(loadExceptions)
watch(() => props.deliveryId, loadExceptions)
</script>

<template>
  <div v-if="canView" class="space-y-4 border-t border-ink-900/8 pt-4">
    <p v-if="error" role="alert" class="flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[11px] text-red-700">
      <AlertTriangle :size="13" class="mt-0.5 shrink-0" />{{ error }}
    </p>

    <section>
      <div class="flex items-center justify-between gap-2">
        <h3 class="flex items-center gap-1.5 text-[11.5px] font-semibold">
          <AlertTriangle :size="13" class="text-amber-600" /> Exceptions
        </h3>
        <button type="button" class="inline-flex items-center gap-1 text-[10px] font-semibold text-brand-700 hover:text-brand-600" :disabled="loading" @click="loadExceptions">
          <RefreshCw :size="11" :class="loading ? 'animate-spin' : ''" /> Refresh
        </button>
      </div>
      <div v-if="exceptions.length" class="mt-2 space-y-2">
        <div v-for="item in exceptions" :key="item.id" class="rounded-lg border border-ink-900/8 bg-canvas/40 p-2.5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-[11px] font-semibold capitalize">
              {{ item.exception_type.replace('_', ' ') }} · leg {{ item.leg_sequence }} · {{ item.custodian_name }}
            </p>
            <span
              class="rounded-full px-1.5 py-0.5 text-[8.5px] font-semibold"
              :class="item.status === 'open' ? 'bg-amber-50 text-amber-700 border border-amber-200' : 'bg-emerald-50 text-emerald-700 border border-emerald-200'"
            >{{ item.status }}</span>
          </div>
          <p v-if="item.note" class="mt-1 text-[10.5px] text-ink-900/60">{{ item.note }}</p>
          <p class="mt-1 text-[9.5px] text-ink-900/40">
            {{ formatTime(item.created_at) }}
            <template v-if="item.fee_minor > 0"> · Fee {{ formatMoney(item.fee_minor) }}</template>
          </p>
          <div v-if="canManage" class="mt-1.5">
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-md border border-ink-900/10 px-2 py-1 text-[10px] font-semibold text-ink-900/65 hover:bg-surface disabled:opacity-50"
              :disabled="busyKey === `exc-${item.id}`"
              @click="setExceptionStatus(item, item.status === 'open' ? 'resolved' : 'open')"
            >
              <Loader2 v-if="busyKey === `exc-${item.id}`" :size="10" class="animate-spin" />
              <Check v-else :size="10" />
              {{ item.status === 'open' ? 'Mark resolved' : 'Reopen' }}
            </button>
          </div>
        </div>
      </div>
      <p v-else class="mt-2 text-[10.5px] text-ink-900/40">No exceptions logged on this shipment.</p>

      <form v-if="canManage" class="mt-3 grid gap-2 rounded-lg border border-ink-900/8 p-2.5 sm:grid-cols-2" @submit.prevent="logException">
        <label class="sm:col-span-2">
          <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Leg</span>
          <select v-model="form.leg_id" class="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-[11px]">
            <option v-for="leg in legs" :key="leg.id" :value="leg.id">{{ legLabel(leg) }}</option>
          </select>
        </label>
        <label>
          <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Type</span>
          <select v-model="form.exception_type" class="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-[11px]">
            <option v-for="type in exceptionTypes" :key="type.value" :value="type.value">{{ type.label }}</option>
          </select>
        </label>
        <label>
          <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Photo (optional)</span>
          <input type="file" accept="image/png,image/jpeg,image/webp,application/pdf" class="w-full text-[10px]" :disabled="busyKey === 'photo'" @change="onPhoto">
        </label>
        <label class="sm:col-span-2">
          <span class="mb-1 block text-[10px] font-medium text-ink-900/55">Note</span>
          <textarea v-model="form.note" rows="2" maxlength="1000" class="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-[11px]" placeholder="What happened?" />
        </label>
        <div class="sm:col-span-2">
          <button type="submit" class="inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-[11px] font-semibold text-amber-800 hover:bg-amber-100 disabled:opacity-50" :disabled="busyKey === 'exception'">
            <Loader2 v-if="busyKey === 'exception'" :size="12" class="animate-spin" />
            <AlertTriangle v-else :size="12" />
            Log exception
          </button>
          <span v-if="form.exception_type === 'loss'" class="ml-2 text-[10px] text-ink-900/45">Loss marks the partner leg cost as disputed in the ledger.</span>
        </div>
      </form>
    </section>

    <section v-if="partnerLegs.length && canManage">
      <h3 class="flex items-center gap-1.5 text-[11.5px] font-semibold">
        <Link2 :size="13" class="text-brand-600" /> Partner links
      </h3>
      <p class="mt-1 text-[10px] text-ink-900/45">
        Share a link with the partner. It shows only the leg cities and reference. No customer details or money values. Valid 7 days, single use.
      </p>
      <div class="mt-2 space-y-2">
        <div v-for="leg in partnerLegs" :key="leg.id" class="rounded-lg border border-ink-900/8 p-2.5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-[10.5px] font-semibold">{{ legLabel(leg) }}</p>
            <span v-if="leg.completed_at" class="text-[9.5px] text-ink-900/40">Completed</span>
            <div v-else class="flex flex-wrap gap-1.5">
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-md border border-brand-200 bg-brand-50 px-2 py-1 text-[10px] font-semibold text-brand-700 hover:bg-brand-100 disabled:opacity-50"
                :disabled="linkBusy[leg.id] === 'create'"
                @click="createLink(leg.id)"
              >
                <Loader2 v-if="linkBusy[leg.id] === 'create'" :size="10" class="animate-spin" />
                <Link2 v-else :size="10" />
                {{ linkUrls[leg.id] ? 'Rotate link' : 'Create link' }}
              </button>
              <button
                v-if="linkUrls[leg.id]"
                type="button"
                class="inline-flex items-center gap-1 rounded-md border border-ink-900/10 px-2 py-1 text-[10px] font-semibold text-ink-900/65 hover:bg-surface disabled:opacity-50"
                :disabled="linkBusy[leg.id] === 'revoke'"
                @click="revokeLink(leg.id)"
              >
                <X :size="10" /> Revoke
              </button>
            </div>
          </div>
          <div v-if="linkUrls[leg.id]" class="mt-1.5 flex items-center gap-2 rounded-md bg-canvas px-2 py-1.5">
            <code class="min-w-0 flex-1 truncate text-[10px] text-ink-900/60">{{ linkUrls[leg.id] }}</code>
            <button type="button" class="inline-flex shrink-0 items-center gap-1 text-[10px] font-semibold text-brand-700" @click="copyLink(leg.id)">
              <Copy :size="10" /> Copy
            </button>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
