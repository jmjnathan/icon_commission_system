<script setup lang="ts">
import AppLayout from "../../components/layout/sidebar-app-layout.vue";
import WorkBoard from "../../components/board/work-board.vue";
import { useAuth } from "../../composables/useAuth";

const { displayName } = useAuth();
const username = localStorage.getItem("username");
</script>

<template>
  <AppLayout>
    <h1 class="text-xl font-semibold text-[#3A2E1F]">
      Selamat datang, {{ displayName }}
    </h1>
    <p class="mt-1 mb-5 text-sm text-[#6B5D45]">
      Geser kartu sesuai tahap yang sedang kamu kerjakan.
    </p>
    <WorkBoard :own-only="username" />
  </AppLayout>
</template>
