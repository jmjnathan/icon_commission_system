<script setup lang="ts">
import { onMounted, ref } from "vue";
import { KeyRound, LogOut } from "lucide-vue-next";
import CommissionProgress from "../dashboard/modals/commission-progress.vue";
import ChangePasswordModal from "../../components/modal/change-password-modal.vue";
import api from "../../services/api";
import { useAuth } from "../../composables/useAuth";
import { apiError, formatDate, toDateInput } from "../../utils/format";
import { addOnLabel } from "../../utils/pricing";
import logo from "../../assets/logo.png";

interface PainterOrder {
  id: number;
  client_name: string;
  deadline: string;
  notes: string;
  items: {
    saint: string;
    size: string;
    material: string;
    style: string;
    notes: string;
    gold_leaf: boolean;
    raised_border: boolean;
  }[];
  photo_urls: string[];
}

const { logout } = useAuth();
const username = localStorage.getItem("username");

const orders = ref<PainterOrder[]>([]);
const isLoading = ref(true);
const errorMessage = ref("");
const showPassword = ref(false);

onMounted(async () => {
  try {
    const response = await api.get("/painter/orders");
    orders.value = response.data.data || [];
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal memuat pesanan");
  } finally {
    isLoading.value = false;
  }
});

function isLate(order: PainterOrder) {
  return toDateInput(new Date(order.deadline)) < toDateInput();
}
</script>

<template>
  <div class="min-h-screen bg-[#F5EFE3] text-[#3A2E1F]">
    <header class="bg-[#0F1C2E] text-[#D9CBB0]">
      <div class="max-w-2xl mx-auto px-4 py-3 flex items-center gap-3">
        <img :src="logo" alt="" class="w-9 h-9 rounded-full" />
        <span class="flex-1 min-w-0 truncate text-sm">{{ username }}</span>
        <button
          type="button"
          @click="showPassword = true"
          aria-label="Ganti Password"
          title="Ganti Password"
          class="p-2.5 rounded-lg hover:bg-white/10">
          <KeyRound :size="18" />
        </button>
        <button
          type="button"
          @click="logout"
          aria-label="Log Out"
          title="Log Out"
          class="p-2.5 rounded-lg hover:bg-white/10">
          <LogOut :size="18" />
        </button>
      </div>
    </header>

    <main class="max-w-2xl mx-auto px-4 py-6 space-y-5">
      <h1 class="text-xl font-semibold">Sedang Dikerjakan</h1>

      <p v-if="isLoading" class="text-sm text-[#8A7A5C]">Memuat...</p>
      <p v-else-if="errorMessage" class="text-sm text-[#B23A32]">
        {{ errorMessage }}
      </p>
      <p v-else-if="orders.length === 0" class="text-sm text-[#8A7A5C]">
        Belum ada pesanan yang sedang dikerjakan.
      </p>

      <article
        v-for="order in orders"
        :key="order.id"
        class="bg-white border border-[#E5D9BF] rounded-xl p-5 space-y-4">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h2 class="font-semibold">Pesanan #{{ order.id }}</h2>
            <p class="text-sm text-[#6B5D45]">{{ order.client_name }}</p>
          </div>
          <p
            class="text-sm text-right"
            :class="
              isLate(order) ? 'font-semibold text-[#B23A32]' : 'text-[#6B5D45]'
            ">
            {{ isLate(order) ? "Terlambat" : "Deadline" }}
            <span class="block">{{ formatDate(order.deadline) }}</span>
          </p>
        </div>

        <ul class="space-y-2 text-sm">
          <li v-for="(item, index) in order.items" :key="index">
            <span class="font-medium">{{ item.saint }}</span>
            <span class="block text-xs text-[#6B5D45]">
              {{ item.size }} · {{ item.material }} · {{ item.style }}
            </span>
            <span v-if="addOnLabel(item)" class="block text-xs font-medium">
              {{ addOnLabel(item) }}
            </span>
            <span v-if="item.notes" class="block text-xs italic text-[#8A7A5C]">
              {{ item.notes }}
            </span>
          </li>
        </ul>
        <p v-if="order.notes" class="text-sm text-[#6B5D45]">
          Catatan: {{ order.notes }}
        </p>

        <div v-if="order.photo_urls.length > 0">
          <p
            class="text-xs font-semibold text-[#8A7A5C] uppercase tracking-wide mb-2">
            Foto Referensi
          </p>
          <div class="flex flex-wrap gap-3">
            <a
              v-for="url in order.photo_urls"
              :key="url"
              :href="url"
              target="_blank"
              rel="noopener">
              <img
                :src="url"
                alt="Foto referensi"
                class="w-20 h-20 rounded-lg object-cover border border-[#E5D9BF]" />
            </a>
          </div>
        </div>

        <CommissionProgress
          :commission-id="order.id"
          status="in_progress"
          :own-only="username" />
      </article>
    </main>

    <ChangePasswordModal
      :visible="showPassword"
      @hide="showPassword = false" />
  </div>
</template>
