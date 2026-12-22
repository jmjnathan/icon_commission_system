<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import ChildModalWrapper from "../modal/child-modal-wrapper.vue";
import PurchaseRequestModal from "./purchase-request-modal.vue";
import {
  isOpenRequest,
  usePurchaseRequest,
} from "../../composables/purchasing/usePurchaseRequest";
import {
  usePainterStock,
  type PainterStock,
} from "../../composables/commission/useWorkBoard";
import { useToast } from "../../composables/etc/useToast";
import { apiError, formatQuantity } from "../../utils/format";

const { stocks, fetchStocks, consume } = usePainterStock();
const { requests, fetchForPainter } = usePurchaseRequest();
const toast = useToast();
const isLoading = ref(true);
const errorMessage = ref("");

async function refresh() {
  try {
    await Promise.all([fetchStocks(), fetchForPainter()]);
    errorMessage.value = "";
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal memuat stok");
  } finally {
    isLoading.value = false;
  }
}

onMounted(refresh);

const keyword = ref("");
const isLow = (item: PainterStock) => item.stock <= item.min_stock;

// Yang hampir habis di atas, supaya langsung terlihat perlu diajukan.
const visibleStocks = computed(() =>
  stocks.value
    .filter((s) =>
      s.name.toLowerCase().includes(keyword.value.trim().toLowerCase())
    )
    .sort((a, b) => Number(isLow(b)) - Number(isLow(a)))
);
const requestedIds = computed(
  () => new Set(requests.value.filter(isOpenRequest).map((r) => r.product_id))
);

const isRequesting = ref(false);
const requestProductId = ref<number | null>(null);

function openRequest(item: PainterStock) {
  requestProductId.value = item.product_id;
  isRequesting.value = true;
}

const selected = ref<PainterStock | null>(null);
const quantity = ref<number | "">("");
const note = ref("");
const formError = ref("");
const isSubmitting = ref(false);

function open(item: PainterStock) {
  selected.value = item;
  quantity.value = "";
  note.value = "";
  formError.value = "";
}

async function submit() {
  if (!selected.value || !quantity.value) return;
  isSubmitting.value = true;
  formError.value = "";
  try {
    await consume({
      product_id: selected.value.product_id,
      quantity: quantity.value,
      note: note.value,
    });
    toast.success(`Stok ${selected.value.name} dikurangi`);
    selected.value = null;
    await refresh();
  } catch (err) {
    formError.value = apiError(err, "Gagal mengurangi stok");
  } finally {
    isSubmitting.value = false;
  }
}

const fieldClass =
  "mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
</script>

<template>
  <div class="text-[#3A2E1F]">
    <input
      v-model="keyword"
      type="search"
      placeholder="Cari barang..."
      aria-label="Cari barang"
      class="w-full max-w-sm mb-4 px-4 py-2.5 bg-white border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
    <p v-if="isLoading" class="text-sm text-[#8A7A5C]">Memuat...</p>
    <p v-else-if="errorMessage" class="text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>
    <p v-else-if="visibleStocks.length === 0" class="text-sm text-[#8A7A5C]">
      Barang tidak ditemukan.
    </p>
    <ul
      v-else
      class="bg-white border border-[#E5D9BF] rounded-xl divide-y divide-[#E5D9BF]">
      <li
        v-for="item in visibleStocks"
        :key="item.product_id"
        class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3 text-sm">
        <span class="flex-1 min-w-48">
          <span class="font-medium">{{ item.name }}</span>
          <span class="flex flex-wrap items-center gap-2 mt-0.5 text-xs">
            <span :class="isLow(item) ? 'text-[#B23A32]' : 'text-[#6B5D45]'">
              Sisa {{ formatQuantity(item.stock) }} {{ item.unit }}
            </span>
            <span
              v-if="isLow(item)"
              class="px-2 py-0.5 rounded-full bg-[#B23A32]/10 text-[#B23A32] font-medium">
              {{ item.stock <= 0 ? "Habis" : "Hampir habis" }}
            </span>
            <span
              v-if="requestedIds.has(item.product_id)"
              class="px-2 py-0.5 rounded-full bg-[#3B6FA8]/10 text-[#3B6FA8] font-medium">
              Sudah diajukan
            </span>
          </span>
        </span>
        <span class="flex gap-2">
          <button
            v-if="item.stock_role === 'consumable'"
            type="button"
            :disabled="item.stock <= 0"
            @click="open(item)"
            class="px-4 py-2 font-medium text-[#6B5D45] border border-[#D9CBB0] rounded-lg hover:bg-[#F8F4EC] disabled:opacity-40">
            Kurangi
          </button>
          <button
            v-if="item.is_active"
            type="button"
            @click="openRequest(item)"
            class="px-4 py-2 font-medium text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5">
            Ajukan
          </button>
        </span>
      </li>
    </ul>

    <PurchaseRequestModal
      :visible="isRequesting"
      :stocks="stocks"
      :product-id="requestProductId"
      @saved="refresh"
      @hide="isRequesting = false" />

    <ChildModalWrapper
      :visible="!!selected"
      :header-title="`Kurangi ${selected?.name ?? ''}`"
      width-class="w-full max-w-md mx-4"
      @hide="selected = null">
      <form @submit.prevent="submit" class="space-y-4">
        <label class="block text-xs font-medium text-[#6B5D45]">
          Jumlah yang dipakai ({{ selected?.unit }})
          <input
            v-model.number="quantity"
            type="number"
            min="0"
            :max="selected?.stock"
            step="any"
            required
            :class="fieldClass" />
        </label>
        <label class="block text-xs font-medium text-[#6B5D45]">
          Catatan
          <input
            v-model="note"
            type="text"
            maxlength="200"
            placeholder="Opsional"
            :class="fieldClass" />
        </label>
        <p v-if="formError" class="text-sm text-[#B23A32]">{{ formError }}</p>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 bg-[#7A1F2B] text-white rounded-lg font-medium hover:bg-[#5F1621] disabled:opacity-50">
          {{ isSubmitting ? "Menyimpan..." : "Kurangi Stok" }}
        </button>
      </form>
    </ChildModalWrapper>
  </div>
</template>
