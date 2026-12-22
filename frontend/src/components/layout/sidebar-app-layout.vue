<script setup lang="ts">
import { RouterLink, useRoute } from "vue-router";
import { useAuth } from "../../composables/useAuth";
import { useSidebar } from "../../composables/etc/useSidebar";
import { onMounted, ref } from "vue";
import {
  LayoutDashboard,
  Briefcase,
  User,
  Package,
  LogOut,
  Notebook,
  BriefcaseBusiness,
  Ruler,
  PaintBucket,
  PersonStanding,
  WarehouseIcon,
  ShoppingCartIcon,
  HandIcon,
  BoxesIcon,
  ChevronDown,
  PanelLeftClose,
  WalletIcon,
  UsersIcon,
  KeyRound,
} from "lucide-vue-next";
import ChangePasswordModal from "../modal/change-password-modal.vue";
import logo from "../../assets/logo.png";

const route = useRoute();
const showPassword = ref(false);

// Halaman turunan seperti form edit tetap menandai menu induknya.
function isActive(path: string) {
  return route.path === path || (path !== "/" && route.path.startsWith(`${path}/`));
}
const { logout } = useAuth();

const { isCollapsed, scrollTop, toggleSidebar, toggleGroup, isGroupOpen } =
  useSidebar();

const navRef = ref<HTMLElement | null>(null);

onMounted(() => {
  if (navRef.value) navRef.value.scrollTop = scrollTop.value;
});

const navItems = [{ name: "Dashboard", path: "/", icon: LayoutDashboard }];

const transactionItems = [
  { name: "Pemesanan", path: "/transaction/commissions", icon: Briefcase },
  {
    name: "Riwayat",
    path: "/transaction/history-transaction",
    icon: Notebook,
  },
  { name: "Client", path: "/transaction/clients", icon: User },
];

const cashflowItem = [
  {
    name: "Arus Kas Masuk",
    path: "/cashflow/cash-in",
    icon: WalletIcon,
  },
  {
    name: "Arus Kas Keluar",
    path: "/cashflow/cash-out",
    icon: BriefcaseBusiness,
  },
  {
    name: "Laporan Keuangan",
    path: "/cashflow/report",
    icon: BriefcaseBusiness,
  },
];

const inventoryItem = [
  {
    name: "Gudang",
    path: "/inventory/current-stock",
    icon: WarehouseIcon,
  },
];

const purchasingItem = [
  {
    name: "Pemesanan Bahan Baku",
    path: "/purchasing/purchase-order",
    icon: ShoppingCartIcon,
  },
  {
    name: "Penerimaan Barang",
    path: "/purchasing/receive-goods",
    icon: HandIcon,
  },
];

const masterItems = [
  { name: "Product", path: "/master/product", icon: BoxesIcon },
  { name: "Ukuran", path: "/master/size", icon: Ruler },
  { name: "Bahan Media", path: "/master/material", icon: Package },
  { name: "Component", path: "/master/material-components", icon: Package },
  { name: "Gaya Lukisan", path: "/master/styles", icon: PaintBucket },
  { name: "Objek Lukisan", path: "/master/saints", icon: PersonStanding },
];

const navGroups = [
  { label: "Navigasi", items: navItems },
  { label: "Transaksi", items: transactionItems },
  { label: "Arus Kas", items: cashflowItem },
  { label: "Pengadaan Stock", items: purchasingItem },
  { label: "Gudang", items: inventoryItem },
  { label: "Master Data", items: masterItems },
  {
    label: "Pengaturan",
    items: [{ name: "Pengguna", path: "/setting/users", icon: UsersIcon }],
  },
];
</script>

<template>
  <div class="min-h-screen flex bg-[#F5EFE3]">
    <!-- Sidebar -->
    <aside
      class="sidebar fixed top-0 left-0 h-screen bg-[#0F1C2E] text-[#D9CBB0] flex flex-col overflow-hidden print:hidden z-50 transition-[width] duration-300 ease-in-out"
      :class="isCollapsed ? 'w-16' : 'w-64'">
      <div
        class="relative shrink-0 pt-5 border-b border-white/10 flex items-start gap-3 transition-all duration-300 ease-in-out"
        :class="isCollapsed ? 'h-29 pl-3' : 'h-20 pl-4'">
        <img
          :src="logo"
          alt="Dominic's Art"
          class="w-10 h-10 object-contain shrink-0" />

        <div
          class="whitespace-nowrap transition-opacity duration-200"
          :class="{ 'opacity-0': isCollapsed }">
          <h1 class="text-[#C9A24B] font-bold text-lg leading-tight">
            DOMINIC'S ART
          </h1>
          <p class="mt-1 text-[11px] italic text-[#A6926A]">
            Sub Tutela Matris
          </p>
        </div>

        <button
          type="button"
          @click="toggleSidebar"
          :title="isCollapsed ? 'Buka sidebar' : 'Tutup sidebar'"
          :aria-label="isCollapsed ? 'Buka sidebar' : 'Tutup sidebar'"
          :aria-expanded="!isCollapsed"
          class="absolute p-1.5 rounded-lg text-[#B0A588] hover:bg-white/5 hover:text-[#D9CBB0] transition-all duration-300 ease-in-out"
          :class="isCollapsed ? 'top-18 right-4.25' : 'top-6 right-3'">
          <PanelLeftClose
            :size="18"
            class="transition-transform duration-300"
            :class="{ 'rotate-180': isCollapsed }" />
        </button>
      </div>

      <nav
        ref="navRef"
        @scroll="scrollTop = ($event.target as HTMLElement).scrollTop"
        class="sidebar-nav flex-1 overflow-y-auto overflow-x-hidden px-3 py-4 space-y-3">
        <div v-for="group in navGroups" :key="group.label">
          <button
            type="button"
            @click="toggleGroup(group.label)"
            :aria-expanded="isGroupOpen(group.label)"
            class="w-full flex items-center justify-between px-3 rounded-lg text-xs text-[#8A7A5C] font-medium uppercase tracking-wider whitespace-nowrap overflow-hidden hover:text-[#D9CBB0] transition-all duration-300 ease-in-out"
            :class="isCollapsed ? 'h-0 opacity-0 invisible' : 'h-8'">
            {{ group.label }}
            <ChevronDown
              :size="14"
              class="shrink-0 transition-transform duration-300"
              :class="{ '-rotate-90': !isGroupOpen(group.label) }" />
          </button>

          <div
            class="grid transition-all duration-300 ease-in-out"
            :class="
              isGroupOpen(group.label)
                ? 'grid-rows-[1fr]'
                : 'grid-rows-[0fr] opacity-0 invisible'
            ">
            <div class="min-h-0 overflow-hidden space-y-1">
              <RouterLink
                v-for="item in group.items"
                :key="item.path"
                :to="item.path"
                :title="isCollapsed ? item.name : undefined"
                :aria-label="item.name"
                class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm whitespace-nowrap overflow-hidden transition-colors"
                :class="
                  isActive(item.path)
                    ? 'bg-[#1E2E44] text-[#C9A24B] font-medium'
                    : 'text-[#B0A588] hover:bg-white/5 hover:text-[#D9CBB0]'
                ">
                <component :is="item.icon" :size="18" class="shrink-0" />
                <span
                  class="transition-opacity duration-200"
                  :class="{ 'opacity-0': isCollapsed }">
                  {{ item.name }}
                </span>
              </RouterLink>
            </div>
          </div>
        </div>
      </nav>

      <div class="shrink-0 px-3 py-4 border-t border-white/10">
        <button
          type="button"
          @click="showPassword = true"
          :title="isCollapsed ? 'Ganti Password' : undefined"
          aria-label="Ganti Password"
          class="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm whitespace-nowrap overflow-hidden text-[#B0A588] hover:bg-white/5 hover:text-[#D9CBB0] transition-colors">
          <KeyRound :size="18" class="shrink-0" />
          <span
            class="transition-opacity duration-200"
            :class="{ 'opacity-0': isCollapsed }">
            Ganti Password
          </span>
        </button>
        <button
          @click="logout"
          :title="isCollapsed ? 'Log Out' : undefined"
          aria-label="Log Out"
          class="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm whitespace-nowrap overflow-hidden text-[#B0A588] hover:bg-white/5 hover:text-[#D9CBB0] transition-colors">
          <LogOut :size="18" class="shrink-0" />
          <span
            class="transition-opacity duration-200"
            :class="{ 'opacity-0': isCollapsed }">
            Log Out
          </span>
        </button>
      </div>
    </aside>

    <!-- Main content -->
    <div
      class="flex-1 flex flex-col min-w-0 print:ml-0 transition-[margin] duration-300 ease-in-out"
      :class="isCollapsed ? 'ml-16' : 'ml-64'">
      <main class="flex-1 overflow-y-auto p-8">
        <slot />
      </main>
    </div>

    <ChangePasswordModal
      :visible="showPassword"
      @hide="showPassword = false" />
  </div>
</template>

<style scoped>
/* Tetap bisa di-scroll, hanya scrollbar-nya yang disembunyikan */
.sidebar-nav {
  scrollbar-width: none;
}
.sidebar-nav::-webkit-scrollbar {
  display: none;
}

@media (prefers-reduced-motion: reduce) {
  .sidebar,
  .sidebar :deep(*) {
    transition: none !important;
  }
}
</style>
