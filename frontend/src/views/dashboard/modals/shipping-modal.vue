<script setup lang="ts">
import { ref, watch } from "vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import {
  useCommission,
  type Commission,
} from "../../../composables/commission/useCommission";
import { useToast } from "../../../composables/etc/useToast";
import { apiError } from "../../../utils/format";
import { couriers } from "../../../utils/tracking";

// Untuk pesanan yang baru selesai, menyimpan sekaligus menandainya dikirim.
const props = defineProps<{
  visible: boolean;
  commission: Commission | null;
}>();
const emit = defineEmits<{ hide: [] }>();

const { updateShipping, updateStatus } = useCommission();
const toast = useToast();

const courier = ref("");
const trackingNumber = ref("");
const formError = ref("");
const isSubmitting = ref(false);

watch(
  () => props.visible,
  (visible) => {
    if (!visible) return;
    courier.value = props.commission?.courier ?? "";
    trackingNumber.value = props.commission?.tracking_number ?? "";
    formError.value = "";
  }
);

async function handleSubmit() {
  if (!props.commission) return;
  const { id, status } = props.commission;

  isSubmitting.value = true;
  formError.value = "";
  try {
    await updateShipping(id, {
      courier: courier.value,
      tracking_number: trackingNumber.value,
    });
    if (status === "completed") await updateStatus(id, "delivered");
    toast.success(
      status === "completed"
        ? "Pesanan ditandai sudah dikirim"
        : "Data pengiriman disimpan"
    );
    emit("hide");
  } catch (err) {
    formError.value = apiError(err, "Gagal menyimpan pengiriman");
  } finally {
    isSubmitting.value = false;
  }
}
</script>

<template>
  <ChildModalWrapper
    :visible="visible"
    :header-title="
      commission?.status === 'completed' ? 'Kirim Pesanan' : 'Data Pengiriman'
    "
    width-class="w-full max-w-md"
    @hide="emit('hide')">
    <form @submit.prevent="handleSubmit" class="space-y-4">
      <p class="text-sm text-[#6B5D45]">
        Pesanan #{{ commission?.id }} — {{ commission?.client?.name }}. Kosongkan
        kalau diambil sendiri; resi juga bisa diisi menyusul.
      </p>
      <label class="block text-xs font-medium text-[#6B5D45]">
        Kurir
        <input
          v-model="courier"
          type="text"
          list="courier-options"
          maxlength="50"
          placeholder="Pilih atau ketik nama kurir"
          class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
        <datalist id="courier-options">
          <option v-for="c in couriers" :key="c" :value="c" />
        </datalist>
      </label>
      <label class="block text-xs font-medium text-[#6B5D45]">
        Nomor Resi
        <input
          v-model="trackingNumber"
          type="text"
          maxlength="60"
          class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm uppercase focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
      </label>
      <p
        v-if="formError"
        class="text-sm text-[#B23A32] bg-[#B23A32]/10 px-3 py-2 rounded-lg">
        {{ formError }}
      </p>
      <button
        type="submit"
        :disabled="isSubmitting"
        class="w-full py-2.5 bg-[#7A1F2B] text-white rounded-lg font-medium hover:bg-[#5F1621] transition disabled:opacity-50">
        {{
          isSubmitting
            ? "Menyimpan..."
            : commission?.status === "completed"
            ? "Tandai Dikirim"
            : "Simpan"
        }}
      </button>
    </form>
  </ChildModalWrapper>
</template>
