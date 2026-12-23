<script setup lang="ts">
import { RouterLink, useRoute } from "vue-router";
import { useAuth } from "../../composables/useAuth";
import { useSidebar } from "../../composables/etc/useSidebar";
import { computed, onMounted, onUnmounted, ref } from "vue";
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
  SquareKanban,
  Menu,
  ClipboardList,
  Globe,
  Inbox,
} from "lucide-vue-next";
import ChangePasswordModal from "../modal/change-password-modal.vue";
import logo from "../../assets/logo.png";
import { useOrderRequests } from "../../composables/useOrderRequests";

const route = useRoute();
const showPassword = ref(false);

// Halaman turunan seperti form edit tetap menandai menu induknya.
function isActive(path: string) {
  return (
    route.path === path ||
    (path !== "/pelukis" && route.path.startsWith(`${path}/`))
  );
}
const { logout, displayName, refreshName } = useAuth();

const sidebar = useSidebar();
const { scrollTop, toggleSidebar, toggleGroup } = sidebar;

// Di layar kecil sidebar jadi menu geser yang selalu tampil penuh.
const smallScreen = window.matchMedia("(max-width: 767px)");
const isSmall = ref(smallScreen.matches);
const isMenuOpen = ref(false);
const isCollapsed = computed(() => sidebar.isCollapsed.value && !isSmall.value);

function handleScreenChange() {
  isSmall.value = smallScreen.matches;
  isMenuOpen.value = false;
}

function handleEscape(event: KeyboardEvent) {
  if (event.key === "Escape") isMenuOpen.value = false;
}

// Saat sidebar mengecil judul grup tidak tampil, jadi semua ikon dimunculkan.
function isGroupOpen(label: string) {
  return isCollapsed.value || !sidebar.closedGroups.value.includes(label);
}

const navRef = ref<HTMLElement | null>(null);

onMounted(() => {
  if (navRef.value) navRef.value.scrollTop = scrollTop.value;
  smallScreen.addEventListener("change", handleScreenChange);
  window.addEventListener("keydown", handleEscape);
});

onUnmounted(() => {
  smallScreen.removeEventListener("change", handleScreenChange);
  window.removeEventListener("keydown", handleEscape);
});

const navItems = [{ name: "Dashboard", path: "/dashboard", icon: LayoutDashboard }];

const requestPath = "/transaction/requests";
const transactionItems = [
  { name: "Permintaan Pesanan", path: requestPath, icon: Inbox },
  { name: "Pemesanan", path: "/transaction/commissions", icon: Briefcase },
  { name: "Papan Kerja", path: "/transaction/board", icon: SquareKanban },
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
  // Component (/master/material-components) sengaja disembunyikan: kayu kini diatur di Product.
  { name: "Gaya Lukisan", path: "/master/styles", icon: PaintBucket },
  { name: "Objek Lukisan", path: "/master/saints", icon: PersonStanding },
];

const painterGroups = [
  {
    label: "Pekerjaan",
    items: [{ name: "Papan Kerja", path: "/pelukis", icon: SquareKanban }],
  },
  {
    label: "Gudang",
    items: [
      { name: "Stok Barang", path: "/pelukis/gudang", icon: WarehouseIcon },
      {
        name: "Permintaan Barang",
        path: "/pelukis/permintaan",
        icon: ClipboardList,
      },
    ],
  },
];

const adminGroups = [
  { label: "Navigasi", items: navItems },
  { label: "Transaksi", items: transactionItems },
  { label: "Arus Kas", items: cashflowItem },
  { label: "Pengadaan Stock", items: purchasingItem },
  { label: "Gudang", items: inventoryItem },
  { label: "Master Data", items: masterItems },
  {
    label: "Website",
    items: [{ name: "Landing Page", path: "/website", icon: Globe }],
  },
  {
    label: "Pengaturan",
    items: [{ name: "Pengguna", path: "/setting/users", icon: UsersIcon }],
  },
];

const isPainter = localStorage.getItem("role") === "painter";

// Jumlah permintaan baru dari website, diperiksa lagi tiap menit.
const { newCount, fetchCount } = useOrderRequests();
let countTimer: number | undefined;
onMounted(() => {
  if (isPainter) {
    refreshName().catch(() => {});
    return;
  }
  fetchCount();
  countTimer = window.setInterval(fetchCount, 60_000);
});
onUnmounted(() => window.clearInterval(countTimer));
const navGroups = isPainter ? painterGroups : adminGroups;
</script>

<template>
  <div class="min-h-screen flex bg-[#F5EFE3]">
    <header
      class="fixed top-0 inset-x-0 z-40 h-14 px-3 flex items-center gap-3 bg-[#0F1C2E] text-[#D9CBB0] md:hidden print:hidden">
      <button
        type="button"
        @click="isMenuOpen = true"
        aria-label="Buka menu"
        :aria-expanded="isMenuOpen"
        class="p-2.5 rounded-lg hover:bg-white/10">
        <Menu :size="20" />
      </button>
      <img :src="logo" alt="" class="w-8 h-8 object-contain" />
      <span class="font-bold text-[#C9A24B]">DOMINIC'S ART</span>
    </header>
    <div
      v-if="isMenuOpen"
      @click="isMenuOpen = false"
      class="fixed inset-0 z-40 bg-black/50 md:hidden"></div>

    <!-- Sidebar -->
    <aside
      :inert="isSmall && !isMenuOpen"
      class="sidebar fixed top-0 left-0 h-screen bg-[#0F1C2E] text-[#D9CBB0] flex flex-col overflow-hidden print:hidden z-50 transition-[width,transform] duration-300 ease-in-out"
      :class="[
        isCollapsed ? 'w-16' : 'w-64',
        { 'max-md:-translate-x-full': !isMenuOpen },
      ]">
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
          v-if="!isSmall"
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
                @click="isMenuOpen = false"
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
                <span
                  v-if="item.path === requestPath && newCount > 0"
                  :title="`${newCount} permintaan baru`"
                  class="min-w-5 h-5 px-1.5 flex items-center justify-center rounded-full bg-[#C9A24B] text-xs font-semibold text-[#0F1C2E]"
                  :class="isCollapsed ? 'absolute ml-4 -mt-4 scale-75' : 'ml-auto'">
                  {{ newCount }}
                </span>
              </RouterLink>
            </div>
          </div>
        </div>
      </nav>

      <div class="shrink-0 px-3 py-4 border-t border-white/10">
        <div
          v-if="isPainter"
          :title="isCollapsed ? displayName : undefined"
          class="flex items-center gap-3 px-1 pb-3 whitespace-nowrap overflow-hidden">
          <span
            class="w-8 h-8 shrink-0 flex items-center justify-center rounded-full bg-[#C9A24B] text-sm font-semibold text-white">
            {{ displayName.charAt(0).toUpperCase() }}
          </span>
          <span
            class="min-w-0 transition-opacity duration-200"
            :class="{ 'opacity-0': isCollapsed }">
            <span class="block truncate text-sm font-medium">{{ displayName }}</span>
            <span class="block text-xs text-[#A6926A]">Pelukis</span>
          </span>
        </div>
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
      :class="isCollapsed ? 'md:ml-16' : 'md:ml-64'">
      <main
        class="flex-1 overflow-y-auto p-4 pt-18 md:p-8 print:p-0">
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
