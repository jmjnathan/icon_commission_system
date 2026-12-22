<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import {
  TrendingUp,
  TrendingDown,
  Wallet,
  Calendar,
  Clock,
  Printer,
  FileSpreadsheet,
} from "lucide-vue-next";
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import DataTablesComponent, {
  type Column,
} from "../../../components/tables/data-tables-component.vue";
import { useCashOut } from "../../../composables/useCashout";
import {
  accountLabel,
  useWithdrawals,
} from "../../../composables/useWithdrawals";
import { useCommission } from "../../../composables/commission/useCommission";
import { remainingAmount } from "../../../utils/payment";
import { downloadXlsx } from "../../../utils/xlsx";

const { items: cashOuts, fetchAll: fetchCashOuts } = useCashOut();
const { commissions, fetchAll: fetchCommissions } = useCommission();
const { withdrawals, fetchWithdrawals } = useWithdrawals();

onMounted(() => {
  fetchCashOuts();
  fetchCommissions();
  fetchWithdrawals();
});

// ===== Pemilih Periode =====
const now = new Date();
const selectedMonth = ref(now.getMonth() + 1); // 1-12
const selectedYear = ref(now.getFullYear());

const monthOptions = [
  { value: 1, label: "Januari" },
  { value: 2, label: "Februari" },
  { value: 3, label: "Maret" },
  { value: 4, label: "April" },
  { value: 5, label: "Mei" },
  { value: 6, label: "Juni" },
  { value: 7, label: "Juli" },
  { value: 8, label: "Agustus" },
  { value: 9, label: "September" },
  { value: 10, label: "Oktober" },
  { value: 11, label: "November" },
  { value: 12, label: "Desember" },
];

const yearOptions = computed(() => {
  const years = [];
  for (let y = now.getFullYear(); y >= now.getFullYear() - 3; y--)
    years.push(y);
  return years;
});

function isInPeriod(dateStr: string) {
  const d = new Date(dateStr);
  return (
    d.getMonth() + 1 === selectedMonth.value &&
    d.getFullYear() === selectedYear.value
  );
}

// Pemasukan = uang yang benar-benar diterima, dicatat pada tanggal bayarnya
// (termasuk DP untuk pesanan yang belum selesai).
const incomeInPeriod = computed(() =>
  commissions.value.flatMap((c) =>
    (c.payments || [])
      .filter((p) => isInPeriod(p.paid_at))
      .map((payment) => ({ commission: c, payment }))
  )
);

const expenseInPeriod = computed(() =>
  cashOuts.value.filter((e) => isInPeriod(e.date))
);

const totalIncome = computed(() =>
  incomeInPeriod.value.reduce((sum, i) => sum + i.payment.amount, 0)
);

// Piutang = sisa tagihan pesanan periode ini yang sudah selesai dikerjakan.
const totalOutstanding = computed(() =>
  commissions.value
    .filter(
      (c) =>
        (c.status === "completed" || c.status === "delivered") &&
        isInPeriod(c.order_date)
    )
    .reduce((sum, c) => sum + remainingAmount(c), 0)
);

const totalExpense = computed(() =>
  expenseInPeriod.value.reduce((sum, e) => sum + e.amount, 0)
);

const netProfit = computed(() => totalIncome.value - totalExpense.value);
// Penarikan owner tidak mengurangi laba, hanya sisa laba di kas usaha.
const withdrawnFromPeriod = computed(() => {
  const period = `${selectedYear.value}-${String(selectedMonth.value).padStart(
    2,
    "0"
  )}`;
  return withdrawals.value
    .filter((w) => w.period === period)
    .reduce((sum, w) => sum + w.amount, 0);
});
const remainingProfit = computed(
  () => netProfit.value - withdrawnFromPeriod.value
);
const isProfit = computed(() => netProfit.value >= 0);

// ===== Rincian per Kategori Pengeluaran =====
const expenseByCategory = computed(() => {
  const groups: Record<string, number> = {};
  expenseInPeriod.value.forEach((e) => {
    groups[e.category] = (groups[e.category] || 0) + e.amount;
  });
  return Object.entries(groups)
    .map(([category, total]) => ({ category, total }))
    .sort((a, b) => b.total - a.total);
});

function categoryPercent(total: number) {
  if (totalExpense.value === 0) return 0;
  return Math.round((total / totalExpense.value) * 100);
}

// ===== Tabel Gabungan Transaksi =====
interface Transaction {
  date: string;
  type: "in" | "out";
  description: string;
  category: string;
  amount: number;
  paymentStatus?: string;
}

const allTransactions = computed<Transaction[]>(() => {
  const incomes: Transaction[] = incomeInPeriod.value.map(
    ({ commission, payment }) => ({
      date: payment.paid_at,
      type: "in",
      description: `Komisi #${commission.id} — ${commission.client?.name}`,
      category: "Pemasukan Komisi",
      amount: payment.amount,
      paymentStatus: commission.payment_status,
    })
  );

  const expenses: Transaction[] = expenseInPeriod.value.map((e) => ({
    date: e.date,
    type: "out",
    description: e.description,
    category: e.category,
    amount: e.amount,
  }));

  const transfers: Transaction[] = withdrawals.value
    .filter((w) => isInPeriod(w.date))
    .map((w) => ({
      date: w.date,
      type: "out",
      description: `${w.document_no} ke ${accountLabel(
        w.to_bank,
        w.to_number,
        w.to_holder
      )}`,
      category: "Penarikan Laba",
      amount: w.amount,
    }));

  return [...incomes, ...expenses, ...transfers].sort(
    (a, b) => new Date(a.date).getTime() - new Date(b.date).getTime()
  );
});

const columns: Column[] = [
  { key: "date", label: "Tanggal" },
  { key: "description", label: "Keterangan" },
  { key: "category", label: "Kategori" },
  { key: "payment_status", label: "Status Bayar", align: "center" },
  { key: "amount", label: "Jumlah", align: "right" },
];

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

function formatRupiah(num: number) {
  return num.toLocaleString("id-ID");
}

function handleExportExcel() {
  const month = monthOptions.find((m) => m.value === selectedMonth.value);
  const period = `${month?.label} ${selectedYear.value}`;

  downloadXlsx(
    `Laporan Keuangan ${selectedYear.value}-${String(
      selectedMonth.value
    ).padStart(2, "0")}.xlsx`,
    [
      {
        name: "Ringkasan",
        widths: [32, 18],
        boldRows: [0, 6, 10],
        rows: [
          ["Laporan Keuangan Dominic's Art"],
          [`Periode ${period}`],
          [],
          ["Total pemasukan", totalIncome.value],
          ["Total pengeluaran", totalExpense.value],
          ["Piutang (belum lunas)", totalOutstanding.value],
          ["Laba bersih", netProfit.value],
          ["Sudah ditarik owner", withdrawnFromPeriod.value],
          ["Sisa laba di kas usaha", remainingProfit.value],
          [],
          ["Pengeluaran per kategori"],
          ...expenseByCategory.value.map((c) => [c.category, c.total]),
        ],
      },
      {
        name: "Transaksi",
        widths: [14, 44, 22, 14, 16, 16],
        boldRows: [0],
        rows: [
          [
            "Tanggal",
            "Keterangan",
            "Kategori",
            "Status Bayar",
            "Masuk",
            "Keluar",
          ],
          ...allTransactions.value.map((t) => [
            new Date(t.date),
            t.description,
            t.category,
            paymentStatusLabel(t.paymentStatus),
            t.type === "in" ? t.amount : null,
            t.type === "out" ? t.amount : null,
          ]),
        ],
      },
    ]
  );
}

function handlePrintReport() {
  window.print();
}

function paymentStatusBadge(status?: string) {
  const map: Record<string, string> = {
    unpaid: "bg-[#B23A32]/15 text-[#B23A32]",
    partial: "bg-[#C9A24B]/15 text-[#8A6D1F]",
    paid: "bg-[#4C8C5B]/15 text-[#4C8C5B]",
  };
  return map[status || ""] || "";
}

function paymentStatusLabel(status?: string) {
  const map: Record<string, string> = {
    unpaid: "Belum Bayar",
    partial: "DP",
    paid: "Lunas",
  };
  return status ? map[status] || status : "-";
}
</script>

<template>
  <AppLayout>
    <div class="flex items-center justify-between mb-6 print:hidden">
      <div>
        <h1 class="text-2xl font-semibold text-[#3A2E1F] mb-1">
          Laporan Keuangan
        </h1>
        <p class="text-sm text-[#8A7A5C]">
          Ringkasan kas masuk, kas keluar, dan laba rugi bulanan.
        </p>
      </div>
      <div class="flex gap-3">
        <button
          @click="handleExportExcel"
          class="flex items-center gap-2 px-4 py-2 text-[#7A1F2B] border border-[#7A1F2B]/40 text-sm font-medium rounded-lg hover:bg-[#7A1F2B]/5 transition">
          <FileSpreadsheet :size="16" />
          Export Excel
        </button>
        <button
          @click="handlePrintReport"
          class="flex items-center gap-2 px-4 py-2 bg-[#7A1F2B] text-white text-sm font-medium rounded-lg hover:bg-[#5F1621] transition">
          <Printer :size="16" />
          Cetak Laporan
        </button>
      </div>
    </div>

    <!-- Pemilih Periode -->
    <div
      class="bg-white border border-[#E5D9BF] rounded-xl p-4 mb-6 print:hidden">
      <div class="flex items-center gap-4">
        <Calendar :size="18" class="text-[#8A7A5C]" />
        <select
          v-model="selectedMonth"
          class="px-4 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
          <option v-for="m in monthOptions" :key="m.value" :value="m.value">
            {{ m.label }}
          </option>
        </select>

        <select
          v-model="selectedYear"
          class="px-4 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
          <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
        </select>
      </div>
    </div>

    <!-- Header cetak (cuma keliatan pas print) -->
    <div class="hidden print:block mb-6">
      <h1 class="text-xl font-bold text-[#3A2E1F]">
        Dominic's Art — Laporan Keuangan
      </h1>
      <p class="text-sm text-[#6B5D45]">
        Periode:
        {{ monthOptions.find((m) => m.value === selectedMonth)?.label }}
        {{ selectedYear }}
      </p>
    </div>

    <!-- Ringkasan Laba Rugi -->
    <div class="grid grid-cols-4 gap-4 mb-6">
      <div
        class="bg-white border border-[#E5D9BF] rounded-xl p-4 flex items-center justify-between">
        <div>
          <p class="text-xs font-medium text-[#4C8C5B] tracking-wide">
            TOTAL PEMASUKAN
          </p>
          <p class="text-lg font-semibold text-[#3A2E1F] mt-1">
            Rp {{ formatRupiah(totalIncome) }}
          </p>
          <p class="text-xs text-[#8A7A5C] mt-0.5">
            {{ incomeInPeriod.length }} transaksi
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-full bg-[#4C8C5B]/15 flex items-center justify-center shrink-0">
          <TrendingUp :size="20" class="text-[#4C8C5B]" />
        </div>
      </div>

      <div
        class="bg-white border border-[#E5D9BF] rounded-xl p-4 flex items-center justify-between">
        <div>
          <p class="text-xs font-medium text-[#C9A24B] tracking-wide">
            PIUTANG (BELUM LUNAS)
          </p>
          <p class="text-lg font-semibold text-[#3A2E1F] mt-1">
            Rp {{ formatRupiah(totalOutstanding) }}
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-full bg-[#C9A24B]/15 flex items-center justify-center shrink-0">
          <Clock :size="20" class="text-[#C9A24B]" />
        </div>
      </div>

      <div
        class="bg-white border border-[#E5D9BF] rounded-xl p-4 flex items-center justify-between">
        <div>
          <p class="text-xs font-medium text-[#B23A32] tracking-wide">
            TOTAL PENGELUARAN
          </p>
          <p class="text-lg font-semibold text-[#3A2E1F] mt-1">
            Rp {{ formatRupiah(totalExpense) }}
          </p>
          <p class="text-xs text-[#8A7A5C] mt-0.5">
            {{ expenseInPeriod.length }} transaksi
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-full bg-[#B23A32]/15 flex items-center justify-center shrink-0">
          <TrendingDown :size="20" class="text-[#B23A32]" />
        </div>
      </div>

      <div
        class="border rounded-xl p-4 flex items-center justify-between"
        :class="
          isProfit
            ? 'bg-[#4C8C5B]/5 border-[#4C8C5B]/30'
            : 'bg-[#B23A32]/5 border-[#B23A32]/30'
        ">
        <div>
          <p
            class="text-xs font-medium tracking-wide"
            :class="isProfit ? 'text-[#4C8C5B]' : 'text-[#B23A32]'">
            {{ isProfit ? "LABA BERSIH" : "RUGI BERSIH" }}
          </p>
          <p class="text-lg font-semibold text-[#3A2E1F] mt-1">
            Rp {{ formatRupiah(Math.abs(netProfit)) }}
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-full flex items-center justify-center shrink-0"
          :class="isProfit ? 'bg-[#4C8C5B]/15' : 'bg-[#B23A32]/15'">
          <Wallet
            :size="20"
            :class="isProfit ? 'text-[#4C8C5B]' : 'text-[#B23A32]'" />
        </div>
      </div>
    </div>

    <!-- Penarikan Laba -->
    <div
      class="bg-white border border-[#E5D9BF] rounded-xl p-6 mb-6 flex flex-wrap items-center gap-x-10 gap-y-3 text-sm">
      <div>
        <p class="text-[#8A7A5C]">Sudah ditarik owner dari laba bulan ini</p>
        <p class="mt-0.5 font-semibold text-[#3A2E1F]">
          Rp {{ formatRupiah(withdrawnFromPeriod) }}
        </p>
      </div>
      <div>
        <p class="text-[#8A7A5C]">Sisa laba di kas usaha</p>
        <p
          class="mt-0.5 font-semibold"
          :class="remainingProfit < 0 ? 'text-[#B23A32]' : 'text-[#3A2E1F]'">
          Rp {{ formatRupiah(remainingProfit) }}
        </p>
      </div>
      <RouterLink
        to="/cashflow/cash-out?tab=penarikan"
        class="ml-auto font-medium text-[#7A1F2B] hover:underline print:hidden">
        Lihat penarikan laba
      </RouterLink>
    </div>

    <!-- Rincian per Kategori -->
    <div class="bg-white border border-[#E5D9BF] rounded-xl p-6 mb-6">
      <h2
        class="text-sm font-semibold text-[#3A2E1F] uppercase tracking-wide mb-4">
        Rincian Pengeluaran per Kategori
      </h2>
      <p v-if="expenseByCategory.length === 0" class="text-sm text-[#8A7A5C]">
        Tidak ada pengeluaran pada periode ini.
      </p>
      <div v-else class="space-y-3">
        <div v-for="cat in expenseByCategory" :key="cat.category">
          <div class="flex items-center justify-between text-sm mb-1">
            <span class="text-[#3A2E1F]">{{ cat.category }}</span>
            <span class="text-[#6B5D45]">
              Rp {{ formatRupiah(cat.total) }} ({{
                categoryPercent(cat.total)
              }}%)
            </span>
          </div>
          <div class="w-full h-2 bg-[#E5D9BF] rounded-full overflow-hidden">
            <div
              class="h-full bg-[#B23A32] rounded-full"
              :style="{ width: categoryPercent(cat.total) + '%' }"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Daftar Transaksi -->
    <h2 class="text-lg font-semibold text-[#3A2E1F] mb-3">Rincian Transaksi</h2>
    <DataTablesComponent
      :columns="columns"
      :items="allTransactions"
      empty-message="Tidak ada transaksi pada periode ini.">
      <template #date="{ item }">
        <span class="text-[#6B5D45]">{{ formatDate(item.date) }}</span>
      </template>
      <template #description="{ item }">
        <span class="text-[#3A2E1F]">{{ item.description }}</span>
      </template>
      <template #category="{ item }">
        <span
          class="px-2 py-0.5 rounded-full text-xs font-medium"
          :class="
            item.type === 'in'
              ? 'bg-[#4C8C5B]/15 text-[#4C8C5B]'
              : 'bg-[#B23A32]/15 text-[#B23A32]'
          ">
          {{ item.category }}
        </span>
      </template>
      <template #payment_status="{ item }">
        <span
          v-if="item.type === 'in'"
          class="px-2 py-0.5 rounded-full text-xs font-medium"
          :class="paymentStatusBadge(item.paymentStatus)">
          {{ paymentStatusLabel(item.paymentStatus) }}
        </span>
        <span v-else class="text-xs text-[#B0A588]">—</span>
      </template>
      <template #amount="{ item }">
        <span
          :class="item.type === 'in' ? 'text-[#4C8C5B]' : 'text-[#B23A32]'"
          class="font-medium">
          {{ item.type === "in" ? "+" : "-" }} Rp
          {{ formatRupiah(item.amount) }}
        </span>
      </template>
    </DataTablesComponent>
  </AppLayout>
</template>

<style>
@media print {
  .print\:hidden {
    display: none !important;
  }
}
</style>
