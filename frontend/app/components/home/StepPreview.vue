<script setup lang="ts">
defineProps<{ step: 1 | 2 | 3 }>()

const sizes = ['Small', 'Medium', 'Large']
const companies = [
  { name: 'Abia Line', tag: 'DROP-OFF', price: '₦3,000', picked: false },
  { name: 'Eastway', tag: 'PICKUP', price: '₦4,500', picked: true },
  { name: 'Swift', tag: 'PICKUP', price: '₦6,800', picked: false },
]
const statuses = [
  { label: 'Picked up', done: true },
  { label: 'On the way', done: true },
  { label: 'Delivered', done: false },
]
</script>

<template>
  <div
    class="mb-4 h-[132px] overflow-hidden rounded-[14px] border border-ink-900/8 bg-canvas p-3 text-left dark:border-white/10"
    aria-hidden="true"
  >
    <div v-if="step === 1" class="flex flex-col gap-1.5">
      <div class="rounded-[9px] border border-ink-900/8 bg-surface px-2.5 py-1.5 text-[12px] dark:border-white/10">
        <span class="text-ink-900/45">From</span> <b>Aba</b>
      </div>
      <div class="rounded-[9px] border border-ink-900/8 bg-surface px-2.5 py-1.5 text-[12px] dark:border-white/10">
        <span class="text-ink-900/45">To</span> <b>Port Harcourt</b>
      </div>
      <div class="flex gap-1.5">
        <span
          v-for="size in sizes"
          :key="size"
          class="rounded-full px-2.5 py-1 text-[11px] font-bold"
          :class="size === 'Medium' ? 'bg-ink-900 text-surface' : 'border border-ink-900/10 bg-surface text-ink-900/60'"
        >
          {{ size }}
        </span>
      </div>
    </div>

    <div v-else-if="step === 2">
      <div
        v-for="company in companies"
        :key="company.name"
        class="mb-1.5 flex items-center justify-between rounded-[9px] bg-surface px-2.5 py-1 text-[12px]"
        :class="company.picked ? 'border-2 border-ink-900' : 'border border-ink-900/8 dark:border-white/10'"
      >
        <span>
          <b>{{ company.name }}</b>
          <span class="ml-1 rounded-full bg-accent-50 px-1.5 py-0.5 text-[10px] font-bold text-accent-700 dark:bg-accent-400/10 dark:text-accent-300">
            {{ company.tag }}
          </span>
        </span>
        <b>{{ company.price }}</b>
      </div>
    </div>

    <div v-else class="flex items-start justify-between gap-2">
      <div>
        <div
          v-for="status in statuses"
          :key="status.label"
          class="mb-2 flex items-center gap-2 text-[12px]"
          :class="status.done ? 'font-bold text-ink-900' : 'text-ink-900/45'"
        >
          <span
            class="size-3 rounded-full"
            :class="status.done ? 'bg-accent-500' : 'border-2 border-ink-900/20'"
          />
          {{ status.label }}
        </div>
      </div>
      <span class="rounded-full bg-success-100 px-2 py-0.5 text-[10.5px] font-bold text-success-700 dark:bg-success-500/15 dark:text-success-200">
        Chioma can see this
      </span>
    </div>
  </div>
</template>
