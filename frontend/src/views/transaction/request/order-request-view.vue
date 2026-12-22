<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { MessageCircle, Trash2 } from "lucide-vue-next";
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import PaymentModal from "../commission/payment-modal.vue";
import ConfirmOrderModal from "./confirm-order-modal.vue";
import { mediaUrl } from "../../../composables/site/useSite";
import { useCommission } from "../../../composables/commission/useCommission";
import {
  describeRequestItem,
  useOrderRequests,
  type OrderRequest,
} from "../../../composables/useOrderRequests";
import { useConfirm } from "../../../composables/etc/useConfirm";
import { useToast } from "../../../composables/etc/useToast";
import { apiError, formatDate, formatRupiah } from "../../../utils/format";
import { remainingAmount, totalPaid } from "../../../utils/payment";
import { whatsappNumber } from "../../../utils/whatsapp";
import { questionMessage } from "../../../utils/order-message";

const route = useRoute();
const router = useRouter();
const toast = useToast();
const { confirm } = useConfirm();
const { requests, fetchRequests, rejectRequest, removeRequest } =
  useOrderRequests();
const { commissions, fetchAll: fetchCommissions } = useCommission();

const isLoading = ref(true);
const hasError = ref(false);
const status = ref<OrderRequest["status"]>("new");

const orderOf = (request: OrderRequest) =>
  commissions.value.find((c) => c.id === request.commission_id);

async function load() {
  isLoading.value = true;
  hasError.value = false;
  try {
    await Promise.all([fetchRequests(), fetchCommissions()]);
  } catch {
    hasError.value = true;
  } finally {
    isLoading.value = false;
  }
}

onMounted(async () => {
  await load();
  // Baru saja dibuat dari form pesanan: langsung siapkan pesan konfirmasinya.
  const created = requests.value.find((r) => r.id === Number(route.query.kirim));
  if (!created) return;
  status.value = created.status;
  confirming.value = created;
  router.replace({ query: {} });
});

const tabs = computed(() =>
  (
    [
      ["new", "Baru"],
      ["accepted", "Disetujui"],
      ["rejected", "Ditolak"],
    ] as const
  ).map(([value, label]) => ({
    value,
    label,
    count: requests.value.filter((r) => r.status === value).length,
  }))
);
const shown = computed(() =>
  requests.value.filter((r) => r.status === status.value)
);

function verify(request: OrderRequest) {
  router.push({
    path: "/transaction/commissions/create",
    query: { permintaan: request.id },
  });
}

function askLink(request: OrderRequest) {
  return `https://wa.me/${whatsappNumber(request.phone)}?text=${encodeURIComponent(questionMessage(request))}`;
}

const confirming = ref<OrderRequest | null>(null);
const paying = ref<OrderRequest | null>(null);
const payingOrder = computed(() => paying.value && orderOf(paying.value));

const rejecting = ref<OrderRequest | null>(null);
const reason = ref("");
const isSubmitting = ref(false);

function openReject(request: OrderRequest) {
  rejecting.value = request;
  reason.value = "";
}

async function submitReject() {
  isSubmitting.value = true;
  try {
    await rejectRequest(rejecting.value!.id, reason.value.trim());
    toast.success("Permintaan ditolak");
    rejecting.value = null;
  } catch (err) {
    toast.error(apiError(err, "Gagal menolak permintaan"));
  } finally {
    isSubmitting.value = false;
  }
}

async function handleDelete(request: OrderRequest) {
  const confirmed = await confirm({
    title: "Hapus Permintaan",
    message: `Permintaan dari ${request.name} beserta fotonya dihapus permanen.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;
  try {
    await removeRequest(request.id);
    toast.success("Permintaan dihapus");
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus permintaan"));
  }
}

const primaryClass =
  "px-4 py-2 bg-[#7A1F2B] text-white font-medium rounded-lg hover:bg-[#5F1621]";
const secondaryClass =
  "inline-flex items-center gap-2 px-4 py-2 font-medium text-[#3A2E1F] border border-[#D9CBB0] rounded-lg hover:bg-[#F5EFE3]";
</script>

<template>
  <AppLayout>
    <h1 class="text-2xl font-semibold text-[#3A2E1F]">Permintaan Pesanan</h1>
    <p class="mt-1 mb-6 text-sm text-[#8A7A5C]">
      Kiriman form pemesanan dari website. Periksa isinya, buat pesanannya, lalu
      kirim konfirmasi dan DP lewat WhatsApp.
    </p>

    <div class="flex flex-wrap gap-2 mb-4 text-sm">
      <button
        v-for="tab in tabs"
        :key="tab.value"
        type="button"
        :aria-pressed="status === tab.value"
        class="px-4 py-2 rounded-lg border font-medium"
        :class="
          status === tab.value
            ? 'bg-[#7A1F2B] border-[#7A1F2B] text-white'
            : 'bg-white border-[#D9CBB0] text-[#6B5D45] hover:bg-[#FAF6EC]'
        "
        @click="status = tab.value">
        {{ tab.label }} ({{ tab.count }})
      </button>
    </div>

    <p v-if="isLoading && requests.length === 0" class="text-sm text-[#8A7A5C]">
      Memuat...
    </p>
    <div
      v-else-if="hasError"
      class="p-8 bg-white border border-[#E5D9BF] rounded-xl text-center text-sm text-[#B23A32]">
      Permintaan gagal dimuat.
      <button type="button" class="font-medium underline" @click="load">
        Coba lagi
      </button>
    </div>
    <p
      v-else-if="shown.length === 0"
      class="p-10 bg-white border border-[#E5D9BF] rounded-xl text-center text-sm text-[#8A7A5C]">
      {{
        status === "new"
          ? "Tidak ada permintaan baru."
          : "Belum ada permintaan di sini."
      }}
    </p>

    <ul v-else class="space-y-4 text-sm text-[#3A2E1F]">
      <li
        v-for="request in shown"
        :key="request.id"
        class="bg-white border border-[#E5D9BF] rounded-xl p-5">
        <div class="grid gap-5 lg:grid-cols-[260px_1fr]">
          <div class="min-w-0 space-y-1 break-words">
            <p class="text-xs text-[#8A7A5C]">
              Permintaan #{{ request.id }} · {{ formatDate(request.created_at) }}
            </p>
            <p class="text-base font-semibold">{{ request.name }}</p>
            <p>{{ request.phone }}</p>
            <p v-if="request.email">{{ request.email }}</p>
            <p class="whitespace-pre-line text-[#6B5D45]">
              {{ [request.address, request.city, request.country].filter(Boolean).join(", ") }}
            </p>
          </div>

          <div class="min-w-0 space-y-3">
            <ol class="space-y-2">
              <li v-for="(item, index) in request.items" :key="index">
                <p class="font-medium break-words">
                  {{ index + 1 }}. {{ item.subject }}
                </p>
                <p class="text-[#6B5D45]">{{ describeRequestItem(item) }}</p>
                <p v-if="item.notes" class="italic text-[#8A7A5C] break-words whitespace-pre-line">
                  {{ item.notes }}
                </p>
              </li>
            </ol>
            <p v-if="request.deadline">
              <span class="text-[#8A7A5C]">Diinginkan selesai:</span>
              {{ formatDate(request.deadline) }}
            </p>
            <p v-if="request.notes" class="break-words whitespace-pre-line">
              <span class="text-[#8A7A5C]">Catatan:</span> {{ request.notes }}
            </p>
            <div v-if="request.photos.length" class="flex flex-wrap gap-2">
              <a
                v-for="(photo, index) in request.photos"
                :key="photo"
                :href="mediaUrl(photo)"
                target="_blank"
                rel="noopener"
                class="w-20 h-20 overflow-hidden rounded-lg border border-[#D9CBB0]">
                <img
                  :src="mediaUrl(photo)"
                  :alt="`Foto referensi ${index + 1}`"
                  loading="lazy"
                  class="w-full h-full object-cover" />
              </a>
            </div>
          </div>
        </div>

        <p
          v-if="request.status === 'rejected'"
          class="mt-4 text-[#B23A32] break-words">
          Ditolak oleh {{ request.processed_username
          }}{{ request.reject_reason ? `: ${request.reject_reason}` : "" }}
        </p>

        <div
          v-if="request.status === 'accepted' && orderOf(request)"
          class="mt-4 pt-4 border-t border-[#E5D9BF]">
          <p>
            <RouterLink
              :to="`/transaction/commissions/${request.commission_id}/edit`"
              class="font-medium text-[#7A1F2B] hover:underline">
              Pesanan #{{ request.commission_id }}
            </RouterLink>
            · total {{ formatRupiah(orderOf(request)!.total_price) }} · dibayar
            {{ formatRupiah(totalPaid(orderOf(request)!)) }}
          </p>
          <p class="mt-1 text-xs text-[#8A7A5C]">
            {{
              request.contacted_at
                ? `Chat konfirmasi dibuka ${formatDate(request.contacted_at)}`
                : "Konfirmasi belum dikirim"
            }}
          </p>
          <div class="flex flex-wrap gap-2 mt-3">
            <button
              type="button"
              :class="request.contacted_at ? secondaryClass : primaryClass"
              @click="confirming = request">
              {{ request.contacted_at ? "Kirim Ulang Konfirmasi" : "Kirim Konfirmasi & DP" }}
            </button>
            <button
              v-if="remainingAmount(orderOf(request)!) > 0 && orderOf(request)!.status !== 'cancelled'"
              type="button"
              :class="request.contacted_at && !totalPaid(orderOf(request)!) ? primaryClass : secondaryClass"
              @click="paying = request">
              Catat Pembayaran
            </button>
          </div>
        </div>

        <div v-else class="flex flex-wrap gap-2 mt-4 pt-4 border-t border-[#E5D9BF]">
          <p
            v-if="request.status === 'accepted'"
            class="w-full text-[#8A6D1F]">
            Pesanannya sudah dihapus. Bisa dibuat lagi dari sini.
          </p>
          <button type="button" :class="primaryClass" @click="verify(request)">
            Verifikasi & Buat Pesanan
          </button>
          <a
            :href="askLink(request)"
            target="_blank"
            rel="noopener"
            :class="secondaryClass">
            <MessageCircle :size="16" />
            Tanya via WhatsApp
          </a>
          <button
            v-if="request.status !== 'rejected'"
            type="button"
            class="px-4 py-2 font-medium text-[#B23A32] border border-[#D9CBB0] rounded-lg hover:bg-[#B23A32]/5"
            @click="openReject(request)">
            Tolak
          </button>
          <button
            type="button"
            :aria-label="`Hapus permintaan ${request.name}`"
            class="p-2 text-[#B23A32] rounded-lg hover:bg-[#B23A32]/10"
            @click="handleDelete(request)">
            <Trash2 :size="18" />
          </button>
        </div>
      </li>
    </ul>

    <ConfirmOrderModal
      :request="confirming"
      :order="confirming ? orderOf(confirming) : undefined"
      @hide="confirming = null" />
    <PaymentModal
      :visible="!!payingOrder"
      :commission-id="payingOrder?.id ?? null"
      :remaining-amount="payingOrder ? remainingAmount(payingOrder) : 0"
      @hide="paying = null" />

    <ChildModalWrapper
      :visible="!!rejecting"
      :header-title="`Tolak permintaan ${rejecting?.name ?? ''}`"
      width-class="w-full max-w-md mx-4"
      @hide="rejecting = null">
      <form class="space-y-4" @submit.prevent="submitReject">
        <label class="block text-xs font-medium text-[#6B5D45]">
          Alasan (hanya terlihat admin, boleh kosong)
          <textarea
            v-model="reason"
            rows="3"
            maxlength="300"
            class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40"></textarea>
        </label>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 bg-[#B23A32] text-white rounded-lg text-sm font-medium disabled:opacity-50">
          Tolak Permintaan
        </button>
      </form>
    </ChildModalWrapper>
  </AppLayout>
</template>
