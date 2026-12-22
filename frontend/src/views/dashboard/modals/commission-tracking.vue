<script setup lang="ts">
import { computed, ref } from "vue";
import { Copy, ExternalLink, Link2, Truck } from "lucide-vue-next";
import ShippingModal from "./shipping-modal.vue";
import { useCommission } from "../../../composables/commission/useCommission";
import { useToast } from "../../../composables/etc/useToast";
import { useConfirm } from "../../../composables/etc/useConfirm";
import { apiError } from "../../../utils/format";
import {
  cekResiLink,
  isLinkLocalOnly,
  trackingLink,
} from "../../../utils/tracking";

const props = defineProps<{ commissionId: number }>();

const { commissions, share, unshare } = useCommission();
const toast = useToast();
const { confirm } = useConfirm();

// Diambil dari daftar supaya ikut berubah setelah disimpan.
const commission = computed(
  () => commissions.value.find((c) => c.id === props.commissionId) ?? null
);
const link = computed(() =>
  commission.value?.share_token
    ? trackingLink(commission.value.share_token)
    : null
);
const canShip = computed(() =>
  ["completed", "delivered"].includes(commission.value?.status ?? "")
);

const showShipping = ref(false);
const isWorking = ref(false);

async function handleCreate() {
  isWorking.value = true;
  try {
    await share(props.commissionId);
  } catch (err) {
    toast.error(apiError(err, "Gagal membuat link"));
  } finally {
    isWorking.value = false;
  }
}

async function handleCopy() {
  if (!link.value) return;
  try {
    await navigator.clipboard.writeText(link.value);
    toast.success("Link disalin");
  } catch {
    toast.error("Link tidak bisa disalin otomatis, salin manual dari kotaknya");
  }
}

async function handleRevoke() {
  const confirmed = await confirm({
    title: "Matikan Link",
    message:
      "Client tidak bisa lagi membuka link ini. Link yang dibuat nanti alamatnya berbeda. Lanjutkan?",
    confirmLabel: "Ya, Matikan",
    danger: true,
  });
  if (!confirmed) return;

  try {
    await unshare(props.commissionId);
    toast.success("Link dimatikan");
  } catch (err) {
    toast.error(apiError(err, "Gagal mematikan link"));
  }
}
</script>

<template>
  <div v-if="commission" class="pt-4 border-t border-[#E5D9BF] space-y-4 text-sm">
    <div>
      <p
        class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
        Link Pantau Client
      </p>
      <template v-if="link">
        <div class="flex gap-2">
          <input
            :value="link"
            readonly
            aria-label="Link pantau"
            @focus="($event.target as HTMLInputElement).select()"
            class="flex-1 min-w-0 px-3 py-2 bg-[#F5EFE3] border border-[#E5D9BF] rounded-lg text-[#3A2E1F]" />
          <button
            type="button"
            @click="handleCopy"
            class="flex items-center gap-2 px-3 py-2 font-medium text-white bg-[#7A1F2B] rounded-lg hover:bg-[#5F1621] transition">
            <Copy :size="14" />
            Salin
          </button>
        </div>
        <p v-if="isLinkLocalOnly" class="mt-2 text-xs text-[#B23A32]">
          Link ini baru bisa dibuka di komputer ini. Client bisa membukanya
          setelah aplikasi dipasang online.
        </p>
        <div class="flex gap-4 mt-2 text-xs font-medium">
          <a
            :href="link"
            target="_blank"
            rel="noopener"
            class="text-[#7A1F2B] hover:underline">
            Lihat halaman client
          </a>
          <button
            type="button"
            @click="handleRevoke"
            class="text-[#B23A32] hover:underline">
            Matikan link
          </button>
        </div>
      </template>
      <button
        v-else
        type="button"
        @click="handleCreate"
        :disabled="isWorking"
        class="flex items-center gap-2 px-3 py-2 font-medium text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 transition disabled:opacity-50">
        <Link2 :size="14" />
        Buat Link
      </button>
    </div>

    <div v-if="canShip">
      <p
        class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
        Pengiriman
      </p>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="text-[#3A2E1F]">
          <template v-if="commission.courier || commission.tracking_number">
            {{ commission.courier || "Kurir belum diisi" }}
            <span v-if="commission.tracking_number" class="font-semibold">
              · {{ commission.tracking_number }}
            </span>
          </template>
          <span v-else class="text-[#8A7A5C]">Resi belum diisi.</span>
        </p>
        <div class="flex gap-2 font-medium">
          <a
            v-if="commission.tracking_number"
            :href="cekResiLink(commission.tracking_number)"
            target="_blank"
            rel="noopener noreferrer"
            class="flex items-center gap-2 px-3 py-1.5 text-[#3B6FA8] border border-[#3B6FA8]/40 rounded-lg hover:bg-[#3B6FA8]/5 transition">
            <ExternalLink :size="14" />
            Cek Resi
          </a>
          <button
            type="button"
            @click="showShipping = true"
            class="flex items-center gap-2 px-3 py-1.5 text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 transition">
            <Truck :size="14" />
            {{ commission.status === "completed" ? "Kirim Pesanan" : "Ubah Resi" }}
          </button>
        </div>
      </div>
    </div>

    <ShippingModal
      :visible="showShipping"
      :commission="commission"
      @hide="showShipping = false" />
  </div>
</template>
