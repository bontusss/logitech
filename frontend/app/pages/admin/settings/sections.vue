<script setup lang="ts">
import { CircleAlert, Layers, Pencil, Plus, Star, Trash2, X } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Pages & sections', robots: 'noindex' })

interface Testimonial {
  id: string
  name: string
  user_type: 'shipper' | 'partner'
  rating: number
  body: string
  published: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

const { api } = useApi()
const { user } = useAuth()
const { notify, confirm } = useWorkspace()
const {
  settings,
  loading: settingsLoading,
  saving: settingsSaving,
  loadError: settingsLoadError,
  formError: settingsFormError,
  savedMessage: settingsSavedMessage,
  load: loadSettings,
  save: saveSettings,
} = usePlatformSettings()

const canEdit = computed(() => user.value?.platform_role !== 'support')

const showFoundingPartners = ref(true)
const showTestimonials = ref(true)

watch(settings, (value) => {
  if (!value) return
  showFoundingPartners.value = value.show_founding_partners !== false
  showTestimonials.value = value.show_testimonials !== false
})

async function submitVisibility() {
  await saveSettings({
    show_founding_partners: showFoundingPartners.value,
    show_testimonials: showTestimonials.value,
  })
}

const items = ref<Testimonial[]>([])
const listLoading = ref(true)
const listError = ref('')
const rowBusyId = ref('')
const actionError = ref('')

const formOpen = ref(false)
const editingId = ref('')
const formBusy = ref(false)
const formError = ref('')
const form = reactive({
  name: '',
  user_type: 'shipper' as 'shipper' | 'partner',
  rating: 5,
  body: '',
  published: true,
  sort_order: 0,
})

const typeLabels: Record<string, string> = {
  shipper: 'Shipper',
  partner: 'Partner',
}

function formatDate(value: string) {
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

async function loadTestimonials() {
  listLoading.value = true
  listError.value = ''
  try {
    const result = await api<{ testimonials: Testimonial[] }>('/admin/testimonials')
    items.value = result.testimonials || []
  } catch (error) {
    listError.value = apiErrorMessage(error, 'Could not load testimonials.')
  } finally {
    listLoading.value = false
  }
}

function resetForm() {
  form.name = ''
  form.user_type = 'shipper'
  form.rating = 5
  form.body = ''
  form.published = true
  form.sort_order = 0
  formError.value = ''
}

function openCreate() {
  if (!canEdit.value) return
  editingId.value = ''
  resetForm()
  formOpen.value = true
}

function openEdit(item: Testimonial) {
  if (!canEdit.value) return
  editingId.value = item.id
  form.name = item.name
  form.user_type = item.user_type
  form.rating = item.rating
  form.body = item.body
  form.published = item.published
  form.sort_order = item.sort_order
  formError.value = ''
  formOpen.value = true
}

function closeForm() {
  if (formBusy.value) return
  formOpen.value = false
  editingId.value = ''
  formError.value = ''
}

async function submitForm() {
  if (!canEdit.value || formBusy.value) return
  if (!form.name.trim()) {
    formError.value = 'Add the person’s name.'
    return
  }
  if (!form.body.trim()) {
    formError.value = 'Write the testimonial text.'
    return
  }
  if (form.rating < 1 || form.rating > 5) {
    formError.value = 'Choose a rating from 1 to 5 stars.'
    return
  }
  formBusy.value = true
  formError.value = ''
  const payload = {
    name: form.name.trim(),
    user_type: form.user_type,
    rating: Number(form.rating),
    body: form.body.trim(),
    published: form.published,
    sort_order: Number(form.sort_order) || 0,
  }
  try {
    if (editingId.value) {
      await api(`/admin/testimonials/${editingId.value}`, { method: 'PATCH', body: payload })
      notify('Testimonial updated.')
    } else {
      await api('/admin/testimonials', { method: 'POST', body: payload })
      notify('Testimonial added.')
    }
    formOpen.value = false
    editingId.value = ''
    await loadTestimonials()
  } catch (error) {
    formError.value = apiErrorMessage(error, 'Could not save this testimonial.')
  } finally {
    formBusy.value = false
  }
}

async function togglePublished(item: Testimonial) {
  if (!canEdit.value || rowBusyId.value) return
  rowBusyId.value = item.id
  actionError.value = ''
  try {
    const result = await api<{ testimonial: Testimonial }>(`/admin/testimonials/${item.id}`, {
      method: 'PATCH',
      body: { published: !item.published },
    })
    const index = items.value.findIndex((entry) => entry.id === item.id)
    if (index >= 0) items.value[index] = result.testimonial
  } catch (error) {
    actionError.value = apiErrorMessage(error, 'Could not change this testimonial.')
  } finally {
    rowBusyId.value = ''
  }
}

async function removeItem(item: Testimonial) {
  if (!canEdit.value || rowBusyId.value) return
  const ok = await confirm({
    title: 'Delete this testimonial?',
    message: `Remove the testimonial from ${item.name}? This cannot be undone.`,
    confirmLabel: 'Delete',
    cancelLabel: 'Keep',
    danger: true,
  })
  if (!ok) return
  rowBusyId.value = item.id
  actionError.value = ''
  try {
    await api(`/admin/testimonials/${item.id}`, { method: 'DELETE' })
    items.value = items.value.filter((entry) => entry.id !== item.id)
    notify('Testimonial deleted.')
  } catch (error) {
    actionError.value = apiErrorMessage(error, 'Could not delete this testimonial.')
  } finally {
    rowBusyId.value = ''
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') closeForm()
}

onMounted(async () => {
  window.addEventListener('keydown', onKeydown)
  await Promise.all([loadSettings(), loadTestimonials()])
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero rounded-xl border p-5 sm:p-6">
      <div class="max-w-[65ch]">
        <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
          Pages &amp; sections
        </h1>
        <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
          Choose which sections show on the index page, and manage what people are saying.
        </p>
      </div>
    </header>

    <p
      v-if="settingsLoadError"
      role="alert"
      class="mt-4 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
    >
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ settingsLoadError }}
    </p>

    <section class="dash-panel mt-4 max-w-[720px] rounded-xl border p-5">
      <div class="flex items-center gap-2.5">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700">
          <Layers :size="15" />
        </span>
        <div>
          <h2 class="text-[14px] font-semibold">Homepage sections</h2>
          <p class="text-[11.5px] text-ink-900/45">
            Last saved {{ formatPlatformSettingsDate(settings?.updated_at ?? null) }}
          </p>
        </div>
      </div>

      <p v-if="!canEdit" class="mt-3 text-[12px] leading-relaxed text-ink-900/55">
        Support accounts have read-only access. Ask an admin to change these settings.
      </p>

      <div v-if="settingsLoading" class="mt-4 flex items-center gap-2 text-[12.5px] text-ink-900/50">
        <BolLoader :size="15" /> Loading section settings…
      </div>

      <form v-else class="mt-5 space-y-4" @submit.prevent="submitVisibility">
        <label class="flex cursor-pointer items-start gap-2.5">
          <input
            v-model="showFoundingPartners"
            type="checkbox"
            :disabled="!canEdit || settingsSaving"
            class="mt-0.5 size-4 rounded border-slate-300"
          />
          <span>
            <span class="block text-[12px] font-medium text-ink-900/80">
              Show founding partners
            </span>
            <span class="mt-0.5 block text-[11px] leading-relaxed text-ink-900/45">
              Shows six random verified founding partners below the programme supporters section on the index page.
            </span>
          </span>
        </label>

        <label class="flex cursor-pointer items-start gap-2.5">
          <input
            v-model="showTestimonials"
            type="checkbox"
            :disabled="!canEdit || settingsSaving"
            class="mt-0.5 size-4 rounded border-slate-300"
          />
          <span>
            <span class="block text-[12px] font-medium text-ink-900/80">
              Show testimonials
            </span>
            <span class="mt-0.5 block text-[11px] leading-relaxed text-ink-900/45">
              Shows the "What people are saying" carousel on the index page. Hidden testimonials stay in the list below and stay off the page.
            </span>
          </span>
        </label>

        <p v-if="settingsFormError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[12px] text-red-700">
          {{ settingsFormError }}
        </p>
        <p v-if="settingsSavedMessage" role="status" class="rounded-lg border border-success-200 bg-success-50 px-3 py-2 text-[12px] text-success-700">
          {{ settingsSavedMessage }}
        </p>

        <button
          type="submit"
          :disabled="!canEdit || settingsSaving"
          class="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-accent-500 px-4 py-2.5 text-[12.5px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 motion-reduce:transition-none"
        >
          <BolLoader v-if="settingsSaving" :size="14" />
          {{ settingsSaving ? 'Saving…' : 'Save section visibility' }}
        </button>
      </form>
    </section>

    <section class="dash-panel mt-5 overflow-hidden rounded-xl border">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-ink-900/8 px-4 py-3.5 sm:px-5">
        <div>
          <h2 class="text-[14px] font-semibold">Testimonials</h2>
          <p class="mt-0.5 text-[11.5px] text-ink-900/45">
            {{ items.length }} {{ items.length === 1 ? 'testimonial' : 'testimonials' }}. Lower sort numbers show first.
          </p>
        </div>
        <button
          v-if="canEdit"
          type="button"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
          @click="openCreate"
        >
          <Plus :size="14" /> Add testimonial
        </button>
      </div>

      <p v-if="actionError" role="alert" class="mx-4 mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[12px] text-red-700 sm:mx-5">
        {{ actionError }}
      </p>

      <div v-if="listLoading" class="flex items-center gap-2 p-6 text-[12.5px] text-ink-900/50">
        <BolLoader :size="15" /> Loading testimonials…
      </div>

      <div v-else-if="listError" role="alert" class="flex flex-col items-start gap-3 p-6">
        <p class="inline-flex items-center gap-1.5 text-[12.5px] text-red-700">
          <CircleAlert :size="14" /> {{ listError }}
        </p>
        <button
          type="button"
          class="inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 px-4 text-[12px] font-semibold"
          @click="loadTestimonials"
        >
          Try again
        </button>
      </div>

      <div v-else-if="items.length === 0" class="p-8 text-center">
        <p class="text-[13px] font-medium">No testimonials yet</p>
        <p class="mt-1 text-[11.5px] text-ink-900/50">
          Add the first one. It appears in the carousel on the index page when it is published and the section is on.
        </p>
      </div>

      <ul v-else class="divide-y divide-ink-900/8">
        <li v-for="item in items" :key="item.id" class="p-4 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                <p class="text-[12.5px] font-semibold">{{ item.name }}</p>
                <span class="text-[11.5px] text-ink-900/50">{{ typeLabels[item.user_type] || item.user_type }}</span>
                <span
                  v-if="!item.published"
                  class="rounded-full bg-canvas px-2 py-0.5 text-[10px] font-semibold text-ink-900/60"
                >Hidden</span>
              </div>
              <div class="mt-1 flex items-center gap-0.5" :aria-label="`${item.rating} out of 5 stars`">
                <Star
                  v-for="star in 5"
                  :key="star"
                  :size="13"
                  :class="star <= item.rating ? 'fill-accent-500 text-accent-500' : 'text-ink-900/20'"
                  aria-hidden="true"
                />
              </div>
              <p class="mt-2 max-w-[72ch] text-[12px] leading-relaxed text-ink-900/70">{{ item.body }}</p>
              <p class="mt-1.5 text-[10.5px] text-ink-900/45">
                Sort {{ item.sort_order }}, added {{ formatDate(item.created_at) }}
              </p>
            </div>

            <div v-if="canEdit" class="flex shrink-0 flex-wrap items-center gap-1.5">
              <button
                type="button"
                class="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-ink-900/15 bg-surface px-3 text-[11px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:opacity-50 motion-reduce:transition-none"
                :disabled="rowBusyId === item.id"
                @click="togglePublished(item)"
              >
                <BolLoader v-if="rowBusyId === item.id" :size="12" />
                {{ item.published ? 'Hide' : 'Publish' }}
              </button>
              <button
                type="button"
                class="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-ink-900/15 bg-surface px-3 text-[11px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:opacity-50 motion-reduce:transition-none"
                :disabled="rowBusyId === item.id"
                @click="openEdit(item)"
              >
                <Pencil :size="12" /> Edit
              </button>
              <button
                type="button"
                class="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-rose-200 bg-rose-50 px-3 text-[11px] font-semibold text-rose-700 transition hover:bg-rose-100 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:opacity-50 motion-reduce:transition-none"
                :disabled="rowBusyId === item.id"
                @click="removeItem(item)"
              >
                <Trash2 :size="12" /> Delete
              </button>
            </div>
          </div>
        </li>
      </ul>
    </section>

    <Teleport to="body">
      <div
        v-if="formOpen"
        class="fixed inset-0 z-[85] flex items-end justify-center bg-ink-950/45 sm:items-center sm:px-4 sm:py-6"
        role="dialog"
        aria-modal="true"
        :aria-label="editingId ? 'Edit testimonial' : 'Add testimonial'"
        @click.self="closeForm"
      >
        <form
          class="flex max-h-[92dvh] w-full flex-col overflow-hidden rounded-t-2xl border border-ink-900/10 bg-surface shadow-2xl sm:max-h-[min(760px,90dvh)] sm:max-w-lg sm:rounded-2xl"
          @submit.prevent="submitForm"
        >
          <header class="flex items-start justify-between gap-3 border-b border-ink-900/8 px-4 py-3.5 sm:px-5">
            <h2 class="text-[14px] font-semibold">{{ editingId ? 'Edit testimonial' : 'Add testimonial' }}</h2>
            <button
              type="button"
              class="inline-flex size-11 items-center justify-center rounded-xl text-ink-900/60 transition hover:bg-canvas hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
              aria-label="Close testimonial form"
              @click="closeForm"
            >
              <X :size="18" />
            </button>
          </header>

          <div class="flex-1 space-y-4 overflow-y-auto px-4 py-4 sm:px-5">
            <label class="block">
              <span class="mb-1 block text-[12px] font-medium text-ink-900/75">Name</span>
              <input
                v-model="form.name"
                type="text"
                maxlength="120"
                required
                placeholder="e.g. Adaeze Okafor"
                class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
              />
            </label>

            <label class="block">
              <span class="mb-1 block text-[12px] font-medium text-ink-900/75">Type of user</span>
              <select
                v-model="form.user_type"
                class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
              >
                <option value="shipper">Shipper</option>
                <option value="partner">Partner</option>
              </select>
            </label>

            <div>
              <span class="mb-1 block text-[12px] font-medium text-ink-900/75">Rating</span>
              <div class="flex items-center gap-1">
                <button
                  v-for="star in 5"
                  :key="star"
                  type="button"
                  class="inline-flex size-11 items-center justify-center rounded-xl transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                  :aria-label="`${star} ${star === 1 ? 'star' : 'stars'}`"
                  :aria-pressed="form.rating === star"
                  @click="form.rating = star"
                >
                  <Star
                    :size="20"
                    :class="star <= form.rating ? 'fill-accent-500 text-accent-500' : 'text-ink-900/25'"
                    aria-hidden="true"
                  />
                </button>
                <span class="ml-1 text-[11.5px] text-ink-900/50">{{ form.rating }} of 5</span>
              </div>
            </div>

            <label class="block">
              <span class="mb-1 block text-[12px] font-medium text-ink-900/75">Testimonial text</span>
              <textarea
                v-model="form.body"
                rows="4"
                maxlength="1000"
                required
                placeholder="What did they say?"
                class="w-full resize-none rounded-xl border border-ink-900/15 bg-surface px-3 py-2.5 text-[13px] leading-relaxed focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
              />
              <span class="mt-1 block text-[10.5px] text-ink-900/40">{{ form.body.length }} of 1000 characters</span>
            </label>

            <div class="grid gap-4 sm:grid-cols-2">
              <label class="block">
                <span class="mb-1 block text-[12px] font-medium text-ink-900/75">Sort order</span>
                <input
                  v-model.number="form.sort_order"
                  type="number"
                  min="0"
                  max="999"
                  step="1"
                  inputmode="numeric"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] tabular-nums focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                />
                <span class="mt-1 block text-[10.5px] text-ink-900/40">Lower numbers show first.</span>
              </label>
              <label class="flex cursor-pointer items-start gap-2.5 pt-2 sm:pt-7">
                <input v-model="form.published" type="checkbox" class="mt-0.5 size-4 rounded border-slate-300" />
                <span>
                  <span class="block text-[12px] font-medium text-ink-900/80">Published</span>
                  <span class="mt-0.5 block text-[10.5px] text-ink-900/45">Show in the carousel.</span>
                </span>
              </label>
            </div>

            <p v-if="formError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[12px] text-red-700">
              {{ formError }}
            </p>
          </div>

          <footer class="flex items-center justify-end gap-2 border-t border-ink-900/8 px-4 py-3 sm:px-5">
            <button
              type="button"
              class="inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 bg-surface px-4 text-[12px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
              :disabled="formBusy"
              @click="closeForm"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="formBusy"
              class="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-accent-500 px-4 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 motion-reduce:transition-none"
            >
              <BolLoader v-if="formBusy" :size="14" />
              {{ editingId ? 'Save changes' : 'Add testimonial' }}
            </button>
          </footer>
        </form>
      </div>
    </Teleport>
  </div>
</template>
