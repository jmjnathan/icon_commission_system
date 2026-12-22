<script setup lang="ts">
import {
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  ref,
  toRaw,
  watch,
} from "vue";
import { onBeforeRouteLeave } from "vue-router";
import {
  ArrowLeft,
  ExternalLink,
  Eye,
  EyeOff,
  GripVertical,
  Monitor,
  Plus,
  RotateCcw,
  Smartphone,
  Trash2,
} from "lucide-vue-next";
import EditorField from "./editor-field.vue";
import LinkList from "./link-list.vue";
import MediaPicker from "./media-picker.vue";
import MoveButtons from "./move-buttons.vue";
import SectionForm from "./section-form.vue";
import {
  isEmptySection,
  type SectionType,
  type SiteContent,
  type SiteSection,
} from "../../composables/site/useSite";
import {
  useSiteEditor,
  type EditorState,
  type SiteRevision,
} from "../../composables/site/useSiteEditor";
import { useConfirm } from "../../composables/etc/useConfirm";
import { useToast } from "../../composables/etc/useToast";
import { apiError } from "../../utils/format";
import {
  moveInList,
  newSection,
  sectionDefinitions,
  sectionName,
} from "../../utils/site-sections";
import { whatsappNumber } from "../../utils/whatsapp";

const editor = useSiteEditor();
const { confirm } = useConfirm();
const toast = useToast();

const content = ref<SiteContent | null>(null);
const state = ref<EditorState | null>(null);
const savedJson = ref("");
const loadError = ref("");
const isBusy = ref(false);

const isDirty = computed(
  () => !!content.value && JSON.stringify(content.value) !== savedJson.value
);

function applyState(next: EditorState) {
  state.value = next;
  content.value = next.content;
  savedJson.value = JSON.stringify(next.content);
}

onMounted(async () => {
  window.addEventListener("message", handleMessage);
  window.addEventListener("beforeunload", handleUnload);
  try {
    applyState(await editor.loadEditor());
  } catch (err) {
    loadError.value = apiError(err, "Gagal memuat landing page");
  }
});
onUnmounted(() => {
  window.removeEventListener("message", handleMessage);
  window.removeEventListener("beforeunload", handleUnload);
  resizeObserver.disconnect();
});

// ===== Simpan dan terbit =====
async function run(action: () => Promise<void>, fallback: string) {
  if (isBusy.value) return;
  isBusy.value = true;
  try {
    await action();
  } catch (err) {
    toast.error(apiError(err, fallback));
  } finally {
    isBusy.value = false;
  }
}

async function saveIfDirty() {
  if (!isDirty.value || !content.value || !state.value) return;
  const sent = JSON.stringify(content.value);
  const next = await editor.saveDraft(content.value, state.value.version);
  state.value = next;
  // Yang diketik selagi menyimpan tidak ditimpa jawaban server.
  if (JSON.stringify(content.value) === sent) applyState(next);
  else savedJson.value = sent;
}

const handleSave = () =>
  run(async () => {
    await saveIfDirty();
    toast.success("Draf tersimpan");
  }, "Gagal menyimpan draf");

const handlePublish = () =>
  run(async () => {
    await saveIfDirty();
    const next = await editor.publish(state.value!.version);
    state.value = next;
    toast.success("Landing page sudah terbit");
    if (activeTab.value === "history") await loadRevisions();
  }, "Gagal menerbitkan");

async function handleDiscard() {
  const confirmed = await confirm({
    title: "Buang Perubahan",
    message: "Draf kembali sama dengan halaman yang sedang tampil ke pengunjung.",
    confirmLabel: "Ya, Buang",
    danger: true,
  });
  if (!confirmed) return;
  run(async () => {
    applyState(await editor.discardDraft(state.value!.version));
    closeSection();
  }, "Gagal membuang perubahan");
}

function handleUnload(event: BeforeUnloadEvent) {
  if (isDirty.value) event.preventDefault();
}

onBeforeRouteLeave(async () => {
  if (!isDirty.value) return true;
  return confirm({
    title: "Perubahan Belum Disimpan",
    message: "Perubahan terakhir akan hilang kalau keluar sekarang.",
    confirmLabel: "Keluar",
    danger: true,
  });
});

const statusText = computed(() => {
  if (isDirty.value) return "Ada perubahan belum disimpan";
  return state.value?.has_changes ? "Draf belum terbit" : "Sudah terbit";
});

// ===== Panel =====
const tabs = [
  { key: "sections", label: "Bagian" },
  { key: "settings", label: "Pengaturan" },
  { key: "history", label: "Riwayat" },
] as const;
const activeTab = ref<(typeof tabs)[number]["key"]>("sections");
const selectedId = ref("");
const isAdding = ref(false);
const selected = computed(() =>
  content.value?.sections.find((section) => section.id === selectedId.value)
);

function openTab(tab: (typeof tabs)[number]["key"]) {
  activeTab.value = tab;
  closeSection();
  if (tab === "history")
    loadRevisions().catch((err) =>
      toast.error(apiError(err, "Gagal memuat riwayat"))
    );
}

function selectSection(id: string) {
  activeTab.value = "sections";
  isAdding.value = false;
  selectedId.value = id;
}

function closeSection() {
  selectedId.value = "";
  isAdding.value = false;
}

function addSection(type: SectionType) {
  const section = newSection(type);
  content.value!.sections.push(section);
  selectSection(section.id);
}

async function removeSection(section: SiteSection) {
  const confirmed = await confirm({
    title: "Hapus Bagian",
    message: `Hapus bagian "${sectionName(
      section
    )}" beserta isinya? Kalau hanya ingin tidak tampil, pakai tombol mata.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed || !content.value) return;
  content.value.sections = content.value.sections.filter(
    (item) => item.id !== section.id
  );
  // Menu yang menuju bagian ini tidak punya tujuan lagi.
  content.value.settings.menu = content.value.settings.menu.filter(
    (link) => link.url !== `#${section.id}`
  );
  closeSection();
}

const dragIndex = ref<number | null>(null);
function handleDragOver(index: number) {
  if (dragIndex.value === null || dragIndex.value === index) return;
  moveInList(content.value!.sections, dragIndex.value, index);
  dragIndex.value = index;
}

// ===== Riwayat =====
const revisions = ref<SiteRevision[]>([]);
async function loadRevisions() {
  revisions.value = await editor.loadRevisions();
}

async function handleRestore(revision: SiteRevision) {
  const confirmed = await confirm({
    title: "Pulihkan Versi",
    message:
      "Isi draf diganti dengan versi ini. Pengunjung baru melihatnya setelah Anda menerbitkan.",
    confirmLabel: "Pulihkan",
  });
  if (!confirmed) return;
  run(async () => {
    applyState(await editor.restoreRevision(revision.id, state.value!.version));
    toast.success("Versi lama dipulihkan ke draf");
  }, "Gagal memulihkan versi");
}

const formatTime = (value: string) =>
  new Date(value).toLocaleString("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  });

// ===== Pratinjau =====
const frame = ref<HTMLIFrameElement | null>(null);
const stage = ref<HTMLElement | null>(null);
const stageSize = ref({ width: 0, height: 0 });
const isPhone = ref(false);
const isFrameReady = ref(false);
// Hanya di layar kecil: panel dan pratinjau bergantian.
const showPreview = ref(false);

const resizeObserver = new ResizeObserver(([entry]) => {
  stageSize.value = {
    width: entry.contentRect.width,
    height: entry.contentRect.height,
  };
});
watch(stage, (element) => {
  resizeObserver.disconnect();
  if (element) resizeObserver.observe(element);
});

// Lebar asli dipertahankan lalu diperkecil, supaya susunannya sama dengan
// yang dilihat pengunjung.
const frameStyle = computed(() => {
  const { width, height } = stageSize.value;
  const frameWidth = isPhone.value ? 390 : Math.max(1280, width);
  const scale = Math.min(1, width / frameWidth);
  return {
    width: `${frameWidth}px`,
    height: `${scale ? height / scale : height}px`,
    transform: `scale(${scale})`,
  };
});

function sendPreview() {
  if (!isFrameReady.value || !content.value) return;
  frame.value?.contentWindow?.postMessage(
    {
      type: "site-content",
      content: JSON.parse(JSON.stringify(toRaw(content.value))),
      selected: selectedId.value,
    },
    location.origin
  );
}
watch([content, selectedId], () => nextTick(sendPreview), { deep: true });

function handleMessage(event: MessageEvent) {
  if (
    event.origin !== location.origin ||
    event.source !== frame.value?.contentWindow
  )
    return;
  if (event.data?.type === "site-ready") {
    isFrameReady.value = true;
    sendPreview();
  } else if (event.data?.type === "site-select") {
    showPreview.value = false;
    if (event.data.id === "settings") openTab("settings");
    else selectSection(event.data.id);
  }
}
</script>

<template>
  <div class="h-dvh flex flex-col bg-[#F5EFE3] text-[#3A2E1F]">
    <header
      class="shrink-0 flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-2.5 bg-[#0F1C2E] text-[#D9CBB0]">
      <RouterLink
        to="/dashboard"
        aria-label="Kembali ke dashboard"
        class="p-2 rounded-lg hover:bg-white/10">
        <ArrowLeft :size="18" />
      </RouterLink>
      <div class="mr-auto">
        <h1 class="text-sm font-semibold text-white">Landing Page</h1>
        <p v-if="state" class="text-xs" aria-live="polite">{{ statusText }}</p>
      </div>
      <div class="hidden md:flex rounded-lg bg-white/10 p-1">
        <button
          v-for="device in [
            { phone: false, label: 'Tampilan komputer', icon: Monitor },
            { phone: true, label: 'Tampilan HP', icon: Smartphone },
          ]"
          :key="device.label"
          type="button"
          :aria-label="device.label"
          :title="device.label"
          :aria-pressed="isPhone === device.phone"
          class="px-3 py-1.5 rounded-md"
          :class="{ 'bg-white/15 text-white': isPhone === device.phone }"
          @click="isPhone = device.phone">
          <component :is="device.icon" :size="16" />
        </button>
      </div>
      <button
        type="button"
        class="px-3 py-2 text-sm rounded-lg hover:bg-white/10 md:hidden"
        @click="showPreview = !showPreview">
        {{ showPreview ? "Edit" : "Pratinjau" }}
      </button>
      <a
        href="/"
        target="_blank"
        class="hidden sm:flex items-center gap-2 px-3 py-2 text-sm rounded-lg hover:bg-white/10">
        <ExternalLink :size="16" />
        Lihat situs
      </a>
      <button
        type="button"
        :disabled="!isDirty || isBusy"
        class="px-3 py-2 text-sm font-medium rounded-lg border border-white/25 hover:bg-white/10 disabled:opacity-40"
        @click="handleSave">
        Simpan Draf
      </button>
      <button
        type="button"
        :disabled="isBusy || !state || (!isDirty && !state.has_changes)"
        class="px-4 py-2 text-sm font-semibold rounded-lg bg-[#C9A24B] text-[#0F1C2E] hover:bg-[#D9B563] disabled:opacity-40"
        @click="handlePublish">
        Terbitkan
      </button>
    </header>

    <p v-if="loadError" class="p-8 text-sm text-[#B23A32]">{{ loadError }}</p>
    <p v-else-if="!content" class="p-8 text-sm text-[#8A7A5C]">Memuat...</p>

    <div v-else class="flex-1 min-h-0 flex">
      <aside
        class="w-full md:w-[380px] shrink-0 flex flex-col bg-white border-r border-[#E5D9BF]"
        :class="{ 'max-md:hidden': showPreview }">
        <div class="shrink-0 flex border-b border-[#E5D9BF]">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            class="flex-1 py-3 text-sm font-medium border-b-2 -mb-px"
            :class="
              activeTab === tab.key
                ? 'border-[#7A1F2B] text-[#7A1F2B]'
                : 'border-transparent text-[#8A7A5C] hover:text-[#3A2E1F]'
            "
            @click="openTab(tab.key)">
            {{ tab.label }}
          </button>
        </div>

        <div class="flex-1 overflow-y-auto p-4">
          <template v-if="activeTab === 'sections'">
            <template v-if="selected || isAdding">
              <button
                type="button"
                class="flex items-center gap-2 mb-4 text-sm text-[#6B5D45] hover:text-[#3A2E1F]"
                @click="closeSection">
                <ArrowLeft :size="16" />
                Semua bagian
              </button>
              <template v-if="selected">
                <div class="flex items-center justify-between gap-2 mb-5">
                  <h2 class="font-semibold">
                    {{ sectionDefinitions[selected.type].label }}
                  </h2>
                  <button
                    type="button"
                    class="flex items-center gap-1.5 px-2 py-1.5 text-sm text-[#B23A32] rounded-lg hover:bg-[#B23A32]/10"
                    @click="removeSection(selected)">
                    <Trash2 :size="15" />
                    Hapus
                  </button>
                </div>
                <SectionForm :key="selected.id" :section="selected" />
              </template>
              <ul v-else class="space-y-2">
                <li v-for="(definition, type) in sectionDefinitions" :key="type">
                  <button
                    type="button"
                    class="w-full px-4 py-3 text-left border border-[#E5D9BF] rounded-lg hover:border-[#C9A24B] hover:bg-[#FAF6EC]"
                    @click="addSection(type)">
                    <span class="block text-sm font-medium">
                      {{ definition.label }}
                    </span>
                    <span class="block text-xs text-[#8A7A5C]">
                      {{ definition.description }}
                    </span>
                  </button>
                </li>
              </ul>
            </template>

            <template v-else>
              <ul class="space-y-2">
                <li
                  v-for="(section, index) in content.sections"
                  :key="section.id"
                  draggable="true"
                  class="flex items-center border border-[#E5D9BF] rounded-lg bg-white hover:border-[#C9A24B]"
                  :class="{ 'opacity-50': dragIndex === index }"
                  @dragstart="dragIndex = index"
                  @dragover.prevent="handleDragOver(index)"
                  @drop.prevent
                  @dragend="dragIndex = null">
                  <GripVertical
                    :size="16"
                    class="ml-2 shrink-0 text-[#B0A588] cursor-grab" />
                  <button
                    type="button"
                    class="flex-1 min-w-0 px-2 py-2.5 text-left"
                    :class="{ 'opacity-50': section.hidden }"
                    @click="selectSection(section.id)">
                    <span class="block text-sm font-medium truncate">
                      {{ sectionDefinitions[section.type].label }}
                    </span>
                    <span class="block text-xs text-[#8A7A5C] truncate">
                      {{
                        section.hidden
                          ? "Disembunyikan"
                          : isEmptySection(section)
                          ? "Belum ada isi, belum tampil"
                          : section.title || section.text
                      }}
                    </span>
                  </button>
                  <button
                    type="button"
                    :aria-label="`${
                      section.hidden ? 'Tampilkan' : 'Sembunyikan'
                    } ${sectionDefinitions[section.type].label}`"
                    class="p-1.5 text-[#8A7A5C] rounded hover:bg-[#E5D9BF]/60"
                    @click="section.hidden = !section.hidden">
                    <EyeOff v-if="section.hidden" :size="16" />
                    <Eye v-else :size="16" />
                  </button>
                  <MoveButtons
                    :list="content.sections"
                    :index="index"
                    :name="sectionDefinitions[section.type].label" />
                </li>
              </ul>
              <button
                type="button"
                class="w-full flex items-center justify-center gap-2 mt-3 py-2.5 text-sm font-medium text-[#7A1F2B] rounded-lg border border-dashed border-[#7A1F2B]/50 hover:bg-[#7A1F2B]/5"
                @click="isAdding = true">
                <Plus :size="16" />
                Tambah bagian
              </button>
            </template>
          </template>

          <div v-else-if="activeTab === 'settings'" class="space-y-5">
            <EditorField
              v-model="content.settings.whatsapp"
              label="Nomor WhatsApp"
              kind="text"
              placeholder="08123456789"
              :hint="
                !content.settings.whatsapp
                  ? 'Tombol WhatsApp belum tampil sampai nomor ini diisi.'
                  : whatsappNumber(content.settings.whatsapp)
                  ? ''
                  : 'Nomor ini belum benar, tombolnya belum tampil.'
              " />
            <EditorField
              v-model="content.settings.whatsapp_message"
              label="Pesan awal WhatsApp"
              kind="text" />
            <EditorField
              :model-value="content.settings.order_label ?? ''"
              label="Tulisan tombol pemesanan"
              kind="text"
              placeholder="Order Now"
              @update:model-value="content.settings.order_label = String($event)" />
            <label class="flex items-start gap-2 text-sm text-[#3A2E1F]">
              <input
                v-model="content.settings.order_closed"
                type="checkbox"
                class="mt-0.5 accent-[#7A1F2B]" />
              Tutup pemesanan sementara (tombol dan formnya tidak tampil)
            </label>
            <EditorField
              v-model="content.settings.brand"
              label="Nama usaha"
              kind="text" />
            <EditorField
              v-model="content.settings.tagline"
              label="Slogan"
              kind="text" />
            <EditorField
              v-model="content.settings.logo"
              label="Logo"
              kind="image"
              hint="Kosong berarti memakai logo bawaan." />
            <LinkList
              title="Menu"
              add-label="Tambah menu"
              :links="content.settings.menu"
              :sections="content.sections" />
            <LinkList
              title="Media sosial"
              add-label="Tambah akun"
              :links="content.settings.socials" />
            <EditorField
              v-model="content.settings.footer_text"
              label="Tulisan di bagian bawah halaman"
              kind="text" />
            <EditorField
              v-model="content.settings.seo_title"
              label="Judul di Google dan tab browser"
              kind="text" />
            <EditorField
              v-model="content.settings.seo_description"
              label="Deskripsi di Google"
              kind="text" />
          </div>

          <template v-else>
            <button
              v-if="state?.has_changes || isDirty"
              type="button"
              class="w-full mb-4 py-2.5 text-sm font-medium text-[#B23A32] border border-[#B23A32]/40 rounded-lg hover:bg-[#B23A32]/5"
              @click="handleDiscard">
              Buang perubahan yang belum terbit
            </button>
            <ul class="space-y-2">
              <li
                v-for="(revision, index) in revisions"
                :key="revision.id"
                class="flex items-center justify-between gap-3 px-3 py-2.5 border border-[#E5D9BF] rounded-lg text-sm">
                <div>
                  <p>{{ formatTime(revision.created_at) }}</p>
                  <p class="text-xs text-[#8A7A5C]">
                    {{ revision.created_username || "Versi awal"
                    }}{{ index === 0 ? " · sedang tampil" : "" }}
                  </p>
                </div>
                <button
                  type="button"
                  class="flex items-center gap-1.5 px-2 py-1.5 text-[#7A1F2B] rounded-lg hover:bg-[#7A1F2B]/5"
                  @click="handleRestore(revision)">
                  <RotateCcw :size="14" />
                  Pulihkan
                </button>
              </li>
            </ul>
            <p class="mt-3 text-xs text-[#8A7A5C]">
              30 versi terakhir yang pernah terbit.
            </p>
          </template>
        </div>
      </aside>

      <div
        class="flex-1 min-w-0 p-3 lg:p-5"
        :class="{ 'max-md:hidden': !showPreview }">
        <div
          ref="stage"
          class="relative w-full h-full overflow-clip"
          :class="{ 'flex justify-center': isPhone }">
          <iframe
            ref="frame"
            src="/website/preview"
            title="Pratinjau landing page"
            class="shrink-0 bg-white shadow-lg"
            :class="isPhone ? 'origin-top' : 'origin-top-left'"
            :style="frameStyle"></iframe>
        </div>
      </div>
    </div>
    <MediaPicker />
  </div>
</template>
