<script setup lang="ts">
import { computed, ref } from "vue";
import { ChevronRight, Plus, Trash2 } from "lucide-vue-next";
import EditorField from "./editor-field.vue";
import MoveButtons from "./move-buttons.vue";
import PhotoList from "./photo-list.vue";
import type { SiteItem, SiteSection } from "../../composables/site/useSite";
import { useConfirm } from "../../composables/etc/useConfirm";
import { newItem, sectionDefinitions } from "../../utils/site-sections";

const props = defineProps<{ section: SiteSection }>();
const { confirm } = useConfirm();
const definition = computed(() => sectionDefinitions[props.section.type]);
const openItem = ref("");

function addItem() {
  const item = newItem();
  props.section.items.push(item);
  openItem.value = item.id;
}

async function removeItem(item: SiteItem, index: number) {
  const hasContent = item.title || item.text || item.photos.length;
  if (
    hasContent &&
    !(await confirm({
      title: "Hapus Isi",
      message: `Hapus "${item.title || "tanpa judul"}" dari bagian ini?`,
      confirmLabel: "Ya, Hapus",
      danger: true,
    }))
  )
    return;
  props.section.items.splice(index, 1);
}
</script>

<template>
  <div class="space-y-5">
    <EditorField
      v-for="field in definition.fields"
      :key="field.key"
      v-model="section[field.key]"
      :label="field.label"
      :kind="field.kind" />

    <div v-if="definition.items">
      <p class="mb-2 text-sm font-semibold text-[#3A2E1F]">
        {{ definition.items.label }} ({{ section.items.length }})
      </p>
      <ul class="space-y-2">
        <li
          v-for="(item, index) in section.items"
          :key="item.id"
          class="border border-[#E5D9BF] rounded-lg bg-[#FAF6EC]">
          <div class="flex items-center pr-1.5">
            <button
              type="button"
              :aria-expanded="openItem === item.id"
              class="flex-1 min-w-0 flex items-center gap-2 px-3 py-2.5 text-left text-sm"
              @click="openItem = openItem === item.id ? '' : item.id">
              <ChevronRight
                :size="16"
                class="shrink-0 transition-transform"
                :class="{ 'rotate-90': openItem === item.id }" />
              <span class="truncate">
                {{ item.title || `${definition.items.label} ${index + 1}` }}
              </span>
            </button>
            <MoveButtons
              :list="section.items"
              :index="index"
              :name="item.title || `isi ${index + 1}`" />
            <button
              type="button"
              :aria-label="`Hapus ${item.title || `isi ${index + 1}`}`"
              class="p-1.5 text-[#B23A32] rounded hover:bg-[#B23A32]/10"
              @click="removeItem(item, index)">
              <Trash2 :size="16" />
            </button>
          </div>
          <div
            v-if="openItem === item.id"
            class="px-3 pt-3 pb-4 space-y-4 border-t border-[#E5D9BF]">
            <EditorField
              v-for="field in definition.items.fields"
              :key="field.key"
              v-model="item[field.key]"
              :label="field.label"
              :kind="field.kind" />
            <PhotoList
              v-if="definition.items.photosLabel"
              :label="definition.items.photosLabel"
              :photos="item.photos" />
          </div>
        </li>
      </ul>
      <button
        type="button"
        class="flex items-center gap-2 mt-2 px-3 py-2 text-sm font-medium text-[#7A1F2B] rounded-lg border border-dashed border-[#7A1F2B]/50 hover:bg-[#7A1F2B]/5"
        @click="addItem">
        <Plus :size="16" />
        {{ definition.items.addLabel }}
      </button>
    </div>

    <PhotoList
      v-if="definition.photosLabel"
      :label="definition.photosLabel"
      :photos="section.photos" />
  </div>
</template>
