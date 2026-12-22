<script setup lang="ts">
defineProps<{ eyebrow: string; title: string }>();
</script>

<template>
  <div v-if="eyebrow || title" class="text-center">
    <p
      v-if="eyebrow"
      class="font-fell text-2xl sm:text-[32px] leading-tight text-[#8f6212]">
      {{ eyebrow }}
    </p>
    <h2
      v-if="title"
      class="mt-3 font-fell text-[32px] sm:text-[46px] leading-tight text-balance">
      {{ title }}
    </h2>
    <div class="w-full max-w-[480px] h-px mt-6 mx-auto bg-linear-to-r from-transparent via-[#a8701c] to-transparent"></div>
  </div>
</template>
