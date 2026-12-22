<script setup lang="ts">
import ToastContainer from "./components/toast/toast-component.vue";
import ConfirmModal from "./components/modal/confirm-modal.vue";
</script>

<template>
  <div class="min-h-screen bg-[#F5EFE3]">
    <!-- key: form baru dan form edit memakai komponen yang sama, jadi harus
         dibuat ulang saat pindah di antara keduanya -->
    <router-view v-slot="{ Component, route }">
      <component :is="Component" :key="route.path" />
    </router-view>
    <ToastContainer />
    <ConfirmModal />
  </div>
</template>
