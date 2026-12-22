<script setup lang="ts">
import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import WorkBoard from "../../../components/board/work-board.vue";
</script>

<template>
  <AppLayout>
    <h1 class="mb-5 text-xl font-semibold text-[#3A2E1F]">Papan Kerja</h1>
    <WorkBoard read-only />
  </AppLayout>
</template>
