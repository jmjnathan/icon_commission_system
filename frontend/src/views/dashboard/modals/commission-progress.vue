<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ImagePlus, Loader2, X } from "lucide-vue-next";
import {
  progressStages,
  stageLabel,
  useProgress,
  type CommissionProgress,
} from "../../../composables/commission/useProgress";
import { useUpload } from "../../../composables/useUpload";
import { useToast } from "../../../composables/etc/useToast";
import { useConfirm } from "../../../composables/etc/useConfirm";
import { apiError, formatDate } from "../../../utils/format";

const props = defineProps<{
  commissionId: number;
  status: string;
  // Diisi di halaman pelukis: hanya foto unggahannya sendiri yang bisa dihapus.
  ownOnly?: string | null;
  // Diisi dari kartu papan kerja: hanya foto ikon dan tahap itu.
  itemId?: number;
  onlyStage?: string;
  readOnly?: boolean;
}>();

const { photos: allPhotos, fetchProgress, add, remove } = useProgress();
const { uploadFile } = useUpload();
const { confirm } = useConfirm();
const toast = useToast();

const photos = computed(() =>
  props.itemId === undefined
    ? allPhotos.value
    : allPhotos.value.filter(
        (photo) =>
          photo.commission_item_id === props.itemId &&
          photo.stage === props.onlyStage
      )
);

const stage = ref(props.onlyStage ?? progressStages[0].value);
const note = ref("");
const isSaving = ref(false);

async function refresh() {
  try {
    await fetchProgress(props.commissionId);
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat foto progres"));
  }
}

watch(
  () => props.commissionId,
  async () => {
    stage.value = props.onlyStage ?? progressStages[0].value;
    note.value = "";
    await refresh();
    // Lanjutkan dari tahap terakhir yang tercatat.
    const last = photos.value[photos.value.length - 1];
    if (last && !props.onlyStage) {
      const known = progressStages.some((s) => s.value === last.stage);
      stage.value = known ? last.stage : progressStages[0].value;
    }
  },
  { immediate: true }
);

async function handleFiles(event: Event) {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files ?? []);
  const id = props.commissionId;
  isSaving.value = true;
  try {
    for (const file of files) {
      const fileUrl = await uploadFile(file);
      await add(id, {
        stage: stage.value,
        file_url: fileUrl,
        note: note.value.trim(),
        item_id: props.itemId,
      });
    }
    note.value = "";
    toast.success("Foto progres disimpan");
  } catch (err) {
    toast.error(apiError(err, "Gagal menyimpan foto progres"));
  } finally {
    input.value = "";
    isSaving.value = false;
    // Sebagian foto bisa sudah tersimpan walau ada yang gagal.
    await refresh();
  }
}

async function handleRemove(photo: CommissionProgress) {
  const confirmed = await confirm({
    title: "Hapus Foto",
    message: `Hapus foto tahap "${stageLabel(photo.stage)}" ini?`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;

  try {
    await remove(props.commissionId, photo.id, !!props.ownOnly);
    await refresh();
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus foto"));
  }
}
</script>

<template>
  <div class="pt-4 border-t border-[#E5D9BF]">
    <p
      class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
      Foto Progres
    </p>

    <p v-if="photos.length === 0" class="text-sm text-[#8A7A5C]">
      Belum ada foto progres.
    </p>
    <div v-else class="flex flex-wrap gap-3">
      <figure v-for="photo in photos" :key="photo.id" class="relative w-28">
        <a :href="photo.file_url" target="_blank" rel="noopener">
          <img
            :src="photo.file_url"
            :alt="`Progres ${stageLabel(photo.stage)}`"
            class="w-28 h-28 rounded-lg object-cover border border-[#E5D9BF]" />
        </a>
        <button
          v-if="
            !readOnly &&
            status !== 'cancelled' &&
            (!ownOnly || photo.created_username === ownOnly)
          "
          type="button"
          @click="handleRemove(photo)"
          aria-label="Hapus foto progres"
          class="absolute top-1 right-1 w-5 h-5 flex items-center justify-center rounded-full bg-black/60 text-white hover:bg-black/80">
          <X :size="12" />
        </button>
        <figcaption class="mt-1 text-xs text-[#6B5D45]">
          <span class="font-medium text-[#3A2E1F]">
            {{ stageLabel(photo.stage) }}
          </span>
          · {{ formatDate(photo.created_at) }}
          <span v-if="photo.note" class="block break-words">
            {{ photo.note }}
          </span>
        </figcaption>
      </figure>
    </div>

    <p v-if="!readOnly && status === 'pending'" class="mt-1 text-xs text-[#8A7A5C]">
      Foto bisa diunggah setelah pesanan berstatus In Progress.
    </p>
    <div
      v-if="!readOnly && status === 'in_progress'"
      class="flex flex-wrap items-center gap-2 mt-3">
      <select
        v-if="!onlyStage"
        v-model="stage"
        aria-label="Tahap"
        class="px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
        <option v-for="s in progressStages" :key="s.value" :value="s.value">
          {{ s.label }}
        </option>
      </select>
      <input
        v-model="note"
        type="text"
        maxlength="500"
        placeholder="Catatan (terlihat oleh client)"
        class="flex-1 min-w-40 px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
      <label
        class="flex items-center gap-2 px-3 py-2 text-sm font-medium text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 cursor-pointer transition"
        :class="{ 'opacity-50 pointer-events-none': isSaving }">
        <Loader2 v-if="isSaving" :size="16" class="animate-spin" />
        <ImagePlus v-else :size="16" />
        {{ isSaving ? "Mengunggah..." : "Tambah Foto" }}
        <input
          type="file"
          accept="image/*"
          multiple
          class="hidden"
          :disabled="isSaving"
          @change="handleFiles" />
      </label>
    </div>
  </div>
</template>
