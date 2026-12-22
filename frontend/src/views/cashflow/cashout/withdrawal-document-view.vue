<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { ArrowLeft, Printer } from "lucide-vue-next";
import {
  accountLabel,
  periodLabel,
  useWithdrawals,
  type OwnerWithdrawal,
} from "../../../composables/useWithdrawals";
import { studio } from "../../../config/studio";
import { apiError, formatDate, formatRupiah } from "../../../utils/format";
import { terbilang } from "../../../utils/terbilang";
import logo from "../../../assets/logo.png";

const route = useRoute();
const { getWithdrawal } = useWithdrawals();
const item = ref<OwnerWithdrawal | null>(null);
const errorMessage = ref("");

onMounted(async () => {
  try {
    item.value = await getWithdrawal(Number(route.params.id));
    // Judul halaman menjadi nama file saat disimpan sebagai PDF.
    document.title = `${item.value.document_no} Penarikan Laba`;
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal memuat dokumen");
  }
});

function printDocument() {
  window.print();
}
</script>

<template>
  <div class="min-h-screen bg-[#F5EFE3] px-4 py-8 print:bg-white print:p-0">
    <p v-if="errorMessage" class="text-center text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>
    <p v-else-if="!item" class="text-center text-sm text-[#8A7A5C]">
      Memuat...
    </p>

    <template v-else>
      <div
        class="max-w-[210mm] mx-auto mb-4 flex items-center justify-between gap-4 print:hidden">
        <RouterLink
          to="/cashflow/cash-out?tab=penarikan"
          class="flex items-center gap-2 text-sm text-[#6B5D45] hover:text-[#3A2E1F]">
          <ArrowLeft :size="16" />
          Kembali
        </RouterLink>
        <button
          type="button"
          class="flex items-center gap-2 px-4 py-2 bg-[#7A1F2B] text-white text-sm font-medium rounded-lg hover:bg-[#5F1621] transition"
          @click="printDocument">
          <Printer :size="16" />
          Cetak / Simpan PDF
        </button>
      </div>

      <article
        class="max-w-[210mm] mx-auto bg-white p-6 sm:p-10 text-sm text-[#3A2E1F] shadow print:shadow-none print:p-0 print:max-w-none">
        <header
          class="flex flex-wrap items-start justify-between gap-4 pb-6 border-b-2 border-[#C9A24B]">
          <div class="flex items-center gap-4">
            <img :src="logo" alt="" class="w-16 h-16 rounded-full" />
            <div>
              <p class="font-serif text-xl font-semibold">{{ studio.name }}</p>
              <p class="text-xs italic text-[#8A7A5C]">{{ studio.tagline }}</p>
              <p v-if="studio.address" class="text-xs text-[#6B5D45]">
                {{ studio.address }}
              </p>
            </div>
          </div>
          <div class="sm:text-right">
            <h1 class="font-serif text-2xl font-semibold text-[#7A1F2B]">
              BUKTI PENARIKAN LABA
            </h1>
            <p class="font-medium">{{ item.document_no }}</p>
            <p class="text-xs text-[#6B5D45]">{{ formatDate(item.date) }}</p>
          </div>
        </header>

        <dl
          class="grid grid-cols-[8rem_1fr] sm:grid-cols-[11rem_1fr] gap-y-3 py-8 [&>dt]:text-[#6B5D45]">
          <dt>Jenis transaksi</dt>
          <dd>Transfer internal, pengambilan laba oleh owner</dd>
          <dt>Laba bulan</dt>
          <dd>{{ periodLabel(item.period) }}</dd>
          <dt>Rekening asal</dt>
          <dd>
            {{ accountLabel(item.from_bank, item.from_number, item.from_holder) }}
          </dd>
          <dt>Rekening tujuan</dt>
          <dd class="font-semibold">
            {{ accountLabel(item.to_bank, item.to_number, item.to_holder) }}
          </dd>
          <dt>No. referensi</dt>
          <dd>{{ item.reference_no || "-" }}</dd>
          <template v-if="item.notes">
            <dt>Catatan</dt>
            <dd class="whitespace-pre-line">{{ item.notes }}</dd>
          </template>
          <dt>Terbilang</dt>
          <dd class="italic first-letter:uppercase">
            {{ terbilang(item.amount) }}
          </dd>
          <dt class="self-center">Jumlah</dt>
          <dd>
            <span
              class="inline-block px-5 py-2 border-2 border-[#C9A24B] text-lg font-semibold">
              {{ formatRupiah(item.amount) }}
            </span>
          </dd>
        </dl>

        <section class="break-inside-avoid">
          <h2 class="pb-2 border-b border-[#E5D9BF] font-semibold">
            Perhitungan laba {{ periodLabel(item.period) }}
          </h2>
          <dl
            class="grid grid-cols-[1fr_auto] gap-y-1.5 pt-3 [&>dd]:text-right">
            <dt>Pemasukan yang diterima</dt>
            <dd>{{ formatRupiah(item.period_income) }}</dd>
            <dt>Pengeluaran</dt>
            <dd>- {{ formatRupiah(item.period_expense) }}</dd>
            <dt class="font-semibold">Laba bersih</dt>
            <dd class="font-semibold">
              {{ formatRupiah(item.period_income - item.period_expense) }}
            </dd>
            <dt>Sudah ditarik sebelumnya</dt>
            <dd>- {{ formatRupiah(item.withdrawn_earlier) }}</dd>
            <dt>Penarikan ini</dt>
            <dd>- {{ formatRupiah(item.amount) }}</dd>
            <dt class="pt-2 border-t border-[#C9A24B] font-semibold">
              Sisa laba di kas usaha
            </dt>
            <dd class="pt-2 border-t border-[#C9A24B] font-semibold">
              {{
                formatRupiah(
                  item.period_income -
                    item.period_expense -
                    item.withdrawn_earlier -
                    item.amount
                )
              }}
            </dd>
          </dl>
          <p class="mt-3 text-xs text-[#8A7A5C]">
            Dihitung dari kas yang tercatat saat dokumen ini terakhir disimpan.
          </p>
        </section>

        <footer
          class="grid grid-cols-2 gap-8 mt-12 text-center break-inside-avoid">
          <div>
            <p>Dicatat oleh,</p>
            <p class="mt-20 pt-1 border-t border-[#3A2E1F]">
              {{ item.created_username }}
            </p>
          </div>
          <div>
            <p>Diterima oleh,</p>
            <p class="mt-20 pt-1 border-t border-[#3A2E1F]">
              {{ item.to_holder }}
            </p>
          </div>
        </footer>

        <section
          v-if="item.proof_urls.length"
          class="mt-12 pt-6 border-t border-[#E5D9BF] print:break-before-page print:border-0">
          <h2 class="mb-4 font-semibold">Lampiran {{ item.document_no }}</h2>
          <div class="grid grid-cols-2 gap-4">
            <a
              v-for="(url, index) in item.proof_urls"
              :key="url"
              :href="url"
              target="_blank"
              rel="noopener"
              class="break-inside-avoid">
              <img
                :src="url"
                :alt="`Lampiran ${index + 1}`"
                class="w-full max-h-[120mm] object-contain border border-[#E5D9BF]" />
            </a>
          </div>
        </section>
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
