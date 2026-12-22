<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { AlertTriangle, History, SlidersHorizontal } from "lucide-vue-next";
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import DataTablesComponent, {
  type Column,
} from "../../../components/tables/data-tables-component.vue";
import PaginationComponent from "../../../components/pagination/pagination-component.vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import OverlayMenu from "../../../components/button/overlay-menu.vue";
import {
  useInventory,
  type StockItem,
  type StockMovement,
} from "../../../composables/inventory/useInventory";
import { useToast } from "../../../composables/etc/useToast";
import { apiError, formatDate, formatQuantity } from "../../../utils/format";

const { items, isLoading, fetchAll, getMovements, adjust } = useInventory();
const toast = useToast();

onMounted(async () => {
  try {
    await fetchAll();
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat stok"));
  }
});

const search = ref("");
const onlyLow = ref(false);
const currentPage = ref(1);
const perPage = ref(50);

function isLow(item: StockItem) {
  return item.min_stock > 0 && item.stock <= item.min_stock;
}

const lowCount = computed(() => items.value.filter(isLow).length);

const filteredItems = computed(() => {
  const keyword = search.value.trim().toLowerCase();
  return items.value.filter(
    (item) =>
      item.name.toLowerCase().includes(keyword) &&
      (!onlyLow.value || isLow(item))
  );
});

const paginatedItems = computed(() => {
  const start = (currentPage.value - 1) * perPage.value;
  return filteredItems.value.slice(start, start + perPage.value);
});

watch([search, onlyLow, perPage], () => (currentPage.value = 1));

const columns: Column[] = [
  { key: "aksi", label: "Aksi", align: "center", width: "80px" },
  { key: "name", label: "Barang" },
  { key: "stock", label: "Stok", align: "right" },
  { key: "min_stock", label: "Stok Minimum", align: "right" },
  { key: "unit", label: "Satuan" },
  { key: "status", label: "Status", align: "center" },
];

function buildMenuItems(item: StockItem) {
  return [
    {
      label: "Sesuaikan Stok",
      icon: SlidersHorizontal,
      command: () => openAdjust(item),
    },
    { label: "Riwayat", icon: History, command: () => openHistory(item) },
  ];
}

const selected = ref<StockItem | null>(null);

// ===== Penyesuaian =====
const showAdjust = ref(false);
const actualQuantity = ref<number | "">("");
const note = ref("");
const formError = ref("");
const isSubmitting = ref(false);

function openAdjust(item: StockItem) {
  selected.value = item;
  actualQuantity.value = item.stock;
  note.value = "";
  formError.value = "";
  showAdjust.value = true;
}

async function submitAdjust() {
  if (!selected.value || actualQuantity.value === "") return;

  isSubmitting.value = true;
  formError.value = "";
  try {
    await adjust({
      product_id: selected.value.product_id,
      actual_quantity: actualQuantity.value,
      note: note.value,
    });
    toast.success("Stok berhasil disesuaikan");
    showAdjust.value = false;
  } catch (err) {
    formError.value = apiError(err, "Gagal menyesuaikan stok");
  } finally {
    isSubmitting.value = false;
  }
}

// ===== Riwayat =====
const showHistory = ref(false);
const movements = ref<StockMovement[]>([]);
const isHistoryLoading = ref(false);

const typeLabel: Record<StockMovement["type"], string> = {
  receive: "Barang masuk",
  usage: "Dipakai pesanan",
  return: "Dikembalikan pesanan",
  adjustment: "Penyesuaian",
  consumption: "Dipakai pelukis",
};

async function openHistory(item: StockItem) {
  selected.value = item;
  movements.value = [];
  showHistory.value = true;
  isHistoryLoading.value = true;
  try {
    movements.value = await getMovements(item.product_id);
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat riwayat stok"));
  } finally {
    isHistoryLoading.value = false;
  }
}

function movementNote(m: StockMovement) {
  return m.commission_id ? `Pesanan #${m.commission_id}` : m.note;
}
</script>

<template>
  <AppLayout>
    <div class="bg-white border border-[#E5D9BF] rounded-xl p-6 mb-6">
      <h1 class="text-xl font-semibold text-[#3A2E1F]">Stok Gudang</h1>
      <p class="text-sm text-[#8A7A5C] mt-1 mb-6">
        Stok bertambah dari Penerimaan Barang. Kayu berkurang saat pesanan mulai
        dikerjakan; kain, pengait, dan gold leaf dari papan kerja; kuas, cat, dan
        sejenisnya dikurangi pelukis.
      </p>

      <div
        v-if="lowCount > 0"
        class="flex items-center gap-2 px-4 py-3 mb-6 rounded-lg bg-[#B23A32]/10 text-[#B23A32] text-sm">
        <AlertTriangle :size="16" class="shrink-0" />
        {{ lowCount }} barang sudah mencapai batas stok minimum.
      </div>

      <div class="flex flex-wrap items-center gap-6 mb-2">
        <input
          v-model="search"
          type="text"
          placeholder="Cari barang..."
          class="w-full max-w-sm px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] placeholder-[#B0A588] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
        <label class="flex items-center gap-2 text-sm text-[#3A2E1F] cursor-pointer">
          <input v-model="onlyLow" type="checkbox" class="accent-[#C9A24B]" />
          Hanya yang menipis
        </label>
        <PaginationComponent
          class="ml-auto"
          v-model:current-page="currentPage"
          v-model:per-page="perPage"
          :total-items="filteredItems.length" />
      </div>

      <DataTablesComponent
        :columns="columns"
        :items="paginatedItems"
        :is-loading="isLoading"
        empty-message="Tidak ditemukan barang."
        row-key="product_id">
        <template #aksi="{ item }">
          <OverlayMenu :items="buildMenuItems(item)" />
        </template>
        <template #stock="{ item }">
          <span class="font-semibold text-[#3A2E1F]">
            {{ formatQuantity(item.stock) }}
          </span>
        </template>
        <template #min_stock="{ item }">
          {{ item.min_stock > 0 ? formatQuantity(item.min_stock) : "-" }}
        </template>
        <template #status="{ item }">
          <span
            class="px-3 py-1 rounded-full text-xs font-semibold"
            :class="
              item.stock <= 0
                ? 'bg-[#8A7A5C]/15 text-[#6B5D45]'
                : isLow(item)
                ? 'bg-[#B23A32]/15 text-[#B23A32]'
                : 'bg-[#4C8C5B]/15 text-[#4C8C5B]'
            ">
            {{ item.stock <= 0 ? "KOSONG" : isLow(item) ? "MENIPIS" : "AMAN" }}
          </span>
        </template>
      </DataTablesComponent>
    </div>

    <ChildModalWrapper
      :visible="showAdjust"
      :header-title="`Sesuaikan Stok — ${selected?.name ?? ''}`"
      width-class="w-full max-w-md"
      @hide="showAdjust = false">
      <form @submit.prevent="submitAdjust" class="space-y-4">
        <p class="text-sm text-[#6B5D45]">
          Stok tercatat:
          <b>{{ formatQuantity(selected?.stock ?? 0) }} {{ selected?.unit }}</b
          >. Isi jumlah yang sebenarnya ada di gudang.
        </p>
        <label class="block text-xs font-medium text-[#6B5D45]">
          Jumlah Sebenarnya
          <input
            v-model.number="actualQuantity"
            type="number"
            min="0"
            step="any"
            required
            class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
        </label>
        <label class="block text-xs font-medium text-[#6B5D45]">
          Alasan
          <input
            v-model="note"
            type="text"
            required
            placeholder="Misal: stok awal, barang rusak"
            class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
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
          {{ isSubmitting ? "Menyimpan..." : "Simpan" }}
        </button>
      </form>
    </ChildModalWrapper>

    <ChildModalWrapper
      :visible="showHistory"
      :header-title="`Riwayat Stok — ${selected?.name ?? ''}`"
      width-class="w-full max-w-xl"
      @hide="showHistory = false">
      <p v-if="isHistoryLoading" class="text-sm text-[#8A7A5C]">Memuat...</p>
      <p v-else-if="movements.length === 0" class="text-sm text-[#8A7A5C]">
        Belum ada pergerakan stok.
      </p>
      <div v-else class="divide-y divide-[#E5D9BF]">
        <div
          v-for="m in movements"
          :key="m.id"
          class="flex items-center justify-between py-3 text-sm">
          <div>
            <p class="font-medium text-[#3A2E1F]">
              {{ typeLabel[m.type] }}
              <span v-if="movementNote(m)" class="font-normal text-[#6B5D45]">
                · {{ movementNote(m) }}
              </span>
            </p>
            <p class="text-xs text-[#8A7A5C]">
              {{ formatDate(m.created_at) }} · {{ m.created_username }}
            </p>
          </div>
          <span
            class="font-semibold"
            :class="m.quantity > 0 ? 'text-[#4C8C5B]' : 'text-[#B23A32]'">
            {{ m.quantity > 0 ? "+" : "" }}{{ formatQuantity(m.quantity) }}
          </span>
        </div>
      </div>
    </ChildModalWrapper>
  </AppLayout>
</template>
