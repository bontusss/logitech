<script setup lang="ts">
import { Phone } from 'lucide-vue-next'

const chiomaCount = ref(6)
function countUp() {
  if (!document.documentElement.classList.contains('motion-ready')) return
  chiomaCount.value = 1
  const start = (calls.length - 1) * 0.32 * 1000 + 400
  window.setTimeout(() => {
    const timer = window.setInterval(() => {
      chiomaCount.value += 1
      if (chiomaCount.value >= 6) window.clearInterval(timer)
    }, 170)
  }, start)
}

const calls = [
  { name: 'Chioma (customer)', detail: '↙ Incoming', time: '2:15 pm', missed: false, count: 'x6' },
  { name: 'Eastway Express', detail: '↗ Outgoing, no answer', time: '1:48 pm', missed: true, count: 'x4' },
  { name: 'Emeka (pickup)', detail: '↗ Outgoing, no answer', time: '1:30 pm', missed: true, count: 'x3' },
  { name: 'Chioma (customer)', detail: '↙ Incoming', time: '11:40 am', missed: false, count: '' },
  { name: 'Eastway Express', detail: '↗ Outgoing, no answer', time: '10:05 am', missed: true, count: '' },
]
</script>

<template>
  <div
    v-reveal="countUp"
    class="w-full max-w-[400px] overflow-hidden rounded-[30px] border-8 border-[#13284f] bg-surface text-left shadow-[0_40px_80px_-30px_rgba(11,31,68,0.45)] lg:rotate-2"
    role="img"
    aria-label="A phone's recent calls: the customer calling six times, and calls to the logistics company and the pickup person going unanswered"
  >
    <div class="flex items-baseline justify-between px-[18px] pt-[18px] pb-3">
      <b class="text-[20px]">Recent calls</b>
      <span class="text-[13px] text-ink-900/55">Today</span>
    </div>
    <div
      v-for="(call, index) in calls"
      :key="call.name + call.time"
      :style="{ '--d': `${(calls.length - 1 - index) * 0.32}s` }"
      :class="call.missed ? 'm-drop-buzz' : 'm-drop'"
      class="flex items-center gap-3.5 border-t border-ink-900/8 px-[18px] py-3.5"
    >
      <span
        class="flex size-10 shrink-0 items-center justify-center rounded-full"
        :class="call.missed ? 'bg-[#fdecec] text-[#b42318]' : 'bg-canvas text-ink-900'"
      >
        <Phone :size="17" />
      </span>
      <span class="min-w-0 flex-1">
        <span class="flex items-center gap-2 text-[15.5px] font-bold" :class="call.missed ? 'text-[#b42318] dark:text-[#f97066]' : ''">
          {{ call.name }}
          <span v-if="call.count" class="rounded-full bg-[#fdecec] px-2 py-0.5 text-[12px] font-bold text-[#b42318] tabular-nums">{{ index === 0 ? `x${chiomaCount}` : call.count }}</span>
        </span>
        <span class="mt-0.5 block text-[13px] text-ink-900/55">{{ call.detail }}</span>
      </span>
      <span class="text-[12.5px] text-ink-900/55">{{ call.time }}</span>
    </div>
  </div>
</template>
