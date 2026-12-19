<script setup lang="ts">
import {
  AlertCircle,
  BadgeCheck,
  Building2,
  Check,
  Clock,
  Loader2,
  MapPin,
  Pencil,
  Phone,
  Plus,
  Search,
  ShieldAlert,
  Truck,
  UserRound,
  X,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Partner carriers' })

type PartnerType = 'interstate_carrier' | 'destination_courier' | 'motor_park' | 'own_fleet'

interface Partner {
  id: string
  name: string
  partner_type: PartnerType
  contact_person: string
  contact_phone: string
  cities_served: string[]
  handover_address: string
  handover_hours: string
  notes: string
  verification_status: 'unverified' | 'verified'
  status: 'active' | 'inactive'
  created_at: string
  updated_at: string
}

const partnerTypeLabels: Record<PartnerType, string> = {
  interstate_carrier: 'Interstate carrier',
  destination_courier: 'Destination courier',
  motor_park: 'Motor park',
  own_fleet: 'Own fleet',
}

const { api } = useApi()
const { load, can, notify, confirm, loading: workspaceLoading } = useWorkspace()

const partners = ref<Partner[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const disabled = ref(false)
const formOpen = ref(false)
const editingId = ref('')
const searchQuery = ref('')

const canManage = computed(() => can('partners.manage'))
const form = reactive({
  name: '',
  partner_type: 'interstate_carrier' as PartnerType,
  contact_person: '',
  contact_phone: '',
  cities: '',
  handover_address: '',
  handover_hours: '',
  notes: '',
})

onMounted(async () => {
  await load()
  await fetchPartners()
  window.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') closeForm()
}

const counts = computed(() => ({
  total: partners.value.length,
  active: partners.value.filter((item) => item.status === 'active').length,
  carriers: partners.value.filter((item) => item.partner_type === 'interstate_carrier' || item.partner_type === 'destination_courier').length,
  inactive: partners.value.filter((item) => item.status !== 'active').length,
}))

const filtered = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase()
  if (!query) return partners.value
  return partners.value.filter((item) =>
    [item.name, item.contact_person, item.contact_phone, item.handover_address, item.cities_served.join(' '), partnerTypeLabels[item.partner_type]]
      .some((value) => value.toLocaleLowerCase().includes(query)),
  )
})

async function fetchPartners() {
  loading.value = true
  error.value = ''
  disabled.value = false
  try {
    partners.value = (await api<{ partners: Partner[] }>('/companies/me/partners')).partners
  } catch (err) {
    const message = apiErrorMessage(err, 'Could not load partner carriers.')
    if (/not enabled/i.test(message)) disabled.value = true
    else error.value = message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = ''
  Object.assign(form, {
    name: '', partner_type: 'interstate_carrier', contact_person: '', contact_phone: '',
    cities: '', handover_address: '', handover_hours: '', notes: '',
  })
  error.value = ''
  formOpen.value = true
}

function openEdit(partner: Partner) {
  editingId.value = partner.id
  Object.assign(form, {
    name: partner.name, partner_type: partner.partner_type, contact_person: partner.contact_person,
    contact_phone: partner.contact_phone, cities: partner.cities_served.join(', '),
    handover_address: partner.handover_address, handover_hours: partner.handover_hours, notes: partner.notes,
  })
  error.value = ''
  formOpen.value = true
}

function closeForm() {
  if (!saving.value) {
    formOpen.value = false
    error.value = ''
  }
}

async function savePartner() {
  error.value = ''
  saving.value = true
  try {
    const body = {
      name: form.name.trim(),
      partner_type: form.partner_type,
      contact_person: form.contact_person.trim(),
      contact_phone: form.contact_phone.trim(),
      cities_served: form.cities.split(',').map((item) => item.trim()).filter(Boolean),
      handover_address: form.handover_address.trim(),
      handover_hours: form.handover_hours.trim(),
      notes: form.notes.trim(),
    }
    if (editingId.value) {
      await api(`/companies/me/partners/${editingId.value}`, { method: 'PUT', body })
      notify('Partner updated. Booked shipments keep their old details.')
    } else {
      await api('/companies/me/partners', { method: 'POST', body })
      notify('Partner added.')
    }
    formOpen.value = false
    editingId.value = ''
    await fetchPartners()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not save this partner.')
  } finally {
    saving.value = false
  }
}

async function toggleStatus(partner: Partner) {
  const nextStatus = partner.status === 'active' ? 'inactive' : 'active'
  if (nextStatus === 'inactive') {
    const approved = await confirm({
      title: 'Deactivate partner?',
      message: `${partner.name} will no longer be available for new route legs. Booked shipments keep their details and can still be updated.`,
      confirmLabel: 'Deactivate partner',
      danger: true,
    })
    if (!approved) return
  }
  try {
    await api(`/companies/me/partners/${partner.id}/status`, { method: 'PATCH', body: { status: nextStatus } })
    notify(nextStatus === 'active' ? 'Partner activated.' : 'Partner deactivated.')
    await fetchPartners()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not update the partner.')
  }
}
</script>

<template>
  <div class="dash-page">
    <div class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-ink-900/10 bg-white p-5 sm:p-6 dark:bg-slate-900/60">
      <div>
        <p class="text-[10px] font-semibold tracking-wide text-brand-700 dark:text-brand-200">YOUR CARRIER NETWORK</p>
        <h1 class="text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-tight">Partner carriers</h1>
        <p class="mt-1.5 max-w-2xl text-[12px] leading-relaxed text-ink-900/60 dark:text-slate-300">
          Add the carriers, motor parks and couriers you hand parcels to for interstate and destination legs. Partners stay private to your company.
        </p>
      </div>
      <button
        v-if="canManage && !disabled"
        type="button"
        class="inline-flex min-h-10 items-center gap-1.5 rounded-xl bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-white shadow-sm transition hover:bg-accent-400 disabled:opacity-50"
        :disabled="loading"
        @click="openCreate"
      >
        <Plus :size="14" /> Add partner
      </button>
    </div>

    <p v-if="!workspaceLoading && disabled" class="mt-4 flex items-start gap-2 rounded-lg border border-accent-200 bg-accent-50 px-3.5 py-2.5 text-[11.5px] text-accent-800">
      <AlertCircle :size="14" class="mt-0.5 shrink-0" />
      Partner carriers are not enabled for your company yet. Ask BOL support to turn them on.
    </p>
    <p v-else-if="!workspaceLoading && !can('partners.view')" class="mt-4 flex items-start gap-2 rounded-lg border border-accent-200 bg-accent-50 px-3.5 py-2.5 text-[11.5px] text-accent-800">
      <AlertCircle :size="14" class="mt-0.5 shrink-0" />
      Your account cannot view partner carriers. Ask a company administrator to update your role.
    </p>
    <p v-if="error && !formOpen" role="alert" class="mt-5 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">{{ error }}</p>

    <section v-if="!disabled" class="mt-4 grid grid-cols-2 gap-3 xl:grid-cols-4" aria-label="Partner summary">
      <article class="rounded-xl border border-ink-900/10 bg-white p-4 dark:bg-slate-900/60">
        <p class="text-[10px] font-semibold text-ink-900/50">Total partners</p>
        <p class="mt-2 text-[22px] font-semibold tracking-tight">{{ counts.total }}</p>
      </article>
      <article class="rounded-xl border border-ink-900/10 bg-white p-4 dark:bg-slate-900/60">
        <p class="text-[10px] font-semibold text-ink-900/50">Active</p>
        <p class="mt-2 text-[22px] font-semibold tracking-tight">{{ counts.active }}</p>
      </article>
      <article class="rounded-xl border border-ink-900/10 bg-white p-4 dark:bg-slate-900/60">
        <p class="text-[10px] font-semibold text-ink-900/50">Carriers &amp; couriers</p>
        <p class="mt-2 text-[22px] font-semibold tracking-tight">{{ counts.carriers }}</p>
      </article>
      <article class="rounded-xl border border-ink-900/10 bg-white p-4 dark:bg-slate-900/60">
        <p class="text-[10px] font-semibold text-ink-900/50">Deactivated</p>
        <p class="mt-2 text-[22px] font-semibold tracking-tight">{{ counts.inactive }}</p>
      </article>
    </section>

    <div
      v-if="formOpen"
      class="fixed inset-0 z-[80] flex items-center justify-center bg-ink-950/55 px-4 py-6 backdrop-blur-md"
      role="dialog"
      aria-modal="true"
      @click.self="closeForm"
    >
      <form class="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-xl border border-ink-900/10 bg-white shadow-2xl dark:bg-slate-900" @submit.prevent="savePartner">
        <div class="flex items-start justify-between gap-4 border-b border-ink-900/8 p-5 sm:p-6">
          <div class="flex items-start gap-3">
            <span class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200"><Truck :size="18" /></span>
            <div>
              <p class="text-[9.5px] font-semibold text-brand-700 dark:text-brand-200">{{ editingId ? 'PARTNER DETAILS' : 'NEW PARTNER' }}</p>
              <h2 class="mt-1 text-[15px] font-semibold">{{ editingId ? 'Edit partner' : 'Add a partner' }}</h2>
              <p class="mt-1 text-[11px] text-ink-900/50">No BOL account is needed. You enter or confirm their progress.</p>
            </div>
          </div>
          <button type="button" class="rounded-lg p-1.5 text-ink-900/45 hover:bg-ink-900/5" aria-label="Close dialog" :disabled="saving" @click="closeForm">
            <X :size="18" />
          </button>
        </div>

        <p v-if="error" role="alert" class="mx-5 mt-4 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700 sm:mx-6">{{ error }}</p>

        <div class="grid gap-3 p-5 sm:grid-cols-2 sm:p-6">
          <label class="block sm:col-span-2">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Partner name</span>
            <input v-model="form.name" required minlength="2" maxlength="120" placeholder="e.g. GIG Logistics" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
          </label>
          <label class="block">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Type</span>
            <select v-model="form.partner_type" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40">
              <option v-for="(label, value) in partnerTypeLabels" :key="value" :value="value">{{ label }}</option>
            </select>
          </label>
          <label class="block">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Cities served</span>
            <input v-model="form.cities" maxlength="300" placeholder="Lagos, Abuja, Port Harcourt" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
            <span class="mt-1 block text-[10px] text-ink-900/40">Separate cities with commas.</span>
          </label>
          <label class="block">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Contact person</span>
            <input v-model="form.contact_person" maxlength="120" autocomplete="off" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
          </label>
          <label class="block">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Contact phone</span>
            <input v-model="form.contact_phone" type="tel" maxlength="30" autocomplete="off" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
          </label>
          <label class="block sm:col-span-2">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Handover / drop-off address</span>
            <input v-model="form.handover_address" maxlength="300" placeholder="Where parcels are dropped off or collected" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
            <span class="mt-1 block text-[10px] text-ink-900/40">Used as the collection point when this partner operates the final leg, unless you set another address on that leg.</span>
          </label>
          <label class="block sm:col-span-2">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Handover hours</span>
            <input v-model="form.handover_hours" maxlength="120" placeholder="e.g. Mon–Sat, 8:00–18:00" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
          </label>
          <label class="block sm:col-span-2">
            <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Notes (private)</span>
            <textarea v-model="form.notes" rows="3" maxlength="1000" placeholder="Agreed rates, drop-off rules, who to call on arrival" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 dark:border-slate-700 dark:bg-slate-950/40" />
          </label>
        </div>

        <div class="flex flex-col-reverse gap-2 border-t border-ink-900/8 p-5 sm:flex-row sm:justify-end sm:px-6 sm:pb-6">
          <button type="button" :disabled="saving" class="rounded-lg border border-ink-900/10 px-4 py-2.5 text-[11px] font-semibold text-ink-900/60 hover:bg-canvas disabled:opacity-50" @click="closeForm">Cancel</button>
          <button type="submit" :disabled="saving" class="inline-flex items-center justify-center gap-1.5 rounded-lg bg-accent-500 px-4 py-2.5 text-[11px] font-semibold text-white hover:bg-accent-400 disabled:opacity-50">
            <Loader2 v-if="saving" :size="14" class="animate-spin" />
            <Check v-else :size="14" />
            {{ editingId ? 'Save changes' : 'Add partner' }}
          </button>
        </div>
      </form>
    </div>

    <section v-if="!disabled" class="mt-4 overflow-hidden rounded-xl border border-ink-900/10 bg-white dark:bg-slate-900/60">
      <div class="flex flex-col gap-3 border-b border-ink-900/8 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 class="text-[13px] font-semibold">Partners</h2>
          <p class="mt-0.5 text-[10.5px] text-ink-900/40">{{ counts.total }} total · all unverified unless marked otherwise</p>
        </div>
        <label class="relative block w-full sm:max-w-xs">
          <Search :size="15" class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-900/35" />
          <input v-model="searchQuery" type="search" placeholder="Search name, city or contact" aria-label="Search partners" class="w-full rounded-lg border border-ink-900/10 py-2.5 pr-3 pl-9 text-[11.5px] outline-none focus:border-brand-500" />
        </label>
      </div>

      <div v-if="loading" class="flex items-center gap-2 p-6 text-[12.5px] text-ink-900/50">
        <Loader2 :size="15" class="animate-spin" /> Loading partners…
      </div>
      <div v-else-if="partners.length === 0" class="p-8 text-center">
        <Building2 :size="21" class="mx-auto text-ink-900/25" />
        <p class="mt-3 text-[13px] font-semibold">No partners added yet</p>
        <p class="mt-1 text-[11.5px] text-ink-900/45">Add your first carrier, courier or motor park to build a multi-leg route.</p>
      </div>
      <div v-else-if="filtered.length === 0" class="p-8 text-center text-[11.5px] text-ink-900/45">
        No partners match “{{ searchQuery }}”.
      </div>
      <div v-else class="grid gap-3 p-4 sm:grid-cols-2 xl:grid-cols-3">
        <article v-for="partner in filtered" :key="partner.id" class="rounded-xl border border-ink-900/10 p-4" :class="partner.status === 'active' ? '' : 'opacity-70'">
          <div class="flex items-start justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <span class="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-50 text-brand-700"><Truck :size="16" /></span>
              <div class="min-w-0">
                <h3 class="truncate text-[12.5px] font-semibold">{{ partner.name }}</h3>
                <p class="truncate text-[10.5px] text-ink-900/40">{{ partnerTypeLabels[partner.partner_type] }}</p>
              </div>
            </div>
            <span class="inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[9.5px] font-medium" :class="partner.verification_status === 'verified' ? 'border-success-200 bg-success-50 text-success-700' : 'border-accent-200 bg-accent-50 text-accent-700'">
              <BadgeCheck v-if="partner.verification_status === 'verified'" :size="11" />
              <ShieldAlert v-else :size="11" />
              {{ partner.verification_status === 'verified' ? 'Verified' : 'Unverified' }}
            </span>
          </div>

          <dl class="mt-4 space-y-2 border-t border-ink-900/8 pt-3 text-[11px]">
            <div class="flex justify-between gap-3"><dt class="shrink-0 text-ink-900/40">Status</dt><dd class="font-medium capitalize">{{ partner.status === 'inactive' ? 'Deactivated' : partner.status }}</dd></div>
            <div v-if="partner.contact_person || partner.contact_phone" class="flex items-start justify-between gap-3">
              <dt class="shrink-0 text-ink-900/40">Contact</dt>
              <dd class="text-right font-medium">
                <span v-if="partner.contact_person" class="flex items-center justify-end gap-1"><UserRound :size="11" /> {{ partner.contact_person }}</span>
                <span v-if="partner.contact_phone" class="flex items-center justify-end gap-1"><Phone :size="11" /> {{ partner.contact_phone }}</span>
              </dd>
            </div>
            <div v-if="partner.cities_served.length" class="flex items-start justify-between gap-3">
              <dt class="shrink-0 text-ink-900/40">Cities</dt>
              <dd class="text-right font-medium">{{ partner.cities_served.join(', ') }}</dd>
            </div>
            <div v-if="partner.handover_address" class="flex items-start justify-between gap-3">
              <dt class="flex shrink-0 items-center gap-1 text-ink-900/40"><MapPin :size="11" /> Handover</dt>
              <dd class="text-right font-medium">{{ partner.handover_address }}</dd>
            </div>
            <div v-if="partner.handover_hours" class="flex items-start justify-between gap-3">
              <dt class="flex shrink-0 items-center gap-1 text-ink-900/40"><Clock :size="11" /> Hours</dt>
              <dd class="text-right font-medium">{{ partner.handover_hours }}</dd>
            </div>
          </dl>

          <p v-if="partner.notes" class="mt-3 rounded-lg bg-canvas/70 p-2.5 text-[10.5px] leading-relaxed text-ink-900/55">{{ partner.notes }}</p>

          <div v-if="canManage" class="mt-3 flex flex-wrap gap-2 border-t border-ink-900/8 pt-3">
            <button type="button" class="inline-flex items-center gap-1 rounded-lg border border-ink-900/10 px-2.5 py-1.5 text-[10.5px] font-semibold hover:bg-canvas" @click="openEdit(partner)">
              <Pencil :size="12" /> Edit
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-lg border px-2.5 py-1.5 text-[10.5px] font-semibold"
              :class="partner.status === 'active' ? 'border-accent-200 text-accent-700 hover:bg-accent-50' : 'border-success-200 text-success-700 hover:bg-success-50'"
              @click="toggleStatus(partner)"
            >
              {{ partner.status === 'active' ? 'Deactivate' : 'Activate' }}
            </button>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>
