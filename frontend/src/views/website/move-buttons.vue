<script setup lang="ts">
import { ChevronDown, ChevronUp } from "lucide-vue-next";
import { moveInList } from "../../utils/site-sections";

defineProps<{ list: unknown[]; index: number; name: string }>();
</script>

<template>
  <span class="flex shrink-0 text-[#8A7A5C]">
    <button
      type="button"
      :aria-label="`Naikkan ${name}`"
      :disabled="index === 0"
      class="p-1.5 rounded hover:bg-[#E5D9BF]/60 disabled:opacity-30"
      @click.stop="moveInList(list, index, index - 1)">
      <ChevronUp :size="16" />
    </button>
    <button
      type="button"
      :aria-label="`Turunkan ${name}`"
      :disabled="index === list.length - 1"
      class="p-1.5 rounded hover:bg-[#E5D9BF]/60 disabled:opacity-30"
      @click.stop="moveInList(list, index, index + 1)">
      <ChevronDown :size="16" />
    </button>
  </span>
</template>
