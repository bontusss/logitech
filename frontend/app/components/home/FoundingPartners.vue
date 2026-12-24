<script setup lang="ts">
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'

interface FoundingPartner {
  id: string
  name: string
  initials: string
  registered_name: string
  slug: string
}

// Cool, dark tile colours. Yellow initials pass contrast on every one of them.
const TILE_COLORS = ['#16171a', '#1f2a44', '#173b3f', '#2c2a5a', '#1f3d33', '#352b4d', '#25324a']

const { api } = useApi()
const partners = ref<FoundingPartner[]>([])
const enabled = ref(false)
const loaded = ref(false)
const trackRef = ref<HTMLDivElement | null>(null)

const visible = computed(() => loaded.value && enabled.value && partners.value.length > 0)

function tileColor(partner: FoundingPartner) {
  let hash = 0
  for (let i = 0; i < partner.id.length; i += 1) {
    hash = (hash * 31 + partner.id.charCodeAt(i)) >>> 0
  }
  return TILE_COLORS[hash % TILE_COLORS.length]
}

function scrollByCard(direction: -1 | 1) {
  const track = trackRef.value
  if (!track) return
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  track.scrollBy({ left: direction * track.clientWidth * 0.78, behavior: reduce ? 'auto' : 'smooth' })
}

onMounted(async () => {
  try {
    const result = await api<{ enabled: boolean; partners: FoundingPartner[] }>('/public/founding-partners')
    enabled.value = Boolean(result.enabled)
    partners.value = result.partners || []
  } catch {
    // If the list cannot load, the section stays hidden.
  } finally {
    loaded.value = true
  }
})
</script>

<template>
  <section v-if="visible" class="border-t border-ink-900/10 bg-surface" aria-label="Founding partners">
    <div class="mx-auto max-w-[1200px] px-5 py-12 sm:px-8 sm:py-16">
      <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.8fr)] lg:items-end">
        <h2 class="display max-w-[22ch] text-[clamp(1.7rem,3.2vw,2.4rem)] text-ink-900">
          Founding partners on BOL.
        </h2>
        <p class="text-[15px] leading-[1.6] text-ink-900/65 text-pretty lg:pb-1">
          Logistics companies that joined BOL early and helped shape how bookings work.
        </p>
      </div>

      <div class="relative mt-8">
        <div
          ref="trackRef"
          class="flex snap-x snap-mandatory gap-4 overflow-x-auto pb-2 sm:grid sm:grid-cols-3 sm:gap-6 sm:overflow-visible sm:pb-0 lg:grid-cols-6"
        >
          <article
            v-for="partner in partners"
            :key="partner.id"
            class="w-[72%] shrink-0 snap-start sm:w-auto sm:shrink"
          >
            <div
              class="flex aspect-[4/5] w-full items-center justify-center rounded-[14px]"
              :style="{ backgroundColor: tileColor(partner) }"
              role="img"
              :aria-label="`${partner.name}, founding partner on BOL`"
            >
              <span class="display text-[clamp(2.6rem,6vw,4.2rem)] text-accent-500" aria-hidden="true">
                {{ partner.initials }}
              </span>
            </div>
            <p class="display mt-4 text-[clamp(1.05rem,1.5vw,1.3rem)] leading-snug text-ink-900">
              by {{ partner.registered_name || partner.name }}
            </p>
            <p class="mt-1 text-[12.5px] text-ink-900/55">{{ partner.name }}</p>
          </article>
        </div>

        <div class="mt-3 flex items-center justify-between sm:hidden">
          <button
            type="button"
            class="inline-flex size-11 items-center justify-center rounded-xl border border-ink-900/15 bg-surface text-ink-900/70 transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
            aria-label="Show previous partners"
            @click="scrollByCard(-1)"
          >
            <ChevronLeft :size="18" />
          </button>
          <p class="text-[11px] text-ink-900/45">Swipe to see more</p>
          <button
            type="button"
            class="inline-flex size-11 items-center justify-center rounded-xl border border-ink-900/15 bg-surface text-ink-900/70 transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
            aria-label="Show next partners"
            @click="scrollByCard(1)"
          >
            <ChevronRight :size="18" />
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
