<script setup lang="ts">
import { useRouter } from "vue-router";
import { FileText, Pencil, Trash2 } from "lucide-vue-next";
import DataTablesComponent, {
  type Column,
} from "../../../components/tables/data-tables-component.vue";
import OverlayMenu from "../../../components/button/overlay-menu.vue";
import {
  accountLabel,
  periodLabel,
  useWithdrawals,
  type OwnerWithdrawal,
} from "../../../composables/useWithdrawals";
import { useConfirm } from "../../../composables/etc/useConfirm";
import { useToast } from "../../../composables/etc/useToast";
import { apiError, formatDate, formatRupiah } from "../../../utils/format";

defineProps<{ items: OwnerWithdrawal[]; isLoading: boolean }>();
const emit = defineEmits<{ edit: [item: OwnerWithdrawal] }>();

const router = useRouter();
const { removeWithdrawal } = useWithdrawals();
const { confirm } = useConfirm();
const toast = useToast();

const columns: Column[] = [
  { key: "aksi", label: "Aksi", align: "center" },
  { key: "document_no", label: "No. Dokumen" },
  { key: "date", label: "Tanggal" },
  { key: "period", label: "Laba Bulan" },
  { key: "account", label: "Rekening Owner" },
  { key: "proof", label: "Bukti", align: "center" },
  { key: "amount", label: "Jumlah", align: "right" },
];

const documentPath = (item: OwnerWithdrawal) =>
  `/cashflow/withdrawals/${item.id}/document`;

function buildMenuItems(item: OwnerWithdrawal) {
  return [
    {
      label: "Dokumen",
      icon: FileText,
      command: () => router.push(documentPath(item)),
    },
    { label: "Edit", icon: Pencil, command: () => emit("edit", item) },
    {
      label: "Hapus",
      icon: Trash2,
      danger: true,
      command: () => handleDelete(item),
    },
  ];
}

async function handleDelete(item: OwnerWithdrawal) {
  const confirmed = await confirm({
    title: "Hapus Penarikan Laba",
    message: `${item.document_no} sebesar ${formatRupiah(
      item.amount
    )} akan dihapus dan saldo kas bertambah lagi.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;
  try {
    await removeWithdrawal(item.id);
    toast.success("Penarikan laba dihapus");
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus penarikan"));
  }
}
</script>

<template>
  <DataTablesComponent
    :columns="columns"
    :items="items"
    :is-loading="isLoading"
    empty-message="Belum ada penarikan laba."
    row-key="id">
    <template #aksi="{ item }">
      <OverlayMenu :items="buildMenuItems(item)" />
    </template>
    <template #document_no="{ item }">
      <RouterLink
        :to="documentPath(item)"
        class="font-medium text-[#7A1F2B] hover:underline">
        {{ item.document_no }}
      </RouterLink>
    </template>
    <template #date="{ item }">{{ formatDate(item.date) }}</template>
    <template #period="{ item }">{{ periodLabel(item.period) }}</template>
    <template #account="{ item }">
      {{ accountLabel(item.to_bank, item.to_number, item.to_holder) }}
    </template>
    <template #proof="{ item }">
      <span
        class="px-2.5 py-1 rounded-full text-xs font-medium whitespace-nowrap"
        :class="
          item.proof_urls.length
            ? 'bg-[#4C8C5B]/15 text-[#4C8C5B]'
            : 'bg-[#C9A24B]/15 text-[#8A6D1F]'
        ">
        {{
          item.proof_urls.length
            ? `${item.proof_urls.length} lampiran`
            : "Belum ada"
        }}
      </span>
    </template>
    <template #amount="{ item }">
      <span class="font-medium whitespace-nowrap">
        {{ formatRupiah(item.amount) }}
      </span>
    </template>
  </DataTablesComponent>
</template>
