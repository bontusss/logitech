<script setup lang="ts">
import { ArrowRight, MapPin } from 'lucide-vue-next'

defineProps<{ kind: 'chat' | 'offices' | 'routes' }>()

const chat = [
  { text: 'Has it reached?', time: '9:02 am' },
  { text: 'Has it reached??', time: '11:40 am' },
  { text: 'Please I need it today o. Has it reached?', time: '2:15 pm' },
]
const offices = ['Logistics office 1', 'Logistics office 2', 'Logistics office 3']
const routes = ['Aba to Port Harcourt', 'Aba to Owerri', 'Aba to Lagos']
</script>

<template>
  <div v-reveal aria-hidden="true">
    <div v-if="kind === 'chat'" class="m-rise rounded-[18px] bg-[#efeae2] p-4">
      <div
        v-for="(message, index) in chat"
        :key="message.time"
        :style="{ '--d': `${0.05 + index * 0.35}s` }"
        class="m-pop mb-2 w-fit max-w-full rounded-xl bg-[#fff] px-3 pt-2 pb-1.5 text-[14.5px] text-[#111b21] shadow-[0_2px_6px_rgba(22,23,26,0.08)] last:mb-0"
      >
        {{ message.text }}
        <div class="text-right text-[11px] text-[#667781]">{{ message.time }}</div>
      </div>
    </div>

    <div v-else-if="kind === 'offices'" class="m-rise rounded-[18px] border border-ink-900/8 bg-surface p-[18px] dark:border-white/10">
      <template v-for="(office, index) in offices" :key="office">
        <div class="m-pop flex items-center gap-3" :style="{ '--d': `${0.05 + index * 0.4}s` }">
          <span class="flex size-[34px] items-center justify-center rounded-full bg-accent-50 text-accent-600 dark:bg-accent-400/10"><MapPin :size="16" /></span>
          <span class="text-[15px] font-semibold">{{ office }}</span>
        </div>
        <div :style="{ '--d': `${0.25 + index * 0.4}s` }" class="m-grow-y my-1 ml-4 h-[22px] w-0.5 bg-[repeating-linear-gradient(to_bottom,#c7cfdb_0_4px,transparent_4px_8px)]" />
      </template>
      <div style="--d: 1.25s" class="m-pop flex items-center gap-3">
        <span class="flex size-[34px] items-center justify-center rounded-full bg-ink-900 text-surface"><MapPin :size="16" /></span>
        <span class="text-[15px] font-semibold">Who goes to Abuja?</span>
      </div>
    </div>

    <div v-else class="m-rise rounded-[18px] border border-ink-900/8 bg-surface p-[18px] dark:border-white/10">
      <div class="text-[13px] font-bold text-ink-900/55">MOVING GOODS EVERY DAY</div>
      <div v-for="(route, index) in routes" :key="route" :style="{ '--d': `${0.05 + index * 0.25}s` }" class="m-slide-in mt-3 flex items-center gap-2.5 text-[15px] font-semibold">
        <ArrowRight :size="16" class="text-accent-600 dark:text-accent-400" />
        {{ route }}
      </div>
    </div>
  </div>
</template>
