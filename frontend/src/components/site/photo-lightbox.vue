<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { ChevronLeft, ChevronRight, X } from "lucide-vue-next";
import { mediaUrl, type SitePhoto } from "../../composables/site/useSite";

const props = defineProps<{ photos: SitePhoto[] }>();
const index = defineModel<number | null>({ required: true });

const dialog = ref<HTMLDialogElement | null>(null);
const photo = computed(() =>
  index.value === null ? null : props.photos[index.value]
);

// <dialog> mengurus fokus dan tombol Escape.
watch(index, async (value, previous) => {
  if (value !== null && previous === null) {
    await nextTick();
    dialog.value?.showModal();
  }
});

function move(step: number) {
  if (index.value === null) return;
  const count = props.photos.length;
  index.value = (index.value + step + count) % count;
}
</script>

<template>
  <dialog
    ref="dialog"
    class="m-0 w-screen h-dvh max-w-none max-h-none bg-black/90 text-white"
    @close="index = null"
    @keydown.left="move(-1)"
    @keydown.right="move(1)">
    <div
      v-if="photo"
      class="relative h-full flex flex-col items-center justify-center gap-4 p-4 sm:p-12"
      @click.self="dialog?.close()">
      <img
        :src="mediaUrl(photo.url)"
        :alt="photo.caption"
        class="min-h-0 max-w-full object-contain" />
      <p v-if="photo.caption" class="font-fell text-xl text-center">
        {{ photo.caption }}
      </p>
      <button
        type="button"
        aria-label="Close"
        class="absolute top-3 right-3 p-3 rounded-full hover:bg-white/15"
        @click="dialog?.close()">
        <X :size="24" />
      </button>
      <template v-if="photos.length > 1">
        <button
          type="button"
          aria-label="Previous photo"
          class="absolute left-2 top-1/2 -translate-y-1/2 p-3 rounded-full bg-black/40 hover:bg-white/15"
          @click="move(-1)">
          <ChevronLeft :size="28" />
        </button>
        <button
          type="button"
          aria-label="Next photo"
          class="absolute right-2 top-1/2 -translate-y-1/2 p-3 rounded-full bg-black/40 hover:bg-white/15"
          @click="move(1)">
          <ChevronRight :size="28" />
        </button>
      </template>
    </div>
  </dialog>
</template>
