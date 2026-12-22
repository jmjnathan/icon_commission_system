<script setup lang="ts">
import { ref, watch } from "vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import type { PurchaseOrderPayment } from "../../../composables/purchasing/purchase-order/usePurchaseOrder";
import { formatRupiah, toDateInput } from "../../../utils/format";

// mode "submit" boleh tanpa pembayaran, mode "pay" selalu dengan pembayaran.
const props = defineProps<{
  visible: boolean;
  mode: "submit" | "pay";
  total: number;
  isSubmitting: boolean;
}>();

const emit = defineEmits<{
  hide: [];
  confirm: [payment: PurchaseOrderPayment | null];
}>();

const recordPayment = ref(true);
const paymentDate = ref("");
const paymentMethod = ref("Transfer");

watch(
  () => props.visible,
  (visible) => {
    if (!visible) return;
    recordPayment.value = props.total > 0;
    paymentDate.value = toDateInput();
    paymentMethod.value = "Transfer";
  }
);

function handleConfirm() {
  emit(
    "confirm",
    recordPayment.value
      ? {
          payment_date: paymentDate.value,
          payment_method: paymentMethod.value,
        }
      : null
  );
}
</script>

<template>
  <ChildModalWrapper
    :visible="visible"
    :header-title="mode === 'submit' ? 'Submit Pemesanan' : 'Catat Pembayaran'"
    width-class="w-full max-w-md"
    @hide="emit('hide')">
    <form @submit.prevent="handleConfirm" class="space-y-4">
      <p v-if="mode === 'submit'" class="text-sm text-[#6B5D45]">
        Setelah di-submit, isi pemesanan tidak bisa diedit lagi.
      </p>

      <div
        class="bg-[#F5EFE3] rounded-lg px-4 py-2.5 flex justify-between text-sm">
        <span class="text-[#8A7A5C]">Total</span>
        <span class="font-semibold text-[#3A2E1F]">{{
          formatRupiah(total)
        }}</span>
      </div>

      <label
        v-if="mode === 'submit' && total > 0"
        class="flex items-center gap-2 text-sm text-[#3A2E1F] cursor-pointer">
        <input
          v-model="recordPayment"
          type="checkbox"
          class="accent-[#C9A24B]" />
        Sudah dibayar, catat ke Arus Kas Keluar
      </label>

      <div v-if="recordPayment" class="grid grid-cols-2 gap-4">
        <label class="block text-xs font-medium text-[#6B5D45]">
          Tanggal Bayar
          <input
            v-model="paymentDate"
            type="date"
            required
            class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
        </label>
        <label class="block text-xs font-medium text-[#6B5D45]">
          Metode
          <select
            v-model="paymentMethod"
            class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
            <option>Transfer</option>
            <option>Cash</option>
            <option>QRIS</option>
          </select>
        </label>
      </div>

      <button
        type="submit"
        :disabled="isSubmitting"
        class="w-full py-2.5 bg-[#7A1F2B] text-white rounded-lg font-medium hover:bg-[#5F1621] transition disabled:opacity-50">
        {{
          isSubmitting ? "Menyimpan..." : mode === "submit" ? "Submit" : "Simpan"
        }}
      </button>
    </form>
  </ChildModalWrapper>
</template>
