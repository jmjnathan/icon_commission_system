<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import {
  Brush,
  CalendarClock,
  Check,
  GripVertical,
  MessageSquare,
  Palette,
  Play,
  Undo2,
} from "lucide-vue-next";
import StepModal from "./step-modal.vue";
import { stageLabel } from "../../composables/commission/useProgress";
import {
  useWorkBoard,
  type BoardItem,
  type BoardOrder,
  type StepStatus,
} from "../../composables/commission/useWorkBoard";
import { useConfirm } from "../../composables/etc/useConfirm";
import { useToast } from "../../composables/etc/useToast";
import { useCommission } from "../../composables/commission/useCommission";
import { useAuth } from "../../composables/useAuth";
import { useUsers } from "../../composables/useUsers";
import {
  apiError,
  formatDate,
  formatQuantity,
  toDateInput,
} from "../../utils/format";
import { addOnLabel } from "../../utils/pricing";

const props = defineProps<{
  ownOnly?: string | null;
  // Admin hanya memantau; kartu digeser oleh pelukis.
  readOnly?: boolean;
}>();

const { orders, fetchOrders, startOrder, cancelStart, assignPainter, moveStep } = useWorkBoard();
const toast = useToast();
const { confirm } = useConfirm();
const isLoading = ref(true);
const errorMessage = ref("");

async function refresh() {
  try {
    await fetchOrders();
    errorMessage.value = "";
  } catch (err) {
    errorMessage.value = apiError(err, "Gagal memuat papan kerja");
  } finally {
    isLoading.value = false;
  }
}

// Pesanan baru dan revisi dari client bisa masuk kapan saja.
function handleVisibility() {
  if (document.visibilityState === "visible" && !drag.value && !isMoving.value)
    refresh();
}

let monitorTimer: number | undefined;

onMounted(() => {
  document.addEventListener("visibilitychange", handleVisibility);
  monitorTimer = window.setInterval(handleVisibility, 30000);
  refresh();
  if (props.readOnly)
    fetchUsers().catch((err) =>
      toast.error(apiError(err, "Gagal memuat daftar pelukis"))
    );
});
onUnmounted(() => {
  window.clearInterval(monitorTimer);
  document.removeEventListener("visibilitychange", handleVisibility);
  stopDrag();
});

// ===== Ikon yang dibuka =====
interface Work {
  order: BoardOrder;
  item: BoardItem;
}

// ===== Pembagian pelukis (admin) =====
const { users, nameOf, fetchAll: fetchUsers } = useUsers();
const { displayName } = useAuth();
const painterName = (username: string) =>
  username === props.ownOnly ? displayName.value : nameOf(username);
const UNASSIGNED = "";
// null berarti semua pelukis.
const painterFilter = ref<string | null>(null);

const allItems = computed(() => orders.value.flatMap((order) => order.items));
const painters = computed(() =>
  users.value
    .filter((user) => user.role === "painter")
    .map(({ username, name }) => ({
      username,
      name: name || username,
      count: allItems.value.filter((item) => item.painter === username).length,
    }))
);
const filters = computed(() => [
  { value: null, label: "Semua", count: allItems.value.length },
  {
    value: UNASSIGNED,
    label: "Belum dibagi",
    count: allItems.value.filter((item) => !item.painter).length,
  },
  ...painters.value.map((p) => ({
    value: p.username,
    label: p.name,
    count: p.count,
  })),
]);

const isAssigning = ref(false);
async function handleAssign(item: BoardItem, event: Event) {
  const select = event.target as HTMLSelectElement;
  // Disimpan dulu: render ulang mengembalikan select ke nilai lama.
  const painter = select.value;
  isAssigning.value = true;
  try {
    await assignPainter(item.id, painter);
    toast.success(
      painter
        ? `${item.saint} dibagikan ke ${painterName(painter)}`
        : `${item.saint} belum dibagi`
    );
    selectedId.value = item.id;
  } catch (err) {
    select.value = item.painter;
    toast.error(apiError(err, "Gagal membagi ikon"));
  } finally {
    isAssigning.value = false;
  }
  await refresh();
}

const isPending = (order: BoardOrder) => order.status === "pending";
// Papan kayu dicatat di tahap pertama saat pesanan dimulai.
const woodOf = (item: BoardItem) =>
  item.usages?.find((usage) => usage.step === "persiapan_media")?.product_name;

// Yang belum dimulai ditaruh setelah yang sedang dikerjakan.
const works = computed<Work[]>(() =>
  [...orders.value]
    .sort((a, b) => Number(isPending(a)) - Number(isPending(b)))
    .flatMap((order) => order.items.map((item) => ({ order, item })))
    .filter(
      ({ item }) =>
        painterFilter.value === null || item.painter === painterFilter.value
    )
);
const activeWorks = computed(() =>
  works.value.filter(({ order }) => !isPending(order))
);
const selectedId = ref<number | null>(null);
const current = computed(
  () => works.value.find((w) => w.item.id === selectedId.value) ?? works.value[0]
);

// Kartu baru bisa digeser setelah pesanannya dimulai.
const isLocked = computed(
  () => props.readOnly || (!!current.value && isPending(current.value.order))
);

async function handleStart(work: Work) {
  const confirmed = await confirm({
    title: "Mulai Kerjakan",
    message: `Mulai mengerjakan pesanan #${work.order.id} (${work.order.client_name})? Bahan pesanan ini langsung dikurangi dari stok gudang.`,
    confirmLabel: "Ya, Mulai",
  });
  if (!confirmed) return;

  selectedId.value = work.item.id;
  isMoving.value = true;
  try {
    await startOrder(work.order.id);
    toast.success(`Pesanan #${work.order.id} mulai dikerjakan`);
  } catch (err) {
    toast.error(apiError(err, "Gagal memulai pesanan"));
  } finally {
    isMoving.value = false;
  }
  await refresh();
}

// Pelukis hanya bisa membatalkan sebelum ada kartu yang dikerjakan; setelah itu
// lewat admin.
const canCancelStart = computed(() => {
  const order = current.value?.order;
  return order?.status === "in_progress" && (props.readOnly || order.is_untouched);
});
const { updateStatus } = useCommission();

async function handleCancelStart(order: BoardOrder) {
  const confirmed = await confirm({
    title: "Batal Mulai",
    message:
      `Kembalikan pesanan #${order.id} (${order.client_name}) ke Pending? Bahannya dikembalikan ke stok gudang.` +
      (order.is_untouched
        ? ""
        : " Sudah ada kartu yang dikerjakan. Kartunya tetap tersimpan, tapi terkunci sampai pelukis memulainya lagi."),
    confirmLabel: "Ya, Batalkan",
    danger: true,
  });
  if (!confirmed) return;

  isMoving.value = true;
  try {
    if (props.readOnly) await updateStatus(order.id, "pending");
    else await cancelStart(order.id);
    toast.success(`Pesanan #${order.id} kembali ke Pending`);
  } catch (err) {
    toast.error(apiError(err, "Gagal membatalkan"));
  } finally {
    isMoving.value = false;
  }
  await refresh();
}

function doneCount(item: BoardItem) {
  return item.steps.filter((s) => s.status === "done").length;
}

function openRevisions({ order, item }: Work) {
  return order.revisions.filter((r) => r.item_id === item.id && !r.done_at)
    .length;
}

function isLate(order: BoardOrder) {
  return toDateInput(new Date(order.deadline)) < toDateInput();
}

const summary = computed(() => {
  const deadlines = works.value.map(({ order }) => order.deadline).sort();
  return [
    { label: "Ikon dikerjakan", value: activeWorks.value.length, icon: Palette },
    {
      label: "Tahap berjalan",
      value: activeWorks.value.reduce(
        (sum, { item }) =>
          sum + item.steps.filter((s) => s.status === "in_progress").length,
        0
      ),
      icon: Brush,
    },
    {
      label: "Revisi menunggu",
      value: works.value.reduce((sum, work) => sum + openRevisions(work), 0),
      icon: MessageSquare,
    },
    {
      label: "Deadline terdekat",
      value: deadlines[0] ? formatDate(deadlines[0]) : "-",
      icon: CalendarClock,
    },
  ];
});

// ===== Kartu =====
const columns: { status: StepStatus; label: string; color: string }[] = [
  { status: "todo", label: "To Do", color: "#8A7A5C" },
  { status: "in_progress", label: "In Progress", color: "#3B6FA8" },
  { status: "done", label: "Done", color: "#4C8C5B" },
];

const cards = computed(() =>
  (current.value?.item.steps ?? []).map((s, index) => ({
    ...s,
    number: index + 1,
    usage: (current.value?.item.usages ?? [])
      .filter((usage) => usage.step === s.step)
      .map((usage) => `${formatQuantity(usage.quantity)} ${usage.unit}`)
      .join(" + "),
  }))
);

function cardsIn(status: StepStatus) {
  return cards.value.filter((card) => card.status === status);
}

const openedStep = ref<string | null>(null);
const isMoving = ref(false);

async function move(step: string, status: StepStatus) {
  const work = current.value;
  const target = work?.item.steps.find((s) => s.step === step);
  if (!work || !target || target.status === status || isMoving.value) return;

  // Jumlah lembarnya wajib dicatat, jadi langsung dibukakan isiannya.
  if (
    step === "gold_leaf" &&
    status === "done" &&
    !work.item.usages?.some((usage) => usage.step === "gold_leaf")
  ) {
    openedStep.value = step;
    toast.error("Isi dulu jumlah lembar gold leaf yang dipakai");
    return;
  }

  const previous = target.status;
  target.status = status;
  isMoving.value = true;
  try {
    await moveStep(work.item.id, step, status);
    if (step === "dikirim" && status === "done")
      toast.success(`${work.item.saint} ditandai sudah dikirim`);
  } catch (err) {
    target.status = previous;
    toast.error(apiError(err, "Gagal memindahkan kartu"));
  } finally {
    isMoving.value = false;
  }
  await refresh();
}

// ===== Geser kartu =====
// Dengan mouse kartu bisa ditarik dari mana saja; dengan sentuhan hanya dari
// pegangannya, supaya halaman tetap bisa digulir.
interface Drag {
  step: string;
  pointerId: number;
  startX: number;
  startY: number;
  x: number;
  y: number;
  active: boolean;
  over: StepStatus | null;
}

const drag = ref<Drag | null>(null);
let justDragged = false;

function startDrag(event: PointerEvent, step: string) {
  const target = event.target as HTMLElement;
  const onHandle = !!target.closest("[data-handle]");
  if (isLocked.value || event.button !== 0 || drag.value || target.closest("[data-action]")) return;
  if (event.pointerType !== "mouse" && !onHandle) return;

  justDragged = false;
  drag.value = {
    step,
    pointerId: event.pointerId,
    startX: event.clientX,
    startY: event.clientY,
    x: 0,
    y: 0,
    active: false,
    over: null,
  };
  window.addEventListener("pointermove", onDrag);
  window.addEventListener("pointerup", dropCard);
  window.addEventListener("pointercancel", stopDrag);
}

function onDrag(event: PointerEvent) {
  const d = drag.value;
  if (!d || event.pointerId !== d.pointerId) return;
  d.x = event.clientX - d.startX;
  d.y = event.clientY - d.startY;
  if (!d.active && Math.hypot(d.x, d.y) < 6) return;
  d.active = true;
  const column = document
    .elementFromPoint(event.clientX, event.clientY)
    ?.closest<HTMLElement>("[data-column]");
  d.over = (column?.dataset.column as StepStatus) ?? null;
}

function dropCard(event: PointerEvent) {
  const d = drag.value;
  if (!d || event.pointerId !== d.pointerId) return;
  stopDrag();
  if (!d.active) return;
  justDragged = true;
  if (d.over) move(d.step, d.over);
}

function stopDrag() {
  drag.value = null;
  window.removeEventListener("pointermove", onDrag);
  window.removeEventListener("pointerup", dropCard);
  window.removeEventListener("pointercancel", stopDrag);
}

function dragStyle(step: string) {
  const d = drag.value;
  if (!d?.active || d.step !== step) return undefined;
  return {
    transform: `translate(${d.x}px, ${d.y}px) rotate(2deg)`,
    pointerEvents: "none" as const,
    position: "relative" as const,
    zIndex: 30,
  };
}

function openCard(step: string) {
  // Klik yang muncul setelah menarik kartu bukan untuk membukanya.
  if (justDragged) {
    justDragged = false;
    return;
  }
  openedStep.value = step;
}
</script>

<template>
  <div class="text-[#3A2E1F]">
    <p v-if="isLoading" class="text-sm text-[#8A7A5C]">Memuat...</p>
    <p v-else-if="errorMessage" class="mb-4 text-sm text-[#B23A32]">
      {{ errorMessage }}
    </p>
    <div
      v-if="readOnly && !isLoading"
      class="flex flex-wrap gap-2 mb-5 text-sm">
      <button
        v-for="option in filters"
        :key="String(option.value)"
        type="button"
        :aria-pressed="painterFilter === option.value"
        class="px-4 py-2 rounded-lg border font-medium"
        :class="
          painterFilter === option.value
            ? 'bg-[#7A1F2B] border-[#7A1F2B] text-white'
            : 'bg-white border-[#D9CBB0] text-[#6B5D45] hover:bg-[#FAF6EC]'
        "
        @click="painterFilter = option.value">
        {{ option.label }} ({{ option.count }})
      </button>
    </div>
    <div
      v-if="!isLoading && !errorMessage && !current"
      class="flex flex-col items-center gap-3 px-6 py-14 bg-white border border-[#E5D9BF] rounded-xl text-center">
      <span class="p-4 rounded-full bg-[#C9A24B]/15 text-[#8A6D1F]">
        <Palette :size="28" />
      </span>
      <p class="font-semibold">
        {{ painterFilter === null ? "Belum ada pesanan" : "Tidak ada ikon di sini" }}
      </p>
      <p v-if="painterFilter === null" class="text-sm text-[#6B5D45]">
        Pesanan muncul di sini begitu dibuat atau disetujui admin.
      </p>
    </div>

    <div v-if="current" class="space-y-5">
      <dl class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div
          v-for="stat in summary"
          :key="stat.label"
          class="flex items-center gap-3 p-4 bg-white border border-[#E5D9BF] rounded-xl">
          <span
            class="hidden w-10 h-10 shrink-0 items-center justify-center rounded-lg bg-[#C9A24B]/15 text-[#8A6D1F] sm:flex">
            <component :is="stat.icon" :size="20" />
          </span>
          <div class="min-w-0">
            <dt class="text-xs text-[#6B5D45]">{{ stat.label }}</dt>
            <dd class="text-lg font-semibold">{{ stat.value }}</dd>
          </div>
        </div>
      </dl>

      <!-- Pilih ikon -->
      <div class="flex gap-3 overflow-x-auto pb-1">
        <button
          v-for="work in works"
          :key="work.item.id"
          type="button"
          @click="selectedId = work.item.id"
          :aria-pressed="work.item.id === current.item.id"
          class="w-56 shrink-0 p-3 text-left bg-white border rounded-xl transition"
          :class="
            work.item.id === current.item.id
              ? 'border-[#7A1F2B] ring-1 ring-[#7A1F2B]'
              : 'border-[#E5D9BF] hover:border-[#C9A24B]'
          ">
          <span class="flex justify-between gap-2 text-xs text-[#6B5D45]">
            <span class="truncate">
              #{{ work.order.id }} {{ work.order.client_name }}
            </span>
            <span
              class="shrink-0"
              :class="{ 'font-semibold text-[#B23A32]': isLate(work.order) }">
              {{ formatDate(work.order.deadline) }}
            </span>
          </span>
          <span class="block mt-1 truncate text-sm font-semibold">
            {{ work.item.saint }}
          </span>
          <span
            class="block mt-0.5 truncate text-xs"
            :class="work.item.painter ? 'text-[#6B5D45]' : 'font-semibold text-[#8A6D1F]'">
            {{ painterName(work.item.painter) || "Belum dibagi" }}
          </span>
          <span
            v-if="isPending(work.order)"
            class="inline-block mt-2 px-2 py-0.5 rounded-full text-xs font-medium"
            :class="
              work.order.waiting_payment
                ? 'bg-[#C9A24B]/20 text-[#8A6D1F]'
                : 'bg-[#4C8C5B]/15 text-[#3E744B]'
            ">
            {{ work.order.waiting_payment ? "Menunggu DP" : "Siap dikerjakan" }}
          </span>
          <span v-else class="flex items-center gap-2 mt-2 text-xs text-[#6B5D45]">
            <span class="flex-1 h-1.5 rounded-full bg-[#E5D9BF] overflow-hidden">
              <span
                class="block h-full bg-[#4C8C5B]"
                :style="{
                  width: `${
                    (doneCount(work.item) / work.item.steps.length) * 100
                  }%`,
                }"></span>
            </span>
            {{ doneCount(work.item) }}/{{ work.item.steps.length }}
            <span
              v-if="openRevisions(work)"
              class="flex items-center gap-1 font-semibold text-[#B23A32]">
              <MessageSquare :size="12" /> Revisi
            </span>
          </span>
        </button>
      </div>

      <!-- Keterangan ikon -->
      <section
        class="flex flex-wrap items-start gap-x-8 gap-y-3 p-4 bg-white border border-[#E5D9BF] rounded-xl text-sm">
        <div class="flex-1 min-w-60">
          <h2 class="font-semibold">{{ current.item.saint }}</h2>
          <p class="text-[#6B5D45]">
            {{ current.item.size }} · {{ current.item.material }} ·
            {{ current.item.style }}
          </p>
          <p v-if="addOnLabel(current.item)" class="font-medium">
            {{ addOnLabel(current.item) }}
          </p>
          <p v-if="woodOf(current.item)" class="text-[#6B5D45]">
            Papan dari gudang: {{ woodOf(current.item) }}
          </p>
          <p
            v-else-if="readOnly && !isPending(current.order)"
            class="text-[#8A6D1F]">
            Stok papan kayu tidak terpotong untuk ikon ini. Daftarkan papan dengan
            bahan dan ukuran yang sama di Product supaya pesanan berikutnya
            terpotong otomatis.
          </p>
          <p v-if="current.item.notes" class="italic text-[#8A7A5C]">
            {{ current.item.notes }}
          </p>
          <p v-if="current.order.notes" class="text-[#6B5D45]">
            Catatan pesanan: {{ current.order.notes }}
          </p>
          <p v-if="!readOnly && !current.item.painter" class="mt-1 text-[#8A6D1F]">
            Belum dibagi. Ikon ini jadi milikmu begitu kamu menggeser kartunya.
          </p>
        </div>
        <label v-if="readOnly" class="text-xs font-medium text-[#6B5D45]">
          Pelukis
          <select
            :key="current.item.id"
            :value="current.item.painter"
            :disabled="isAssigning"
            class="block mt-1.5 min-w-48 px-3 py-2.5 bg-white border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40"
            @change="handleAssign(current.item, $event)">
            <option value="">Belum dibagi</option>
            <option
              v-for="painter in painters"
              :key="painter.username"
              :value="painter.username">
              {{ painter.name }} ({{ painter.count }} ikon)
            </option>
          </select>
        </label>
        <div v-if="current.order.photo_urls.length" class="flex flex-wrap gap-2">
          <a
            v-for="url in current.order.photo_urls"
            :key="url"
            :href="url"
            target="_blank"
            rel="noopener">
            <img
              :src="url"
              alt="Foto referensi"
              class="w-16 h-16 rounded-lg object-cover border border-[#E5D9BF]" />
          </a>
        </div>
      </section>

      <section
        v-if="isPending(current.order)"
        class="flex flex-wrap items-center justify-between gap-4 p-4 border rounded-xl text-sm"
        :class="
          current.order.waiting_payment
            ? 'bg-[#C9A24B]/10 border-[#C9A24B]'
            : 'bg-[#4C8C5B]/10 border-[#4C8C5B]'
        ">
        <div class="flex-1 min-w-60">
          <p class="font-semibold">
            {{
              current.order.waiting_payment
                ? "Menunggu DP dari client"
                : "DP sudah masuk, siap dikerjakan"
            }}
          </p>
          <p class="text-[#6B5D45]">
            <template v-if="current.order.waiting_payment">
              Pesanan bisa dimulai setelah admin mencatat pembayarannya.
            </template>
            <template v-else-if="readOnly">
              Menunggu pelukis menekan Mulai Kerjakan.
            </template>
            <template v-else>
              Kartunya bisa digeser setelah pesanan dimulai.
            </template>
          </p>
        </div>
        <button
          v-if="!readOnly"
          type="button"
          :disabled="current.order.waiting_payment || isMoving"
          class="flex items-center gap-2 px-5 py-2.5 bg-[#7A1F2B] text-white font-medium rounded-lg hover:bg-[#5F1621] disabled:opacity-40 disabled:cursor-not-allowed"
          @click="handleStart(current)">
          <Play :size="16" /> Mulai Kerjakan
        </button>
      </section>

      <div
        v-if="canCancelStart"
        class="flex flex-wrap items-center justify-between gap-3 text-sm text-[#6B5D45]">
        <p>
          {{
            current.order.is_untouched
              ? "Pesanan sudah dimulai, belum ada kartu yang dikerjakan."
              : "Pesanan sedang dikerjakan."
          }}
        </p>
        <button
          type="button"
          :disabled="isMoving"
          class="flex items-center gap-2 px-4 py-2 bg-white border border-[#D9CBB0] text-[#B23A32] font-medium rounded-lg hover:bg-[#B23A32]/5 disabled:opacity-50"
          @click="handleCancelStart(current.order)">
          <Undo2 :size="16" /> Batal Mulai
        </button>
      </div>

      <!-- Papan -->
      <div
        class="flex gap-4 overflow-x-auto snap-x snap-mandatory md:grid md:grid-cols-3 md:items-start md:overflow-visible">
        <section
          v-for="column in columns"
          :key="column.status"
          :data-column="column.status"
          class="w-[80%] shrink-0 snap-center p-3 rounded-xl transition md:w-auto"
          :class="
            drag?.active && drag.over === column.status
              ? 'bg-[#C9A24B]/25'
              : 'bg-[#E5D9BF]/40'
          ">
          <h3 class="flex items-center gap-2 mb-3 text-sm font-semibold">
            <span
              class="w-2 h-2 rounded-full"
              :style="{ background: column.color }"></span>
            {{ column.label }}
            <span class="text-xs font-normal text-[#8A7A5C]">
              {{ cardsIn(column.status).length }}
            </span>
          </h3>
          <div class="space-y-2 min-h-24">
            <article
              v-for="card in cardsIn(column.status)"
              :key="card.step"
              :data-step="card.step"
              :style="dragStyle(card.step)"
              @pointerdown="startDrag($event, card.step)"
              class="p-3 bg-white border border-[#E5D9BF] rounded-lg shadow-sm"
              :class="{
                'select-none cursor-grab active:cursor-grabbing': !isLocked,
              }">
              <div class="flex items-start gap-2">
                <span
                  v-if="!isLocked"
                  data-handle
                  class="mt-0.5 text-[#B0A588] touch-none"
                  aria-hidden="true">
                  <GripVertical :size="16" />
                </span>
                <button
                  type="button"
                  @click="openCard(card.step)"
                  class="flex-1 text-left text-sm font-medium hover:text-[#7A1F2B]"
                  :class="{ 'cursor-[inherit]': !isLocked }">
                  <span class="text-[#8A7A5C]">{{ card.number }}.</span>
                  {{ stageLabel(card.step) }}
                  <span
                    v-if="card.usage"
                    class="block text-xs font-normal text-[#6B5D45]">
                    {{ card.usage }}
                  </span>
                  <span
                    v-if="card.step === 'revisi' && openRevisions(current)"
                    class="flex items-center gap-1 text-xs font-semibold text-[#B23A32]">
                    <MessageSquare :size="12" /> Ada permintaan revisi
                  </span>
                </button>
                <span v-if="!isLocked" data-action class="flex gap-1">
                  <button
                    v-if="card.status !== 'todo'"
                    type="button"
                    :disabled="isMoving"
                    @click="
                      move(
                        card.step,
                        card.status === 'done' ? 'in_progress' : 'todo'
                      )
                    "
                    :aria-label="`Kembalikan ${stageLabel(card.step)}`"
                    title="Kembalikan"
                    class="p-1.5 rounded-lg text-[#8A7A5C] hover:bg-[#E5D9BF]/60">
                    <Undo2 :size="16" />
                  </button>
                  <button
                    v-if="card.status !== 'done'"
                    type="button"
                    :disabled="isMoving"
                    @click="
                      move(
                        card.step,
                        card.status === 'todo' ? 'in_progress' : 'done'
                      )
                    "
                    :aria-label="`${
                      card.status === 'todo' ? 'Mulai' : 'Selesaikan'
                    } ${stageLabel(card.step)}`"
                    :title="card.status === 'todo' ? 'Mulai' : 'Selesai'"
                    class="p-1.5 rounded-lg text-white"
                    :class="
                      card.status === 'todo' ? 'bg-[#3B6FA8]' : 'bg-[#4C8C5B]'
                    ">
                    <Play v-if="card.status === 'todo'" :size="16" />
                    <Check v-else :size="16" />
                  </button>
                </span>
              </div>
            </article>
          </div>
        </section>
      </div>
      <p class="text-xs text-[#8A7A5C]">
        {{
          readOnly
            ? "Kartu digeser oleh pelukis. Klik kartu untuk melihat foto, pemakaian bahan, dan permintaan revisi."
            : "Klik kartu untuk mengunggah foto, mencatat gold leaf, atau melihat permintaan revisi."
        }}
      </p>
    </div>

    <StepModal
      v-if="current && openedStep"
      :key="`${current.item.id}-${openedStep}`"
      :order="current.order"
      :item="current.item"
      :step="openedStep"
      :own-only="ownOnly"
      :read-only="readOnly"
      @changed="refresh"
      @hide="openedStep = null" />
  </div>
</template>
