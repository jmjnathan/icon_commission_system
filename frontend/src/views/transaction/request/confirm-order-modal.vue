<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { MessageCircle } from "lucide-vue-next";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import MoneyInput from "../../../components/input-text/money-input.vue";
import type { Commission } from "../../../composables/commission/useCommission";
import {
  useOrderRequests,
  type OrderRequest,
} from "../../../composables/useOrderRequests";
import { useToast } from "../../../composables/etc/useToast";
import { studio } from "../../../config/studio";
import { apiError, formatRupiah } from "../../../utils/format";
import { confirmationMessage } from "../../../utils/order-message";
import { whatsappNumber } from "../../../utils/whatsapp";

const props = defineProps<{
  request: OrderRequest | null;
  order?: Commission;
}>();
const emit = defineEmits<{ hide: [] }>();

const { markContacted } = useOrderRequests();
const toast = useToast();

const accountKey = "dp_account";
const account = ref("");
const amount = ref<number | null>(null);
const message = ref("");
const isEdited = ref(false);

watch(
  () => props.request,
  (request) => {
    if (!request || !props.order) return;
    account.value =
      localStorage.getItem(accountKey) ?? studio.bankAccounts.join("\n");
    setPercent(50);
    isEdited.value = false;
    message.value = defaultMessage.value;
  }
);

function setPercent(percent: number) {
  // Dibulatkan ke ribuan supaya enak ditransfer.
  const total = props.order?.total_price ?? 0;
  amount.value =
    percent === 100
      ? total
      : Math.min(Math.ceil((total * percent) / 100 / 1000) * 1000, total);
}

const defaultMessage = computed(() =>
  props.order && props.request
    ? confirmationMessage(
        props.request.name,
        props.order,
        amount.value ?? 0,
        account.value
      )
    : ""
);

// Pesan yang sudah diubah sendiri tidak ditimpa.
watch(defaultMessage, (text) => {
  if (!isEdited.value) message.value = text;
});

function resetMessage() {
  isEdited.value = false;
  message.value = defaultMessage.value;
}

async function handleSend() {
  const request = props.request!;
  localStorage.setItem(accountKey, account.value.trim());
  window.open(
    `https://wa.me/${whatsappNumber(request.phone)}?text=${encodeURIComponent(message.value)}`,
    "_blank",
    "noopener"
  );
  emit("hide");
  try {
    await markContacted(request.id);
  } catch (err) {
    toast.error(apiError(err, "Tanda sudah dikirim gagal disimpan"));
  }
}

const inputClass =
  "mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
</script>

<template>
  <ChildModalWrapper
    :visible="!!request && !!order"
    header-title="Kirim Konfirmasi & DP"
    width-class="w-full max-w-lg mx-4"
    @hide="emit('hide')">
    <form
      v-if="request && order"
      class="space-y-4 text-xs font-medium text-[#6B5D45]"
      @submit.prevent="handleSend">
      <p class="text-sm font-normal">
        Untuk <b>{{ request.name }}</b> ({{ request.phone }}), pesanan #{{
          order.id
        }}, total {{ formatRupiah(order.total_price) }}.
      </p>
      <div>
        <label>
          Jumlah DP (Rp)
          <MoneyInput
            v-model="amount"
            required
            :min="1"
            :max="order.total_price"
            :class="inputClass" />
        </label>
        <div class="flex gap-2 mt-2">
          <button
            v-for="percent in [30, 50, 100]"
            :key="percent"
            type="button"
            class="px-3 py-1.5 border border-[#D9CBB0] rounded-lg hover:bg-[#F5EFE3]"
            @click="setPercent(percent)">
            {{ percent === 100 ? "Lunas" : `${percent}%` }}
          </button>
        </div>
      </div>
      <label class="block">
        Rekening tujuan
        <textarea
          v-model="account"
          required
          rows="2"
          placeholder="BCA 1234567890 a.n. Nama Pemilik"
          :class="inputClass"></textarea>
        <span class="block mt-1 font-normal text-[#8A7A5C]">
          Diingat di browser ini untuk konfirmasi berikutnya.
        </span>
      </label>
      <div>
        <label>
          Pesan
          <textarea
            v-model="message"
            required
            rows="14"
            :class="inputClass"
            @input="isEdited = true"></textarea>
        </label>
        <button
          v-if="isEdited"
          type="button"
          class="mt-1 text-[#7A1F2B] hover:underline"
          @click="resetMessage">
          Kembalikan ke pesan otomatis
        </button>
      </div>
      <button
        type="submit"
        class="w-full flex items-center justify-center gap-2 py-2.5 bg-[#4C8C5B] text-white text-sm rounded-lg hover:bg-[#3E744B]">
        <MessageCircle :size="18" />
        Buka WhatsApp
      </button>
      <p class="font-normal text-[#8A7A5C]">
        Pesannya sudah terisi di WhatsApp, tinggal tekan kirim.
      </p>
    </form>
  </ChildModalWrapper>
</template>
