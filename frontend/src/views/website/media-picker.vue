<script setup lang="ts">
import { ref, watch } from "vue";
import { Check, Loader2, Trash2, Upload } from "lucide-vue-next";
import ChildModalWrapper from "../../components/modal/child-modal-wrapper.vue";
import { mediaUrl } from "../../composables/site/useSite";
import {
  useMediaPicker,
  type SiteMedia,
} from "../../composables/site/useSiteEditor";
import { useConfirm } from "../../composables/etc/useConfirm";
import { useToast } from "../../composables/etc/useToast";
import { apiError } from "../../utils/format";

const {
  media,
  isPickerOpen,
  isPickMultiple,
  loadMedia,
  uploadMedia,
  deleteMedia,
  finishPick,
} = useMediaPicker();
const { confirm } = useConfirm();
const toast = useToast();

const selected = ref<string[]>([]);
const isUploading = ref(false);
const isLoading = ref(false);

watch(isPickerOpen, async (open) => {
  if (!open) return;
  selected.value = [];
  isLoading.value = media.value.length === 0;
  try {
    await loadMedia();
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat media"));
  } finally {
    isLoading.value = false;
  }
});

function toggle(url: string) {
  if (selected.value.includes(url))
    selected.value = selected.value.filter((item) => item !== url);
  else selected.value = isPickMultiple.value ? [...selected.value, url] : [url];
}

async function handleFiles(event: Event) {
  const input = event.target as HTMLInputElement;
  isUploading.value = true;
  try {
    for (const file of Array.from(input.files ?? []))
      toggle((await uploadMedia(file)).url);
  } catch (err) {
    toast.error(apiError(err, "Gagal mengunggah gambar"));
  } finally {
    isUploading.value = false;
    input.value = "";
  }
}

async function handleDelete(item: SiteMedia) {
  const confirmed = await confirm({
    title: "Hapus Gambar",
    message: `Hapus "${item.name}" dari Media?`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;
  try {
    await deleteMedia(item.id);
    selected.value = selected.value.filter((url) => url !== item.url);
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus gambar"));
  }
}
</script>

<template>
  <ChildModalWrapper
    :visible="isPickerOpen"
    :header-title="isPickMultiple ? 'Pilih Foto' : 'Pilih Gambar'"
    width-class="w-full max-w-4xl mx-4"
    @hide="finishPick()">
    <div class="flex items-center justify-between gap-4 mb-5">
      <p class="text-sm text-[#6B5D45]">JPG, PNG, WebP, atau GIF, maks. 10 MB.</p>
      <label
        class="flex items-center gap-2 px-4 py-2 rounded-lg bg-[#7A1F2B] text-white text-sm font-medium cursor-pointer hover:bg-[#5F1621] focus-within:ring-2 focus-within:ring-[#C9A24B]">
        <Loader2 v-if="isUploading" :size="16" class="animate-spin" />
        <Upload v-else :size="16" />
        {{ isUploading ? "Mengunggah..." : "Unggah" }}
        <input
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          multiple
          class="sr-only"
          :disabled="isUploading"
          @change="handleFiles" />
      </label>
    </div>

    <p
      v-if="isLoading || media.length === 0"
      class="py-16 text-center text-sm text-[#8A7A5C]">
      {{
        isLoading ? "Memuat..." : "Belum ada gambar. Unggah gambar pertama Anda."
      }}
    </p>
    <ul v-else class="grid grid-cols-3 sm:grid-cols-5 gap-3">
      <li v-for="item in media" :key="item.id" class="relative group">
        <button
          type="button"
          :title="item.name"
          :aria-label="item.name"
          :aria-pressed="selected.includes(item.url)"
          class="block w-full aspect-square overflow-hidden rounded-lg border-2"
          :class="
            selected.includes(item.url)
              ? 'border-[#7A1F2B]'
              : 'border-[#E5D9BF] hover:border-[#C9A24B]'
          "
          @click="toggle(item.url)">
          <img
            :src="mediaUrl(item.url)"
            alt=""
            loading="lazy"
            class="w-full h-full object-cover" />
        </button>
        <span
          v-if="selected.includes(item.url)"
          class="absolute top-2 left-2 p-1 rounded-full bg-[#7A1F2B] text-white pointer-events-none">
          <Check :size="14" />
        </span>
        <button
          type="button"
          :aria-label="`Hapus ${item.name}`"
          class="absolute top-2 right-2 p-1.5 rounded-lg bg-white/90 text-[#B23A32] opacity-0 group-hover:opacity-100 focus:opacity-100"
          @click="handleDelete(item)">
          <Trash2 :size="14" />
        </button>
      </li>
    </ul>

    <div class="sticky -bottom-5 flex justify-end pt-4 pb-1 mt-4 bg-white">
      <button
        type="button"
        :disabled="selected.length === 0"
        class="px-5 py-2.5 rounded-lg bg-[#7A1F2B] text-white text-sm font-medium hover:bg-[#5F1621] disabled:opacity-50"
        @click="finishPick(selected)">
        {{
          isPickMultiple && selected.length
            ? `Pakai ${selected.length} foto`
            : "Pakai gambar"
        }}
      </button>
    </div>
  </ChildModalWrapper>
</template>
