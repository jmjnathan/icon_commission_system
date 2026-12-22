<script setup lang="ts">
import { onMounted, ref } from "vue";
import { Plus, Trash2 } from "lucide-vue-next";
import AppLayout from "../../components/layout/sidebar-app-layout.vue";
import PurchaseRequestModal from "../../components/board/purchase-request-modal.vue";
import { usePainterStock } from "../../composables/commission/useWorkBoard";
import {
  requestQuantity,
  requestStatus,
  usePurchaseRequest,
  type PurchaseRequest,
} from "../../composables/purchasing/usePurchaseRequest";
import { useToast } from "../../composables/etc/useToast";
import { useConfirm } from "../../composables/etc/useConfirm";
import { apiError, formatDate } from "../../utils/format";

const { requests, fetchForPainter, removeOwn } = usePurchaseRequest();
const { stocks, fetchStocks } = usePainterStock();
const { confirm } = useConfirm();
const toast = useToast();

const username = localStorage.getItem("username");
const isLoading = ref(true);
const errorMessage = ref("");
const isRequesting = ref(false);

async function refresh() {
  try {
    await Promise.all([fetchForPainter(), fetchStocks()]);
    errorMessage.value = "";
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal memuat permintaan");
  } finally {
    isLoading.value = false;
  }
}

onMounted(refresh);

async function handleRemove(request: PurchaseRequest) {
  const confirmed = await confirm({
    title: "Batalkan Permintaan",
    message: `Batalkan permintaan ${request.item_name}?`,
    confirmLabel: "Ya, Batalkan",
    danger: true,
  });
  if (!confirmed) return;

  try {
    await removeOwn(request.id);
    toast.success("Permintaan dibatalkan");
  } catch (err) {
    toast.error(apiError(err, "Gagal membatalkan permintaan"));
  }
  await refresh();
}
</script>

<template>
  <AppLayout>
    <div class="flex flex-wrap items-start justify-between gap-4 mb-5">
      <div>
        <h1 class="text-xl font-semibold text-[#3A2E1F]">Permintaan Barang</h1>
        <p class="mt-1 text-sm text-[#6B5D45]">
          Ajukan barang yang habis atau dibutuhkan. Admin yang memesankannya.
        </p>
      </div>
      <button
        type="button"
        @click="isRequesting = true"
        class="flex items-center gap-2 px-4 py-2.5 bg-[#7A1F2B] text-white text-sm font-medium rounded-lg hover:bg-[#5F1621]">
        <Plus :size="16" /> Ajukan Barang
      </button>
    </div>

    <p v-if="isLoading" class="text-sm text-[#8A7A5C]">Memuat...</p>
    <p v-else-if="errorMessage" class="text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>
    <p
      v-else-if="requests.length === 0"
      class="p-8 bg-white border border-[#E5D9BF] rounded-xl text-center text-sm text-[#8A7A5C]">
      Belum ada permintaan.
    </p>
    <ul
      v-else
      class="bg-white border border-[#E5D9BF] rounded-xl divide-y divide-[#E5D9BF] text-sm text-[#3A2E1F]">
      <li
        v-for="request in requests"
        :key="request.id"
        class="flex items-start justify-between gap-4 px-4 py-3.5">
        <div class="min-w-0">
          <p class="font-medium break-words">{{ request.item_name }}</p>
          <p class="text-[#6B5D45]">{{ requestQuantity(request) }}</p>
          <p v-if="request.note" class="italic text-[#8A7A5C] break-words">
            {{ request.note }}
          </p>
          <p
            v-if="request.status === 'rejected'"
            class="text-[#B23A32] break-words">
            Alasan: {{ request.reject_reason }}
          </p>
          <p class="mt-1 text-xs text-[#8A7A5C]">
            {{ request.created_username }} · {{ formatDate(request.created_at) }}
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <span
            class="px-2.5 py-1 rounded-full text-xs font-semibold"
            :class="requestStatus(request.status).badge">
            {{ requestStatus(request.status).label }}
          </span>
          <button
            v-if="
              request.status === 'pending' &&
              request.created_username === username
            "
            type="button"
            @click="handleRemove(request)"
            :aria-label="`Batalkan permintaan ${request.item_name}`"
            title="Batalkan"
            class="p-1.5 rounded-lg text-[#B23A32] hover:bg-[#B23A32]/10">
            <Trash2 :size="16" />
          </button>
        </div>
      </li>
    </ul>

    <PurchaseRequestModal
      :visible="isRequesting"
      :stocks="stocks"
      @saved="refresh"
      @hide="isRequesting = false" />
  </AppLayout>
</template>
