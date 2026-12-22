<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import SearchableSelect from "../../../components/input-text/serchable-select.vue";
import { useMasterProduct } from "../../../composables/master/m_product";
import {
  requestQuantity,
  requestStatus,
  type PurchaseRequest,
} from "../../../composables/purchasing/usePurchaseRequest";
import { useToast } from "../../../composables/etc/useToast";
import { apiError, formatDate, formatQuantity } from "../../../utils/format";

const props = defineProps<{
  requests: PurchaseRequest[];
  link: (id: number, productId: number) => Promise<void>;
  reject: (id: number, reason: string) => Promise<void>;
}>();
const emit = defineEmits<{ changed: [] }>();

const router = useRouter();
const toast = useToast();
const { items: products, fetchAll: fetchProducts } = useMasterProduct();

onMounted(fetchProducts);

const productOptions = computed(() =>
  products.value
    .filter((p) => p.is_active && p.is_stocked)
    .map((p) => ({ label: p.name, value: p.id }))
);

const pending = computed(() =>
  props.requests.filter((r) => r.status === "pending")
);
const processed = computed(() =>
  props.requests.filter((r) => r.status !== "pending")
);

const checkedIds = ref<number[]>([]);
const ready = computed(() =>
  pending.value.filter((r) => r.product_id && checkedIds.value.includes(r.id))
);

function createOrder() {
  router.push({
    path: "/purchasing/purchase-order/form",
    query: { permintaan: ready.value.map((r) => r.id).join(",") },
  });
}

async function handleLink(request: PurchaseRequest, productId: number | null) {
  if (!productId) return;
  try {
    await props.link(request.id, productId);
    checkedIds.value.push(request.id);
  } catch (err) {
    toast.error(apiError(err, "Gagal menghubungkan barang"));
  }
  emit("changed");
}

const rejecting = ref<PurchaseRequest | null>(null);
const reason = ref("");
const isSubmitting = ref(false);

function openReject(request: PurchaseRequest) {
  rejecting.value = request;
  reason.value = "";
}

async function submitReject() {
  if (!rejecting.value) return;
  isSubmitting.value = true;
  try {
    await props.reject(rejecting.value.id, reason.value);
    toast.success("Permintaan ditolak");
    rejecting.value = null;
  } catch (err) {
    toast.error(apiError(err, "Gagal menolak permintaan"));
  } finally {
    isSubmitting.value = false;
  }
  emit("changed");
}
</script>

<template>
  <div class="space-y-8 text-sm text-[#3A2E1F]">
    <section>
      <div class="flex flex-wrap items-center justify-between gap-3 mb-3">
        <p class="text-[#6B5D45]">
          Centang barang yang mau dibeli, lalu buat pemesanannya. Vendor dan
          harga diisi di langkah berikutnya.
        </p>
        <button
          type="button"
          :disabled="ready.length === 0"
          @click="createOrder"
          class="px-4 py-2 bg-[#7A1F2B] text-white font-medium rounded-lg hover:bg-[#5F1621] disabled:opacity-40">
          Buat Pemesanan ({{ ready.length }})
        </button>
      </div>
      <p
        v-if="pending.length === 0"
        class="p-8 border border-[#E5D9BF] rounded-lg text-center text-[#8A7A5C]">
        Tidak ada permintaan yang menunggu.
      </p>
      <ul
        v-else
        class="border border-[#E5D9BF] rounded-lg divide-y divide-[#E5D9BF]">
        <li
          v-for="request in pending"
          :key="request.id"
          class="flex items-start gap-3 px-4 py-3">
          <input
            v-model="checkedIds"
            type="checkbox"
            :value="request.id"
            :disabled="!request.product_id"
            :aria-label="`Pilih ${request.item_name}`"
            class="mt-1 accent-[#7A1F2B]" />
          <div class="flex-1 min-w-0">
            <p class="font-medium break-words">
              {{ request.item_name }}
              <span class="font-normal text-[#6B5D45]">
                · {{ requestQuantity(request) }}
              </span>
            </p>
            <p v-if="request.note" class="italic text-[#8A7A5C] break-words">
              {{ request.note }}
            </p>
            <p class="text-xs text-[#8A7A5C]">
              {{ request.created_username }} ·
              {{ formatDate(request.created_at) }}
              <template v-if="request.product_id">
                · sisa di gudang {{ formatQuantity(request.stock) }}
                {{ request.stock_unit }}
              </template>
            </p>
            <div v-if="!request.product_id" class="max-w-sm mt-2">
              <p class="mb-1 text-xs text-[#8A6D1F]">
                Belum ada di Master Data. Pilih barang yang sesuai, atau
                tambahkan dulu di menu Product.
              </p>
              <SearchableSelect
                :model-value="null"
                placeholder="Pilih barang"
                :options="productOptions"
                @update:model-value="handleLink(request, $event)" />
            </div>
          </div>
          <button
            type="button"
            @click="openReject(request)"
            class="px-3 py-1.5 font-medium text-[#B23A32] border border-[#D9CBB0] rounded-lg hover:bg-[#B23A32]/5">
            Tolak
          </button>
        </li>
      </ul>
    </section>

    <section v-if="processed.length > 0">
      <h2 class="mb-3 font-semibold">Sudah diproses</h2>
      <ul
        class="border border-[#E5D9BF] rounded-lg divide-y divide-[#E5D9BF]">
        <li
          v-for="request in processed"
          :key="request.id"
          class="flex items-start justify-between gap-4 px-4 py-3">
          <div class="min-w-0">
            <p class="break-words">
              {{ request.item_name }} · {{ requestQuantity(request) }}
            </p>
            <p class="text-xs text-[#8A7A5C] break-words">
              {{ request.created_username }} ·
              {{ formatDate(request.created_at) }}
              <template v-if="request.reject_reason">
                · {{ request.reject_reason }}
              </template>
              <RouterLink
                v-if="request.purchase_order_id"
                :to="`/purchasing/purchase-order/form/${request.purchase_order_id}`"
                class="font-medium text-[#7A1F2B] hover:underline">
                · {{ request.document_no }}
              </RouterLink>
            </p>
          </div>
          <span
            class="shrink-0 px-2.5 py-1 rounded-full text-xs font-semibold"
            :class="requestStatus(request.status).badge">
            {{ requestStatus(request.status).label }}
          </span>
        </li>
      </ul>
    </section>

    <ChildModalWrapper
      :visible="!!rejecting"
      :header-title="`Tolak ${rejecting?.item_name ?? ''}`"
      width-class="w-full max-w-md mx-4"
      @hide="rejecting = null">
      <form @submit.prevent="submitReject" class="space-y-4">
        <label class="block text-xs font-medium text-[#6B5D45]">
          Alasan (terlihat oleh pelukis)
          <textarea
            v-model="reason"
            rows="3"
            maxlength="300"
            required
            class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40"></textarea>
        </label>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 bg-[#B23A32] text-white rounded-lg font-medium disabled:opacity-50">
          Tolak Permintaan
        </button>
      </form>
    </ChildModalWrapper>
  </div>
</template>
