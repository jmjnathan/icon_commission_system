<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { PackageCheck } from "lucide-vue-next";
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import DataTablesComponent, {
  type Column,
} from "../../../components/tables/data-tables-component.vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import {
  usePurchaseOrder,
  type PurchaseOrder,
  type PurchaseOrderItem,
} from "../../../composables/purchasing/purchase-order/usePurchaseOrder";
import { useGoodsReceipt } from "../../../composables/purchasing/useGoodsReceipt";
import { useToast } from "../../../composables/etc/useToast";
import {
  apiError,
  formatDate,
  formatQuantity,
  toDateInput,
} from "../../../utils/format";

const { items: orders, isLoading, fetchAll, getItems } = usePurchaseOrder();
const {
  receipts,
  isLoading: isReceiptLoading,
  fetchReceipts,
  receive,
} = useGoodsReceipt();
const toast = useToast();

async function refresh() {
  try {
    await Promise.all([fetchAll(), fetchReceipts()]);
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat data"));
  }
}

onMounted(refresh);

const activeTab = ref<"waiting" | "history">("waiting");
const waitingOrders = computed(() =>
  orders.value.filter((po) => po.status === "ordered")
);

const waitingColumns: Column[] = [
  { key: "document_no", label: "No. Pemesanan" },
  { key: "order_date", label: "Tanggal Pesan" },
  { key: "vendor_name", label: "Vendor" },
  { key: "aksi", label: "", align: "right" },
];

const historyColumns: Column[] = [
  { key: "document_no", label: "No. Penerimaan" },
  { key: "received_date", label: "Tanggal Terima" },
  { key: "purchase_order", label: "Pemesanan" },
  { key: "items", label: "Barang" },
  { key: "remark", label: "Catatan" },
];

// ===== Form penerimaan =====
interface ReceiveLine {
  item: PurchaseOrderItem;
  remaining: number;
  quantity: number | "";
}

const selected = ref<PurchaseOrder | null>(null);
const lines = ref<ReceiveLine[]>([]);
const receivedDate = ref("");
const remark = ref("");
const formError = ref("");
const showModal = ref(false);
const isOpening = ref(false);
const isSubmitting = ref(false);

async function openReceive(po: PurchaseOrder) {
  isOpening.value = true;
  try {
    const items = await getItems(po.id);
    lines.value = items
      .filter((item) => item.is_stocked)
      .map((item) => {
        // Dibulatkan supaya sisa pecahan float tidak ikut tampil.
        const remaining =
          Math.round((item.quantity - item.received_quantity) * 1e6) / 1e6;
        return { item, remaining, quantity: remaining };
      })
      .filter((line) => line.remaining > 0);
    selected.value = po;
    receivedDate.value = toDateInput();
    remark.value = "";
    formError.value = "";
    showModal.value = true;
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat barang"));
  } finally {
    isOpening.value = false;
  }
}

async function submitReceive() {
  if (!selected.value) return;

  const items = lines.value
    .filter((line) => Number(line.quantity) > 0)
    .map((line) => ({
      purchase_order_item_id: line.item.id,
      quantity: Number(line.quantity),
    }));

  if (items.length === 0) {
    formError.value = "Isi jumlah minimal satu barang yang diterima";
    return;
  }

  isSubmitting.value = true;
  formError.value = "";
  try {
    await receive(selected.value.id, {
      received_date: receivedDate.value,
      remark: remark.value,
      items,
    });
    toast.success("Barang diterima, stok gudang bertambah");
    showModal.value = false;
    await refresh();
  } catch (err) {
    formError.value = apiError(err, "Gagal menyimpan penerimaan");
  } finally {
    isSubmitting.value = false;
  }
}
</script>

<template>
  <AppLayout>
    <div class="bg-white border border-[#E5D9BF] rounded-xl p-6 mb-6">
      <h1 class="text-xl font-semibold text-[#3A2E1F]">Penerimaan Barang</h1>
      <p class="text-sm text-[#8A7A5C] mt-1 mb-4">
        Catat barang yang datang. Boleh sebagian dulu, sisanya menyusul.
      </p>

      <div class="flex gap-1 border-b border-[#E5D9BF] mb-6">
        <button
          v-for="tab in ([
            ['waiting', `Menunggu Barang (${waitingOrders.length})`],
            ['history', 'Riwayat Penerimaan'],
          ] as const)"
          :key="tab[0]"
          type="button"
          @click="activeTab = tab[0]"
          class="px-5 py-3 text-sm font-medium border-b-2 transition"
          :class="
            activeTab === tab[0]
              ? 'text-[#7A1F2B] border-[#7A1F2B]'
              : 'text-[#8A7A60] border-transparent hover:text-[#3A2E1F]'
          ">
          {{ tab[1] }}
        </button>
      </div>

      <DataTablesComponent
        v-if="activeTab === 'waiting'"
        :columns="waitingColumns"
        :items="waitingOrders"
        :is-loading="isLoading"
        empty-message="Tidak ada pemesanan yang menunggu barang."
        row-key="id">
        <template #order_date="{ item }">
          {{ formatDate(item.order_date) }}
        </template>
        <template #aksi="{ item }">
          <button
            type="button"
            @click="openReceive(item)"
            :disabled="isOpening"
            class="flex items-center gap-2 px-3 py-1.5 bg-[#7A1F2B] text-white text-sm rounded-lg hover:bg-[#5F1621] disabled:opacity-50 transition">
            <PackageCheck :size="14" />
            Terima
          </button>
        </template>
      </DataTablesComponent>

      <DataTablesComponent
        v-else
        :columns="historyColumns"
        :items="receipts"
        :is-loading="isReceiptLoading"
        empty-message="Belum ada penerimaan barang."
        row-key="id">
        <template #received_date="{ item }">
          {{ formatDate(item.received_date) }}
        </template>
        <template #purchase_order="{ item }">
          <div>
            <p class="text-[#3A2E1F]">{{ item.purchase_order.document_no }}</p>
            <p class="text-xs text-[#8A7A5C]">
              {{ item.purchase_order.vendor_name }}
            </p>
          </div>
        </template>
        <template #items="{ item }">
          <ul>
            <li v-for="line in item.items" :key="line.id">
              {{ line.product_name }} × {{ formatQuantity(line.quantity) }}
            </li>
          </ul>
        </template>
      </DataTablesComponent>
    </div>

    <ChildModalWrapper
      :visible="showModal"
      :header-title="`Terima Barang — ${selected?.document_no ?? ''}`"
      width-class="w-full max-w-xl"
      @hide="showModal = false">
      <form @submit.prevent="submitReceive" class="space-y-4">
        <div
          v-for="line in lines"
          :key="line.item.id"
          class="flex items-center justify-between gap-4 border border-[#E5D9BF] rounded-lg px-4 py-3">
          <div class="min-w-0">
            <p class="text-sm font-medium text-[#3A2E1F]">
              {{ line.item.product_name }}
            </p>
            <p class="text-xs text-[#8A7A5C]">
              Belum diterima: {{ formatQuantity(line.remaining) }}
              {{ line.item.unit }}
              <template
                v-if="line.item.pack_size > 1 && Number(line.quantity) > 0">
                · masuk stok
                {{ formatQuantity(Number(line.quantity) * line.item.pack_size) }}
                {{ line.item.stock_unit }}
              </template>
            </p>
          </div>
          <input
            v-model.number="line.quantity"
            type="number"
            min="0"
            :max="line.remaining"
            step="any"
            :aria-label="`Jumlah diterima ${line.item.product_name}`"
            class="w-28 px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm text-right focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
        </div>

        <div class="grid grid-cols-2 gap-4">
          <label class="block text-xs font-medium text-[#6B5D45]">
            Tanggal Terima
            <input
              v-model="receivedDate"
              type="date"
              required
              class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
          </label>
          <label class="block text-xs font-medium text-[#6B5D45]">
            Catatan
            <input
              v-model="remark"
              type="text"
              placeholder="Opsional"
              class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
          </label>
        </div>

        <p
          v-if="formError"
          class="text-sm text-[#B23A32] bg-[#B23A32]/10 px-3 py-2 rounded-lg">
          {{ formError }}
        </p>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 bg-[#7A1F2B] text-white rounded-lg font-medium hover:bg-[#5F1621] transition disabled:opacity-50">
          {{ isSubmitting ? "Menyimpan..." : "Simpan Penerimaan" }}
        </button>
      </form>
    </ChildModalWrapper>
  </AppLayout>
</template>
