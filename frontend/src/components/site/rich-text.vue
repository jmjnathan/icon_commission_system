<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{ text: string }>();

// Baris kosong memisahkan paragraf, *teks* menjadi miring.
const paragraphs = computed(() =>
  props.text
    .split(/\n\s*\n/)
    .filter((paragraph) => paragraph.trim())
    .map((paragraph) =>
      paragraph
        .split(/(\*[^*\n]+\*)/)
        .filter(Boolean)
        .map((part) =>
          part.length > 2 && part.startsWith("*") && part.endsWith("*")
            ? { italic: true, text: part.slice(1, -1) }
            : { italic: false, text: part }
        )
    )
);
</script>

<template>
  <p
    v-for="(parts, index) in paragraphs"
    :key="index"
    class="whitespace-pre-line not-first:mt-[1.5em]">
    <template v-for="(part, i) in parts" :key="i"
      ><em v-if="part.italic">{{ part.text }}</em
      ><template v-else>{{ part.text }}</template></template
    >
  </p>
</template>
