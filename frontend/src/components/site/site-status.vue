<script setup lang="ts">
defineProps<{ hasError: boolean }>();
defineEmits<{ retry: [] }>();
</script>

<template>
  <div
    class="min-h-screen flex flex-col items-center justify-center gap-5 px-6 bg-[#ecebd9] font-fell text-2xl text-center text-[#192a3a]">
    <template v-if="hasError">
      <p>Sorry, this page could not be loaded.</p>
      <button
        type="button"
        class="underline underline-offset-4"
        @click="$emit('retry')">
        Try again
      </button>
    </template>
    <p v-else>Loading...</p>
  </div>
</template>
