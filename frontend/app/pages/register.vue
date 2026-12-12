<script setup lang="ts">
import { CheckCircle2 } from 'lucide-vue-next'
import { isValidNigerianPhone } from '~/utils/nigeria'

definePageMeta({ layout: 'auth' })
useSeoMeta({
  title: 'Create an account',
  description: 'Create a BOL marketplace account or register your logistics company.',
})

const route = useRoute()
const { registerCustomer, registerCompany, setupCompany: setupGoogleCompany, fetchMe, companies } = useAuth()

// ?mode=company opens straight on the logistics company tab
const mode = ref<'customer' | 'company'>(route.query.mode === 'company' ? 'company' : 'customer')
const audience = useState<'sender' | 'company'>('auth-audience', () => 'sender')
audience.value = mode.value === 'company' ? 'company' : 'sender'
const error = ref('')
const pending = ref(false)
const googleSetup = ref(false)
const googleAccountEmail = ref('')
const turnstileToken = ref('')
const agreedToTerms = ref(false)
const turnstile = ref<{ reset: () => void } | null>(null)

watch(mode, () => {
  turnstileToken.value = ''
  audience.value = mode.value === 'company' ? 'company' : 'sender'
})

const customer = reactive({ full_name: '', email: '', phone: '', password: '' })
const company = reactive({
  company_name: '',
  business_email: '',
  phone: '',
  contact_name: '',
  country: 'NG',
  state: '',
  city: '',
  address: '',
  password: '',
})

onMounted(async () => {
  if (route.query.google !== 'provider') return

  googleSetup.value = true
  mode.value = 'company'

  const current = await fetchMe()
  if (!current) {
    googleSetup.value = false
    error.value = 'Your Google session expired. Sign in with Google again.'
    return
  }
  googleAccountEmail.value = current.email

  if (current.account_type !== 'company') {
    googleSetup.value = false
    error.value = 'Only provider accounts can finish a company setup.'
    return
  }
  if (companies.value.length > 0) {
    await navigateTo('/dashboard')
    return
  }

  company.business_email = current.email
  company.contact_name = current.full_name
})

async function submitCustomer() {
  error.value = ''
  if (customer.phone && !isValidNigerianPhone(customer.phone)) {
    error.value = 'Enter a valid Nigerian phone number.'
    return
  }
  pending.value = true
  try {
    await registerCustomer({ ...customer }, turnstileToken.value)
    await navigateTo('/dashboard')
  } catch (err) {
    turnstile.value?.reset()
    error.value = apiErrorMessage(err, 'Could not create your account.')
  } finally {
    pending.value = false
  }
}

async function submitCompany() {
  error.value = ''
  if (!isValidNigerianPhone(company.phone)) {
    error.value = 'Enter a valid Nigerian phone number.'
    return
  }
  pending.value = true
  try {
    if (googleSetup.value) {
      await setupGoogleCompany({
        company_name: company.company_name,
        business_email: company.business_email,
        phone: company.phone,
        contact_name: company.contact_name,
        country: company.country,
        state: company.state,
        city: company.city,
        address: company.address,
      })
    } else {
      await registerCompany({ ...company }, turnstileToken.value)
    }
    await navigateTo('/onboarding')
  } catch (err) {
    turnstile.value?.reset()
    error.value = apiErrorMessage(err, 'Could not register your company.')
  } finally {
    pending.value = false
  }
}

const labelClass = 'mb-1.5 block text-[13px] font-semibold text-ink-900'
</script>

<template>
  <div>
    <h1 class="text-[1.9rem] leading-[1.1] sm:text-[2.05rem]">
      {{ googleSetup ? 'Finish your company setup' : 'Create your free BOL account' }}
    </h1>
    <p class="mt-2.5 text-[15.5px] leading-relaxed text-ink-900/70">
      {{ googleSetup
        ? 'Your Google account is connected. Add your company details to open your workspace.'
        : mode === 'company'
          ? 'Put your company where businesses are looking for logistics.'
          : 'Book, pay and track your goods from one place.' }}
    </p>

    <div v-if="!googleSetup" class="mt-6 grid grid-cols-2 gap-1 rounded-lg border border-ink-900/15 bg-canvas p-1">
      <button
        type="button"
        class="min-h-11 rounded-md px-3 py-2.5 text-center text-[14px] leading-tight font-bold transition"
        :class="mode === 'customer' ? 'bg-ink-900 text-surface dark:text-ink-950' : 'text-ink-900/65 hover:text-ink-900'"
        @click="mode = 'customer'"
      >
        Sending goods
      </button>
      <button
        type="button"
        class="min-h-11 rounded-md px-3 py-2.5 text-center text-[14px] leading-tight font-bold transition"
        :class="mode === 'company' ? 'bg-ink-900 text-surface dark:text-ink-950' : 'text-ink-900/65 hover:text-ink-900'"
        @click="mode = 'company'"
      >
        Logistics company
      </button>
    </div>

    <div v-if="!googleSetup" class="mt-6">
      <GoogleAuthButton class="auth-pill"
        :intent="mode === 'customer' ? 'customer' : 'provider'"
        label="Sign up with Google"
      />
      <p class="mt-2.5 text-center text-[12.5px] leading-relaxed text-ink-900/65">
        By signing up with Google, you agree to BOL’s
        <NuxtLink to="/terms" target="_blank" class="font-semibold underline">Terms of Use</NuxtLink>
        and
        <NuxtLink to="/privacy" target="_blank" class="font-semibold underline">Privacy Policy</NuxtLink>.
      </p>
      <div class="my-4 flex items-center gap-3">
        <span class="h-px flex-1 bg-ink-900/10" />
        <span class="text-[13px] text-ink-900/55">or with email</span>
        <span class="h-px flex-1 bg-ink-900/10" />
      </div>
    </div>

    <p v-if="error" role="alert" class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200">
      {{ error }}
    </p>

    <div v-if="googleSetup" class="mt-4 flex items-start gap-2.5 rounded-xl border border-brand-100 bg-brand-50/60 p-3 text-brand-700 dark:border-brand-400/20 dark:bg-brand-400/10 dark:text-brand-200">
      <CheckCircle2 :size="15" class="mt-0.5 shrink-0" />
      <p class="text-[13px] leading-relaxed">
        Google connected as <strong class="font-semibold">{{ googleAccountEmail }}</strong>.
        You can sign in with Google from now on.
      </p>
    </div>

    <TurnstileWidget
      v-if="!googleSetup"
      ref="turnstile"
      :key="mode"
      v-model="turnstileToken"
      :action="mode === 'customer' ? 'register_customer' : 'register_company'"
      class="mt-4"
    />

    <form v-if="mode === 'customer'" class="mt-5 space-y-3.5" @submit.prevent="submitCustomer">
      <FormTextField
        v-model="customer.full_name"
        label="Full name"
        autocomplete="name"
        placeholder="Ada Obi"
        required
      />
      <div class="grid gap-3 sm:grid-cols-2">
        <FormTextField
          v-model="customer.email"
          label="Email"
          type="email"
          autocomplete="email"
          placeholder="you@example.com"
          required
        />
        <label class="block">
          <span :class="labelClass">Phone (optional)</span>
          <NigeriaPhoneInput v-model="customer.phone" />
        </label>
      </div>
      <label class="block">
        <span :class="labelClass">Password</span>
        <PasswordInput
          v-model="customer.password"
          required
          :minlength="8"
          autocomplete="new-password"
          placeholder="At least 8 characters"
        />
      </label>

      <TermsAgree v-model="agreedToTerms" />

      <SubmitButton class="auth-pill"
        :pending="pending"
        label="Create free account"
        pending-label="Creating account…"
      />
    </form>

    <form v-else class="mt-5 space-y-3.5" @submit.prevent="submitCompany">
      <div class="grid gap-3 sm:grid-cols-2">
        <FormTextField
          v-model="company.company_name"
          label="Company name"
          placeholder="Aba Freight Ltd"
          required
        />
      </div>

      <div class="grid gap-3 sm:grid-cols-2">
        <FormTextField
          v-model="company.business_email"
          label="Business email"
          type="email"
          autocomplete="email"
          placeholder="ops@company.com"
          required
        />
        <label class="block">
          <span :class="labelClass">Phone</span>
          <NigeriaPhoneInput v-model="company.phone" required />
        </label>
      </div>

      <FormTextField
        v-model="company.contact_name"
        label="Contact person"
        autocomplete="name"
        placeholder="Owner's full name"
        required
      />

      <NigeriaLocationFields v-model:state="company.state" v-model:city="company.city" required />

      <FormTextField
        v-model="company.address"
        label="Business address"
        placeholder="12 Port Harcourt Road"
        required
      />

      <label v-if="!googleSetup" class="block">
        <span :class="labelClass">Password</span>
        <PasswordInput
          v-model="company.password"
          required
          :minlength="8"
          autocomplete="new-password"
          placeholder="At least 8 characters"
        />
      </label>

      <TermsAgree v-model="agreedToTerms" founding />

      <SubmitButton class="auth-pill"
        :pending="pending"
        :label="googleSetup ? 'Finish company setup' : 'Register company'"
        :pending-label="googleSetup ? 'Saving company…' : 'Registering company…'"
      />
      <p class="text-[13px] leading-relaxed text-ink-900/65">
        You become the company owner. Your company starts as pending until its profile is reviewed.
      </p>
    </form>

    <p v-if="!googleSetup" class="mt-6 text-center text-[14px] font-medium text-ink-900/70">
      Already have an account?
      <NuxtLink to="/login" class="font-semibold text-brand-700 underline underline-offset-2 hover:text-brand-600 dark:text-brand-200">
        Sign in
      </NuxtLink>
    </p>
  </div>
</template>
