<script setup lang="ts">
/* Who is behind the programme BOL is part of. Names only for now: swap them for the
   official logos once the programme team sends the files and says they can be used. */
const supporters = ['UNDP', 'Mastercard Foundation']
</script>

<template>
  <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between sm:gap-10">
    <p class="max-w-[44ch] text-[15px] leading-[1.55] text-ink-900/70">
      BOL is part of the <strong class="font-semibold text-ink-900">Young Africa Innovates</strong> programme, supported by
    </p>
    <ul class="flex flex-wrap items-center gap-x-8 gap-y-2">
      <li v-for="name in supporters" :key="name" class="display text-[22px] whitespace-nowrap text-ink-900 sm:text-[26px]">
        {{ name }}
      </li>
    </ul>
  </div>
</template>
