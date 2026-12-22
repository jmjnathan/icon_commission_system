<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Plus, Trash2, ArrowLeft } from "lucide-vue-next";

import AppLayout from "../../../components/layout/sidebar-app-layout.vue";
import SearchableSelect from "../../../components/input-text/serchable-select.vue";
import InputText from "../../../components/input-text/input-text-component.vue";
import MoneyInput from "../../../components/input-text/money-input.vue";
import InputNumber from "../../../components/input-text/input-number-component.vue";
import PhotoPicker from "../../../components/upload-file/upload-photo.vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";

import { useCommission } from "../../../composables/commission/useCommission";
import { useClientApi } from "../../../composables/commission/client_api.ts";
import { useMasterSize } from "../../../composables/master/m_size.ts";
import { useMasterMaterial } from "../../../composables/master/m_material.ts";
import { useMasterStyle } from "../../../composables/master/m_style.ts";
import { useMasterSaints } from "../../../composables/master/m_saints.ts";
import {
  areaOf,
  customSizeError,
  isActive,
  quoteCustom,
  quoteStandard,
} from "../../../utils/pricing";
import { apiError } from "../../../utils/format";
import { useToast } from "../../../composables/etc/useToast.ts";
import {
  useCommissionItemMaterial,
  type MaterialComponentVariant,
} from "../../../composables/commission/useCommissionMaterial.ts";

import {
  describeRequestItem,
  useOrderRequests,
  type OrderRequestDetail,
} from "../../../composables/useOrderRequests";
import { useUsers } from "../../../composables/useUsers";
import { mediaUrl } from "../../../composables/site/useSite";

const route = useRoute();
const router = useRouter();
const editId = route.params.id ? Number(route.params.id) : null;
const CUSTOM = "custom" as const;
const requestId =
  editId === null && route.query.permintaan
    ? Number(route.query.permintaan)
    : null;
// Permintaan dari website yang sedang diverifikasi.
const request = ref<OrderRequestDetail | null>(null);
const NEW_CLIENT = -1;
const { users, fetchAll: fetchUsers } = useUsers();
const painters = computed(() =>
  users.value.filter((user) => user.role === "painter")
);
// Pilihan tambahan saja; ikon tetap bisa dibagi nanti di Papan Kerja.
onMounted(() => fetchUsers().catch(() => {}));
const { getRequest, acceptRequest } = useOrderRequests();
const isLoadingOrder = ref(editId !== null || requestId !== null);
const toast = useToast();

// ===== Composables (data master & submit) =====
const { create, update, getById } = useCommission();
const { items: clients, fetchAll: fetchClients } = useClientApi();
const { items: sizes, fetchAll: fetchSizes } = useMasterSize();
const { items: materials, fetchAll: fetchMaterials } = useMasterMaterial();
const { items: styles, fetchAll: fetchStyles } = useMasterStyle();
const { items: saints, fetchAll: fetchSaints } = useMasterSaints();

const {
  variants: materialVariants,
  fetchVariants,
} = useCommissionItemMaterial();

onMounted(async () => {
  await Promise.all([
    fetchClients(),
    fetchSizes(),
    fetchMaterials(),
    fetchVariants(),
    fetchStyles(),
    fetchSaints(),
  ]);
  // Setelah daftar ukuran ada, supaya harganya langsung terhitung.
  if (requestId !== null) await fillFromRequest(requestId);
});

async function fillFromRequest(id: number) {
  try {
    const data = await getRequest(id);
    if (data.commission) {
      toast.error("Permintaan ini sudah dibuatkan pesanan");
      router.replace("/transaction/requests");
      return;
    }
    request.value = data;
    clientId.value = data.matched_client_id ?? NEW_CLIENT;
    deadline.value = data.deadline?.slice(0, 10) ?? "";
    notes.value = data.notes;
    photoUrls.value = data.photos.map(mediaUrl);
    itemRows.value = data.items.map((item) => {
      const row: ItemRow = {
        ...emptyRow(),
        saintId:
          saints.value.find((s) => s.id === item.saint_id)?.id ??
          saints.value.find((s) => sameName(s.name, item.subject))?.id ??
          NEW_SAINT,
        saintName: item.subject,
        materialId: item.material_id,
        styleId: item.style_id,
        goldLeaf: item.gold_leaf,
        raisedBorder: item.raised_border,
        hook: item.hook,
        backCover: item.back_cover || "flannel",
        notes: item.notes,
      };
      if (item.size_id || item.custom_length)
        changeSize(row, {
          sizeId: item.size_id ?? CUSTOM,
          customLength: item.custom_length || null,
          customWidth: item.custom_width || null,
        });
      return row;
    });
    isLoadingOrder.value = false;
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat permintaan"));
    router.replace("/transaction/requests");
  }
}

onMounted(async () => {
  if (editId === null) return;

  try {
    const order = await getById(editId);
    clientId.value = order.client_id;
    deadline.value = order.deadline.slice(0, 10);
    notes.value = order.notes;
    photoUrls.value = (order.photos || []).map((p) => p.file_url);
    discountType.value = order.discount_type as "" | "percent" | "fixed";
    discountValue.value = order.discount_value || null;
    itemRows.value = order.items.map((item) => ({
      id: item.id,
      saintId: item.saint_id,
      saintName: "",
      sizeId: item.size_id ?? CUSTOM,
      customLength: item.custom_length || null,
      customWidth: item.custom_width || null,
      goldLeaf: item.gold_leaf,
      raisedBorder: item.raised_border,
      hook: item.hook,
      backCover: item.back_cover as BackCover,
      addOnPrices: {
        goldLeaf: item.gold_leaf_price,
        raisedBorder: item.raised_border_price,
        backCover: item.back_motif_price,
      },
      materialId: item.material_id,
      styleId: item.style_id,
      price: item.price,
      notes: item.notes,
      painter: "",
      materials: (item.materials || []).map((m) => ({
        id: m.id,
        savedPrice: m.unit_price,
        savedVariant: m.material_component_variant as MaterialComponentVariant,
        materialComponentVariantId: m.material_component_variant_id,
        quantity: m.quantity,
        remark: m.remark,
      })),
    }));
    isLoadingOrder.value = false;
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat pesanan"));
    router.replace("/dashboard");
  }
});

// ===== Opsi dropdown =====
const clientOptions = computed(() => [
  ...(request.value
    ? [{ label: `Client baru: ${request.value.name}`, value: NEW_CLIENT }]
    : []),
  ...clients.value.map((c) => ({ label: c.name, value: c.id })),
]);
// Ukuran nonaktif hanya tampil kalau masih dipakai item yang sedang diedit.
const sizeOptions = computed(() => [
  ...sizes.value
    .filter(
      (s) => isActive(s) || itemRows.value.some((row) => row.sizeId === s.id)
    )
    .sort((a, b) => (areaOf(a.size) ?? 0) - (areaOf(b.size) ?? 0))
    .map((s) => ({
      label: `${s.name} (${s.size})`,
      value: s.id as number | typeof CUSTOM,
    })),
  { label: "Custom (isi panjang & lebar)", value: CUSTOM },
]);
const materialOptions = computed(() =>
  materials.value.map((m) => ({ label: m.name, value: m.id }))
);
const styleOptions = computed(() =>
  styles.value.map((s) => ({ label: s.name, value: s.id }))
);
// Tokoh yang belum terdaftar, dibuat bersama pesanan dari permintaan website.
const NEW_SAINT = -1;
const saintOptions = computed(() => [
  ...(request.value
    ? [{ label: "+ Tokoh baru (tulis namanya)", value: NEW_SAINT }]
    : []),
  ...saints.value.map((s) => ({ label: s.name, value: s.id })),
]);

function sameName(a: string, b: string) {
  const tidy = (name: string) => name.trim().replace(/\s+/g, " ").toLowerCase();
  return tidy(a) === tidy(b);
}

// ===== Tipe data form =====
interface ItemMaterialRow {
  // Terisi untuk bahan yang sudah tersimpan; harganya tidak ikut master lagi.
  id?: number;
  savedPrice?: number;
  savedVariant?: MaterialComponentVariant;
  materialComponentVariantId: number | null;
  quantity: number | null;
  remark: string;
}

// Kosong hanya untuk pesanan dari sebelum pilihan ini ada.
type AddOnKey = "goldLeaf" | "raisedBorder" | "backCover";
type BackCover = "" | "flannel" | "plain" | "motif";

interface ItemRow {
  id?: number; // terisi untuk item yang sudah tersimpan
  saintId: number | null;
  saintName: string; // hanya untuk NEW_SAINT
  sizeId: number | typeof CUSTOM | null;
  customLength: number | null;
  customWidth: number | null;
  goldLeaf: boolean;
  raisedBorder: boolean;
  hook: boolean;
  backCover: BackCover;
  // Harga tambahan yang sudah termasuk di price, untuk rincian invoice.
  addOnPrices: Record<AddOnKey, number | null>;
  materialId: number | null;
  styleId: number | null;
  price: number | null;
  notes: string;
  painter: string; // hanya untuk ikon baru
  materials: ItemMaterialRow[];
}

function emptyRow(): ItemRow {
  return {
    saintId: null,
    saintName: "",
    sizeId: null,
    customLength: null,
    customWidth: null,
    goldLeaf: false,
    raisedBorder: false,
    hook: false,
    backCover: "flannel",
    addOnPrices: { goldLeaf: null, raisedBorder: null, backCover: null },
    materialId: null,
    styleId: null,
    price: null,
    notes: "",
    painter: "",
    materials: [],
  };
}

// ===== State form header =====
const clientId = ref<number | null>(null);
const deadline = ref("");
const notes = ref("");
const photoUrls = ref<string[]>([]);

// ===== State item-item pesanan =====
const itemRows = ref<ItemRow[]>([emptyRow()]);

function addRow() {
  itemRows.value.push(emptyRow());
}

function removeRow(index: number) {
  if (itemRows.value.length === 1) return; // minimal 1 item
  itemRows.value.splice(index, 1);
}

// ===== Harga otomatis =====
function quoteOf(row: ItemRow) {
  if (row.sizeId === CUSTOM)
    return quoteCustom(sizes.value, row.customLength, row.customWidth);
  const size = sizes.value.find((s) => s.id === row.sizeId);
  return size ? quoteStandard(size) : null;
}

// Harga tambahan yang dipilih menurut Master Data saat ini.
function currentAddOnPrices(row: ItemRow): ItemRow["addOnPrices"] {
  const quote = quoteOf(row);
  return {
    goldLeaf: row.goldLeaf ? quote?.goldLeaf ?? null : null,
    raisedBorder: row.raisedBorder ? quote?.raisedBorder ?? null : null,
    backCover: row.backCover === "motif" ? quote?.backMotif ?? null : null,
  };
}

function useAutoPrice(row: ItemRow) {
  row.price = autoPrice(row);
  row.addOnPrices = currentAddOnPrices(row);
}

function autoPrice(row: ItemRow): number | null {
  const quote = quoteOf(row);
  if (!quote) return null;
  return (
    quote.base +
    Object.values(currentAddOnPrices(row)).reduce<number>(
      (sum, price) => sum + (price ?? 0),
      0
    )
  );
}

// Ganti ukuran selalu memakai harga otomatis yang baru.
function changeSize(row: ItemRow, change: Partial<ItemRow>) {
  Object.assign(row, change);
  const quote = quoteOf(row);
  // Ukuran custom yang belum lengkap belum diketahui ketersediaannya.
  if (quote || row.sizeId !== CUSTOM) {
    if (quote?.goldLeaf == null) row.goldLeaf = false;
    if (quote?.raisedBorder == null) row.raisedBorder = false;
    if (quote?.backMotif == null && row.backCover === "motif")
      row.backCover = "plain";
  }
  useAutoPrice(row);
}

// Harga yang sudah diubah manual tetap dipakai, hanya ditambah atau dikurangi
// sebesar harga tambahannya.
function changeAddOn(row: ItemRow, key: AddOnKey, change: Partial<ItemRow>) {
  // Yang dikurangi adalah harga saat pesanan disimpan, bukan harga terbaru.
  const before = row.addOnPrices[key] ?? currentAddOnPrices(row)[key] ?? 0;
  Object.assign(row, change);
  row.addOnPrices[key] = currentAddOnPrices(row)[key];
  const after = row.addOnPrices[key] ?? 0;
  row.price =
    row.price === null
      ? autoPrice(row)
      : Math.max(row.price + after - before, 0);
}

function readNumber(event: Event) {
  return (event.target as HTMLInputElement).valueAsNumber || null;
}

function isChecked(event: Event) {
  return (event.target as HTMLInputElement).checked;
}

function addOnsOf(row: ItemRow) {
  const quote = quoteOf(row);
  return [
    { key: "goldLeaf" as const, label: "Gold Leaf", price: quote?.goldLeaf },
    {
      key: "raisedBorder" as const,
      label: "Raised Border",
      price: quote?.raisedBorder,
    },
  ];
}

// ===== State modal tambah komponen bahan =====
const showMaterialModal = ref(false);
const activeItemIndex = ref<number | null>(null);
const selectedMaterialVariantId = ref<number | null>(null);
const materialQuantity = ref<number | null>(null);
const materialRemark = ref("");

const selectedVariant = computed(() =>
  materialVariants.value.find(
    (item) => item.id === selectedMaterialVariantId.value
  )
);

const estimatedMaterialCost = computed(() => {
  if (!selectedVariant.value || !materialQuantity.value) return 0;
  return selectedVariant.value.unit_price * materialQuantity.value;
});

function openMaterialModal(index: number) {
  activeItemIndex.value = index;
  selectedMaterialVariantId.value = null;
  materialQuantity.value = null;
  materialRemark.value = "";
  showMaterialModal.value = true;
}

function closeMaterialModal() {
  activeItemIndex.value = null;
  selectedMaterialVariantId.value = null;
  materialQuantity.value = null;
  materialRemark.value = "";
  showMaterialModal.value = false;
}

function addMaterialToItem() {
  if (activeItemIndex.value === null) return;

  if (
    !selectedMaterialVariantId.value ||
    !materialQuantity.value ||
    materialQuantity.value <= 0
  ) {
    toast.error("Komponen bahan dan quantity wajib diisi");
    return;
  }

  itemRows.value[activeItemIndex.value].materials.push({
    materialComponentVariantId: selectedMaterialVariantId.value,
    quantity: materialQuantity.value,
    remark: materialRemark.value,
  });

  closeMaterialModal();
}

// ===== Format helper =====
function formatRupiah(value: number) {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(value);
}

function formatVariantLabel(
  variant: MaterialComponentVariant,
  unitPrice = variant.unit_price
) {
  const componentName = variant.material_component?.name ?? "Unknown";

  const dimensions = [variant.length, variant.width, variant.thickness]
    .filter((value) => value > 0)
    .join(" × ");

  const specification =
    dimensions !== ""
      ? `${dimensions} cm`
      : variant.specification || variant.unit;

  return `${componentName} — ${specification} — ${formatRupiah(unitPrice)}/${
    variant.unit
  }`;
}

function formatMaterialLabel(material: ItemMaterialRow) {
  const variant =
    material.savedVariant ??
    materialVariants.value.find(
      (item) => item.id === material.materialComponentVariantId
    );
  if (!variant) return "Komponen tidak ditemukan";
  return formatVariantLabel(variant, material.savedPrice);
}

// ===== Validasi & Submit =====
const errors = ref<Record<string, string>>({});
const isSubmitting = ref(false);

function validate(): boolean {
  errors.value = {};
  if (!clientId.value) errors.value.client = "Client wajib dipilih";
  if (!deadline.value) errors.value.deadline = "Deadline wajib diisi";

  itemRows.value.forEach((row, i) => {
    if (
      !row.saintId ||
      (row.saintId === NEW_SAINT && !row.saintName.trim()) ||
      !row.sizeId ||
      !row.materialId ||
      !row.styleId ||
      !row.price
    ) {
      errors.value[`item_${i}`] = "Semua field item wajib diisi";
    }
    const sizeError =
      row.sizeId === CUSTOM &&
      customSizeError(row.customLength, row.customWidth);
    if (sizeError) errors.value[`item_${i}`] = sizeError;
  });

  if (
    discountType.value === "percent" &&
    (discountValue.value ?? 0) > 100
  )
    errors.value.discount = "Diskon tidak boleh lebih dari 100%";
  if ((discountValue.value || 0) < 0)
    errors.value.discount = "Diskon tidak boleh negatif";

  return Object.keys(errors.value).length === 0;
}

async function handleSubmit() {
  if (!validate()) {
    toast.error(
      errors.value.discount || "Mohon lengkapi semua field yang wajib diisi"
    );
    return;
  }

  isSubmitting.value = true;
  // Melengkapi rincian pesanan lama yang harganya masih sama dengan daftar.
  for (const row of itemRows.value)
    if (row.price === autoPrice(row)) row.addOnPrices = currentAddOnPrices(row);
  try {
    const payload = {
      client_id: clientId.value === NEW_CLIENT ? 0 : clientId.value,
      deadline: deadline.value,
      notes: notes.value,
      photo_urls: photoUrls.value,
      discount_type: discountType.value || undefined,
      discount_value: discountType.value ? discountValue.value || 0 : 0,
      items: itemRows.value.map((row) => ({
        id: row.id,
        saint_id: row.saintId === NEW_SAINT ? 0 : row.saintId,
        saint_name: row.saintId === NEW_SAINT ? row.saintName : undefined,
        size_id: row.sizeId === CUSTOM ? null : row.sizeId,
        custom_length: row.sizeId === CUSTOM ? row.customLength : 0,
        custom_width: row.sizeId === CUSTOM ? row.customWidth : 0,
        gold_leaf: row.goldLeaf,
        raised_border: row.raisedBorder,
        hook: row.hook,
        back_cover: row.backCover,
        gold_leaf_price: row.addOnPrices.goldLeaf,
        raised_border_price: row.addOnPrices.raisedBorder,
        back_motif_price: row.addOnPrices.backCover,
        material_id: row.materialId,
        style_id: row.styleId,
        price: row.price,
        notes: row.notes,
        painter: row.painter,
        materials: row.materials.map((material) => ({
          id: material.id,
          material_component_variant_id: material.materialComponentVariantId,
          quantity: material.quantity,
          remark: material.remark,
        })),
      })),
    };

    if (editId !== null) {
      await update(editId, payload);
      toast.success("Pesanan berhasil diperbarui");
      router.back();
      return;
    }

    if (requestId !== null) {
      await acceptRequest(requestId, payload);
      toast.success("Pesanan dibuat, tinggal kirim konfirmasinya");
      router.push(`/transaction/requests?kirim=${requestId}`);
      return;
    }

    await create(payload);
    toast.success("Pemesanan baru berhasil dibuat");
    router.push("/transaction/commissions");
  } catch (err) {
    toast.error(apiError(err, "Gagal menyimpan pesanan"));
  } finally {
    isSubmitting.value = false;
  }
}

const discountType = ref<"" | "percent" | "fixed">("");
const discountValue = ref<number | null>(null);

const subtotal = computed(() =>
  itemRows.value.reduce((sum, row) => sum + (row.price ?? 0), 0)
);

const discountAmount = computed(() => {
  if (!discountType.value || !discountValue.value) return 0;
  if (discountType.value === "percent")
    return subtotal.value * (discountValue.value / 100);
  return discountValue.value;
});

const totalPrice = computed(() =>
  Math.round(Math.max(subtotal.value - discountAmount.value, 0))
);
</script>

<template>
  <AppLayout>
    <div class="flex items-center gap-3 mb-6">
      <button
        @click="router.back()"
        class="w-9 h-9 flex items-center justify-center rounded-lg text-[#8A7A5C] hover:bg-[#E5D9BF]/50 transition">
        <ArrowLeft :size="18" />
      </button>
      <h1 class="text-2xl font-semibold text-[#3A2E1F]">
        {{
          requestId !== null
            ? `Verifikasi Permintaan #${requestId}`
            : editId === null
            ? "Buat Pemesanan Baru"
            : `Edit Pesanan #${editId}`
        }}
      </h1>
    </div>

    <p v-if="isLoadingOrder" class="text-sm text-[#8A7A5C]">Memuat...</p>
    <form v-else @submit.prevent="handleSubmit" class="space-y-6">
      <!-- Isian asli client -->
      <section
        v-if="request"
        class="bg-[#FBF8F1] border border-[#C9A24B] rounded-xl p-6 text-sm text-[#3A2E1F]">
        <h2 class="font-semibold">Isian {{ request.name }} di website</h2>
        <p class="mt-1 text-[#6B5D45] break-words">
          {{
            [request.phone, request.email, request.address, request.city, request.country]
              .filter(Boolean)
              .join(" · ")
          }}
        </p>
        <ol class="mt-3 space-y-1">
          <li v-for="(item, index) in request.items" :key="index" class="break-words">
            <b>{{ index + 1 }}. {{ item.subject }}</b> ·
            {{ describeRequestItem(item) }}
          </li>
        </ol>
        <p class="mt-3 text-[#6B5D45]">
          {{
            request.matched_client_id
              ? "Nomornya sama dengan client yang sudah terdaftar, jadi client itu yang dipilih."
              : "Nomor ini belum terdaftar. Client baru dibuat otomatis saat pesanan disimpan."
          }}
        </p>
      </section>

      <!-- Info Umum -->
      <div class="bg-white border border-[#E5D9BF] rounded-xl p-6">
        <h2
          class="text-sm font-semibold text-[#3A2E1F] mb-4 uppercase tracking-wide">
          Informasi Umum
        </h2>
        <div class="grid grid-cols-12 gap-6">
          <div class="col-span-6">
            <SearchableSelect
              required
              v-model="clientId"
              label="Client"
              placeholder="Pilih client"
              :options="clientOptions"
              :error-message="errors.client" />
          </div>
          <div class="col-span-6">
            <label class="block text-xs font-medium text-[#6B5D45] mb-1.5">
              Deadline <span class="text-[#B23A32]">*</span>
            </label>
            <input
              v-model="deadline"
              type="date"
              class="w-full px-4 py-2.5 bg-white border rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40 transition"
              :class="
                errors.deadline ? 'border-[#B23A32]' : 'border-[#D9CBB0]'
              " />
            <p v-if="errors.deadline" class="text-xs text-[#B23A32] mt-1">
              {{ errors.deadline }}
            </p>
          </div>
          <div class="col-span-12">
            <InputText
              v-model="notes"
              label="Catatan Umum"
              placeholder="Catatan tambahan untuk komisi ini" />
          </div>
          <div class="col-span-12">
            <PhotoPicker v-model="photoUrls" />
          </div>
        </div>
      </div>

      <!-- Items -->
      <div class="bg-white border border-[#E5D9BF] rounded-xl p-6">
        <div class="flex items-center justify-between mb-4">
          <h2
            class="text-sm font-semibold text-[#3A2E1F] uppercase tracking-wide">
            Detail Ikon Pesanan
          </h2>
          <button
            type="button"
            @click="addRow"
            class="flex items-center gap-2 px-3 py-1.5 text-sm text-[#7A1F2B] border border-[#7A1F2B]/30 rounded-lg hover:bg-[#7A1F2B]/5 transition">
            <Plus :size="14" />
            Tambah Item
          </button>
        </div>

        <div class="space-y-4">
          <div
            v-for="(row, index) in itemRows"
            :key="index"
            class="border border-[#E5D9BF] rounded-lg p-4 relative">
            <button
              v-if="itemRows.length > 1"
              type="button"
              @click="removeRow(index)"
              class="absolute top-3 right-3 w-7 h-7 flex items-center justify-center rounded-lg text-[#B23A32] hover:bg-[#B23A32]/10 transition">
              <Trash2 :size="14" />
            </button>

            <p class="text-xs font-semibold text-[#8A7A5C] mb-3">
              Item #{{ index + 1 }}
            </p>

            <div class="grid grid-cols-12 gap-4">
              <div class="col-span-6">
                <SearchableSelect
                  v-model="row.saintId"
                  label="Santo / Santa"
                  placeholder="Pilih santo pelindung"
                  :options="saintOptions" />
                <label
                  v-if="row.saintId === NEW_SAINT"
                  class="block mt-3 text-xs font-medium text-[#6B5D45]">
                  Nama tokoh baru
                  <input
                    v-model="row.saintName"
                    maxlength="200"
                    class="mt-1.5 w-full px-4 py-2.5 border border-[#C9A24B] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
                  <span class="block mt-1 font-normal text-[#8A6D1F]">
                    Belum ada di Master Data. Ditambahkan otomatis saat pesanan
                    disimpan dan ikut tampil di website, jadi rapikan dulu
                    ejaannya. Kalau sebenarnya sudah ada, pilih dari daftar.
                  </span>
                </label>
              </div>
              <div class="col-span-6">
                <SearchableSelect
                  :model-value="row.sizeId"
                  @update:model-value="changeSize(row, { sizeId: $event })"
                  label="Ukuran"
                  placeholder="Pilih ukuran"
                  :options="sizeOptions" />
              </div>
              <div
                v-if="row.sizeId === CUSTOM"
                class="col-span-12 grid grid-cols-2 gap-4 text-xs font-medium text-[#6B5D45]">
                <label>
                  Panjang (cm)
                  <input
                    :value="row.customLength"
                    @input="changeSize(row, { customLength: readNumber($event) })"
                    type="number"
                    min="0"
                    step="any"
                    class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
                </label>
                <label>
                  Lebar (cm)
                  <input
                    :value="row.customWidth"
                    @input="changeSize(row, { customWidth: readNumber($event) })"
                    type="number"
                    min="0"
                    step="any"
                    class="mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm text-[#3A2E1F] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
                </label>
                <p
                  v-if="
                    row.customLength &&
                    row.customWidth &&
                    customSizeError(row.customLength, row.customWidth)
                  "
                  class="col-span-2 text-[#B23A32]">
                  {{ customSizeError(row.customLength, row.customWidth) }}
                </p>
              </div>
              <div class="col-span-4">
                <SearchableSelect
                  v-model="row.materialId"
                  label="Material"
                  placeholder="Pilih material"
                  :options="materialOptions" />
              </div>
              <div class="col-span-4">
                <SearchableSelect
                  v-model="row.styleId"
                  label="Style"
                  placeholder="Pilih style"
                  :options="styleOptions" />
              </div>
              <div class="col-span-4">
                <InputNumber
                  v-model="row.price"
                  label="Harga"
                  prefix="Rp"
                  :max-fraction-digits="0" />
              </div>
              <div
                v-if="row.sizeId"
                class="col-span-12 flex flex-wrap items-center gap-x-6 gap-y-2 text-sm">
                <label
                  v-for="addOn in addOnsOf(row)"
                  :key="addOn.key"
                  class="flex items-center gap-2"
                  :class="
                    addOn.price == null
                      ? 'text-[#B0A588]'
                      : 'text-[#3A2E1F] cursor-pointer'
                  ">
                  <input
                    type="checkbox"
                    :checked="row[addOn.key]"
                    :disabled="addOn.price == null"
                    @change="changeAddOn(row, addOn.key, { [addOn.key]: isChecked($event) })"
                    class="accent-[#7A1F2B]" />
                  {{ addOn.label }}
                  <span class="text-xs text-[#8A7A5C]">
                    {{
                      addOn.price == null
                        ? "tidak tersedia"
                        : `+ ${formatRupiah(addOn.price)}`
                    }}
                  </span>
                </label>
                <span
                  v-if="autoPrice(row) !== null"
                  class="ml-auto text-xs text-[#8A7A5C]">
                  <template v-if="row.price === autoPrice(row)">
                    Harga dasar {{ formatRupiah(quoteOf(row)!.base) }}
                  </template>
                  <template v-else>
                    Harga diubah manual.
                    <button
                      type="button"
                      @click="useAutoPrice(row)"
                      class="font-medium text-[#7A1F2B] hover:underline">
                      Pakai harga otomatis {{ formatRupiah(autoPrice(row)!) }}
                    </button>
                  </template>
                </span>
                <span v-else-if="row.sizeId !== CUSTOM" class="text-xs text-[#8A7A5C]">
                  Ukuran ini belum punya harga di Master Data, isi harga manual.
                </span>
              </div>
              <div
                class="col-span-12 flex flex-wrap items-center gap-x-6 gap-y-2 text-sm text-[#3A2E1F]">
                <label class="flex items-center gap-2">
                  Sisi belakang
                  <select
                    :value="row.backCover"
                    @change="
                      changeAddOn(row, 'backCover', {
                        backCover: ($event.target as HTMLSelectElement)
                          .value as BackCover,
                      })
                    "
                    class="px-3 py-2 border border-[#D9CBB0] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
                    <option v-if="row.backCover === ''" value="">
                      Belum dipilih
                    </option>
                    <option value="flannel">Kain flanel (gratis)</option>
                    <option value="plain">Cat polos (gratis)</option>
                    <option
                      value="motif"
                      :disabled="quoteOf(row)?.backMotif == null">
                      Motif
                      {{
                        quoteOf(row)?.backMotif == null
                          ? "(pilih ukuran dulu)"
                          : `(+ ${formatRupiah(quoteOf(row)!.backMotif!)})`
                      }}
                    </option>
                  </select>
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                  <input
                    v-model="row.hook"
                    type="checkbox"
                    class="accent-[#7A1F2B]" />
                  Pakai pengait
                  <span class="text-xs text-[#8A7A5C]">gratis</span>
                </label>
                <label
                  v-if="!row.id && painters.length > 0"
                  class="flex items-center gap-2">
                  Pelukis
                  <select
                    v-model="row.painter"
                    class="px-3 py-2 border border-[#D9CBB0] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
                    <option value="">Belum dibagi</option>
                    <option
                      v-for="painter in painters"
                      :key="painter.id"
                      :value="painter.username">
                      {{ painter.username }}
                    </option>
                  </select>
                </label>
              </div>
              <div class="col-span-12">
                <InputText
                  v-model="row.notes"
                  label="Catatan Item"
                  placeholder="Detail khusus untuk item ini" />
              </div>

              <!-- Komponen Bahan -->
              <div class="col-span-12">
                <div
                  class="border border-[#E5D9BF] rounded-lg p-4 bg-[#FBF8F1]">
                  <div class="flex items-center justify-between mb-3">
                    <div>
                      <p class="text-sm font-semibold text-[#3A2E1F]">
                        Komponen Bahan
                      </p>
                      <p class="text-xs text-[#8A7A5C] mt-1">
                        Untuk kayu dan bahan lain. Linen, flanel, pengait, dan
                        gold leaf tercatat sendiri dari papan kerja.
                      </p>
                    </div>
                    <button
                      type="button"
                      @click="openMaterialModal(index)"
                      class="flex items-center gap-2 px-3 py-1.5 text-sm text-[#7A1F2B] border border-[#7A1F2B]/30 rounded-lg hover:bg-[#7A1F2B]/5 transition">
                      <Plus :size="14" />
                      Tambah Bahan
                    </button>
                  </div>

                  <div
                    v-if="row.materials.length === 0"
                    class="text-xs text-[#8A7A5C]">
                    Belum ada komponen bahan.
                  </div>

                  <div v-else class="space-y-2">
                    <div
                      v-for="(material, materialIndex) in row.materials"
                      :key="materialIndex"
                      class="flex items-center justify-between bg-white border border-[#E5D9BF] rounded-lg px-3 py-2">
                      <div>
                        <p class="text-sm text-[#3A2E1F]">
                          {{
                            formatMaterialLabel(material)
                          }}
                        </p>
                        <p class="text-xs text-[#8A7A5C]">
                          Qty: {{ material.quantity }}
                        </p>
                      </div>
                      <button
                        type="button"
                        @click="row.materials.splice(materialIndex, 1)"
                        class="text-[#B23A32] hover:bg-[#B23A32]/10 w-7 h-7 rounded-lg flex items-center justify-center">
                        <Trash2 :size="14" />
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <p
              v-if="errors[`item_${index}`]"
              class="text-xs text-[#B23A32] mt-2">
              {{ errors[`item_${index}`] }}
            </p>
          </div>
        </div>

        <div class="flex justify-end mt-4 pt-4 border-t border-[#E5D9BF]">
          <div class="w-full max-w-xs space-y-3">
            <div class="grid grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-medium text-[#6B5D45] mb-1.5"
                  >Tipe Diskon</label
                >
                <select
                  v-model="discountType"
                  class="w-full px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40">
                  <option value="">Tanpa Diskon</option>
                  <option value="percent">Persen (%)</option>
                  <option value="fixed">Nominal (Rp)</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-medium text-[#6B5D45] mb-1.5"
                  >Nilai Diskon</label
                >
                <MoneyInput
                  v-if="discountType === 'fixed'"
                  v-model="discountValue"
                  class="w-full px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40" />
                <input
                  v-else
                  v-model.number="discountValue"
                  type="number"
                  min="0"
                  step="any"
                  :disabled="!discountType"
                  class="w-full px-3 py-2 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40 disabled:bg-[#F5EFE3]" />
              </div>
            </div>

            <div class="space-y-1 pt-2 border-t border-[#E5D9BF] text-sm">
              <div class="flex justify-between text-[#6B5D45]">
                <span>Subtotal</span>
                <span>Rp {{ subtotal.toLocaleString("id-ID") }}</span>
              </div>
              <div
                v-if="discountAmount > 0"
                class="flex justify-between text-[#B23A32]">
                <span>Diskon</span>
                <span
                  >- Rp {{ (subtotal - totalPrice).toLocaleString("id-ID") }}</span
                >
              </div>
              <div
                class="flex justify-between text-base font-semibold text-[#3A2E1F] pt-1">
                <span>Total</span>
                <span>Rp {{ totalPrice.toLocaleString("id-ID") }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="flex justify-end gap-3">
        <button
          type="button"
          @click="router.back()"
          class="px-5 py-2.5 text-sm font-medium text-[#6B5D45] rounded-lg hover:bg-[#E5D9BF]/50 transition">
          Batal
        </button>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="px-5 py-2.5 bg-[#7A1F2B] text-white text-sm font-medium rounded-lg hover:bg-[#5F1621] transition disabled:opacity-50">
          {{ isSubmitting ? "Menyimpan..." : "Simpan Pesanan" }}
        </button>
      </div>
    </form>
  </AppLayout>

  <ChildModalWrapper
    :visible="showMaterialModal"
    header-title="Tambah Komponen Bahan"
    width-class="w-full max-w-md"
    @hide="closeMaterialModal">
    <div class="space-y-4">
      <SearchableSelect
        v-model="selectedMaterialVariantId"
        label="Komponen Bahan"
        placeholder="Pilih komponen bahan"
        :options="
          materialVariants.map((variant) => ({
            label: formatVariantLabel(variant),
            value: variant.id,
          }))
        " />

      <div v-if="selectedVariant">
        <label class="block text-xs font-medium text-[#6B5D45] mb-1.5">
          Harga Satuan
        </label>
        <div
          class="w-full px-4 py-2.5 bg-[#F5EFE3] border border-[#E5D9BF] rounded-lg text-sm text-[#3A2E1F]">
          {{ formatRupiah(selectedVariant.unit_price) }}
          / {{ selectedVariant.unit }}
        </div>
      </div>

      <InputNumber
        v-model="materialQuantity"
        label="Quantity"
        :max-fraction-digits="3" />

      <InputText
        v-model="materialRemark"
        label="Catatan"
        placeholder="Catatan penggunaan bahan" />

      <div
        v-if="selectedVariant && materialQuantity"
        class="bg-[#7A1F2B]/5 border border-[#7A1F2B]/10 rounded-lg p-4">
        <p class="text-xs text-[#8A7A5C]">Estimasi Material Cost</p>
        <p class="text-lg font-semibold text-[#7A1F2B] mt-1">
          Rp {{ estimatedMaterialCost.toLocaleString("id-ID") }}
        </p>
      </div>

      <button
        type="button"
        @click="addMaterialToItem"
        class="w-full py-2.5 bg-[#7A1F2B] text-white rounded-lg font-medium hover:bg-[#5F1621] transition">
        Tambahkan
      </button>
    </div>
  </ChildModalWrapper>
</template>
