<script setup lang="ts">
import SidebarAppLayout from "../../../components/layout/sidebar-app-layout.vue";
import { ref, computed, onMounted } from "vue";
import {
  useClientApi,
  type ClientApi,
} from "../../../composables/commission/client_api.ts";
import { useToast } from "../../../composables/etc/useToast.ts";
import { useConfirm } from "../../../composables/etc/useConfirm.ts";
import { History, Pencil, Trash2, Plus } from "lucide-vue-next";
import ClientFormModal from "./client-form-modal.vue";
import DataTablesComponent from "../../../components/tables/data-tables-component.vue";
import PaginationComponent from "../../../components/pagination/pagination-component.vue";
import ClientHistoryModal from "./client-history-modal.vue";
import { useCommission } from "../../../composables/commission/useCommission";
import OverlayMenu from "../../../components/button/overlay-menu.vue";

interface Column {
  key: string;
  label: string;
  align?: "left" | "center" | "right";
}
const { items, isLoading, fetchAll, remove } = useClientApi();

onMounted(async () => {
  isLoading.value = true;
  await new Promise((resolve) => setTimeout(resolve, 500));
  fetchAll();
  fetchCommissions();
});

const { fetchAll: fetchCommissions } = useCommission();
const historyClient = ref<ClientApi | null>(null);

const toast = useToast();
const { confirm } = useConfirm();
const search = ref("");
const currentPage = ref(1);
const perPage = ref(50);

const filteredItems = computed(() => {
  return items.value.filter((item) => {
    const matchSearch = item.name
      .toLowerCase()
      .includes(search.value.toLowerCase());
    return matchSearch;
  });
});

const paginatedItems = computed(() => {
  const start = (currentPage.value - 1) * perPage.value;
  return filteredItems.value.slice(start, start + perPage.value);
});

const columns: Column[] = [
  { key: "aksi", label: "Aksi", align: "center" },
  { key: "name", label: "Nama" },
  { key: "email", label: "Email" },
  { key: "phone", label: "Telepon" },
  { key: "address", label: "Alamat" },
  { key: "total_orders", label: "Total Pesanan", align: "center" },
  { key: "notes", label: "Catatan" },
];

// ===== Form modal =====
const showModal = ref(false);
const editingClient = ref<ClientApi | null>(null); // null = tambah baru

function openModal(item: ClientApi | null) {
  editingClient.value = item;
  showModal.value = true;
}

async function handleDelete(item: ClientApi) {
  const confirmed = await confirm({
    title: "Hapus Klien",
    message: `Yakin ingin menghapus klien "${item.name}"? Tindakan ini tidak dapat dibatalkan.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });

  if (!confirmed) return;

  try {
    await remove(item.id);
    toast.success("Klien berhasil dihapus");
  } catch (err: any) {
    toast.error(err.response?.data?.error || "Gagal menghapus data");
  }
}

function buildMenuItems(item: ClientApi) {
  return [
    {
      label: "Riwayat Pesanan",
      icon: History,
      command: () => {
        historyClient.value = item;
      },
    },
    {
      label: "Edit",
      icon: Pencil,
      command: () => openModal(item),
    },
    {
      label: "Hapus",
      icon: Trash2,
      danger: true,
      command: () => handleDelete(item),
    },
  ];
}
</script>

<template>
  <SidebarAppLayout>
    <div class="bg-white border border-[#E5D9BF] rounded-xl p-6 mb-6">
      <div class="flex items-center justify-between mb-6">
        <h1
          class="text-xl font-semibold text-[#3A2E1F] flex items-center gap-2">
          Klien
        </h1>
        <button
          @click="openModal(null)"
          class="flex items-center gap-2 px-4 py-2 bg-[#7A1F2B] text-white text-sm font-medium rounded-lg hover:bg-[#5F1621] transition">
          <Plus :size="16" />
          Tambah
        </button>
      </div>

      <div class="grid grid-cols-12 gap-6 mb-6">
        <div class="col-span-6">
          <label class="block text-xs font-medium text-[#6B5D45] mb-1.5">
            Search
          </label>
          <input
            v-model="search"
            type="text"
            placeholder="Ketik untuk mencari..."
            class="w-full px-4 py-2.5 bg-white border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] placeholder-[#B0A588] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40 focus:border-[#C9A24B] transition" />
        </div>

        <div class="col-span-6"></div>
      </div>
      <div class="flex justify-end mb-2">
        <PaginationComponent
          v-model:current-page="currentPage"
          v-model:per-page="perPage"
          :total-items="filteredItems.length" />
      </div>

      <DataTablesComponent
        :columns="columns"
        :items="paginatedItems"
        :is-loading="isLoading"
        empty-message="Tidak ditemukan data."
        row-key="id">
        <template #aksi="{ item }">
          <OverlayMenu :items="buildMenuItems(item)" />
        </template>
      </DataTablesComponent>

      <PaginationComponent
        v-model:current-page="currentPage"
        v-model:per-page="perPage"
        :total-items="filteredItems.length" />
    </div>

    <ClientHistoryModal
      :client="historyClient"
      @hide="historyClient = null" />

    <ClientFormModal
      :visible="showModal"
      :client="editingClient"
      @hide="showModal = false" />
  </SidebarAppLayout>
</template>
