<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute } from "vue-router";
import { Check, ExternalLink } from "lucide-vue-next";
import api from "../../services/api";
import { studio } from "../../config/studio";
import { stageLabel } from "../../composables/commission/useProgress";
import { formatDate } from "../../utils/format";
import { cekResiLink } from "../../utils/tracking";
import logo from "../../assets/logo.png";

interface Tracking {
  id: number;
  client_name: string;
  status: string;
  order_date: string;
  deadline: string;
  items: { saint: string; size: string; style: string }[];
  progress: {
    id: number;
    stage: string;
    file_url: string;
    note: string;
    created_at: string;
  }[];
  courier: string;
  tracking_number: string;
  shipped_at: string | null;
}

const route = useRoute();
const order = ref<Tracking | null>(null);
const errorMessage = ref("");

async function load() {
  try {
    const response = await api.get(`/public/tracking/${route.params.token}`);
    order.value = response.data.data;
    errorMessage.value = "";
  } catch (err: any) {
    // Data lama tetap ditampilkan kalau hanya koneksinya yang putus.
    if (err.response?.status === 404) {
      order.value = null;
      errorMessage.value =
        "Link ini tidak berlaku lagi. Silakan hubungi studio untuk link baru.";
    } else if (!order.value) {
      errorMessage.value = "Halaman belum bisa dimuat. Coba lagi sebentar lagi.";
    }
  }
}

// Client sering membuka lagi tab yang sama untuk melihat kabar terbaru.
function handleVisibility() {
  if (document.visibilityState === "visible") load();
}

const robots = document.createElement("meta");
robots.name = "robots";
robots.content = "noindex";

onMounted(() => {
  document.title = `Pantau Pesanan — ${studio.name}`;
  document.head.append(robots);
  document.addEventListener("visibilitychange", handleVisibility);
  load();
});

onUnmounted(() => {
  robots.remove();
  document.removeEventListener("visibilitychange", handleVisibility);
});

const flow = ["pending", "in_progress", "completed", "delivered"];

const latestProgress = computed(() => {
  const list = order.value?.progress ?? [];
  return list[list.length - 1];
});

const steps = computed(() => {
  const current = flow.indexOf(order.value?.status ?? "");
  const details = [
    order.value ? `Dipesan ${formatDate(order.value.order_date)}` : "",
    current === 1 && latestProgress.value
      ? `Tahap ${stageLabel(latestProgress.value.stage)}`
      : current === 1
      ? "Sedang dilukis"
      : "",
    current === 2 ? "Menunggu dikirim" : "",
    order.value?.shipped_at
      ? `Dikirim ${formatDate(order.value.shipped_at)}`
      : "",
  ];
  return ["Pesanan diterima", "Dikerjakan", "Selesai dilukis", "Dikirim"].map(
    (label, index) => ({
      label,
      detail: details[index],
      done: index < current || current === flow.length - 1,
      active: index === current && current !== flow.length - 1,
    })
  );
});

const newestFirst = computed(() => [...(order.value?.progress ?? [])].reverse());
</script>

<template>
  <div class="min-h-screen bg-[#F5EFE3] px-4 py-8 text-[#3A2E1F]">
    <main class="max-w-xl mx-auto space-y-5">
      <header class="text-center">
        <img :src="logo" alt="" class="w-16 h-16 mx-auto rounded-full" />
        <p class="mt-2 font-serif text-xl font-semibold text-[#7A1F2B]">
          {{ studio.name }}
        </p>
      </header>

      <p
        v-if="errorMessage"
        class="bg-white border border-[#E5D9BF] rounded-xl p-6 text-center">
        {{ errorMessage }}
      </p>
      <p v-else-if="!order" class="text-center text-sm text-[#8A7A5C]">
        Memuat...
      </p>

      <template v-else>
        <section class="bg-white border border-[#E5D9BF] rounded-xl p-6">
          <h1 class="text-lg font-semibold">Pesanan #{{ order.id }}</h1>
          <p class="text-sm text-[#6B5D45]">Untuk {{ order.client_name }}</p>
          <ul class="mt-4 space-y-2 text-sm">
            <li v-for="(item, index) in order.items" :key="index">
              <span class="font-medium">{{ item.saint }}</span>
              <span class="block text-xs text-[#6B5D45]">
                {{ item.size }} · {{ item.style }}
              </span>
            </li>
          </ul>
          <p
            v-if="order.status === 'pending' || order.status === 'in_progress'"
            class="mt-4 text-sm text-[#6B5D45]">
            Perkiraan selesai
            <strong class="text-[#3A2E1F]">
              {{ formatDate(order.deadline) }}
            </strong>
          </p>
        </section>

        <section
          v-if="order.status === 'cancelled'"
          class="bg-white border border-[#B23A32]/40 rounded-xl p-6 text-center font-semibold text-[#B23A32]">
          Pesanan ini dibatalkan.
        </section>
        <section v-else class="bg-white border border-[#E5D9BF] rounded-xl p-6">
          <h2 class="mb-4 font-semibold">Status</h2>
          <ol>
            <li
              v-for="(step, index) in steps"
              :key="step.label"
              :aria-current="step.active ? 'step' : undefined"
              class="flex gap-4">
              <div class="flex flex-col items-center">
                <span
                  class="w-7 h-7 shrink-0 flex items-center justify-center rounded-full text-xs font-semibold"
                  :class="
                    step.done
                      ? 'bg-[#4C8C5B] text-white'
                      : step.active
                      ? 'bg-[#C9A24B] text-white ring-4 ring-[#C9A24B]/25'
                      : 'bg-[#E5D9BF] text-[#8A7A5C]'
                  ">
                  <Check v-if="step.done" :size="14" />
                  <template v-else>{{ index + 1 }}</template>
                </span>
                <span
                  v-if="index < steps.length - 1"
                  class="w-0.5 flex-1 min-h-6"
                  :class="step.done ? 'bg-[#4C8C5B]' : 'bg-[#E5D9BF]'"></span>
              </div>
              <div class="pb-5">
                <p
                  :class="
                    step.done || step.active
                      ? 'font-semibold'
                      : 'text-[#8A7A5C]'
                  ">
                  {{ step.label }}
                </p>
                <p v-if="step.detail" class="text-sm text-[#6B5D45]">
                  {{ step.detail }}
                </p>
              </div>
            </li>
          </ol>
        </section>

        <section
          v-if="
            order.status === 'delivered' &&
            (order.courier || order.tracking_number)
          "
          class="bg-white border border-[#E5D9BF] rounded-xl p-6">
          <h2 class="mb-3 font-semibold">Pengiriman</h2>
          <p class="text-sm">
            {{ order.courier }}
            <strong v-if="order.tracking_number" class="block text-base">
              {{ order.tracking_number }}
            </strong>
          </p>
          <template v-if="order.tracking_number">
            <a
              :href="cekResiLink(order.tracking_number)"
              target="_blank"
              rel="noopener noreferrer"
              class="mt-4 flex items-center justify-center gap-2 py-3 bg-[#7A1F2B] text-white font-medium rounded-lg hover:bg-[#5F1621] transition">
              <ExternalLink :size="16" />
              Lacak di cekresi.com
            </a>
            <p class="mt-2 text-xs text-center text-[#8A7A5C]">
              Nomor resi sudah terisi, tinggal tekan tombol cek di sana.
            </p>
          </template>
        </section>

        <section
          v-if="newestFirst.length > 0"
          class="bg-white border border-[#E5D9BF] rounded-xl p-6">
          <h2 class="mb-4 font-semibold">Foto Progres</h2>
          <div class="space-y-6">
            <figure v-for="photo in newestFirst" :key="photo.id">
              <a :href="photo.file_url" target="_blank" rel="noopener">
                <img
                  :src="photo.file_url"
                  :alt="`Progres ${stageLabel(photo.stage)}`"
                  loading="lazy"
                  class="w-full rounded-lg border border-[#E5D9BF]" />
              </a>
              <figcaption class="mt-2 text-sm">
                <span class="font-medium">{{ stageLabel(photo.stage) }}</span>
                <span class="text-[#8A7A5C]">
                  · {{ formatDate(photo.created_at) }}
                </span>
                <span v-if="photo.note" class="block break-words text-[#6B5D45]">
                  {{ photo.note }}
                </span>
              </figcaption>
            </figure>
          </div>
        </section>
      </template>
    </main>
  </div>
</template>
