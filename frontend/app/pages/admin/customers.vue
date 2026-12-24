<script setup lang="ts">
import { Pencil, RefreshCw, Users, X } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Customers · Admin', robots: 'noindex' })

interface AdminCustomer {
  id: string
  email: string
  full_name: string
  phone: string | null
  status: string
  email_verified_at: string | null
  last_login_at: string | null
  created_at: string
}

const { api } = useApi()
const { user } = useAuth()
const { notify } = useWorkspace()

const customers = ref<AdminCustomer[]>([])
const loading = ref(true)
const loadError = ref('')

const editingId = ref('')
const savingEdit = ref(false)
const editError = ref('')
const editForm = reactive({
  full_name: '',
  phone: '',
  status: 'active',
})

const canManage = computed(() => user.value?.platform_role !== 'support')

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await api<{ customers: AdminCustomer[] }>('/admin/overview')
    customers.value = data.customers
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load customers.')
  } finally {
    loading.value = false
  }
}

function startEdit(customer: AdminCustomer) {
  if (!canManage.value) return
  editingId.value = customer.id
  editError.value = ''
  editForm.full_name = customer.full_name
  editForm.phone = customer.phone || ''
  editForm.status = customer.status === 'suspended' ? 'suspended' : 'active'
}

function cancelEdit() {
  editingId.value = ''
  editError.value = ''
}

async function saveEdit(customer: AdminCustomer) {
  if (!canManage.value) return
  if (!editForm.full_name.trim()) {
    editError.value = 'Enter the customer name.'
    return
  }
  savingEdit.value = true
  editError.value = ''
  try {
    const result = await api<{ customer: AdminCustomer }>(`/admin/customers/${customer.id}`, {
      method: 'PATCH',
      body: {
        full_name: editForm.full_name.trim(),
        phone: editForm.phone.trim(),
        status: editForm.status,
      },
    })
    customer.full_name = result.customer.full_name
    customer.phone = result.customer.phone
    customer.status = result.customer.status
    editingId.value = ''
    notify(`${result.customer.full_name} has been updated.`)
  } catch (err) {
    editError.value = apiErrorMessage(err, 'Could not update this customer.')
  } finally {
    savingEdit.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero rounded-xl border p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="max-w-[65ch]">
          <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
            Customers
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            People booking deliveries through the marketplace.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex min-h-11 cursor-pointer items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-[12px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50"
          :disabled="loading"
          @click="load"
        >
          <RefreshCw :size="14" :class="loading ? 'animate-spin' : ''" /> Refresh
        </button>
      </div>
    </header>

    <p v-if="loadError" role="alert" class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
      {{ loadError }}
    </p>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex items-center gap-2.5 border-b border-ink-900/8 px-4 py-3.5 dark:border-white/10">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
          <Users :size="15" />
        </span>
        <div>
          <h2 class="text-[13.5px] font-semibold">Customer accounts</h2>
          <p class="text-[11px] text-ink-900/40">Marketplace shippers.</p>
        </div>
        <p v-if="!canManage" class="ml-auto text-[11px] text-ink-900/40">Support accounts have read-only access.</p>
      </div>

      <div v-if="loading && !customers.length" class="flex items-center gap-2 px-4 py-10 text-[12.5px] text-ink-900/40">
        <BolLoader :size="15" /> Loading customers…
      </div>
      <div v-else-if="!customers.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/40">
        No customer accounts yet.
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[760px] text-left">
          <thead class="bg-canvas/70 text-[10.5px] text-ink-900/40 dark:bg-white/5">
            <tr>
              <th class="px-4 py-2.5 font-medium">Customer</th>
              <th class="px-4 py-2.5 font-medium">Phone</th>
              <th class="px-4 py-2.5 font-medium">Status</th>
              <th class="px-4 py-2.5 font-medium">Email verified</th>
              <th class="px-4 py-2.5 font-medium">Joined</th>
              <th class="px-4 py-2.5 font-medium">Last seen</th>
              <th class="px-4 py-2.5 text-right font-medium">Action</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-ink-900/6">
            <template v-for="customer in customers" :key="customer.id">
              <tr>
                <td class="px-4 py-3">
                  <p class="text-[12.5px] font-semibold">{{ customer.full_name }}</p>
                  <p class="text-[11px] text-ink-900/40">{{ customer.email }}</p>
                </td>
                <td class="px-4 py-3 text-[11.5px] text-ink-900/60">{{ customer.phone || '—' }}</td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex rounded-full border px-2 py-0.5 text-[10.5px] font-medium capitalize"
                    :class="customer.status === 'suspended'
                      ? 'border-red-200 bg-red-50 text-red-700 dark:border-red-500/25 dark:bg-red-500/10 dark:text-red-200'
                      : 'border-success-200 bg-success-50 text-success-700 dark:border-success-500/25 dark:bg-success-500/10 dark:text-success-200'"
                  >
                    {{ customer.status }}
                  </span>
                </td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex rounded-full border px-2 py-0.5 text-[10.5px] font-medium"
                    :class="customer.email_verified_at
                      ? 'bg-success-50 text-success-700 border-success-200'
                      : 'bg-accent-50 text-accent-700 border-accent-200'"
                  >
                    {{ customer.email_verified_at ? 'Verified' : 'Pending' }}
                  </span>
                </td>
                <td class="px-4 py-3 text-[11.5px] text-ink-900/50">{{ formatDate(customer.created_at) }}</td>
                <td class="px-4 py-3 text-[11.5px] text-ink-900/50">{{ formatDate(customer.last_login_at) }}</td>
                <td class="px-4 py-3 text-right">
                  <button
                    v-if="canManage && editingId !== customer.id"
                    type="button"
                    class="inline-flex items-center gap-1 rounded-lg border border-ink-900/10 px-2.5 py-1.5 text-[11px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50"
                    :disabled="savingEdit"
                    @click="startEdit(customer)"
                  >
                    <Pencil :size="12" /> Edit
                  </button>
                  <button
                    v-else-if="editingId === customer.id"
                    type="button"
                    class="rounded-lg p-1.5 text-ink-900/35 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/10"
                    aria-label="Cancel editing"
                    @click="cancelEdit"
                  >
                    <X :size="14" />
                  </button>
                </td>
              </tr>

              <tr v-if="editingId === customer.id" class="bg-canvas/60 dark:bg-white/5">
                <td colspan="7" class="px-4 py-3">
                  <form class="flex flex-wrap items-end gap-3" @submit.prevent="saveEdit(customer)">
                    <label class="min-w-[160px] flex-1">
                      <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Full name</span>
                      <input
                        v-model="editForm.full_name"
                        type="text"
                        required
                        maxlength="120"
                        :disabled="savingEdit"
                        class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
                      />
                    </label>
                    <label class="min-w-[140px] flex-1">
                      <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Phone</span>
                      <input
                        v-model="editForm.phone"
                        type="text"
                        maxlength="40"
                        :disabled="savingEdit"
                        class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
                      />
                    </label>
                    <label class="min-w-[130px]">
                      <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Status</span>
                      <select
                        v-model="editForm.status"
                        :disabled="savingEdit"
                        class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
                      >
                        <option value="active">Active</option>
                        <option value="suspended">Suspended</option>
                      </select>
                    </label>
                    <button
                      type="submit"
                      :disabled="savingEdit"
                      class="inline-flex items-center gap-1.5 rounded-full bg-accent-500 px-3 py-1.5 text-[11.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
                    >
                      <BolLoader v-if="savingEdit" :size="12" />
                      {{ savingEdit ? 'Saving…' : 'Save changes' }}
                    </button>
                    <button
                      type="button"
                      class="rounded-xl border border-ink-900/10 px-3 py-1.5 text-[11.5px] font-semibold text-ink-900/60 transition hover:border-ink-900/20 hover:text-ink-900 dark:border-white/10 dark:text-slate-300"
                      :disabled="savingEdit"
                      @click="cancelEdit"
                    >
                      Cancel
                    </button>
                    <p v-if="editError" role="alert" class="w-full text-[11px] text-red-600">{{ editError }}</p>
                  </form>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
