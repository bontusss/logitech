<script setup lang="ts">
import {
  ArrowRight,
  BadgeCheck,
  Building2,
  Check,
  ChevronDown,
  CircleAlert,
  Cpu,
  Handshake,
  Landmark,
  Lightbulb,
  Mail,
  MapPinned,
  Megaphone,
  Network,
  Send,
  ShoppingCart,
  TrendingUp,
  Users,
  Warehouse,
} from 'lucide-vue-next'

useSeoMeta({
  title: 'Partnerships · BOL',
  description:
    'Partner with BOL to make shipping more accessible, efficient and reliable across Nigeria. Explore partnership options for e-commerce, associations, logistics infrastructure, finance, technology, institutions and media.',
  ogTitle: 'Let’s build a better logistics ecosystem together.',
  ogDescription:
    'BOL works with organisations that bring customers, expand delivery infrastructure, improve fulfilment or offer complementary services.',
  ogUrl: 'https://bolapp.ng/partnership',
})

const categories = [
  {
    slug: 'ecommerce_retail',
    title: 'E-commerce & Retail Partners',
    icon: ShoppingCart,
    summary: 'Bring BOL shipping into online stores, marketplaces and retail operations so sellers can arrange delivery without leaving the tools they already use.',
    benefits: ['Simpler shipping for your sellers', 'Delivery options at the point of sale', 'One place to follow every order'],
    media: 'A small online store owner packing a parcel at a desk, laptop open beside the box.',
  },
  {
    slug: 'business_associations',
    title: 'Business Associations & Communities',
    icon: Users,
    summary: 'Give your members access to BOL’s logistics network and shipping benefits they can use in their daily business.',
    benefits: ['Member shipping benefits', 'Guides that are easy to share', 'A referral route for your members'],
    media: 'A group of market traders talking around a table at a business meeting.',
  },
  {
    slug: 'logistics_infrastructure',
    title: 'Logistics Infrastructure Partners',
    icon: Warehouse,
    summary: 'Work with pickup locations, transport terminals, warehouses and last-mile operators to extend how parcels move from sender to receiver.',
    benefits: ['More pickup and drop-off points', 'Shared routes and handovers', 'More capacity for growing demand'],
    media: 'A clean warehouse loading bay with parcels stacked neatly for dispatch.',
  },
  {
    slug: 'financial_insurance',
    title: 'Financial & Insurance Partners',
    icon: Landmark,
    summary: 'Explore payment integrations, shipment insurance and financial services that help logistics businesses and shippers trade with confidence.',
    benefits: ['Payment options inside BOL', 'Shipment cover where it fits', 'Financial tools for logistics operators'],
    media: 'A logistics business owner checking a payment notification on a phone.',
  },
  {
    slug: 'technology',
    title: 'Technology Partners',
    icon: Cpu,
    summary: 'Integrate mapping, address verification, communication, e-commerce and other complementary technologies that make shipping work better.',
    benefits: ['Product integrations', 'Shared developer support', 'Reach logistics companies on BOL'],
    media: 'A developer screen showing a map with a delivery route and a code panel.',
  },
  {
    slug: 'institutional',
    title: 'Institutional Partners',
    icon: Building2,
    summary: 'Collaborate with chambers of commerce, trade associations, government agencies and business development organisations on logistics programmes.',
    benefits: ['Programmes for trade clusters', 'Data-informed logistics support', 'Shared reach across Nigeria'],
    media: 'A formal meeting room with a presentation board showing a map of Nigeria.',
  },
  {
    slug: 'media_marketing',
    title: 'Media & Marketing Partners',
    icon: Megaphone,
    summary: 'Collaborate on business awareness, customer acquisition, referrals and education about better logistics for small businesses.',
    benefits: ['Co-created campaigns', 'Referral programmes', 'Stories from the logistics sector'],
    media: 'A reporter recording a conversation with a logistics business owner.',
  },
]

const reasons = [
  {
    icon: Network,
    title: 'Access to a growing logistics network',
    text: 'Join a platform built around Nigerian logistics companies and the businesses that send with them.',
  },
  {
    icon: Lightbulb,
    title: 'New business opportunities',
    text: 'Reach shippers and logistics businesses looking for complementary products and services.',
  },
  {
    icon: TrendingUp,
    title: 'Technology infrastructure',
    text: 'Use BOL’s booking, tracking, chat and payment flows instead of building them from scratch.',
  },
  {
    icon: Handshake,
    title: 'Additional revenue opportunities',
    text: 'Create services, integrations or member benefits that add value to your own customers.',
  },
  {
    icon: MapPinned,
    title: 'Businesses across Nigeria',
    text: 'Work with a partner that understands local routes, cities and the way goods move across the country.',
  },
]

const steps = [
  { title: 'Apply', text: 'Tell us about your organisation and the collaboration you have in mind using the form below.' },
  { title: 'Discuss', text: 'We review the enquiry and talk through goals, fit and what each side needs.' },
  { title: 'Agree on partnership', text: 'We agree on the scope, responsibilities, commercial terms and a start date.' },
  { title: 'Launch collaboration', text: 'We set up the integration or programme and launch it with a clear review plan.' },
]

const faqs = [
  {
    question: 'Who can partner with BOL?',
    answer:
      'Any registered organisation can apply: e-commerce businesses, retail brands, business associations, logistics operators, financial institutions, technology companies, public institutions, media houses and marketing agencies. We review each enquiry to check that the partnership fits what BOL is building.',
  },
  {
    question: 'How do commercial arrangements work?',
    answer:
      'Commercial terms depend on the partnership type. Some partnerships are referral or integration agreements. Others may involve shared programmes or member benefits. Terms are agreed in writing before any work begins, and nothing is charged without your agreement.',
  },
  {
    question: 'How long does onboarding take?',
    answer:
      'After the first discussion, we agree on a simple plan. Most partnerships start with a short pilot so both sides can test the work before rolling it out wider. The time depends on how much technical integration or legal review is needed.',
  },
  {
    question: 'What integration possibilities exist?',
    answer:
      'Depending on the partnership, BOL can work on ways to create bookings, compare rates, track shipments and share delivery updates. Technical details are shared during the discussion stage so your team can check what is possible.',
  },
  {
    question: 'Are partnerships exclusive?',
    answer:
      'No. By default, partnerships are non-exclusive so that both organisations can keep serving their customers in other ways. If exclusive terms make sense for a particular programme, they will be discussed openly and agreed in writing.',
  },
]

const organisationTypes = [
  { value: 'company', label: 'Company or business' },
  { value: 'association', label: 'Business association or community' },
  { value: 'government', label: 'Government agency' },
  { value: 'ngo', label: 'NGO or non-profit' },
  { value: 'education', label: 'School or university' },
  { value: 'media', label: 'Media organisation' },
  { value: 'technology', label: 'Technology company' },
  { value: 'other', label: 'Other' },
]

const { api } = useApi()

const form = reactive({
  organisation_name: '',
  contact_name: '',
  business_email: '',
  phone: '',
  organisation_type: '',
  website: '',
  partnership_category: '',
  message: '',
  company_fax: '',
})

const turnstileToken = ref('')
const turnstileRef = ref<{ reset: () => void } | null>(null)
const submitting = ref(false)
const submitted = ref(false)
const formError = ref('')
const errors = reactive<Record<string, string>>({})

const categoriesForSelect = computed(() =>
  categories.map((category) => ({ value: category.slug, label: category.title })),
)

const structuredData = computed(() => ({
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'WebPage',
      name: 'Partnerships at BOL',
      description:
        'Partner with BOL to make shipping more accessible, efficient and reliable across Nigeria.',
      url: 'https://bolapp.ng/partnership',
      isPartOf: { '@type': 'WebSite', name: 'BOL', url: 'https://bolapp.ng' },
    },
    {
      '@type': 'Organization',
      name: 'BOL, Based on Logistics',
      url: 'https://bolapp.ng',
      description: 'BOL connects shippers with logistics companies for bookings, tracking and deliveries.',
    },
    {
      '@type': 'FAQPage',
      mainEntity: faqs.map((faq) => ({
        '@type': 'Question',
        name: faq.question,
        acceptedAnswer: { '@type': 'Answer', text: faq.answer },
      })),
    },
  ],
}))

useHead({
  script: [
    {
      type: 'application/ld+json',
      innerHTML: JSON.stringify(structuredData.value),
    },
  ],
})

function clearErrors() {
  for (const key of Object.keys(errors)) delete errors[key]
}

function phoneDigitCount(value: string) {
  return value.replace(/[^0-9]/g, '').length
}

function validate() {
  clearErrors()
  if (form.organisation_name.trim().length < 2) errors.organisation_name = 'Enter your organisation name.'
  if (form.contact_name.trim().length < 2) errors.contact_name = 'Enter the contact person’s name.'
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.business_email.trim())) {
    errors.business_email = 'Enter a valid business email address.'
  }
  const digits = phoneDigitCount(form.phone)
  if (digits < 7 || digits > 15) errors.phone = 'Enter a valid phone number.'
  if (!form.organisation_type) errors.organisation_type = 'Choose your organisation type.'
  if (!form.partnership_category) errors.partnership_category = 'Choose a partnership category.'
  const trimmed = form.message.trim()
  if (trimmed.length < 20) errors.message = 'Describe the proposed collaboration in at least 20 characters.'
  if (trimmed.length > 3000) errors.message = 'Keep the message under 3000 characters.'
  return Object.keys(errors).length === 0
}

function pickCategory(slug: string) {
  form.partnership_category = slug
  document.getElementById('enquiry')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function submit() {
  if (submitting.value) return
  formError.value = ''
  if (!validate()) {
    formError.value = 'Please fix the highlighted fields and try again.'
    return
  }
  submitting.value = true
  try {
    await api('/public/partnership-enquiries', {
      method: 'POST',
      headers: turnstileToken.value ? { 'X-Turnstile-Token': turnstileToken.value } : {},
      body: {
        organisation_name: form.organisation_name.trim(),
        contact_name: form.contact_name.trim(),
        business_email: form.business_email.trim(),
        phone: form.phone.trim(),
        organisation_type: form.organisation_type,
        website: form.website.trim(),
        partnership_category: form.partnership_category,
        message: form.message.trim(),
        company_fax: form.company_fax,
      },
    })
    submitted.value = true
    form.organisation_name = ''
    form.contact_name = ''
    form.business_email = ''
    form.phone = ''
    form.organisation_type = ''
    form.website = ''
    form.partnership_category = ''
    form.message = ''
    clearErrors()
    turnstileRef.value?.reset()
    nextTick(() => document.getElementById('enquiry-success')?.scrollIntoView({ behavior: 'smooth', block: 'center' }))
  } catch (error) {
    formError.value = apiErrorMessage(error, 'Could not send your enquiry. Try again in a moment.')
    turnstileRef.value?.reset()
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div>
    <!-- Hero -->
    <section id="top" class="marketing-hero">
      <div class="mx-auto grid max-w-[1200px] items-center gap-10 px-5 pt-10 pb-16 sm:px-8 sm:pt-14 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)] lg:gap-14 lg:pb-24">
        <div>
          <h1 class="display reveal reveal-1 text-[clamp(2.4rem,5.2vw,3.9rem)] text-ink-900">
            Let’s build a better logistics ecosystem together.
          </h1>
          <p class="mt-5 max-w-[52ch] text-[17px] leading-[1.65] text-ink-900/70 text-pretty">
            BOL works with organisations across Nigeria to make shipping more accessible, efficient and reliable. Bring your customers, your infrastructure or your technology and let’s build something that lasts.
          </p>
          <div class="mt-7 flex flex-col gap-2.5 sm:flex-row">
            <a
              href="#enquiry"
              class="inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-accent-500 px-5 py-3 text-[15px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none"
            >
              Become a Partner
              <ArrowRight :size="16" />
            </a>
            <a
              href="#opportunities"
              class="inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-[#16171a] px-5 py-3 text-[15px] font-semibold text-white transition hover:bg-[#2b2c30] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none dark:border dark:border-white/30 dark:bg-white/5 dark:hover:bg-white/10"
            >
              See partnership options
            </a>
          </div>
          <p class="mt-4 text-[13.5px] leading-relaxed text-ink-900/55">
            Open to businesses, associations, institutions, technology companies and media organisations.
          </p>
        </div>

        <div class="w-full lg:max-w-[540px] lg:justify-self-end">
          <HomeMediaPlaceholder
            :width="640"
            :height="480"
            tone="paper"
            description="Two people shaking hands across a table in a bright office, with a laptop and a parcel nearby."
          />
        </div>
      </div>
    </section>

    <!-- Partnership opportunities -->
    <section id="opportunities" class="border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-20">
        <div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.85fr)] lg:items-end">
          <h2 class="display max-w-[22ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
            Seven ways to partner with BOL.
          </h2>
          <p class="max-w-[52ch] text-[16px] leading-[1.65] text-ink-900/65 text-pretty lg:pb-1">
            Pick the option that is closest to what you do. If your idea crosses more than one category, choose the nearest one and tell us more in the form.
          </p>
        </div>

        <div class="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          <article
            v-for="(category, index) in categories"
            :key="category.slug"
            class="flex flex-col rounded-[18px] border border-ink-900/10 p-5 sm:p-6"
            :class="index === 4 ? 'bg-ink-950 text-white' : 'bg-surface'"
          >
            <HomeMediaPlaceholder
              :width="480"
              :height="300"
              :tone="index === 4 ? 'navy' : 'paper'"
              :description="category.media"
            />
            <div class="mt-5 flex items-center gap-3">
              <span
                class="flex size-9 shrink-0 items-center justify-center rounded-xl"
                :class="index === 4 ? 'bg-white/10 text-accent-400' : 'bg-brand-100 text-brand-700'"
              >
                <component :is="category.icon" :size="17" />
              </span>
              <h3 class="text-[15px] leading-snug font-semibold" :class="index === 4 ? 'text-white' : 'text-ink-900'">
                {{ category.title }}
              </h3>
            </div>
            <p class="mt-3 text-[13.5px] leading-[1.65]" :class="index === 4 ? 'text-white/75' : 'text-ink-900/65'">
              {{ category.summary }}
            </p>
            <ul class="mt-4 grid gap-1.5">
              <li
                v-for="benefit in category.benefits"
                :key="benefit"
                class="flex items-start gap-2 text-[12.5px] leading-snug"
                :class="index === 4 ? 'text-white/80' : 'text-ink-900/70'"
              >
                <Check :size="14" class="mt-0.5 shrink-0" :class="index === 4 ? 'text-accent-400' : 'text-success-600'" />
                {{ benefit }}
              </li>
            </ul>
            <div class="mt-auto pt-5">
              <button
                type="button"
                class="inline-flex min-h-11 items-center gap-1.5 rounded-lg text-[13px] font-semibold underline decoration-accent-500 decoration-2 underline-offset-4 transition hover:opacity-80 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                :class="index === 4 ? 'text-white' : 'text-ink-900'"
                @click="pickCategory(category.slug)"
              >
                Apply for this partnership
                <ArrowRight :size="13" />
              </button>
            </div>
          </article>
        </div>
      </div>
    </section>

    <!-- Why partner with BOL -->
    <section class="bg-ink-950 text-white">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-20">
        <div class="grid gap-10 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)] lg:gap-14">
          <div>
            <h2 class="display max-w-[16ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-white">
              Why partner with BOL.
            </h2>
            <p class="mt-4 max-w-[42ch] text-[16px] leading-[1.65] text-white/70">
              BOL is building the rails for how goods move in Nigeria. A partnership puts your organisation on those rails.
            </p>
            <div class="mt-8">
              <a
                href="#enquiry"
                class="inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-accent-500 px-5 py-3 text-[15px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none"
              >
                Start a conversation
                <ArrowRight :size="16" />
              </a>
            </div>
          </div>

          <ul class="grid gap-3 sm:grid-cols-2">
            <li
              v-for="(reason, index) in reasons"
              :key="reason.title"
              class="rounded-[18px] border border-white/10 bg-white/5 p-5"
              :class="index === reasons.length - 1 ? 'sm:col-span-2' : ''"
            >
              <span class="flex size-9 items-center justify-center rounded-xl bg-white/10 text-accent-400">
                <component :is="reason.icon" :size="17" />
              </span>
              <h3 class="mt-3 text-[14px] font-semibold text-white">{{ reason.title }}</h3>
              <p class="mt-1.5 text-[13px] leading-[1.65] text-white/70">{{ reason.text }}</p>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <!-- How partnerships work -->
    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-20">
        <h2 class="display max-w-[20ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
          How partnerships work.
        </h2>
        <p class="mt-4 max-w-[54ch] text-[16px] leading-[1.65] text-ink-900/65">
          Four simple steps. No long forms and no commitment until both sides agree.
        </p>

        <ol class="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <li
            v-for="(step, index) in steps"
            :key="step.title"
            class="rounded-[18px] border border-ink-900/10 bg-canvas p-5 sm:p-6"
          >
            <span class="inline-flex size-8 items-center justify-center rounded-full bg-ink-900 text-[12px] font-semibold text-accent-500">
              {{ index + 1 }}
            </span>
            <h3 class="mt-4 text-[15px] font-semibold text-ink-900">{{ step.title }}</h3>
            <p class="mt-2 text-[13px] leading-[1.65] text-ink-900/65">{{ step.text }}</p>
          </li>
        </ol>
      </div>
    </section>

    <!-- Enquiry form -->
    <section id="enquiry" class="border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-16 sm:px-8 lg:grid-cols-[minmax(0,0.8fr)_minmax(0,1.2fr)] lg:gap-14 lg:py-20">
        <div>
          <h2 class="display max-w-[16ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
            Tell us about your idea.
          </h2>
          <p class="mt-4 max-w-[44ch] text-[16px] leading-[1.65] text-ink-900/65">
            Fill the form and the BOL team will review your enquiry. We reply to the business email you give us.
          </p>
          <ul class="mt-6 grid gap-2.5 text-[13.5px] text-ink-900/65">
            <li class="flex items-start gap-2">
              <BadgeCheck :size="16" class="mt-0.5 shrink-0 text-brand-600" />
              Every enquiry is read by a person, not an auto-reply.
            </li>
            <li class="flex items-start gap-2">
              <BadgeCheck :size="16" class="mt-0.5 shrink-0 text-brand-600" />
              We only ask for details we need to understand the partnership.
            </li>
            <li class="flex items-start gap-2">
              <BadgeCheck :size="16" class="mt-0.5 shrink-0 text-brand-600" />
              You can also email <a href="mailto:support@bolapp.ng" class="underline underline-offset-2">support@bolapp.ng</a>.
            </li>
          </ul>
          <div class="mt-8 hidden lg:block">
            <HomeMediaPlaceholder
              :width="480"
              :height="360"
              tone="paper"
              description="A BOL team member reviewing a partnership enquiry on a laptop beside a notebook."
            />
          </div>
        </div>

        <div class="rounded-[18px] border border-ink-900/10 bg-surface p-5 sm:p-7">
          <div v-if="submitted" id="enquiry-success" role="status" class="rounded-xl border border-success-200 bg-success-50 p-5">
            <div class="flex items-start gap-3">
              <span class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-success-100 text-success-700">
                <Check :size="17" />
              </span>
              <div>
                <h3 class="text-[15px] font-semibold text-success-700">Thank you. Your enquiry has been sent.</h3>
                <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/70">
                  The BOL partnerships team will review it and reply to your business email. If you need to add something, email
                  <a href="mailto:support@bolapp.ng" class="underline underline-offset-2">support@bolapp.ng</a>.
                </p>
                <button
                  type="button"
                  class="mt-4 inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 bg-surface px-4 text-[12.5px] font-semibold text-ink-900 transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                  @click="submitted = false"
                >
                  Send another enquiry
                </button>
              </div>
            </div>
          </div>

          <form v-else class="space-y-4" novalidate @submit.prevent="submit">
            <div class="grid gap-4 sm:grid-cols-2">
              <label class="block">
                <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Organisation name</span>
                <input
                  v-model="form.organisation_name"
                  type="text"
                  maxlength="160"
                  autocomplete="organization"
                  placeholder="e.g. Aba Traders Association"
                  :aria-invalid="errors.organisation_name ? 'true' : undefined"
                  aria-describedby="err-organisation_name"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  :class="errors.organisation_name ? 'border-red-400' : ''"
                />
                <span v-if="errors.organisation_name" id="err-organisation_name" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.organisation_name }}
                </span>
              </label>

              <label class="block">
                <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Contact person’s name</span>
                <input
                  v-model="form.contact_name"
                  type="text"
                  maxlength="120"
                  autocomplete="name"
                  placeholder="e.g. Chinedu Eze"
                  :aria-invalid="errors.contact_name ? 'true' : undefined"
                  aria-describedby="err-contact_name"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  :class="errors.contact_name ? 'border-red-400' : ''"
                />
                <span v-if="errors.contact_name" id="err-contact_name" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.contact_name }}
                </span>
              </label>

              <label class="block">
                <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Business email</span>
                <input
                  v-model="form.business_email"
                  type="email"
                  maxlength="254"
                  autocomplete="email"
                  placeholder="name@organisation.com"
                  :aria-invalid="errors.business_email ? 'true' : undefined"
                  aria-describedby="err-business_email"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  :class="errors.business_email ? 'border-red-400' : ''"
                />
                <span v-if="errors.business_email" id="err-business_email" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.business_email }}
                </span>
              </label>

              <label class="block">
                <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Phone number</span>
                <input
                  v-model="form.phone"
                  type="tel"
                  maxlength="30"
                  autocomplete="tel"
                  placeholder="+234 801 234 5678"
                  :aria-invalid="errors.phone ? 'true' : undefined"
                  aria-describedby="err-phone"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  :class="errors.phone ? 'border-red-400' : ''"
                />
                <span v-if="errors.phone" id="err-phone" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.phone }}
                </span>
              </label>

              <label class="block">
                <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Organisation type</span>
                <select
                  v-model="form.organisation_type"
                  :aria-invalid="errors.organisation_type ? 'true' : undefined"
                  aria-describedby="err-organisation_type"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  :class="errors.organisation_type ? 'border-red-400' : ''"
                >
                  <option value="" disabled>Choose one</option>
                  <option v-for="type in organisationTypes" :key="type.value" :value="type.value">{{ type.label }}</option>
                </select>
                <span v-if="errors.organisation_type" id="err-organisation_type" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.organisation_type }}
                </span>
              </label>

              <label class="block">
                <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Website <span class="font-normal text-ink-900/45">(optional)</span></span>
                <input
                  v-model="form.website"
                  type="url"
                  maxlength="300"
                  autocomplete="url"
                  placeholder="https://yourorganisation.com"
                  :aria-invalid="errors.website ? 'true' : undefined"
                  aria-describedby="err-website"
                  class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  :class="errors.website ? 'border-red-400' : ''"
                />
                <span v-if="errors.website" id="err-website" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.website }}
                </span>
              </label>
            </div>

            <label class="block">
              <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Partnership category</span>
              <select
                v-model="form.partnership_category"
                :aria-invalid="errors.partnership_category ? 'true' : undefined"
                aria-describedby="err-partnership_category"
                class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                :class="errors.partnership_category ? 'border-red-400' : ''"
              >
                <option value="" disabled>Choose the closest option</option>
                <option v-for="category in categoriesForSelect" :key="category.value" :value="category.value">
                  {{ category.label }}
                </option>
              </select>
              <span v-if="errors.partnership_category" id="err-partnership_category" role="alert" class="mt-1 block text-[11.5px] text-red-700 dark:text-red-300">
                {{ errors.partnership_category }}
              </span>
            </label>

            <label class="block">
              <span class="mb-1 block text-[12.5px] font-medium text-ink-900/75">Message</span>
              <textarea
                v-model="form.message"
                rows="5"
                maxlength="3000"
                placeholder="Describe the proposed collaboration. What would you like to build or offer together?"
                :aria-invalid="errors.message ? 'true' : undefined"
                aria-describedby="err-message message-count"
                class="w-full resize-none rounded-xl border border-ink-900/15 bg-surface px-3 py-2.5 text-[13px] leading-relaxed focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                :class="errors.message ? 'border-red-400' : ''"
              />
              <div class="mt-1 flex items-start justify-between gap-3">
                <span v-if="errors.message" id="err-message" role="alert" class="text-[11.5px] text-red-700 dark:text-red-300">
                  {{ errors.message }}
                </span>
                <span v-else class="text-[11px] text-ink-900/40">At least 20 characters.</span>
                <span id="message-count" class="shrink-0 text-[11px] text-ink-900/40 tabular-nums">{{ form.message.length }} / 3000</span>
              </div>
            </label>

            <!-- Honeypot. Hidden from people and screen readers. -->
            <div class="sr-only" aria-hidden="true">
              <label for="company-fax">Company fax</label>
              <input id="company-fax" v-model="form.company_fax" type="text" tabindex="-1" autocomplete="off" />
            </div>

            <TurnstileWidget ref="turnstileRef" v-model="turnstileToken" action="partnership_enquiry" />

            <p v-if="formError" role="alert" class="flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
              <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ formError }}
            </p>

            <button
              type="submit"
              :disabled="submitting"
              class="inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-5 py-3 text-[14.5px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 disabled:cursor-not-allowed disabled:opacity-60 motion-reduce:transition-none sm:w-auto"
            >
              <BolLoader v-if="submitting" :size="16" />
              <Send v-else :size="15" />
              {{ submitting ? 'Sending enquiry…' : 'Send partnership enquiry' }}
            </button>
            <p class="text-[11px] leading-relaxed text-ink-900/45">
              By sending this form you agree that BOL may contact you about this enquiry. See our
              <NuxtLink to="/privacy" class="underline underline-offset-2">privacy policy</NuxtLink>.
            </p>
          </form>
        </div>
      </div>
    </section>

    <!-- FAQ -->
    <section id="faq" class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 lg:py-20">
        <div class="grid gap-10 lg:grid-cols-[minmax(0,0.75fr)_minmax(0,1.25fr)] lg:gap-14">
          <div>
            <h2 class="display max-w-[14ch] text-[clamp(1.9rem,3.8vw,2.75rem)] text-ink-900">
              Partnership questions.
            </h2>
            <p class="mt-4 max-w-[40ch] text-[15.5px] leading-[1.65] text-ink-900/65">
              Still unsure? Send the enquiry form and ask. We will give you a straight answer.
            </p>
          </div>

          <div class="grid gap-3">
            <details
              v-for="faq in faqs"
              :key="faq.question"
              class="group rounded-[16px] border border-ink-900/10 bg-canvas px-4 py-3"
            >
              <summary class="flex min-h-11 cursor-pointer list-none items-center justify-between gap-4 text-[14px] font-semibold text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none [&::-webkit-details-marker]:hidden">
                {{ faq.question }}
                <ChevronDown :size="17" class="shrink-0 text-ink-900/40 transition group-open:rotate-180 motion-reduce:transition-none" />
              </summary>
              <p class="pb-2 pt-1 text-[13.5px] leading-[1.7] text-ink-900/65">{{ faq.answer }}</p>
            </details>
          </div>
        </div>
      </div>
    </section>

    <!-- Final CTA -->
    <section class="bg-canvas px-5 pb-16 sm:px-8 lg:pb-24">
      <div class="mx-auto max-w-[1200px] overflow-hidden rounded-[18px] bg-ink-950 px-6 py-12 text-white sm:px-10 sm:py-16">
        <div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-end">
          <div>
            <h2 class="display max-w-[20ch] text-[clamp(1.9rem,4vw,2.8rem)] text-white">
              Have an idea for a partnership? Let’s explore it.
            </h2>
            <p class="mt-4 max-w-[48ch] text-[16px] leading-[1.65] text-white/70">
              Send a short message about your organisation and what you want to build. We will tell you if it fits and what the next step looks like.
            </p>
          </div>
          <div class="flex flex-col gap-3 sm:flex-row lg:pb-1">
            <a
              href="#enquiry"
              class="inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-accent-500 px-5 py-3 text-[15px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none max-sm:w-full"
            >
              Become a Partner
              <ArrowRight :size="15" />
            </a>
            <a
              href="mailto:support@bolapp.ng"
              class="inline-flex min-h-12 items-center justify-center gap-2 rounded-full border border-white/35 px-5 py-3 text-[15px] font-semibold text-white transition hover:bg-white/10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none max-sm:w-full"
            >
              <Mail :size="15" />
              Email the team
            </a>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
