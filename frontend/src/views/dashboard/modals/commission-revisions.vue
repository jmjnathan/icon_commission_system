<script setup lang="ts">
import { computed, ref } from "vue";
import MoneyInput from "../../../components/input-text/money-input.vue";
import { Trash2 } from "lucide-vue-next";
import {
  useCommission,
  type Commission,
  type CommissionRevision,
} from "../../../composables/commission/useCommission";
import { useToast } from "../../../composables/etc/useToast";
import { useConfirm } from "../../../composables/etc/useConfirm";
import { apiError, formatDate, formatRupiah } from "../../../utils/format";

const props = defineProps<{ commission: Commission }>();

const { setRevisionFee, removeRevision } = useCommission();
const toast = useToast();
const { confirm } = useConfirm();

const revisions = computed(() => props.commission.revisions ?? []);
const canEdit = computed(() => props.commission.status !== "cancelled");
const fees = ref<Record<number, number | null>>({});
const isWorking = ref(false);

function saintOf(revision: CommissionRevision) {
  return props.commission.items.find(
    (item) => item.id === revision.commission_item_id
  )?.saint?.name;
}

async function run(action: () => Promise<void>, success: string) {
  isWorking.value = true;
  try {
    await action();
    toast.success(success);
  } catch (err) {
    toast.error(apiError(err, "Gagal menyimpan revisi"));
  } finally {
    isWorking.value = false;
  }
}

async function saveFee(revision: CommissionRevision) {
  const fee = fees.value[revision.id];
  if (typeof fee !== "number") return;
  await run(
    () => setRevisionFee(props.commission.id, revision.id, fee),
    "Biaya revisi masuk ke total tagihan"
  );
}

async function handleRemove(revision: CommissionRevision) {
  const confirmed = await confirm({
    title: "Hapus Revisi",
    message:
      "Hapus permintaan revisi ini? Jatah gratis client kembali dan biayanya dikeluarkan dari tagihan.",
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (confirmed)
    await run(
      () => removeRevision(props.commission.id, revision.id),
      "Revisi dihapus"
    );
}
</script>

<template>
  <div v-if="revisions.length > 0" class="pt-4 border-t border-[#E5D9BF]">
    <p
      class="mb-2 text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide">
      Revisi dari Client ({{ revisions.length }})
    </p>
    <ul class="space-y-3 text-sm text-[#3A2E1F]">
      <li
        v-for="(revision, index) in revisions"
        :key="revision.id"
        class="p-3 border border-[#E5D9BF] rounded-lg space-y-2">
        <div class="flex items-start justify-between gap-3">
          <p class="text-xs text-[#6B5D45]">
            Ke-{{ index + 1 }} · {{ saintOf(revision) }} ·
            {{ formatDate(revision.created_at) }} ·
            {{ revision.done_at ? "Selesai" : "Belum dikerjakan" }}
          </p>
          <button
            v-if="canEdit"
            type="button"
            :disabled="isWorking"
            @click="handleRemove(revision)"
            aria-label="Hapus revisi"
            class="p-1 rounded text-[#B23A32] hover:bg-[#B23A32]/10">
            <Trash2 :size="14" />
          </button>
        </div>
        <p class="whitespace-pre-line break-words">{{ revision.comment }}</p>
        <p v-if="!revision.paid" class="text-xs text-[#4C8C5B]">Gratis</p>
        <template v-else>
          <p v-if="revision.fee !== null" class="text-xs font-medium">
            Biaya {{ formatRupiah(revision.fee) }}
          </p>
          <form
            v-if="canEdit"
            @submit.prevent="saveFee(revision)"
            class="flex items-center gap-2">
            <MoneyInput
              v-model="fees[revision.id]"
              required
              :placeholder="revision.fee === null ? 'Biaya (Rp)' : 'Ubah biaya'"
              aria-label="Biaya revisi"
              class="w-40 px-3 py-1.5 border border-[#D9CBB0] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
            <button
              type="submit"
              :disabled="isWorking"
              class="px-3 py-1.5 font-medium text-[#7A1F2B] border border-[#7A1F2B]/40 rounded-lg hover:bg-[#7A1F2B]/5 disabled:opacity-50">
              Simpan Biaya
            </button>
          </form>
        </template>
      </li>
    </ul>
  </div>
</template>
