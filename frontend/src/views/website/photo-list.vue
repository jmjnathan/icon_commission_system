<script setup lang="ts">
import { ImagePlus, Trash2 } from "lucide-vue-next";
import MoveButtons from "./move-buttons.vue";
import { mediaUrl, type SitePhoto } from "../../composables/site/useSite";
import { useMediaPicker } from "../../composables/site/useSiteEditor";

const props = defineProps<{ label: string; photos: SitePhoto[] }>();
const { pickMedia } = useMediaPicker();

async function addPhotos() {
  const urls = await pickMedia(true);
  props.photos.push(...urls.map((url) => ({ url, caption: "" })));
}
</script>

<template>
  <div>
    <p class="mb-1.5 text-xs font-medium text-[#6B5D45]">
      {{ label }} ({{ photos.length }})
    </p>
    <ul class="space-y-2">
      <li
        v-for="(photo, index) in photos"
        :key="photo.url + index"
        class="flex items-center gap-2">
        <img
          :src="mediaUrl(photo.url)"
          alt=""
          class="w-11 h-11 shrink-0 rounded object-cover" />
        <input
          v-model="photo.caption"
          maxlength="300"
          placeholder="Keterangan foto"
          :aria-label="`Keterangan foto ${index + 1}`"
          class="flex-1 min-w-0 px-2.5 py-2 bg-white border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
        <MoveButtons :list="photos" :index="index" :name="`foto ${index + 1}`" />
        <button
          type="button"
          :aria-label="`Lepas foto ${index + 1}`"
          class="p-1.5 text-[#B23A32] rounded hover:bg-[#B23A32]/10"
          @click="photos.splice(index, 1)">
          <Trash2 :size="16" />
        </button>
      </li>
    </ul>
    <button
      type="button"
      class="flex items-center gap-2 mt-2 px-3 py-2 text-sm font-medium text-[#7A1F2B] rounded-lg border border-dashed border-[#7A1F2B]/50 hover:bg-[#7A1F2B]/5"
      @click="addPhotos">
      <ImagePlus :size="16" />
      Tambah foto
    </button>
  </div>
</template>
