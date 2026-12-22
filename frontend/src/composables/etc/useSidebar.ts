import { ref, watch } from "vue";

const STORAGE_KEY = "sidebar";

function loadState(): { collapsed?: boolean; closedGroups?: string[] } {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) || "{}") || {};
  } catch {
    return {};
  }
}

const saved = loadState();

// Layout dibuat ulang di tiap halaman, jadi state-nya disimpan di luar komponen.
const isCollapsed = ref(saved.collapsed ?? false);
const closedGroups = ref<string[]>(saved.closedGroups ?? []);
const scrollTop = ref(0);

watch([isCollapsed, closedGroups], () => {
  localStorage.setItem(
    STORAGE_KEY,
    JSON.stringify({
      collapsed: isCollapsed.value,
      closedGroups: closedGroups.value,
    })
  );
});

export function useSidebar() {
  function toggleSidebar() {
    isCollapsed.value = !isCollapsed.value;
  }

  function toggleGroup(label: string) {
    closedGroups.value = closedGroups.value.includes(label)
      ? closedGroups.value.filter((g) => g !== label)
      : [...closedGroups.value, label];
  }

  // Saat sidebar mengecil judul grup tidak tampil, jadi semua ikon dimunculkan.
  function isGroupOpen(label: string) {
    return isCollapsed.value || !closedGroups.value.includes(label);
  }

  return { isCollapsed, scrollTop, toggleSidebar, toggleGroup, isGroupOpen };
}
