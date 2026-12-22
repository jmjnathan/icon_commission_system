<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useOrderRequests } from "../../composables/useOrderRequests";
import { formatDate } from "../../utils/format";

const { requests, fetchRequests } = useOrderRequests();
// Gagal memuat di sini tidak mengganggu dashboard; menunya tetap bisa dibuka.
onMounted(() => fetchRequests().catch(() => {}));

const fresh = computed(() => requests.value.filter((r) => r.status === "new"));
</script>

<template>
  <section
    v-if="fresh.length > 0"
    class="mb-4 bg-white border border-[#C9A24B] rounded-xl p-5 text-sm text-[#3A2E1F]">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-base font-semibold">
        Permintaan pesanan dari website ({{ fresh.length }})
      </h2>
      <RouterLink
        to="/transaction/requests"
        class="font-medium text-[#7A1F2B] hover:underline">
        Lihat semua
      </RouterLink>
    </div>
    <ul class="mt-3 divide-y divide-[#E5D9BF]">
      <li
        v-for="request in fresh.slice(0, 5)"
        :key="request.id"
        class="flex flex-wrap items-center justify-between gap-3 py-3">
        <div class="min-w-0 break-words">
          <p class="font-medium">{{ request.name }} · {{ request.phone }}</p>
          <p class="text-[#6B5D45]">
            {{ request.items.map((item) => item.subject).join(", ") }} ·
            {{ formatDate(request.created_at) }}
          </p>
        </div>
        <RouterLink
          :to="`/transaction/commissions/create?permintaan=${request.id}`"
          class="px-4 py-2 bg-[#7A1F2B] text-white font-medium rounded-lg hover:bg-[#5F1621]">
          Verifikasi
        </RouterLink>
      </li>
    </ul>
  </section>
</template>
