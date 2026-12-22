<script setup lang="ts">
import { reactive, ref, watch } from "vue";
import ChildModalWrapper from "../../../components/modal/child-modal-wrapper.vue";
import {
  useClientApi,
  type ClientApi,
  type ClientPayload,
} from "../../../composables/commission/client_api.ts";
import { useToast } from "../../../composables/etc/useToast.ts";
import { apiError } from "../../../utils/format";

// client null berarti menambah client baru.
const props = defineProps<{ visible: boolean; client: ClientApi | null }>();
const emit = defineEmits<{ hide: [] }>();

const { create, update } = useClientApi();
const toast = useToast();

interface Field {
  key: keyof ClientPayload;
  label: string;
  placeholder?: string;
  type?: "text" | "tel" | "email" | "textarea";
  required?: boolean;
  wide?: boolean;
  options?: string[];
}

const sections: { title: string; fields: Field[] }[] = [
  {
    title: "Data Diri & Kontak",
    fields: [
      { key: "name", label: "Nama Lengkap", required: true },
      { key: "nickname", label: "Nama Panggilan" },
      {
        key: "phone",
        label: "Telepon / WhatsApp",
        type: "tel",
        placeholder: "08xxxxxxxxxx",
        required: true,
      },
      { key: "alternate_phone", label: "Telepon Lain", type: "tel" },
      {
        key: "email",
        label: "Email",
        type: "email",
        placeholder: "nama@contoh.com",
      },
      { key: "instagram_handle", label: "Instagram", placeholder: "@username" },
    ],
  },
  {
    title: "Alamat Pengiriman",
    fields: [
      {
        key: "address",
        label: "Alamat Lengkap",
        type: "textarea",
        placeholder: "Jalan, nomor rumah, RT/RW, kelurahan, kecamatan",
        wide: true,
      },
      { key: "city", label: "Kota / Kabupaten" },
      { key: "province", label: "Provinsi" },
      { key: "postal_code", label: "Kode Pos" },
      { key: "country", label: "Negara" },
    ],
  },
  {
    title: "Preferensi",
    fields: [
      {
        key: "denomination",
        label: "Denominasi",
        options: ["Katolik", "Ortodoks", "Protestan"],
      },
      { key: "parish_name", label: "Paroki / Gereja" },
      { key: "patron_saint_preference", label: "Santo Pelindung" },
      {
        key: "preferred_payment_method",
        label: "Metode Pembayaran",
        options: ["Transfer BCA", "Transfer Mandiri", "QRIS", "Cash"],
      },
      { key: "notes", label: "Catatan", type: "textarea", wide: true },
    ],
  },
];

const allFields = sections.flatMap((section) => section.fields);

function emptyForm() {
  return Object.fromEntries(
    allFields.map((field) => [field.key, ""])
  ) as unknown as ClientPayload;
}

const form = reactive<ClientPayload>(emptyForm());
const formError = ref("");
const isSubmitting = ref(false);

watch(
  () => props.visible,
  (visible) => {
    if (!visible) return;
    formError.value = "";
    for (const { key } of allFields) form[key] = props.client?.[key] ?? "";
    form.country ||= "Indonesia";
  }
);

async function handleSubmit() {
  isSubmitting.value = true;
  formError.value = "";
  try {
    const payload = emptyForm();
    for (const { key } of allFields) payload[key] = form[key].trim();

    if (props.client) {
      await update(props.client.id, payload);
      toast.success("Client berhasil diperbarui");
    } else {
      await create(payload);
      toast.success("Client baru berhasil ditambahkan");
    }
    emit("hide");
  } catch (err) {
    formError.value = apiError(err, "Gagal menyimpan data");
  } finally {
    isSubmitting.value = false;
  }
}

const fieldClass =
  "mt-1.5 block w-full px-3.5 py-2.5 bg-white border border-[#D9CBB0] rounded-lg text-sm font-normal text-[#3A2E1F] placeholder-[#B0A588] focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40 focus:border-[#C9A24B] transition";
</script>

<template>
  <!-- Klik di luar tidak menutup, supaya isian yang panjang tidak hilang. -->
  <ChildModalWrapper
    :visible="visible"
    :header-title="client ? 'Edit Klien' : 'Tambah Klien Baru'"
    width-class="w-full max-w-3xl mx-4"
    :dismissable-mask="false"
    @hide="emit('hide')">
    <form @submit.prevent="handleSubmit" class="space-y-7">
      <fieldset v-for="section in sections" :key="section.title">
        <legend
          class="w-full pb-2 mb-4 border-b border-[#E5D9BF] text-sm font-semibold text-[#7A1F2B]">
          {{ section.title }}
        </legend>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-x-5 gap-y-4">
          <label
            v-for="field in section.fields"
            :key="field.key"
            class="block text-xs font-medium text-[#6B5D45]"
            :class="{ 'sm:col-span-2': field.wide }">
            {{ field.label }}
            <span v-if="field.required" class="text-[#B23A32]">*</span>
            <textarea
              v-if="field.type === 'textarea'"
              v-model="form[field.key]"
              rows="2"
              :placeholder="field.placeholder"
              :class="fieldClass"></textarea>
            <input
              v-else
              v-model="form[field.key]"
              :type="field.type ?? 'text'"
              :required="field.required"
              :placeholder="field.placeholder"
              :list="field.options && `client-${field.key}`"
              autocomplete="off"
              :class="fieldClass" />
            <datalist v-if="field.options" :id="`client-${field.key}`">
              <option
                v-for="option in field.options"
                :key="option"
                :value="option" />
            </datalist>
          </label>
        </div>
      </fieldset>

      <div
        class="sticky -bottom-5 -mx-6 -mb-5 px-6 py-4 bg-white border-t border-[#E5D9BF]">
        <p
          v-if="formError"
          class="mb-3 text-sm text-[#B23A32] bg-[#B23A32]/10 px-3 py-2 rounded-lg">
          {{ formError }}
        </p>
        <div class="flex justify-end gap-3 text-sm font-medium">
          <button
            type="button"
            @click="emit('hide')"
            class="px-5 py-2.5 text-[#6B5D45] rounded-lg hover:bg-[#E5D9BF]/50 transition">
            Batal
          </button>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="px-6 py-2.5 bg-[#7A1F2B] text-white rounded-lg hover:bg-[#5F1621] transition disabled:opacity-50">
            {{ isSubmitting ? "Menyimpan..." : "Simpan" }}
          </button>
        </div>
      </div>
    </form>
  </ChildModalWrapper>
</template>
