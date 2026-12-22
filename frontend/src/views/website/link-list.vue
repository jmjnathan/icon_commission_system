<script setup lang="ts">
import { computed } from "vue";
import { Plus, Trash2 } from "lucide-vue-next";
import MoveButtons from "./move-buttons.vue";
import type { SiteLink, SiteSection } from "../../composables/site/useSite";
import { sectionName } from "../../utils/site-sections";

// Tanpa sections (media sosial) isinya selalu alamat luar.
const props = defineProps<{
  title: string;
  addLabel: string;
  links: SiteLink[];
  sections?: SiteSection[];
}>();

const targets = computed(() => [
  ...(props.sections ?? []).map((section) => ({
    url: `#${section.id}`,
    label: `Bagian: ${sectionName(section)}`,
  })),
  { url: "/collections", label: "Halaman semua koleksi" },
  { url: "/order", label: "Form pemesanan" },
  { url: "/login", label: "Halaman login" },
]);

const isCustom = (url: string) =>
  !targets.value.some((target) => target.url === url);

function setTarget(link: SiteLink, value: string) {
  link.url = value || "https://";
}

const inputClass =
  "w-full px-2.5 py-2 bg-white border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
</script>

<template>
  <div>
    <p class="mb-2 text-sm font-semibold text-[#3A2E1F]">{{ title }}</p>
    <ul class="space-y-2">
      <li
        v-for="(link, index) in links"
        :key="index"
        class="flex items-start gap-1 p-2.5 border border-[#E5D9BF] rounded-lg bg-[#FAF6EC]">
        <div class="flex-1 min-w-0 space-y-2">
          <input
            v-model="link.label"
            maxlength="300"
            placeholder="Tulisan link"
            :aria-label="`Tulisan link ${index + 1}`"
            :class="inputClass" />
          <select
            v-if="sections"
            :value="isCustom(link.url) ? '' : link.url"
            :aria-label="`Tujuan ${link.label}`"
            :class="inputClass"
            @change="setTarget(link, ($event.target as HTMLSelectElement).value)">
            <option v-for="target in targets" :key="target.url" :value="target.url">
              {{ target.label }}
            </option>
            <option value="">Alamat lain</option>
          </select>
          <input
            v-if="!sections || isCustom(link.url)"
            v-model.trim="link.url"
            type="url"
            maxlength="500"
            placeholder="https://"
            :aria-label="`Alamat ${link.label}`"
            :class="inputClass" />
        </div>
        <MoveButtons :list="links" :index="index" :name="link.label" />
        <button
          type="button"
          :aria-label="`Hapus ${link.label}`"
          class="p-1.5 text-[#B23A32] rounded hover:bg-[#B23A32]/10"
          @click="links.splice(index, 1)">
          <Trash2 :size="16" />
        </button>
      </li>
    </ul>
    <button
      type="button"
      class="flex items-center gap-2 mt-2 px-3 py-2 text-sm font-medium text-[#7A1F2B] rounded-lg border border-dashed border-[#7A1F2B]/50 hover:bg-[#7A1F2B]/5"
      @click="links.push({ label: '', url: 'https://' })">
      <Plus :size="16" />
      {{ addLabel }}
    </button>
  </div>
</template>
