<script setup lang="ts">
import { ref, computed } from "vue";
import { AlertTriangle, ShoppingCart, Wallet, X } from "lucide-vue-next";

export interface Reminder {
  key: string;
  commissionId?: number; // kosong untuk permintaan barang
  type: "deadline" | "payment" | "revision" | "request";
  title: string;
  message: string;
}

const props = defineProps<{ items: Reminder[] }>();
const emit = defineEmits<{ open: [item: Reminder] }>();

const VISIBLE_LIMIT = 5;
const dismissedKeys = ref<Set<string>>(new Set());
const showAll = ref(false);

const activeItems = computed(() =>
  props.items.filter((item) => !dismissedKeys.value.has(item.key))
);
const visibleItems = computed(() =>
  showAll.value ? activeItems.value : activeItems.value.slice(0, VISIBLE_LIMIT)
);

function dismiss(key: string) {
  dismissedKeys.value = new Set([...dismissedKeys.value, key]);
}

function dismissAll() {
  dismissedKeys.value = new Set(props.items.map((item) => item.key));
}
</script>

<template>
  <div
    v-if="activeItems.length > 0"
    class="bg-white border border-[#D9534F]/30 rounded-xl p-4 mb-8">
    <div class="flex items-center justify-between mb-3">
      <h3 class="text-sm font-semibold text-[#B23A32]">
        Pengingat ({{ activeItems.length }})
      </h3>
      <button
        v-if="activeItems.length > 1"
        type="button"
        @click="dismissAll"
        class="text-xs text-[#8A7A5C] hover:text-[#3A2E1F] transition">
        Tutup semua
      </button>
    </div>

    <ul class="space-y-2">
      <li
        v-for="item in visibleItems"
        :key="item.key"
        class="flex items-center justify-between gap-3 text-sm text-[#3A2E1F] rounded-lg px-3 py-2"
        :class="item.type === 'deadline' ? 'bg-[#D9534F]/5' : 'bg-[#C9A24B]/10'">
        <button
          type="button"
          @click="emit('open', item)"
          class="flex items-start gap-2 flex-1 text-left hover:underline">
          <AlertTriangle
            v-if="item.type === 'deadline'"
            :size="14"
            class="mt-0.5 shrink-0 text-[#B23A32]" />
          <ShoppingCart
            v-else-if="item.type === 'request'"
            :size="14"
            class="mt-0.5 shrink-0 text-[#8A6D1F]" />
          <Wallet v-else :size="14" class="mt-0.5 shrink-0 text-[#8A6D1F]" />
          <span>
            {{ item.title }} — <strong>{{ item.message }}</strong>
          </span>
        </button>
        <button
          type="button"
          @click="dismiss(item.key)"
          class="shrink-0 w-5 h-5 flex items-center justify-center rounded-full text-[#B23A32]/60 hover:text-[#B23A32] hover:bg-[#B23A32]/10 transition"
          aria-label="Tutup pengingat ini">
          <X :size="14" />
        </button>
      </li>
    </ul>

    <button
      v-if="activeItems.length > VISIBLE_LIMIT"
      type="button"
      @click="showAll = !showAll"
      class="mt-3 text-xs font-medium text-[#7A1F2B] hover:underline">
      {{
        showAll
          ? "Tampilkan sedikit"
          : `Tampilkan ${activeItems.length - VISIBLE_LIMIT} lainnya`
      }}
    </button>
  </div>
</template>
