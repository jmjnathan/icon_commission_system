<script setup lang="ts">
import { ImagePlus, Star } from "lucide-vue-next";
import { mediaUrl } from "../../composables/site/useSite";
import { useMediaPicker } from "../../composables/site/useSiteEditor";

defineProps<{
  label: string;
  kind: "text" | "textarea" | "image" | "rating";
  hint?: string;
  placeholder?: string;
}>();
const value = defineModel<string | number>({ required: true });
const { pickMedia } = useMediaPicker();

async function chooseImage() {
  const [url] = await pickMedia();
  if (url) value.value = url;
}

const inputClass =
  "w-full px-3 py-2 bg-white border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] placeholder-[#B0A588] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40 focus:border-[#C9A24B]";
</script>

<template>
  <component :is="kind === 'text' || kind === 'textarea' ? 'label' : 'div'" class="block">
    <span class="block mb-1.5 text-xs font-medium text-[#6B5D45]">{{ label }}</span>
    <input
      v-if="kind === 'text'"
      v-model="value"
      type="text"
      maxlength="300"
      :placeholder="placeholder"
      :class="inputClass" />
    <template v-else-if="kind === 'textarea'">
      <textarea
        v-model="value"
        rows="4"
        maxlength="5000"
        :class="[inputClass, 'field-sizing-content min-h-20 max-h-80']"></textarea>
      <span class="block mt-1 text-xs text-[#8A7A5C]">
        Tulis *seperti ini* untuk huruf miring. Baris kosong memisahkan paragraf.
      </span>
    </template>
    <div v-else-if="kind === 'rating'" class="flex">
      <button
        v-for="n in 5"
        :key="n"
        type="button"
        :aria-label="`${n} bintang`"
        class="p-1 text-[#C9A24B]"
        @click="value = n">
        <Star :size="22" :fill="n <= Number(value) ? 'currentColor' : 'none'" />
      </button>
    </div>
    <div v-else class="flex items-center gap-3">
      <button
        type="button"
        :aria-label="value ? `Ganti ${label}` : `Pilih ${label}`"
        class="flex items-center justify-center w-20 h-20 shrink-0 overflow-hidden rounded-lg border border-[#D9CBB0] bg-[#F5EFE3] text-[#8A7A5C] hover:border-[#C9A24B]"
        @click="chooseImage">
        <img
          v-if="value"
          :src="mediaUrl(String(value))"
          alt=""
          class="w-full h-full object-cover" />
        <ImagePlus v-else :size="22" />
      </button>
      <div class="flex flex-col items-start gap-1.5 text-sm">
        <button
          type="button"
          class="font-medium text-[#7A1F2B] hover:underline"
          @click="chooseImage">
          {{ value ? "Ganti gambar" : "Pilih gambar" }}
        </button>
        <button
          v-if="value"
          type="button"
          class="text-[#6B5D45] hover:underline"
          @click="value = ''">
          Lepas gambar
        </button>
      </div>
    </div>
    <span v-if="hint" class="block mt-1 text-xs text-[#8A7A5C]">{{ hint }}</span>
  </component>
</template>
