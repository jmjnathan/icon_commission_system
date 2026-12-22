<script setup lang="ts">
import { computed } from "vue";
import { mediaUrl, type SiteItem } from "../../composables/site/useSite";
import logo from "../../assets/logo.png";

const props = defineProps<{ item: SiteItem }>();
const image = computed(() =>
  mediaUrl(props.item.image || props.item.photos[0]?.url || "")
);
</script>

<template>
  <RouterLink :to="`/collections/${item.id}`" class="group block text-center">
    <span
      class="flex items-center justify-center aspect-[262/347] overflow-hidden rounded-2xl border border-white/80 bg-linear-to-br from-white/70 to-[#e8cf9d]/60 shadow-[0_10px_30px_-8px_rgba(81,37,30,.25)]">
      <img
        v-if="image"
        :src="image"
        alt=""
        loading="lazy"
        class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105" />
      <img v-else :src="logo" alt="" class="w-2/5 rounded-full opacity-40" />
    </span>
    <span
      class="block mt-4 text-sm sm:text-lg lg:text-xl group-hover:underline underline-offset-4">
      {{ item.title }}
    </span>
  </RouterLink>
</template>
