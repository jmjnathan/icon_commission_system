<script setup lang="ts">
import AppLayout from "../../components/layout/sidebar-app-layout.vue";
import PainterStock from "../../components/board/painter-stock.vue";
</script>

<template>
  <AppLayout>
    <h1 class="text-xl font-semibold text-[#3A2E1F]">Stok Barang</h1>
    <p class="mt-1 mb-5 max-w-2xl text-sm text-[#6B5D45]">
      Kurangi kuas, cat, pernis, lem, dan gesso di sini setelah dipakai. Kain,
      pengait, dan gold leaf berkurang dari papan kerja. Kalau ada yang habis,
      ajukan pembeliannya ke admin.
    </p>
    <PainterStock />
  </AppLayout>
</template>
