<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{ to: string }>();
const isInternal = computed(() => /^[/#]/.test(props.to));
</script>

<template>
  <RouterLink
    v-if="isInternal"
    :to="to.startsWith('#') ? { path: '/', hash: to } : to">
    <slot />
  </RouterLink>
  <a
    v-else
    :href="to"
    :target="to.startsWith('http') ? '_blank' : undefined"
    rel="noopener">
    <slot />
  </a>
</template>
