<script setup lang="ts">
import { addOnLabel, priceLines } from "../../../utils/pricing";
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { Printer } from "lucide-vue-next";
import {
  useCommission,
  type Commission,
} from "../../../composables/commission/useCommission";
import { studio } from "../../../config/studio";
import { apiError, formatDate, formatRupiah } from "../../../utils/format";
import { remainingAmount, totalPaid } from "../../../utils/payment";
import { terbilang } from "../../../utils/terbilang";
import logo from "../../../assets/logo.png";

// Satu halaman untuk dua dokumen: invoice, atau kuitansi kalau ada paymentId.
const route = useRoute();
const paymentId = route.params.paymentId
  ? Number(route.params.paymentId)
  : null;

const { getById } = useCommission();
const commission = ref<Commission | null>(null);
const errorMessage = ref("");

const payment = computed(() =>
  commission.value?.payments?.find((p) => p.id === paymentId)
);

const pad = (id: number) => String(id).padStart(5, "0");
const documentNo = computed(() =>
  paymentId === null
    ? `INV-${pad(commission.value?.id ?? 0)}`
    : `KW-${pad(paymentId)}`
);

onMounted(async () => {
  try {
    const data = await getById(Number(route.params.id));
    commission.value = data;
    if (paymentId !== null && !payment.value) {
      errorMessage.value = "Pembayaran tidak ditemukan";
      return;
    }
    // Judul halaman menjadi nama file saat disimpan sebagai PDF.
    document.title = `${documentNo.value} ${data.client?.name ?? ""}`.trim();
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal memuat dokumen");
  }
});

const discount = computed(() => {
  const c = commission.value;
  return c ? c.subtotal + c.revision_fee - c.total_price : 0;
});
const paidRevisions = computed(
  () => commission.value?.revisions?.filter((r) => r.fee).length ?? 0
);

const clientAddress = computed(() => {
  const client = commission.value?.client;
  return [client?.address, client?.city, client?.province, client?.postal_code]
    .filter(Boolean)
    .join(", ");
});

const paymentTypeLabel: Record<string, string> = {
  dp: "Uang muka (DP)",
  cicilan: "Cicilan",
  pelunasan: "Pelunasan",
};

const iconNames = computed(() =>
  (commission.value?.items ?? [])
    .map((item) => item.saint?.name)
    .filter(Boolean)
    .join(", ")
);

function printDocument() {
  window.print();
}
</script>

<template>
  <div class="min-h-screen bg-[#F5EFE3] py-8 print:bg-white print:p-0">
    <p v-if="errorMessage" class="text-center text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>
    <p v-else-if="!commission" class="text-center text-sm text-[#8A7A5C]">
      Memuat...
    </p>

    <template v-else>
      <div
        class="max-w-[210mm] mx-auto mb-4 flex items-center justify-between gap-4 print:hidden">
        <p class="text-sm text-[#6B5D45]">
          Untuk menyimpan PDF, klik Cetak lalu pilih tujuan "Simpan sebagai
          PDF".
        </p>
        <button
          type="button"
          @click="printDocument"
          class="flex items-center gap-2 px-4 py-2 bg-[#7A1F2B] text-white text-sm font-medium rounded-lg hover:bg-[#5F1621] transition">
          <Printer :size="16" />
          Cetak
        </button>
      </div>

      <article
        class="max-w-[210mm] mx-auto bg-white p-10 text-sm text-[#3A2E1F] shadow print:shadow-none print:p-0 print:max-w-none">
        <header
          class="flex items-start justify-between pb-6 border-b-2 border-[#C9A24B]">
          <div class="flex items-center gap-4">
            <img :src="logo" alt="" class="w-16 h-16 rounded-full" />
            <div>
              <p class="font-serif text-xl font-semibold">{{ studio.name }}</p>
              <p class="text-xs italic text-[#8A7A5C]">{{ studio.tagline }}</p>
              <p v-if="studio.address" class="text-xs text-[#6B5D45]">
                {{ studio.address }}
              </p>
              <p v-if="studio.phone" class="text-xs text-[#6B5D45]">
                {{ studio.phone }}
              </p>
            </div>
          </div>
          <div class="text-right">
            <h1 class="font-serif text-2xl font-semibold text-[#7A1F2B]">
              {{ payment ? "KUITANSI" : "INVOICE" }}
            </h1>
            <p class="font-medium">{{ documentNo }}</p>
            <p class="text-xs text-[#6B5D45]">
              {{ formatDate(payment?.paid_at ?? commission.order_date) }}
            </p>
          </div>
        </header>

        <p
          v-if="commission.status === 'cancelled'"
          class="mt-6 px-4 py-2 border border-[#B23A32] text-[#B23A32] font-semibold text-center">
          PESANAN DIBATALKAN
        </p>

        <!-- KUITANSI -->
        <dl
          v-if="payment"
          class="grid grid-cols-[11rem_1fr] gap-y-3 py-8 leading-relaxed">
          <dt class="text-[#6B5D45]">Sudah terima dari</dt>
          <dd class="font-semibold">{{ commission.client?.name }}</dd>
          <dt class="text-[#6B5D45]">Uang sejumlah</dt>
          <dd class="italic first-letter:uppercase">
            {{ terbilang(payment.amount) }}
          </dd>
          <dt class="text-[#6B5D45]">Untuk pembayaran</dt>
          <dd>
            {{ paymentTypeLabel[payment.payment_type] ?? payment.payment_type }}
            pesanan ikon #{{ commission.id }}
            <template v-if="iconNames">({{ iconNames }})</template>
          </dd>
          <dt class="text-[#6B5D45]">Metode</dt>
          <dd>{{ payment.method }}</dd>
          <template v-if="payment.notes">
            <dt class="text-[#6B5D45]">Catatan</dt>
            <dd>{{ payment.notes }}</dd>
          </template>
          <dt class="self-center text-[#6B5D45]">Jumlah</dt>
          <dd>
            <span
              class="inline-block px-5 py-2 border-2 border-[#C9A24B] text-lg font-semibold">
              {{ formatRupiah(payment.amount) }}
            </span>
          </dd>
        </dl>

        <!-- INVOICE -->
        <template v-else>
          <div class="flex justify-between gap-8 py-6">
            <div>
              <p class="text-xs text-[#8A7A5C]">Ditagihkan kepada</p>
              <p class="font-semibold">{{ commission.client?.name }}</p>
              <p v-if="clientAddress" class="max-w-xs text-[#6B5D45]">
                {{ clientAddress }}
              </p>
              <p v-if="commission.client?.phone" class="text-[#6B5D45]">
                {{ commission.client.phone }}
              </p>
            </div>
            <div class="text-right">
              <p class="text-xs text-[#8A7A5C]">Perkiraan selesai</p>
              <p>{{ formatDate(commission.deadline) }}</p>
            </div>
          </div>

          <table class="w-full">
            <thead>
              <tr
                class="border-y border-[#E5D9BF] text-left text-xs text-[#8A6D1F]">
                <th class="py-2 w-8">No</th>
                <th class="py-2">Ikon</th>
                <th class="py-2 text-right">Harga</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(item, index) in commission.items"
                :key="item.id"
                class="border-b border-[#E5D9BF] align-top break-inside-avoid">
                <td class="py-3">{{ index + 1 }}</td>
                <td class="py-3">
                  <p class="font-medium">{{ item.saint?.name }}</p>
                  <p class="text-xs text-[#6B5D45]">
                    {{ item.size?.name }} ({{ item.size?.size }}) ·
                    {{ item.material?.name }} · {{ item.style?.name }}
                  </p>
                  <dl
                    v-if="priceLines(item)"
                    class="mt-1.5 grid grid-cols-[1fr_auto] gap-x-6 gap-y-0.5 max-w-sm text-xs text-[#6B5D45]">
                    <template
                      v-for="line in priceLines(item)"
                      :key="line.label">
                      <dt>{{ line.label }}</dt>
                      <dd class="text-right whitespace-nowrap">
                        {{
                          line.amount > 0 ? formatRupiah(line.amount) : "Gratis"
                        }}
                      </dd>
                    </template>
                  </dl>
                  <p
                    v-else-if="addOnLabel(item)"
                    class="text-xs text-[#6B5D45]">
                    Termasuk {{ addOnLabel(item) }}
                  </p>
                </td>
                <td class="py-3 text-right font-medium whitespace-nowrap">
                  {{ formatRupiah(item.price) }}
                </td>
              </tr>
            </tbody>
          </table>

          <div class="flex justify-end pt-4 break-inside-avoid">
            <dl class="grid grid-cols-2 gap-y-1 w-80 [&>dd]:text-right">
              <template v-if="discount > 0 || commission.revision_fee > 0">
                <dt>Subtotal</dt>
                <dd>{{ formatRupiah(commission.subtotal) }}</dd>
                <template v-if="discount > 0">
                  <dt>Diskon</dt>
                  <dd>- {{ formatRupiah(discount) }}</dd>
                </template>
                <template v-if="commission.revision_fee > 0">
                  <dt>Biaya revisi ({{ paidRevisions }}x)</dt>
                  <dd>{{ formatRupiah(commission.revision_fee) }}</dd>
                </template>
              </template>
              <dt class="font-semibold">Total</dt>
              <dd class="font-semibold">
                {{ formatRupiah(commission.total_price) }}
              </dd>
              <template v-for="p in commission.payments" :key="p.id">
                <dt class="text-[#6B5D45]">
                  Dibayar {{ formatDate(p.paid_at) }}
                </dt>
                <dd class="text-[#6B5D45]">- {{ formatRupiah(p.amount) }}</dd>
              </template>
              <dt
                class="mt-1 pt-2 border-t-2 border-[#C9A24B] text-base font-semibold">
                {{ remainingAmount(commission) > 0 ? "Sisa tagihan" : "Status" }}
              </dt>
              <dd
                class="mt-1 pt-2 border-t-2 border-[#C9A24B] text-base font-semibold">
                {{
                  remainingAmount(commission) > 0
                    ? formatRupiah(remainingAmount(commission))
                    : totalPaid(commission) > 0
                    ? "LUNAS"
                    : "Tidak ada tagihan"
                }}
              </dd>
            </dl>
          </div>

          <div
            v-if="
              studio.bankAccounts.length > 0 && remainingAmount(commission) > 0
            "
            class="mt-8 break-inside-avoid">
            <p class="text-xs text-[#8A7A5C]">Pembayaran ke rekening</p>
            <p v-for="account in studio.bankAccounts" :key="account">
              {{ account }}
            </p>
          </div>
        </template>

        <footer class="flex justify-end mt-10 break-inside-avoid">
          <div class="w-56 text-center">
            <p>Hormat kami,</p>
            <p class="mt-20 pt-1 border-t border-[#3A2E1F]">{{ studio.name }}</p>
          </div>
        </footer>
      </article>
    </template>
  </div>
</template>

<style>
@page {
  size: A4;
  margin: 15mm;
}
</style>
