<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { FileSpreadsheet, Plus, Printer, Trash2 } from "lucide-vue-next";
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import DataTablesComponent, {
  type Column,
} from "../../../components/tables/data-tables-component.vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import OverlayMenu from "../../../components/button/overlay-menu.vue";
import PaginationComponent from "../../../components/pagination/pagination-component.vue";
import PaymentModal from "../../transaction/commission/payment-modal.vue";
import {
  useCommission,
  type Commission,
} from "../../../composables/commission/useCommission";
import { useToast } from "../../../composables/etc/useToast";
import { useConfirm } from "../../../composables/etc/useConfirm";
import {
  apiError,
  formatDate,
  formatRupiah,
  toDateInput,
} from "../../../utils/format";
import { paymentTypeLabel, remainingAmount } from "../../../utils/payment";
import { downloadXlsx } from "../../../utils/xlsx";

const { commissions, isLoading, errorMessage, fetchAll, removePayment } =
  useCommission();
const toast = useToast();
const { confirm } = useConfirm();
const router = useRouter();

onMounted(fetchAll);

const search = ref("");
const type = ref("all");
const startDate = ref("");
const endDate = ref("");

// Kas masuk = semua pembayaran yang dicatat di pesanan.
const payments = computed(() =>
  commissions.value
    .flatMap((order) =>
      (order.payments || []).map((payment) => ({
        ...payment,
        order_id: order.id,
        client: order.client?.name ?? "-",
        order_status: order.status,
      }))
    )
    .sort(
      (a, b) =>
        new Date(b.paid_at).getTime() - new Date(a.paid_at).getTime() ||
        b.id - a.id
    )
);
type PaymentRow = (typeof payments.value)[number];

const filtered = computed(() => {
  const keyword = search.value.trim().toLowerCase();
  return payments.value.filter((p) => {
    const date = toDateInput(new Date(p.paid_at));
    return (
      (type.value === "all" || p.payment_type === type.value) &&
      (!startDate.value || date >= startDate.value) &&
      (!endDate.value || date <= endDate.value) &&
      `#${p.order_id} ${p.client}`.toLowerCase().includes(keyword)
    );
  });
});

function sumOf(paymentType?: string) {
  return filtered.value
    .filter((p) => !paymentType || p.payment_type === paymentType)
    .reduce((total, p) => total + p.amount, 0);
}

const unpaidOrders = computed(() =>
  commissions.value.filter(
    (c) => c.status !== "cancelled" && remainingAmount(c) > 0
  )
);

const summary = computed(() => [
  { label: "Total Kas Masuk", value: sumOf(), color: "text-[#4C8C5B]" },
  { label: "DP", value: sumOf("dp"), color: "text-[#3A2E1F]" },
  { label: "Cicilan", value: sumOf("cicilan"), color: "text-[#3A2E1F]" },
  { label: "Pelunasan", value: sumOf("pelunasan"), color: "text-[#3A2E1F]" },
  {
    label: "Belum Dibayar (semua pesanan)",
    value: unpaidOrders.value.reduce((t, c) => t + remainingAmount(c), 0),
    color: "text-[#B23A32]",
  },
]);

const currentPage = ref(1);
const perPage = ref(50);
watch([search, type, startDate, endDate, perPage], () => {
  currentPage.value = 1;
});
const paginated = computed(() => {
  const start = (currentPage.value - 1) * perPage.value;
  return filtered.value.slice(start, start + perPage.value);
});

const columns: Column[] = [
  { key: "aksi", label: "Aksi", align: "center" },
  { key: "paid_at", label: "Tanggal" },
  { key: "client", label: "Pesanan" },
  { key: "payment_type", label: "Jenis" },
  { key: "method", label: "Metode" },
  { key: "notes", label: "Catatan" },
  { key: "amount", label: "Jumlah", align: "right" },
];

function menuItems(payment: PaymentRow) {
  return [
    {
      label: "Kuitansi",
      icon: Printer,
      command: () => {
        const { href } = router.resolve(
          `/transaction/commissions/${payment.order_id}/receipt/${payment.id}`
        );
        window.open(href, "_blank", "noopener");
      },
    },
    {
      label: "Hapus",
      icon: Trash2,
      danger: true,
      command: () => handleDelete(payment),
    },
  ];
}

async function handleDelete(payment: PaymentRow) {
  const confirmed = await confirm({
    title: "Hapus Pembayaran",
    message: `Hapus ${paymentTypeLabel(payment.payment_type)} ${formatRupiah(
      payment.amount
    )} dari pesanan #${payment.order_id} (${
      payment.client
    })? Sisa tagihannya akan bertambah lagi.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;

  try {
    await removePayment(payment.order_id, payment.id);
    toast.success("Pembayaran dihapus");
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus pembayaran"));
  }
}

// ===== Catat pembayaran: pilih pesanan dulu, lalu isi jumlahnya =====
const showPicker = ref(false);
const showPayment = ref(false);
const selectedOrder = ref<Commission | null>(null);

function pickOrder(order: Commission) {
  selectedOrder.value = order;
  showPicker.value = false;
  showPayment.value = true;
}

function handleExport() {
  downloadXlsx(`Kas Masuk ${toDateInput()}.xlsx`, [
    {
      name: "Kas Masuk",
      widths: [14, 12, 28, 14, 14, 32, 16],
      boldRows: [0, filtered.value.length + 1],
      rows: [
        ["Tanggal", "Pesanan", "Client", "Jenis", "Metode", "Catatan", "Jumlah"],
        ...filtered.value.map((p) => [
          new Date(p.paid_at),
          `#${p.order_id}`,
          p.client,
          paymentTypeLabel(p.payment_type),
          p.method,
          p.notes,
          p.amount,
        ]),
        ["Total", null, null, null, null, null, sumOf()],
      ],
    },
  ]);
}

const fieldClass =
  "w-full px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
</script>

<template>
  <AppLayout>
    <div class="flex flex-wrap items-start justify-between gap-4 mb-6">
      <div>
        <h1 class="text-2xl font-semibold text-[#3A2E1F] mb-1">
          Arus Kas Masuk
        </h1>
        <p class="text-sm text-[#8A7A5C]">
          Uang yang diterima dari client: DP, cicilan, dan pelunasan.
        </p>
      </div>
      <div class="flex gap-3 text-sm font-medium">
        <button
          type="button"
          @click="handleExport"
          :disabled="filtered.length === 0"
          class="flex items-center gap-2 px-4 py-2.5 text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 transition disabled:opacity-50">
          <FileSpreadsheet :size="16" />
          Export Excel
        </button>
        <button
          type="button"
          @click="showPicker = true"
          class="flex items-center gap-2 px-4 py-2.5 text-white bg-[#7A1F2B] rounded-lg hover:bg-[#5F1621] transition">
          <Plus :size="16" />
          Catat Pembayaran
        </button>
      </div>
    </div>

    <div class="grid grid-cols-2 lg:grid-cols-5 gap-4 mb-6">
      <div
        v-for="card in summary"
        :key="card.label"
        class="bg-white border border-[#E5D9BF] rounded-xl p-4">
        <p class="text-xs text-[#8A7A5C]">{{ card.label }}</p>
        <p class="mt-1 text-lg font-semibold" :class="card.color">
          {{ formatRupiah(card.value) }}
        </p>
      </div>
    </div>

    <div
      class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4 text-xs font-medium text-[#6B5D45]">
      <label>
        Client / No. Pesanan
        <input
          v-model="search"
          type="text"
          placeholder="Ketik untuk mencari"
          class="mt-1.5"
          :class="fieldClass" />
      </label>
      <label>
        Jenis
        <select v-model="type" class="mt-1.5" :class="fieldClass">
          <option value="all">Semua</option>
          <option value="dp">DP</option>
          <option value="cicilan">Cicilan</option>
          <option value="pelunasan">Pelunasan</option>
        </select>
      </label>
      <label>
        Dari Tanggal
        <input
          v-model="startDate"
          type="date"
          class="mt-1.5"
          :class="fieldClass" />
      </label>
      <label>
        Sampai Tanggal
        <input
          v-model="endDate"
          type="date"
          class="mt-1.5"
          :class="fieldClass" />
      </label>
    </div>

    <p v-if="errorMessage" class="mb-4 text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>

    <div class="flex justify-end mb-4">
      <PaginationComponent
        v-model:current-page="currentPage"
        v-model:per-page="perPage"
        :total-items="filtered.length" />
    </div>

    <DataTablesComponent
      :columns="columns"
      :items="paginated"
      :is-loading="isLoading"
      empty-message="Belum ada pembayaran."
      row-key="id">
      <template #aksi="{ item }">
        <OverlayMenu :items="menuItems(item)" />
      </template>
      <template #paid_at="{ item }">{{ formatDate(item.paid_at) }}</template>
      <template #client="{ item }">
        <span>
          <span class="font-medium text-[#3A2E1F]">{{ item.client }}</span>
          <span class="block text-xs text-[#8A7A5C]">
            #{{ item.order_id }}
            <span v-if="item.order_status === 'cancelled'" class="text-[#B23A32]">
              · pesanan dibatalkan
            </span>
          </span>
        </span>
      </template>
      <template #payment_type="{ item }">
        {{ paymentTypeLabel(item.payment_type) }}
      </template>
      <template #notes="{ item }">{{ item.notes || "-" }}</template>
      <template #amount="{ item }">
        <span class="font-semibold text-[#4C8C5B] whitespace-nowrap">
          + {{ formatRupiah(item.amount) }}
        </span>
      </template>
    </DataTablesComponent>

    <ChildModalWrapper
      :visible="showPicker"
      header-title="Pilih Pesanan"
      width-class="w-full max-w-md"
      @hide="showPicker = false">
      <p v-if="unpaidOrders.length === 0" class="text-sm text-[#8A7A5C]">
        Semua pesanan sudah lunas.
      </p>
      <div v-else class="space-y-2">
        <button
          v-for="order in unpaidOrders"
          :key="order.id"
          type="button"
          @click="pickOrder(order)"
          class="w-full flex items-center justify-between gap-4 px-4 py-3 text-sm text-left border border-[#E5D9BF] rounded-lg hover:bg-[#F5EFE3] transition">
          <span class="font-medium text-[#3A2E1F]">
            #{{ order.id }} {{ order.client?.name }}
          </span>
          <span class="text-[#B23A32] whitespace-nowrap">
            sisa {{ formatRupiah(remainingAmount(order)) }}
          </span>
        </button>
      </div>
    </ChildModalWrapper>

    <PaymentModal
      :visible="showPayment"
      :commission-id="selectedOrder?.id ?? null"
      :remaining-amount="selectedOrder ? remainingAmount(selectedOrder) : 0"
      @hide="showPayment = false" />
  </AppLayout>
</template>
