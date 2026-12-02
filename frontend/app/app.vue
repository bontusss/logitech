<script setup lang="ts">
useHead({
  titleTemplate: (title) => (title ? `${title} · BOL` : 'BOL'),
})
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <ToastHost />
  <ConfirmDialog />
</template>
