<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Check, Trash2 } from "lucide-vue-next";
import ChildModalWrapper from "../modal/child-modal-wrapper.vue";
import CommissionProgress from "../../views/dashboard/modals/commission-progress.vue";
import { stageLabel } from "../../composables/commission/useProgress";
import {
  usePainterStock,
  useWorkBoard,
  type BoardItem,
  type BoardOrder,
  APPROVED_BY_CLIENT,
  type BoardRevision,
} from "../../composables/commission/useWorkBoard";
import { useToast } from "../../composables/etc/useToast";
import { apiError, formatDate, formatQuantity } from "../../utils/format";

const props = defineProps<{
  order: BoardOrder;
  item: BoardItem;
  step: string;
  // Diisi untuk pelukis: hanya catatan miliknya sendiri yang bisa dihapus.
  ownOnly?: string | null;
  readOnly?: boolean;
}>();
const emit = defineEmits<{ hide: []; changed: [] }>();

const { addGoldLeaf, removeGoldLeaf, completeRevision } = useWorkBoard();
const { stocks, fetchStocks } = usePainterStock();
const toast = useToast();

const isWorking = ref(false);
const canWork = computed(
  () => !props.readOnly && props.order.status === "in_progress"
);
const stepStatus = computed(
  () => props.item.steps.find((s) => s.step === props.step)?.status
);
const isApproved = computed(() =>
  props.item.steps.some(
    (s) =>
      s.step === "revisi" &&
      s.status === "done" &&
      s.updated_username === APPROVED_BY_CLIENT
  )
);
const usages = computed(() =>
  (props.item.usages ?? []).filter((usage) => usage.step === props.step)
);
const revisions = computed(() =>
  props.order.revisions.filter((r) => r.item_id === props.item.id)
);

async function run(action: () => Promise<void>, failure: string) {
  isWorking.value = true;
  try {
    await action();
    emit("changed");
    return true;
  } catch (err) {
    toast.error(apiError(err, failure));
    return false;
  } finally {
    isWorking.value = false;
  }
}

// ===== Gold leaf =====
const isGoldLeaf = computed(() => props.step === "gold_leaf");
const goldLeaves = computed(() =>
  stocks.value.filter((s) => s.stock_role === "gold_leaf")
);
const productId = ref<number | null>(null);
const sheets = ref<number | "">("");

async function loadStocks() {
  try {
    await fetchStocks();
    productId.value ??= goldLeaves.value[0]?.product_id ?? null;
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat stok gold leaf"));
  }
}

watch(
  isGoldLeaf,
  (value) => value && !props.readOnly && loadStocks(),
  { immediate: true }
);

async function handleAddGoldLeaf() {
  if (!productId.value || !sheets.value) return;
  const payload = { product_id: productId.value, sheets: sheets.value };
  if (
    await run(
      () => addGoldLeaf(props.item.id, payload),
      "Gagal mencatat gold leaf"
    )
  ) {
    sheets.value = "";
    toast.success("Pemakaian gold leaf dicatat, stok gudang berkurang");
    await loadStocks();
  }
}

async function handleRemoveGoldLeaf(usageId: number) {
  if (
    await run(
      () => removeGoldLeaf(props.item.id, usageId),
      "Gagal menghapus catatan"
    )
  )
    await loadStocks();
}

async function handleCompleteRevision(revision: BoardRevision) {
  await run(
    () => completeRevision(props.order.id, revision.id),
    "Gagal menyelesaikan revisi"
  );
}
</script>

<template>
  <ChildModalWrapper
    visible
    :header-title="stageLabel(step)"
    width-class="w-full max-w-lg mx-4"
    @hide="emit('hide')">
    <div class="space-y-5 text-sm text-[#3A2E1F]">
      <p class="text-[#6B5D45]">
        #{{ order.id }} {{ order.client_name }} · {{ item.saint }} ·
        {{ item.size }}
      </p>

      <section v-if="isGoldLeaf" class="space-y-3">
        <h3 class="font-semibold">Lembar yang dipakai</h3>
        <p v-if="usages.length === 0" class="text-[#8A7A5C]">
          Belum diisi. Kartu ini baru bisa selesai setelah jumlahnya dicatat.
        </p>
        <ul v-else class="divide-y divide-[#E5D9BF]">
          <li
            v-for="usage in usages"
            :key="usage.id"
            class="flex items-center justify-between gap-3 py-2">
            <span>
              {{ usage.product_name }}
              <span class="block text-xs text-[#8A7A5C]">
                {{ usage.created_username }}
              </span>
            </span>
            <span class="flex items-center gap-2 whitespace-nowrap font-medium">
              {{ formatQuantity(usage.quantity) }} {{ usage.unit }}
              <button
                v-if="
                  canWork &&
                  stepStatus !== 'done' &&
                  (!ownOnly || usage.created_username === ownOnly)
                "
                type="button"
                :disabled="isWorking"
                @click="handleRemoveGoldLeaf(usage.id)"
                aria-label="Hapus catatan gold leaf"
                class="p-1.5 rounded-lg text-[#B23A32] hover:bg-[#B23A32]/10">
                <Trash2 :size="14" />
              </button>
            </span>
          </li>
        </ul>
        <form
          v-if="canWork && goldLeaves.length > 0"
          @submit.prevent="handleAddGoldLeaf"
          class="flex flex-wrap gap-2">
          <select
            v-model="productId"
            aria-label="Jenis gold leaf"
            class="flex-1 min-w-48 px-3 py-2 border border-[#D9CBB0] rounded-lg">
            <option
              v-for="s in goldLeaves"
              :key="s.product_id"
              :value="s.product_id">
              {{ s.name }} (sisa {{ formatQuantity(s.stock) }})
            </option>
          </select>
          <input
            v-model.number="sheets"
            type="number"
            min="0"
            step="any"
            required
            placeholder="Lembar"
            aria-label="Jumlah lembar"
            class="w-24 px-3 py-2 border border-[#D9CBB0] rounded-lg" />
          <button
            type="submit"
            :disabled="isWorking"
            class="px-4 py-2 bg-[#7A1F2B] text-white font-medium rounded-lg hover:bg-[#5F1621] disabled:opacity-50">
            Catat
          </button>
        </form>
        <p v-else-if="canWork" class="text-[#B23A32]">
          Belum ada barang gold leaf di gudang. Hubungi admin.
        </p>
      </section>

      <p v-else-if="usages.length > 0" class="text-[#6B5D45]">
        Dari gudang:
        <span v-for="usage in usages" :key="usage.id" class="font-medium">
          {{ usage.product_name }} {{ formatQuantity(usage.quantity) }}
          {{ usage.unit }}
        </span>
      </p>

      <section v-if="step === 'revisi'" class="space-y-3">
        <h3 class="font-semibold">Permintaan revisi</h3>
        <p class="text-xs text-[#8A7A5C]">
          Selama kartu ini di In Progress, client bisa menulis revisi lewat link
          pantaunya.
        </p>
        <p v-if="isApproved" class="font-medium text-[#4C8C5B]">
          Client sudah menyatakan cocok, tidak ada revisi lagi.
        </p>
        <p v-else-if="revisions.length === 0" class="text-[#8A7A5C]">
          Belum ada permintaan.
        </p>
        <div
          v-for="revision in revisions"
          :key="revision.id"
          class="p-3 border border-[#E5D9BF] rounded-lg space-y-2">
          <p class="text-xs text-[#8A7A5C]">
            Revisi ke-{{ revision.number }} ·
            {{ formatDate(revision.created_at) }}
          </p>
          <p class="whitespace-pre-line break-words">{{ revision.comment }}</p>
          <p
            v-if="revision.done_at"
            class="flex items-center gap-1 text-xs font-medium text-[#4C8C5B]">
            <Check :size="14" /> Selesai
          </p>
          <p v-else-if="revision.needs_fee" class="text-xs text-[#8A6D1F]">
            Revisi berbayar. Tunggu admin mengisi biayanya dulu.
          </p>
          <button
            v-else-if="canWork"
            type="button"
            :disabled="isWorking"
            @click="handleCompleteRevision(revision)"
            class="px-3 py-1.5 text-xs font-medium text-[#4C8C5B] border border-[#4C8C5B]/40 rounded-lg hover:bg-[#4C8C5B]/5">
            Tandai sudah direvisi
          </button>
        </div>
      </section>

      <CommissionProgress
        :commission-id="order.id"
        :status="order.status"
        :own-only="ownOnly"
        :read-only="readOnly"
        :item-id="item.id"
        :only-stage="step" />
    </div>
  </ChildModalWrapper>
</template>
