<script setup lang="ts">
import { onMounted, ref } from "vue";
import { Pencil, Plus, Trash2 } from "lucide-vue-next";
import AppLayout from "../../components/layout/sidebar-app-layout.vue";
import DataTablesComponent, {
  type Column,
} from "../../components/tables/data-tables-component.vue";
import ChildModalWrapper from "../../components/modal/child-modal-wrapper.vue";
import OverlayMenu from "../../components/button/overlay-menu.vue";
import {
  roleLabel,
  roles,
  userLabel,
  useUsers,
  type User,
} from "../../composables/useUsers";
import { useToast } from "../../composables/etc/useToast";
import { useConfirm } from "../../composables/etc/useConfirm";
import { apiError, formatDate } from "../../utils/format";

const { users, isLoading, fetchAll, create, update, remove } = useUsers();
const toast = useToast();
const { confirm } = useConfirm();
const currentUsername = localStorage.getItem("username");

onMounted(async () => {
  try {
    await fetchAll();
  } catch (err) {
    toast.error(apiError(err, "Gagal memuat pengguna"));
  }
});

const columns: Column[] = [
  { key: "aksi", label: "Aksi", align: "center", width: "80px" },
  { key: "name", label: "Nama" },
  { key: "username", label: "Username" },
  { key: "role", label: "Peran" },
  { key: "created_at", label: "Dibuat" },
];

const showModal = ref(false);
const editing = ref<User | null>(null);
const username = ref("");
const name = ref("");
const password = ref("");
const role = ref("painter");
const formError = ref("");
const isSubmitting = ref(false);

function openModal(user: User | null) {
  editing.value = user;
  username.value = user?.username ?? "";
  name.value = user?.name ?? "";
  password.value = "";
  role.value = user?.role ?? "painter";
  formError.value = "";
  showModal.value = true;
}

async function handleSubmit() {
  isSubmitting.value = true;
  formError.value = "";
  try {
    if (editing.value) {
      await update(editing.value.id, {
        name: name.value,
        role: role.value,
        password: password.value,
      });
    } else {
      await create({
        username: username.value,
        name: name.value,
        password: password.value,
        role: role.value,
      });
    }
    toast.success("Pengguna disimpan");
    showModal.value = false;
  } catch (err) {
    formError.value = apiError(err, "Gagal menyimpan pengguna");
  } finally {
    isSubmitting.value = false;
  }
}

async function handleDelete(user: User) {
  const confirmed = await confirm({
    title: "Hapus Pengguna",
    message: `Hapus akun "${userLabel(user)}"? Akun ini langsung tidak bisa masuk lagi. Data yang pernah dicatatnya tetap ada.`,
    confirmLabel: "Ya, Hapus",
    danger: true,
  });
  if (!confirmed) return;

  try {
    await remove(user.id);
    toast.success("Pengguna dihapus");
  } catch (err) {
    toast.error(apiError(err, "Gagal menghapus pengguna"));
  }
}

function menuItems(user: User) {
  return [
    { label: "Edit", icon: Pencil, command: () => openModal(user) },
    {
      label: "Hapus",
      icon: Trash2,
      danger: true,
      command: () => handleDelete(user),
    },
  ];
}

const fieldClass =
  "mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40 disabled:bg-[#F5EFE3]";
</script>

<template>
  <AppLayout>
    <div class="flex flex-wrap items-start justify-between gap-4 mb-6">
      <div>
        <h1 class="text-2xl font-semibold text-[#3A2E1F] mb-1">Pengguna</h1>
        <p class="text-sm text-[#8A7A5C]">
          Pelukis hanya bisa melihat pesanan yang sedang dikerjakan dan
          mengunggah foto progres.
        </p>
      </div>
      <button
        type="button"
        @click="openModal(null)"
        class="flex items-center gap-2 px-4 py-2.5 text-sm font-medium text-white bg-[#7A1F2B] rounded-lg hover:bg-[#5F1621] transition">
        <Plus :size="16" />
        Tambah Pengguna
      </button>
    </div>

    <DataTablesComponent
      :columns="columns"
      :items="users"
      :is-loading="isLoading"
      row-key="id">
      <template #aksi="{ item }">
        <span
          v-if="item.username === currentUsername"
          class="text-xs text-[#8A7A5C]">
          Anda
        </span>
        <OverlayMenu v-else :items="menuItems(item)" />
      </template>
      <template #name="{ item }">
        <span class="font-medium text-[#3A2E1F]">{{ item.name || "-" }}</span>
      </template>
      <template #role="{ item }">{{ roleLabel(item.role) }}</template>
      <template #created_at="{ item }">
        {{ formatDate(item.created_at) }}
      </template>
    </DataTablesComponent>

    <ChildModalWrapper
      :visible="showModal"
      :header-title="editing ? 'Edit Pengguna' : 'Tambah Pengguna'"
      width-class="w-full max-w-md"
      @hide="showModal = false">
      <form
        @submit.prevent="handleSubmit"
        class="space-y-4 text-xs font-medium text-[#6B5D45]">
        <label class="block">
          Nama{{ role === "painter" ? " Pelukis" : "" }}
          <input
            v-model.trim="name"
            type="text"
            :required="role === 'painter'"
            maxlength="60"
            autocomplete="off"
            placeholder="Tampil di pilihan pelukis dan kartu ikon"
            :class="fieldClass" />
        </label>
        <label class="block">
          Username (untuk login)
          <input
            v-model="username"
            type="text"
            required
            maxlength="30"
            autocomplete="off"
            :disabled="!!editing"
            :class="fieldClass" />
        </label>
        <label class="block">
          Peran
          <select v-model="role" :class="fieldClass">
            <option v-for="r in roles" :key="r.value" :value="r.value">
              {{ r.label }}
            </option>
          </select>
        </label>
        <label class="block">
          {{
            editing
              ? "Password Baru (kosongkan kalau tidak diganti)"
              : "Password (minimal 8 karakter)"
          }}
          <input
            v-model="password"
            type="password"
            :required="!editing"
            minlength="8"
            maxlength="72"
            autocomplete="new-password"
            :class="fieldClass" />
        </label>
        <p
          v-if="formError"
          class="text-sm text-[#B23A32] bg-[#B23A32]/10 px-3 py-2 rounded-lg">
          {{ formError }}
        </p>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 text-sm bg-[#7A1F2B] text-white rounded-lg hover:bg-[#5F1621] transition disabled:opacity-50">
          {{ isSubmitting ? "Menyimpan..." : "Simpan" }}
        </button>
      </form>
    </ChildModalWrapper>
  </AppLayout>
</template>
