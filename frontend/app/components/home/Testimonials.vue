<script setup lang="ts">
import { Star } from 'lucide-vue-next'

interface Testimonial {
  id: string
  name: string
  user_type: 'shipper' | 'partner'
  rating: number
  body: string
  published: boolean
  sort_order: number
}

const { api } = useApi()
const testimonials = ref<Testimonial[]>([])
const enabled = ref(false)
const loaded = ref(false)

const visible = computed(() => loaded.value && enabled.value && testimonials.value.length > 0)
// Duplicate the list so the loop can scroll without a visible jump. A short
// list still fills the track.
const loop = computed(() => {
  if (testimonials.value.length === 0) return []
  if (testimonials.value.length >= 3) return testimonials.value
  return [...testimonials.value, ...testimonials.value, ...testimonials.value]
})
const looped = computed(() => [...loop.value, ...loop.value])
const duration = computed(() => Math.max(24, loop.value.length * 7))

const typeLabels: Record<string, string> = {
  shipper: 'Shipper',
  partner: 'Partner',
}

onMounted(async () => {
  try {
    const result = await api<{ enabled: boolean; testimonials: Testimonial[] }>('/public/testimonials')
    enabled.value = Boolean(result.enabled)
    testimonials.value = result.testimonials || []
  } catch {
    // If the list cannot load, the section stays hidden.
  } finally {
    loaded.value = true
  }
})
</script>

<template>
  <section v-if="visible" class="border-t border-ink-900/10 bg-canvas" aria-label="What people are saying">
    <div class="mx-auto max-w-[1200px] px-5 py-12 sm:px-8 sm:py-16">
      <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.8fr)] lg:items-end">
        <h2 class="display max-w-[22ch] text-[clamp(1.7rem,3.2vw,2.4rem)] text-ink-900">
          What people are saying.
        </h2>
        <p class="text-[15px] leading-[1.6] text-ink-900/65 text-pretty lg:pb-1">
          Shippers and logistics partners on what changed after they started using BOL.
        </p>
      </div>

      <div class="testimonial-track mt-8 overflow-hidden" :style="{ '--testimonial-duration': `${duration}s` }">
        <ul class="testimonial-marquee flex w-max">
          <li
            v-for="(item, index) in looped"
            :key="`${item.id}-${index}`"
            class="mr-4 w-[min(84vw,360px)] shrink-0 rounded-[18px] border border-ink-900/10 bg-surface p-5 sm:mr-5 sm:p-6"
            :aria-hidden="index >= loop.length ? 'true' : undefined"
          >
            <div class="flex items-center gap-1" :aria-label="`${item.rating} out of 5 stars`">
              <Star
                v-for="star in 5"
                :key="star"
                :size="15"
                :class="star <= item.rating ? 'fill-accent-500 text-accent-500' : 'text-ink-900/20'"
                aria-hidden="true"
              />
            </div>
            <blockquote class="mt-4">
              <p class="text-[14px] leading-[1.65] text-ink-900/80">“{{ item.body }}”</p>
            </blockquote>
            <footer class="mt-5">
              <p class="text-[13px] font-semibold text-ink-900">{{ item.name }}</p>
              <p class="mt-0.5 text-[11.5px] text-ink-900/50">{{ typeLabels[item.user_type] || item.user_type }}</p>
            </footer>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>

<style scoped>
.testimonial-marquee {
  animation: testimonial-scroll var(--testimonial-duration, 36s) linear infinite;
  will-change: transform;
}
.testimonial-track:hover .testimonial-marquee,
.testimonial-track:focus-within .testimonial-marquee {
  animation-play-state: paused;
}
@keyframes testimonial-scroll {
  from { transform: translateX(0); }
  to { transform: translateX(-50%); }
}
@media (prefers-reduced-motion: reduce) {
  .testimonial-track { overflow-x: auto; }
  .testimonial-marquee { animation: none; }
  .testimonial-marquee > li[aria-hidden="true"] { display: none; }
}
</style>
