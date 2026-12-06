<script setup lang="ts">
const sent = [
  { text: 'Emeka, where are you now?', time: '10:05 am' },
  { text: 'Have you picked up the one at Ariaria?', time: '11:40 am' },
]
</script>

<template>
  <div
    v-reveal
    class="w-full max-w-[340px] overflow-hidden rounded-[22px] border-[6px] border-[#13284f] shadow-[0_24px_50px_-20px_rgba(0,0,0,0.6)] lg:rotate-2"
    role="img"
    aria-label="A logistics business owner messaging and calling a rider several times with no reply"
  >
    <div class="flex items-center gap-2.5 bg-[#075e54] px-3 py-2.5 text-white">
      <div class="flex size-[30px] items-center justify-center rounded-full bg-[#3a6fc2] text-[12px] font-bold">EM</div>
      <div>
        <div class="text-[14px] font-bold">Emeka (rider)</div>
        <div class="text-[11px] opacity-80">last seen 9:48 am</div>
      </div>
    </div>
    <div class="flex flex-col gap-2 bg-[#efeae2] p-3">
      <div
        v-for="(message, index) in sent"
        :key="message.time"
        :style="{ '--d': `${0.2 + index * 0.45}s` }"
        class="m-pop max-w-[85%] self-end rounded-[10px] bg-[#d9fdd3] px-2.5 pt-1.5 pb-1 text-[13.5px] text-[#111b21] shadow-[0_1px_1px_rgba(0,0,0,0.08)]"
      >
        {{ message.text }}
        <div class="mt-0.5 text-right text-[10.5px] text-[#667781]">{{ message.time }}</div>
      </div>
      <div style="--d: 1.15s" class="m-buzz flex items-center gap-2 self-center rounded-lg bg-[#fdecec] px-2.5 py-1.5 text-[12px] font-bold text-[#b42318]">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M22 16.9v3a2 2 0 0 1-2.2 2 19.8 19.8 0 0 1-8.6-3.1 19.5 19.5 0 0 1-6-6A19.8 19.8 0 0 1 2.1 4.2 2 2 0 0 1 4.1 2h3a2 2 0 0 1 2 1.7c.1.9.4 1.8.7 2.7a2 2 0 0 1-.5 2.1L8 9.8a16 16 0 0 0 6 6l1.3-1.3a2 2 0 0 1 2.1-.5c.9.3 1.8.6 2.7.7a2 2 0 0 1 1.7 2z" />
          <path d="M17 3l4 4M21 3l-4 4" />
        </svg>
        You called Emeka 3 times. No answer.
      </div>
      <div style="--d: 2.3s" class="m-pop max-w-[85%] self-end rounded-[10px] bg-[#d9fdd3] px-2.5 pt-1.5 pb-1 text-[13.5px] text-[#111b21] shadow-[0_1px_1px_rgba(0,0,0,0.08)]">
        The customer is asking. Has it reached??
        <div class="mt-0.5 text-right text-[10.5px] text-[#667781]">2:15 pm</div>
      </div>
    </div>
  </div>
</template>
