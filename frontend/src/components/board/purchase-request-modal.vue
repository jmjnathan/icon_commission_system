<script setup lang="ts">
import { computed, ref, watch } from "vue";
import ChildModalWrapper from "../modal/child-modal-wrapper.vue";
import SearchableSelect from "../input-text/serchable-select.vue";
import type { PainterStock } from "../../composables/commission/useWorkBoard";
import {
  purchaseUnit,
  usePurchaseRequest,
} from "../../composables/purchasing/usePurchaseRequest";
import { useToast } from "../../composables/etc/useToast";
import { apiError, formatQuantity } from "../../utils/format";

const props = defineProps<{
  visible: boolean;
  stocks: PainterStock[];
  productId?: number | null;
}>();
const emit = defineEmits<{ hide: []; saved: [] }>();

const { create } = usePurchaseRequest();
const toast = useToast();

const chosenId = ref<number | null>(null);
const isOther = ref(false);
const itemName = ref("");
const quantity = ref<number | "">("");
const note = ref("");
const errorMessage = ref("");
const isSubmitting = ref(false);

watch(
  () => props.visible,
  (visible) => {
    if (!visible) return;
    chosenId.value = props.productId ?? null;
    isOther.value = false;
    itemName.value = "";
    quantity.value = "";
    note.value = "";
    errorMessage.value = "";
  }
);

const options = computed(() =>
  props.stocks
    .filter((s) => s.is_active)
    .map((s) => ({ label: s.name, value: s.product_id }))
);
const chosen = computed(() =>
  isOther.value
    ? undefined
    : props.stocks.find((s) => s.product_id === chosenId.value)
);
const unit = computed(() =>
  chosen.value
    ? purchaseUnit(
        chosen.value.purchase_unit,
        chosen.value.pack_size,
        chosen.value.unit
      )
    : ""
);

async function submit() {
  if (!isOther.value && !chosenId.value) {
    errorMessage.value = "Pilih barangnya dulu";
    return;
  }
  if (!quantity.value) return;
  isSubmitting.value = true;
  errorMessage.value = "";
  try {
    await create({
      product_id: isOther.value ? null : chosenId.value,
      item_name: isOther.value ? itemName.value : "",
      quantity: quantity.value,
      note: note.value,
    });
    toast.success("Permintaan terkirim ke admin");
    emit("saved");
    emit("hide");
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal mengirim permintaan");
  } finally {
    isSubmitting.value = false;
  }
}

const fieldClass =
  "mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
</script>

<template>
  <ChildModalWrapper
    :visible="visible"
    header-title="Ajukan Pembelian Barang"
    width-class="w-full max-w-md mx-4"
    @hide="emit('hide')">
    <form
      @submit.prevent="submit"
      class="space-y-4 text-xs font-medium text-[#6B5D45]">
      <div v-if="!isOther">
        <SearchableSelect
          v-model="chosenId"
          label="Barang"
          placeholder="Pilih barang"
          :options="options" />
        <p v-if="chosen" class="mt-1.5 font-normal">
          Sisa di gudang {{ formatQuantity(chosen.stock) }} {{ chosen.unit }}
        </p>
      </div>
      <label v-else class="block">
        Nama barang
        <input
          v-model="itemName"
          type="text"
          maxlength="100"
          required
          placeholder="Misalnya: Cat akrilik merah 100 ml"
          :class="fieldClass" />
      </label>
      <label class="flex items-center gap-2 text-sm font-normal">
        <input v-model="isOther" type="checkbox" class="accent-[#7A1F2B]" />
        Barangnya tidak ada di daftar
      </label>
      <label class="block">
        Jumlah<template v-if="unit"> dalam {{ unit }}</template>
        <input
          v-model.number="quantity"
          type="number"
          min="0"
          step="any"
          required
          :class="fieldClass" />
      </label>
      <label class="block">
        Catatan
        <textarea
          v-model="note"
          rows="2"
          maxlength="300"
          placeholder="Opsional, misalnya merek atau dibutuhkan kapan"
          :class="fieldClass"></textarea>
      </label>
      <p v-if="errorMessage" class="text-sm font-normal text-[#B23A32]">
        {{ errorMessage }}
      </p>
      <button
        type="submit"
        :disabled="isSubmitting"
        class="w-full py-2.5 bg-[#7A1F2B] text-sm text-white rounded-lg hover:bg-[#5F1621] disabled:opacity-50">
        {{ isSubmitting ? "Mengirim..." : "Kirim Permintaan" }}
      </button>
    </form>
  </ChildModalWrapper>
</template>
