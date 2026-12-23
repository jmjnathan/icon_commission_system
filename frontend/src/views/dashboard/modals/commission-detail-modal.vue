<script setup lang="ts">
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import {
  Calendar,
  User,
  FileText,
  MessageCircle,
  Printer,
} from "lucide-vue-next";
import CommissionProgress from "./commission-progress.vue";
import CommissionRevisions from "./commission-revisions.vue";
import CommissionTracking from "./commission-tracking.vue";
import { whatsappLink } from "../../../utils/whatsapp";
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import {
  useCommission,
  type Commission,
} from "../../../composables/commission/useCommission";
import { useToast } from "../../../composables/etc/useToast";
import { useConfirm } from "../../../composables/etc/useConfirm";
import { useUsers } from "../../../composables/useUsers";
import { apiError, formatRupiah } from "../../../utils/format";
import { addOnLabel } from "../../../utils/pricing";
import { materialCost } from "../../../utils/payment";

const props = defineProps<{
  visible: boolean;
  commission: Commission | null;
}>();

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString("id-ID", {
    day: "numeric",
    month: "long",
    year: "numeric",
  });
}

function statusBadge(status: string) {
  const map: Record<string, string> = {
    pending: "bg-[#C9A24B]/15 text-[#8A6D1F]",
    in_progress: "bg-[#3B6FA8]/15 text-[#3B6FA8]",
    completed: "bg-[#4C8C5B]/15 text-[#4C8C5B]",
    delivered: "bg-[#8A7A5C]/15 text-[#8A7A5C]",
    cancelled: "bg-[#B23A32]/15 text-[#B23A32]",
  };
  return map[status] || "bg-gray-100 text-gray-600";
}

const emit = defineEmits<{
  hide: [];
  "add-payment": [commission: Commission];
}>();

const router = useRouter();
const toast = useToast();
const { confirm } = useConfirm();
const { commissions, cancel, remove } = useCommission();
const { nameOf, fetchAll: fetchUsers } = useUsers();

// Diambil dari daftar supaya ikut berubah setelah biaya revisi disimpan.
const current = computed(
  () =>
    commissions.value.find((c) => c.id === props.commission?.id) ??
    props.commission
);

const isProduced = computed(() =>
  ["in_progress", "completed", "delivered"].includes(
    current.value?.status ?? ""
  )
);
const canEdit = computed(() => current.value?.status !== "cancelled");
const canCancel = computed(
  () => !["cancelled", "delivered"].includes(current.value?.status ?? "")
);
const canDelete = computed(
  () => !isProduced.value && !current.value?.payments?.length
);

const chatLink = computed(() =>
  current.value ? whatsappLink(current.value) : null
);

// ===== Untung =====
const cost = computed(() =>
  current.value ? materialCost(current.value) : null
);
const profit = computed(
  () => (current.value?.total_price ?? 0) - (cost.value ?? 0)
);

// ===== Batal & hapus =====
const showCancel = ref(false);
const returnMaterials = ref(true);
const isWorking = ref(false);

const hasStockMaterials = computed(
  () =>
    isProduced.value &&
    !!current.value?.items.some((i) =>
      i.materials?.some((m) => m.product_id !== null)
    )
);

watch([() => props.visible, () => current.value?.id], () => {
  showCancel.value = false;
  returnMaterials.value = true;
  // Kalau gagal dimuat, yang tampil username-nya.
  if (props.visible) fetchUsers().catch(() => {});
});

async function handleCancel() {
  if (!current.value) return;
  isWorking.value = true;
  try {
    await cancel(current.value.id, returnMaterials.value);
    toast.success("Pesanan dibatalkan");
    emit("hide");
  } catch (err) {
    toast.error(apiError(err, "Gagal membatalkan pesanan"));
  } finally {
    isWorking.value = false;
  }
}

async function handleDelete() {
  if (!current.value) return;
  const { id, client } = current.value;
  const confirmed = await confirm({
    title: "Hapus Pesanan",
    message: `Yakin ingin menghapus pesanan #${id} (${client?.name})? Tindakan ini tidak dapat dibatalkan.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;

  isWorking.value = true;
  try {
    await remove(id);
    toast.success("Pesanan berhasil dihapus");
    emit("hide");
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus pesanan"));
  } finally {
    isWorking.value = false;
  }
}

function handleEdit() {
  router.push(`/transaction/commissions/${current.value?.id}/edit`);
}

const remainingAmount = computed(() => {
  if (!current.value) return 0;
  const paid = (current.value.payments || []).reduce(
    (sum, p) => sum + p.amount,
    0
  );
  return Math.max(current.value.total_price - paid, 0);
});

function paymentBadge(status: string) {
  const map: Record<string, string> = {
    unpaid: "bg-[#B23A32]/15 text-[#B23A32]",
    partial: "bg-[#C9A24B]/15 text-[#8A6D1F]",
    paid: "bg-[#4C8C5B]/15 text-[#4C8C5B]",
  };
  return map[status] || "bg-gray-100 text-gray-600";
}

function paymentStatusLabel(status: string) {
  const map: Record<string, string> = {
    unpaid: "Belum Bayar",
    partial: "DP / Sebagian",
    paid: "Lunas",
  };
  return map[status] || status;
}

function paymentTypeLabel(type: string) {
  const map: Record<string, string> = {
    dp: "DP",
    cicilan: "Cicilan",
    pelunasan: "Pelunasan",
  };
  return map[type] || type;
}
</script>

<template>
  <ChildModalWrapper
    :visible="visible"
    header-title="Detail Komisi"
    width-class="w-full max-w-2xl"
    @hide="emit('hide')">
    <div v-if="current" class="space-y-6">
      <!-- Info Umum -->
      <div class="flex items-start justify-between">
        <div class="space-y-2">
          <div class="flex items-center gap-2 text-sm text-[#3A2E1F]">
            <User :size="16" class="text-[#8A7A5C]" />
            <span class="font-medium">{{ current.client?.name }}</span>
          </div>
          <div class="flex items-center gap-2 text-sm text-[#6B5D45]">
            <Calendar :size="16" class="text-[#8A7A5C]" />
            <span>Deadline: {{ formatDate(current.deadline) }}</span>
          </div>
          <div
            v-if="current.notes"
            class="flex items-start gap-2 text-sm text-[#6B5D45]">
            <FileText :size="16" class="text-[#8A7A5C] mt-0.5" />
            <span>{{ current.notes }}</span>
          </div>
        </div>
        <span
          class="px-3 py-1 rounded-full text-xs font-semibold shrink-0"
          :class="statusBadge(current.status)">
          {{ current.status.toUpperCase() }}
        </span>
      </div>

      <!-- Dokumen & chat -->
      <div class="flex flex-wrap gap-2 text-sm font-medium">
        <RouterLink
          :to="`/transaction/commissions/${current.id}/invoice`"
          target="_blank"
          class="flex items-center gap-2 px-3 py-1.5 text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 transition">
          <Printer :size="14" />
          Invoice
        </RouterLink>
        <a
          v-if="chatLink"
          :href="chatLink"
          target="_blank"
          rel="noopener noreferrer"
          class="flex items-center gap-2 px-3 py-1.5 text-[#4C8C5B] border border-[#4C8C5B]/40 rounded-lg hover:bg-[#4C8C5B]/5 transition">
          <MessageCircle :size="14" />
          Kabari via WhatsApp
        </a>
      </div>

      <!-- Foto Referensi -->
      <div v-if="current.photos && current.photos.length > 0">
        <p
          class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
          Foto Referensi
        </p>
        <div class="flex flex-wrap gap-3">
          <img
            v-for="photo in current.photos"
            :key="photo.id"
            :src="photo.file_url"
            class="w-20 h-20 rounded-lg object-cover border border-[#E5D9BF]" />
        </div>
      </div>

      <!-- Daftar Item -->
      <div>
        <p
          class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
          Detail Ikon Pesanan ({{ current.items?.length || 0 }} item)
        </p>
        <div class="space-y-3">
          <div
            v-for="(item, index) in current.items"
            :key="item.id"
            class="border border-[#E5D9BF] rounded-lg p-4">
            <div class="flex items-start justify-between mb-2">
              <p class="text-sm font-medium text-[#3A2E1F]">
                #{{ index + 1 }} — {{ item.saint?.name }}
              </p>
              <p class="text-sm font-semibold text-[#3A2E1F]">
                Rp {{ item.price?.toLocaleString("id-ID") }}
              </p>
            </div>
            <div class="grid grid-cols-2 gap-2 text-xs text-[#6B5D45]">
              <p>
                Ukuran:
                <span class="text-[#3A2E1F]"
                  >{{ item.size?.name }} ({{ item.size?.size }})</span
                >
              </p>
              <p>
                Material:
                <span class="text-[#3A2E1F]">{{ item.material?.name }}</span>
              </p>
              <p>
                Style:
                <span class="text-[#3A2E1F]">{{ item.style?.name }}</span>
              </p>
              <p>
                Pelukis:
                <span class="text-[#3A2E1F]">{{
                  nameOf(item.painter_username) || "Belum dibagi"
                }}</span>
              </p>
              <p v-if="addOnLabel(item)">
                Tambahan:
                <span class="text-[#3A2E1F]">{{ addOnLabel(item) }}</span>
              </p>
            </div>
            <p v-if="item.notes" class="text-xs text-[#8A7A5C] mt-2 italic">
              Catatan: {{ item.notes }}
            </p>
            <ul
              v-if="item.materials?.length"
              class="mt-2 pt-2 border-t border-[#E5D9BF] text-xs text-[#6B5D45] space-y-1">
              <li
                v-for="m in item.materials"
                :key="m.id"
                class="flex justify-between">
                <span>
                  {{ m.material_component_variant?.material_component?.name }}
                  {{ m.material_component_variant?.specification }} ×
                  {{ m.quantity }} {{ m.material_component_variant?.unit }}
                </span>
                <span>Rp {{ m.total_cost.toLocaleString("id-ID") }}</span>
              </li>
            </ul>
          </div>
        </div>
      </div>

      <CommissionProgress
        :commission-id="current.id"
        :status="current.status" />

      <CommissionRevisions :commission="current" />

      <CommissionTracking :commission-id="current.id" />

      <!-- Total -->
      <div class="flex justify-end pt-4 border-t border-[#E5D9BF]">
        <div class="text-right">
          <p class="text-xs text-[#8A7A5C]">Total Harga</p>
          <p class="text-lg font-semibold text-[#3A2E1F]">
            Rp {{ current.total_price?.toLocaleString("id-ID") }}
          </p>
        </div>
      </div>
      <!-- Ringkasan Harga dengan Diskon -->
      <div class="pt-4 border-t border-[#E5D9BF] space-y-1 text-sm">
        <div class="flex justify-between text-[#6B5D45]">
          <span>Subtotal</span>
          <span>Rp {{ current.subtotal?.toLocaleString("id-ID") }}</span>
        </div>
        <div
          v-if="current.discount_value > 0"
          class="flex justify-between text-[#B23A32]">
          <span
            >Diskon ({{
              current.discount_type === "percent"
                ? current.discount_value + "%"
                : "Nominal"
            }})</span
          >
          <span
            >- Rp
            {{
              (
                current.subtotal +
                current.revision_fee -
                current.total_price
              ).toLocaleString(
                "id-ID"
              )
            }}</span
          >
        </div>
        <div
          v-if="current.revision_fee > 0"
          class="flex justify-between text-[#6B5D45]">
          <span>Biaya revisi</span>
          <span>+ {{ formatRupiah(current.revision_fee) }}</span>
        </div>
        <div
          class="flex justify-between text-base font-semibold text-[#3A2E1F]">
          <span>Total Tagihan</span>
          <span>Rp {{ current.total_price?.toLocaleString("id-ID") }}</span>
        </div>
      </div>

      <!-- Riwayat Pembayaran -->
      <div class="pt-4 border-t border-[#E5D9BF]">
        <div class="flex items-center justify-between mb-2">
          <p
            class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide">
            Riwayat Pembayaran
          </p>
          <span
            class="px-2 py-0.5 rounded-full text-xs font-medium"
            :class="paymentBadge(current.payment_status)">
            {{ paymentStatusLabel(current.payment_status) }}
          </span>
        </div>

        <p
          v-if="!current.payments || current.payments.length === 0"
          class="text-sm text-[#8A7A5C]">
          Belum ada pembayaran.
        </p>
        <div v-else class="space-y-2">
          <div
            v-for="p in current.payments"
            :key="p.id"
            class="flex items-center justify-between text-sm border border-[#E5D9BF] rounded-lg px-3 py-2">
            <div>
              <p class="text-[#3A2E1F] font-medium">
                {{ paymentTypeLabel(p.payment_type) }} — {{ p.method }}
              </p>
              <p class="text-xs text-[#8A7A5C]">{{ formatDate(p.paid_at) }}</p>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-[#4C8C5B] font-semibold"
                >+ Rp {{ p.amount.toLocaleString("id-ID") }}</span
              >
              <RouterLink
                :to="`/transaction/commissions/${current.id}/receipt/${p.id}`"
                target="_blank"
                class="flex items-center gap-1 text-xs font-medium text-[#7A1F2B] hover:underline">
                <Printer :size="12" />
                Kuitansi
              </RouterLink>
            </div>
          </div>
        </div>

        <div
          class="flex items-center justify-between mt-3 pt-2 border-t border-dashed border-[#E5D9BF] text-sm">
          <span class="text-[#8A7A5C]">Sisa Tagihan</span>
          <span class="font-semibold text-[#3A2E1F]"
            >Rp {{ remainingAmount.toLocaleString("id-ID") }}</span
          >
        </div>

        <button
          v-if="current.payment_status !== 'paid' && canEdit"
          @click="emit('add-payment', current)"
          class="w-full mt-3 py-2 text-sm font-medium text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 transition">
          + Catat Pembayaran
        </button>
      </div>

      <!-- Untung: hanya pesanan lama yang biaya bahannya dicatat -->
      <div
        v-if="current.status !== 'cancelled' && cost !== null"
        class="pt-4 border-t border-[#E5D9BF] space-y-1 text-sm">
        <p
          class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
          Perkiraan Untung
        </p>
          <div class="flex justify-between text-[#6B5D45]">
            <span>Total tagihan</span>
            <span>{{ formatRupiah(current.total_price) }}</span>
          </div>
          <div class="flex justify-between text-[#6B5D45]">
            <span>Biaya bahan</span>
            <span>- {{ formatRupiah(cost) }}</span>
          </div>
          <div
            class="flex justify-between font-semibold"
            :class="profit >= 0 ? 'text-[#4C8C5B]' : 'text-[#B23A32]'">
            <span>Untung</span>
            <span>{{ formatRupiah(profit) }}</span>
          </div>
      </div>

      <!-- Aksi -->
      <div
        v-if="showCancel"
        class="p-4 rounded-lg bg-[#B23A32]/5 border border-[#B23A32]/20 space-y-3 text-sm">
        <p class="text-[#3A2E1F]">
          Batalkan pesanan ini? Pesanan yang batal tidak bisa diaktifkan lagi.
          <template v-if="current.payments?.length">
            Pembayaran yang sudah masuk tetap tercatat; kalau uangnya
            dikembalikan, catat di Arus Kas Keluar.
          </template>
        </p>
        <label
          v-if="hasStockMaterials"
          class="flex items-center gap-2 text-[#3A2E1F] cursor-pointer">
          <input
            v-model="returnMaterials"
            type="checkbox"
            class="accent-[#C9A24B]" />
          Bahan masih utuh, kembalikan ke gudang
        </label>
        <div class="flex justify-end gap-3">
          <button
            type="button"
            @click="showCancel = false"
            class="px-4 py-2 font-medium text-[#6B5D45] rounded-lg hover:bg-[#E5D9BF]/50 transition">
            Tidak Jadi
          </button>
          <button
            type="button"
            @click="handleCancel"
            :disabled="isWorking"
            class="px-4 py-2 font-medium text-white bg-[#B23A32] rounded-lg hover:bg-[#8F2E27] transition disabled:opacity-50">
            Ya, Batalkan Pesanan
          </button>
        </div>
      </div>
      <div
        v-else-if="canEdit || canDelete"
        class="flex justify-end gap-3 pt-4 border-t border-[#E5D9BF] text-sm font-medium">
        <button
          v-if="canDelete"
          type="button"
          @click="handleDelete"
          :disabled="isWorking"
          class="px-4 py-2 text-[#B23A32] rounded-lg hover:bg-[#B23A32]/5 transition disabled:opacity-50">
          Hapus
        </button>
        <button
          v-if="canCancel"
          type="button"
          @click="showCancel = true"
          class="px-4 py-2 text-[#B23A32] border border-[#B23A32]/40 rounded-lg hover:bg-[#B23A32]/5 transition">
          Batalkan Pesanan
        </button>
        <button
          v-if="canEdit"
          type="button"
          @click="handleEdit"
          class="px-4 py-2 text-white bg-[#7A1F2B] rounded-lg hover:bg-[#5F1621] transition">
          Edit
        </button>
      </div>
    </div>
  </ChildModalWrapper>
</template>
