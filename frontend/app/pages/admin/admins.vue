<script setup lang="ts">
import { Loader2, RefreshCw, ShieldCheck, UserPlus } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Admins · Admin', robots: 'noindex' })

interface AdminAccount {
  id: string
  email: string
  full_name: string
  platform_role: string | null
  status: string
  last_login_at: string | null
  created_at: string
}

const { api } = useApi()
const { user } = useAuth()
const { notify } = useWorkspace()

const admins = ref<AdminAccount[]>([])
const loading = ref(true)
const loadError = ref('')
const creatingAdmin = ref(false)
const createError = ref('')
const adminForm = reactive({
  email: '',
  role: 'admin' as 'admin' | 'support',
})

const isSuperAdmin = computed(() => user.value?.platform_role === 'super_admin')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await api<{ admins: AdminAccount[] }>('/admin/overview')
    admins.value = data.admins
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load admin accounts.')
  } finally {
    loading.value = false
  }
}

async function createAdmin() {
  createError.value = ''
  creatingAdmin.value = true
  try {
    const result = await api<{ admin: AdminAccount }>('/admin/admins', {
      method: 'POST',
      body: {
        email: adminForm.email,
        role: adminForm.role,
      },
    })
    admins.value.unshift(result.admin)
    notify(`Invitation email sent to ${result.admin.email}.`)
    adminForm.email = ''
    adminForm.role = 'admin'
  } catch (err) {
    createError.value = apiErrorMessage(err, 'Could not create this admin account.')
  } finally {
    creatingAdmin.value = false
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
            Admins
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            Everyone who can sign in to the admin dashboard.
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

    <section class="mt-4 grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,360px)]">
      <div class="dash-panel overflow-hidden rounded-xl border">
        <div class="flex items-center gap-2.5 border-b border-ink-900/8 px-4 py-3.5 dark:border-white/10">
          <span class="flex size-8 items-center justify-center rounded-xl bg-success-100 text-success-700 dark:bg-success-500/15 dark:text-success-200">
            <ShieldCheck :size="15" />
          </span>
          <div>
            <h2 class="text-[13.5px] font-semibold">Admin accounts</h2>
            <p class="text-[11px] text-ink-900/40">Dashboard access holders.</p>
          </div>
        </div>
        <div v-if="loading && !admins.length" class="flex items-center gap-2 px-4 py-10 text-[12.5px] text-ink-900/40">
          <Loader2 :size="15" class="animate-spin" /> Loading admin accounts…
        </div>
        <div v-else-if="!admins.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/40">
          No admin accounts yet.
        </div>
        <ul v-else class="divide-y divide-ink-900/6">
          <li v-for="admin in admins" :key="admin.id" class="flex items-center gap-3 px-4 py-3">
            <div class="grid size-8 shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-700 dark:text-brand-200">
              <ShieldCheck :size="14" />
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-[12.5px] font-semibold">{{ admin.full_name }}</p>
              <p class="truncate text-[11px] text-ink-900/40">{{ admin.email }}</p>
            </div>
            <span class="rounded-full border border-success-200 bg-success-50 px-2 py-0.5 text-[10.5px] font-medium capitalize text-success-700">
              {{ admin.platform_role?.replace('_', ' ') }}
            </span>
          </li>
        </ul>
      </div>

      <div class="dash-soft rounded-xl border p-4">
        <h2 class="flex items-center gap-2 text-[13.5px] font-semibold">
          <span class="flex size-8 items-center justify-center rounded-xl bg-brand-600 text-white">
            <UserPlus :size="15" />
          </span>
          Add an admin
        </h2>
        <p v-if="!isSuperAdmin" class="mt-2 text-[11.5px] leading-relaxed text-ink-900/45">
          Only the super administrator can create admin accounts.
        </p>
        <form v-else class="mt-4 space-y-3" @submit.prevent="createAdmin">
          <label class="block">
            <span class="mb-1 block text-[11px] font-medium text-ink-900/55">Email</span>
            <input
              v-model="adminForm.email"
              type="email"
              required
              autocomplete="off"
              placeholder="name@company.com"
              class="min-h-11 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-[12.5px] transition hover:border-slate-300 focus:border-brand-500 dark:border-white/10 dark:bg-white/5"
            />
            <span class="mt-1 block text-[11px] text-ink-900/45">
              We send an invitation email with the admin login link and a link to set the password.
            </span>
          </label>
          <label class="block">
            <span class="mb-1 block text-[11px] font-medium text-ink-900/55">Role</span>
            <select
              v-model="adminForm.role"
              class="min-h-11 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-[12.5px] transition hover:border-slate-300 focus:border-brand-500 dark:border-white/10 dark:bg-white/5"
            >
              <option value="admin">Admin: approve and manage</option>
              <option value="support">Support: read only</option>
            </select>
          </label>
          <p v-if="createError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[11.5px] text-red-700">
            {{ createError }}
          </p>

          <button
            type="submit"
            :disabled="creatingAdmin"
            class="flex min-h-11 w-full cursor-pointer items-center justify-center gap-2 rounded-xl bg-brand-600 px-3 py-2.5 text-[12px] font-semibold text-white transition hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:translate-y-0 disabled:opacity-60"
          >
            <Loader2 v-if="creatingAdmin" :size="14" class="animate-spin" />
            Send admin invitation
          </button>
          <p class="text-[10.5px] leading-relaxed text-ink-900/35">
            The invitation expires after 7 days. The new admin sets a password from the email, then signs in.
          </p>
        </form>
      </div>
    </section>
  </div>
</template>
