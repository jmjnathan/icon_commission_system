<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { Eye, Pencil, Plus, Printer } from "lucide-vue-next";
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import DataTablesComponent, {
  type Column,
} from "../../../components/tables/data-tables-component.vue";
import OverlayMenu from "../../../components/button/overlay-menu.vue";
import PaginationComponent from "../../../components/pagination/pagination-component.vue";
import CommissionDetailModal from "../../dashboard/modals/commission-detail-modal.vue";
import PaymentModal from "./payment-modal.vue";
import {
  useCommission,
  type Commission,
} from "../../../composables/commission/useCommission";
import { formatDate, formatRupiah, toDateInput } from "../../../utils/format";
import { remainingAmount } from "../../../utils/payment";

const { commissions, isLoading, errorMessage, fetchAll } = useCommission();
const router = useRouter();

onMounted(fetchAll);

const statuses = [
  { value: "pending", label: "Pending", badge: "bg-[#C9A24B]/15 text-[#8A6D1F]" },
  { value: "in_progress", label: "In Progress", badge: "bg-[#3B6FA8]/15 text-[#3B6FA8]" },
  { value: "completed", label: "Completed", badge: "bg-[#4C8C5B]/15 text-[#4C8C5B]" },
  { value: "delivered", label: "Delivered", badge: "bg-[#8A7A5C]/15 text-[#8A7A5C]" },
  { value: "cancelled", label: "Dibatalkan", badge: "bg-[#B23A32]/15 text-[#B23A32]" },
];

const search = ref("");
const status = ref("all");
const payment = ref("all");

const searched = computed(() => {
  const keyword = search.value.trim().toLowerCase();
  return commissions.value.filter((c) => {
    const subjects = (c.items || []).map((i) => i.saint?.name).join(" ");
    const isUnpaid = c.status !== "cancelled" && remainingAmount(c) > 0;
    return (
      `#${c.id} ${c.client?.name} ${subjects}`.toLowerCase().includes(keyword) &&
      (payment.value === "all" ||
        (payment.value === "unpaid" ? isUnpaid : c.payment_status === "paid"))
    );
  });
});

const tabs = computed(() => [
  { value: "all", label: "Semua", count: searched.value.length },
  ...statuses.map(({ value, label }) => ({
    value,
    label,
    count: searched.value.filter((c) => c.status === value).length,
  })),
]);

// Terbaru di atas.
const filtered = computed(() =>
  searched.value
    .filter((c) => status.value === "all" || c.status === status.value)
    .sort((a, b) => b.id - a.id)
);

const currentPage = ref(1);
const perPage = ref(50);
watch([search, status, payment, perPage], () => {
  currentPage.value = 1;
});
const paginated = computed(() => {
  const start = (currentPage.value - 1) * perPage.value;
  return filtered.value.slice(start, start + perPage.value);
});

const columns: Column[] = [
  { key: "aksi", label: "Aksi", align: "center" },
  { key: "client", label: "Pesanan" },
  { key: "subject", label: "Ikon" },
  { key: "order_date", label: "Tgl Pesan" },
  { key: "deadline", label: "Deadline" },
  { key: "total_price", label: "Total", align: "right" },
  { key: "remaining", label: "Sisa Tagihan", align: "right" },
  { key: "status", label: "Status", align: "center" },
];

function subject(c: Commission) {
  const names = (c.items || []).map((i) => i.saint?.name).filter(Boolean);
  if (names.length === 0) return "-";
  return names.length === 1
    ? names[0]
    : `${names[0]} +${names.length - 1} lainnya`;
}

function isLate(c: Commission) {
  return (
    ["pending", "in_progress"].includes(c.status) &&
    toDateInput(new Date(c.deadline)) < toDateInput()
  );
}

function statusOf(value: string) {
  return statuses.find((s) => s.value === value);
}

// Diambil dari daftar supaya isi modal ikut berubah setelah disimpan.
const selectedId = ref<number | null>(null);
const selected = computed(
  () => commissions.value.find((c) => c.id === selectedId.value) ?? null
);
const showDetail = ref(false);
const showPayment = ref(false);

function openDetail(c: Commission) {
  selectedId.value = c.id;
  showDetail.value = true;
}

function openPayment() {
  showDetail.value = false;
  showPayment.value = true;
}

function menuItems(c: Commission) {
  return [
    { label: "Lihat Detail", icon: Eye, command: () => openDetail(c) },
    {
      label: "Edit",
      icon: Pencil,
      access: c.status !== "cancelled",
      command: () => router.push(`/transaction/commissions/${c.id}/edit`),
    },
    {
      label: "Invoice",
      icon: Printer,
      command: () =>
        window.open(
          router.resolve(`/transaction/commissions/${c.id}/invoice`).href,
          "_blank",
          "noopener"
        ),
    },
  ];
}
</script>

<template>
  <AppLayout>
    <div class="flex flex-wrap items-start justify-between gap-4 mb-6">
      <div>
        <h1 class="text-2xl font-semibold text-[#3A2E1F] mb-1">Pemesanan</h1>
        <p class="text-sm text-[#8A7A5C]">Semua pesanan dari awal sampai selesai.</p>
      </div>
      <RouterLink
        to="/transaction/commissions/create"
        class="flex items-center gap-2 px-4 py-2.5 text-sm font-medium text-white bg-[#7A1F2B] rounded-lg hover:bg-[#5F1621] transition">
        <Plus :size="16" />
        Buat Pesanan
      </RouterLink>
    </div>

    <div class="flex flex-wrap gap-2 mb-4 text-sm">
      <button
        v-for="tab in tabs"
        :key="tab.value"
        type="button"
        @click="status = tab.value"
        :aria-pressed="status === tab.value"
        class="px-3 py-1.5 rounded-full border transition"
        :class="
          status === tab.value
            ? 'bg-[#7A1F2B] border-[#7A1F2B] text-white'
            : 'bg-white border-[#E5D9BF] text-[#6B5D45] hover:bg-[#E5D9BF]/40'
        ">
        {{ tab.label }} ({{ tab.count }})
      </button>
    </div>

    <div class="flex flex-wrap items-center gap-3 mb-4">
      <input
        v-model="search"
        type="text"
        aria-label="Cari pesanan"
        placeholder="Cari nomor, client, atau ikon"
        class="w-72 px-3 py-2 bg-white border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
      <select
        v-model="payment"
        aria-label="Pembayaran"
        class="px-3 py-2 bg-white border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
        <option value="all">Semua pembayaran</option>
        <option value="unpaid">Belum lunas</option>
        <option value="paid">Lunas</option>
      </select>
      <PaginationComponent
        class="ml-auto"
        v-model:current-page="currentPage"
        v-model:per-page="perPage"
        :total-items="filtered.length" />
    </div>

    <p v-if="errorMessage" class="mb-4 text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>

    <DataTablesComponent
      :columns="columns"
      :items="paginated"
      :is-loading="isLoading"
      empty-message="Tidak ada pesanan yang cocok."
      row-key="id">
      <template #aksi="{ item }">
        <OverlayMenu :items="menuItems(item)" />
      </template>
      <template #client="{ item }">
        <button type="button" @click="openDetail(item)" class="text-left">
          <span class="font-medium text-[#3A2E1F] hover:underline">
            {{ item.client?.name }}
          </span>
          <span class="block text-xs text-[#8A7A5C]">#{{ item.id }}</span>
        </button>
      </template>
      <template #subject="{ item }">{{ subject(item) }}</template>
      <template #order_date="{ item }">
        {{ formatDate(item.order_date) }}
      </template>
      <template #deadline="{ item }">
        <span :class="{ 'font-semibold text-[#B23A32]': isLate(item) }">
          {{ formatDate(item.deadline) }}
          <span v-if="isLate(item)" class="block text-xs">Terlambat</span>
        </span>
      </template>
      <template #total_price="{ item }">
        <span class="whitespace-nowrap">{{ formatRupiah(item.total_price) }}</span>
      </template>
      <template #remaining="{ item }">
        <span v-if="item.status === 'cancelled'">-</span>
        <span
          v-else
          class="whitespace-nowrap"
          :class="remainingAmount(item) > 0 ? 'text-[#B23A32]' : 'text-[#4C8C5B]'">
          {{
            remainingAmount(item) > 0
              ? formatRupiah(remainingAmount(item))
              : "Lunas"
          }}
        </span>
      </template>
      <template #status="{ item }">
        <span
          class="px-3 py-1 rounded-full text-xs font-semibold whitespace-nowrap"
          :class="statusOf(item.status)?.badge">
          {{ statusOf(item.status)?.label ?? item.status }}
        </span>
      </template>
    </DataTablesComponent>

    <CommissionDetailModal
      :visible="showDetail"
      :commission="selected"
      @hide="showDetail = false"
      @add-payment="openPayment" />
    <PaymentModal
      :visible="showPayment"
      :commission-id="selectedId"
      :remaining-amount="selected ? remainingAmount(selected) : 0"
      @hide="showPayment = false" />
  </AppLayout>
</template>
