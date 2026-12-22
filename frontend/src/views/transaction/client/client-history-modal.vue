<script setup lang="ts">
import { computed, ref } from "vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import CommissionDetailModal from "../../dashboard/modals/commission-detail-modal.vue";
import PaymentModal from "../commission/payment-modal.vue";
import {
  useCommission,
  type Commission,
} from "../../../composables/commission/useCommission";
import { formatDate, formatRupiah } from "../../../utils/format";
import { remainingAmount } from "../../../utils/payment";

const props = defineProps<{
  client: { id: number; name: string } | null;
}>();
const emit = defineEmits<{ hide: [] }>();

const { commissions, isLoading } = useCommission();

const orders = computed(() =>
  commissions.value
    .filter((c) => c.client_id === props.client?.id)
    .sort((a, b) => b.id - a.id)
);
const activeOrders = computed(() =>
  orders.value.filter((c) => c.status !== "cancelled")
);

const summary = computed(() => [
  { label: "Jumlah Pesanan", value: String(activeOrders.value.length) },
  {
    label: "Total Belanja",
    value: formatRupiah(
      activeOrders.value.reduce((sum, c) => sum + c.total_price, 0)
    ),
  },
  {
    label: "Sisa Tagihan",
    value: formatRupiah(
      activeOrders.value.reduce((sum, c) => sum + remainingAmount(c), 0)
    ),
  },
]);

const statusLabel: Record<string, string> = {
  pending: "Menunggu",
  in_progress: "Dikerjakan",
  completed: "Selesai",
  delivered: "Dikirim",
  cancelled: "Dibatalkan",
};

function iconNames(c: Commission) {
  return (
    c.items
      ?.map((item) => item.saint?.name)
      .filter(Boolean)
      .join(", ") || "-"
  );
}

// Diambil dari daftar, supaya ikut berubah setelah pembayaran dicatat.
const selectedId = ref<number | null>(null);
const showPayment = ref(false);
const selected = computed(
  () => commissions.value.find((c) => c.id === selectedId.value) ?? null
);
</script>

<template>
  <ChildModalWrapper
    :visible="client !== null && selectedId === null"
    :header-title="`Riwayat — ${client?.name ?? ''}`"
    width-class="w-full max-w-2xl"
    @hide="emit('hide')">
    <div class="grid grid-cols-3 gap-3 mb-5">
      <div
        v-for="stat in summary"
        :key="stat.label"
        class="bg-[#F5EFE3] rounded-lg px-4 py-3">
        <p class="text-xs text-[#8A7A5C]">{{ stat.label }}</p>
        <p class="font-semibold text-[#3A2E1F]">{{ stat.value }}</p>
      </div>
    </div>

    <p
      v-if="isLoading && orders.length === 0"
      class="text-sm text-[#8A7A5C]">
      Memuat...
    </p>
    <p v-else-if="orders.length === 0" class="text-sm text-[#8A7A5C]">
      Belum ada pesanan.
    </p>
    <div v-else class="divide-y divide-[#E5D9BF]">
      <button
        v-for="order in orders"
        :key="order.id"
        type="button"
        @click="selectedId = order.id"
        class="w-full flex items-center justify-between gap-4 px-2 py-3 text-left text-sm rounded-lg hover:bg-[#F5EFE3]/60 transition">
        <div class="min-w-0">
          <p class="font-medium text-[#3A2E1F] truncate">
            #{{ order.id }} · {{ iconNames(order) }}
          </p>
          <p class="text-xs text-[#8A7A5C]">
            {{ formatDate(order.order_date) }} ·
            {{ statusLabel[order.status] ?? order.status }}
          </p>
        </div>
        <div class="text-right shrink-0">
          <p class="font-semibold text-[#3A2E1F]">
            {{ formatRupiah(order.total_price) }}
          </p>
          <p
            v-if="order.status !== 'cancelled'"
            class="text-xs"
            :class="
              remainingAmount(order) > 0 ? 'text-[#B23A32]' : 'text-[#4C8C5B]'
            ">
            {{
              remainingAmount(order) > 0
                ? `Sisa ${formatRupiah(remainingAmount(order))}`
                : "Lunas"
            }}
          </p>
        </div>
      </button>
    </div>
  </ChildModalWrapper>

  <CommissionDetailModal
    :visible="selected !== null && !showPayment"
    :commission="selected"
    @hide="selectedId = null"
    @add-payment="showPayment = true" />
  <PaymentModal
    :visible="showPayment"
    :commission-id="selectedId"
    :remaining-amount="selected ? remainingAmount(selected) : 0"
    @hide="showPayment = false" />
</template>
