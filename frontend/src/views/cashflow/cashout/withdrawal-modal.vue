<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import InputNumberComponent from "../../../components/input-text/input-number-component.vue";
import PhotoPicker from "../../../components/upload-file/upload-photo.vue";
import {
  periodLabel,
  useWithdrawals,
  type OwnerWithdrawal,
  type ProfitSummary,
  type WithdrawalPayload,
} from "../../../composables/useWithdrawals";
import { useToast } from "../../../composables/etc/useToast";
import { apiError, formatRupiah, toDateInput } from "../../../utils/format";

const props = defineProps<{
  visible: boolean;
  item: OwnerWithdrawal | null;
}>();
const emit = defineEmits<{ hide: [] }>();

const { withdrawals, getSummary, saveWithdrawal } = useWithdrawals();
const toast = useToast();

function emptyForm(): WithdrawalPayload {
  // Rekeningnya hampir selalu sama, jadi diisi dari penarikan terakhir.
  const last = withdrawals.value[0];
  return {
    date: toDateInput(),
    period: toDateInput().slice(0, 7),
    amount: 0,
    from_bank: last?.from_bank ?? "",
    from_number: last?.from_number ?? "",
    from_holder: last?.from_holder ?? "",
    to_bank: last?.to_bank ?? "",
    to_number: last?.to_number ?? "",
    to_holder: last?.to_holder ?? "",
    reference_no: "",
    proof_urls: [],
    notes: "",
  };
}

const form = reactive(emptyForm());
const amount = ref<number | null>(null);
const summary = ref<ProfitSummary | null>(null);
const errorMessage = ref("");
const isSubmitting = ref(false);

const periodOptions = computed(() => {
  const now = new Date();
  const periods = Array.from({ length: 24 }, (_, i) =>
    toDateInput(new Date(now.getFullYear(), now.getMonth() - i, 1)).slice(0, 7)
  );
  if (form.period && !periods.includes(form.period)) periods.push(form.period);
  return periods;
});

watch(
  () => props.visible,
  (visible) => {
    if (!visible) return;
    const item = props.item;
    Object.assign(form, emptyForm());
    if (item) {
      for (const key of Object.keys(form) as (keyof WithdrawalPayload)[])
        Object.assign(form, { [key]: item[key] });
      form.date = item.date.split("T")[0];
    }
    amount.value = item?.amount ?? null;
    errorMessage.value = "";
    loadSummary();
  }
);
watch(
  () => form.period,
  () => props.visible && loadSummary()
);

async function loadSummary() {
  const period = form.period;
  summary.value = null;
  try {
    const result = await getSummary(period, props.item?.id);
    if (form.period === period) summary.value = result;
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal menghitung laba");
  }
}

const maxAmount = computed(() =>
  summary.value
    ? Math.max(0, Math.min(summary.value.available, summary.value.balance))
    : 0
);
const overBalance = computed(
  () => !!summary.value && (amount.value ?? 0) > summary.value.balance
);
const overProfit = computed(
  () =>
    !overBalance.value &&
    !!summary.value &&
    (amount.value ?? 0) > summary.value.available
);

const accountGroups = [
  {
    title: "Rekening asal (kas usaha)",
    bank: "from_bank",
    number: "from_number",
    holder: "from_holder",
    required: false,
  },
  {
    title: "Rekening tujuan (owner)",
    bank: "to_bank",
    number: "to_number",
    holder: "to_holder",
    required: true,
  },
] as const;

const inputClass =
  "w-full px-4 py-2.5 bg-white border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
const labelClass = "block text-xs font-medium text-[#6B5D45] mb-1.5";

async function handleSubmit() {
  if (!amount.value) {
    errorMessage.value = "Isi jumlah yang ditransfer";
    return;
  }
  isSubmitting.value = true;
  errorMessage.value = "";
  try {
    await saveWithdrawal({ ...form, amount: amount.value }, props.item?.id);
    toast.success(
      props.item ? "Penarikan laba diperbarui" : "Penarikan laba dicatat"
    );
    emit("hide");
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal menyimpan penarikan");
  } finally {
    isSubmitting.value = false;
  }
}
</script>

<template>
  <ChildModalWrapper
    :visible="visible"
    :header-title="item ? `Edit ${item.document_no}` : 'Catat Penarikan Laba'"
    width-class="w-full max-w-2xl mx-4"
    @hide="emit('hide')">
    <form class="space-y-5" @submit.prevent="handleSubmit">
      <div class="grid sm:grid-cols-2 gap-4">
        <label>
          <span :class="labelClass">Laba bulan</span>
          <select v-model="form.period" :class="inputClass">
            <option v-for="p in periodOptions" :key="p" :value="p">
              {{ periodLabel(p) }}
            </option>
          </select>
        </label>
        <label>
          <span :class="labelClass">Tanggal transfer</span>
          <input v-model="form.date" type="date" required :class="inputClass" />
        </label>
      </div>

      <dl
        class="grid grid-cols-[1fr_auto] gap-y-1.5 p-4 rounded-lg bg-[#F5EFE3] text-sm text-[#6B5D45] [&>dd]:text-right">
        <template v-if="summary">
          <dt>Pemasukan {{ periodLabel(form.period) }}</dt>
          <dd>{{ formatRupiah(summary.income) }}</dd>
          <dt>Pengeluaran</dt>
          <dd>- {{ formatRupiah(summary.expense) }}</dd>
          <dt>Sudah ditarik untuk bulan ini</dt>
          <dd>- {{ formatRupiah(summary.withdrawn) }}</dd>
          <dt class="pt-1.5 border-t border-[#D9CBB0] font-semibold text-[#3A2E1F]">
            Sisa laba yang bisa diambil
          </dt>
          <dd
            class="pt-1.5 border-t border-[#D9CBB0] font-semibold"
            :class="summary.available > 0 ? 'text-[#4C8C5B]' : 'text-[#B23A32]'">
            {{ formatRupiah(summary.available) }}
          </dd>
          <dt>Saldo kas saat ini</dt>
          <dd>{{ formatRupiah(summary.balance) }}</dd>
        </template>
        <dt v-else>Menghitung laba...</dt>
      </dl>

      <div>
        <InputNumberComponent
          v-model="amount"
          label="Jumlah transfer"
          prefix="Rp"
          :max-fraction-digits="0"
          :error-message="
            overBalance ? 'Melebihi saldo kas, tidak bisa disimpan.' : ''
          "
          :info-message="
            overProfit
              ? 'Lebih besar dari sisa laba bulan ini. Masih bisa disimpan, tetapi yang terambil termasuk modal.'
              : ''
          " />
        <button
          v-if="maxAmount > 0 && amount !== maxAmount"
          type="button"
          class="mt-1.5 text-xs font-medium text-[#7A1F2B] hover:underline"
          @click="amount = maxAmount">
          Ambil semua ({{ formatRupiah(maxAmount) }})
        </button>
      </div>

      <fieldset v-for="group in accountGroups" :key="group.bank">
        <legend class="mb-2 text-sm font-semibold text-[#3A2E1F]">
          {{ group.title }}
        </legend>
        <div class="grid sm:grid-cols-3 gap-3">
          <label>
            <span :class="labelClass">Bank</span>
            <input
              v-model="form[group.bank]"
              required
              maxlength="60"
              :placeholder="group.required ? 'BCA' : 'BCA atau Kas Tunai'"
              :class="inputClass" />
          </label>
          <label>
            <span :class="labelClass">No. rekening</span>
            <input
              v-model="form[group.number]"
              :required="group.required"
              maxlength="40"
              inputmode="numeric"
              :class="inputClass" />
          </label>
          <label>
            <span :class="labelClass">Atas nama</span>
            <input
              v-model="form[group.holder]"
              :required="group.required"
              maxlength="100"
              :class="inputClass" />
          </label>
        </div>
      </fieldset>

      <label class="block">
        <span :class="labelClass">No. referensi transfer</span>
        <input
          v-model="form.reference_no"
          maxlength="100"
          placeholder="Opsional, dari bukti transfer bank"
          :class="inputClass" />
      </label>

      <PhotoPicker
        v-model="form.proof_urls"
        label="Bukti transfer dan dokumen pendukung (maks. 5 gambar)"
        :max="5" />

      <label class="block">
        <span :class="labelClass">Catatan</span>
        <textarea
          v-model="form.notes"
          rows="2"
          maxlength="1000"
          placeholder="Opsional"
          :class="inputClass"></textarea>
      </label>

      <p
        v-if="errorMessage"
        class="text-sm text-[#B23A32] bg-[#B23A32]/10 px-3 py-2 rounded-lg">
        {{ errorMessage }}
      </p>
      <button
        type="submit"
        :disabled="isSubmitting || overBalance"
        class="w-full py-2.5 bg-[#7A1F2B] text-white rounded-lg font-medium hover:bg-[#5F1621] transition disabled:opacity-50">
        {{ isSubmitting ? "Menyimpan..." : "Simpan" }}
      </button>
    </form>
  </ChildModalWrapper>
</template>
