<script setup lang="ts">
import { ref, watch } from "vue";
import ChildModalWrapper from "./child-modal-wrapper.vue";
import { useAuth } from "../../composables/useAuth";
import { useToast } from "../../composables/etc/useToast";
import { apiError } from "../../utils/format";

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ hide: [] }>();

const { changePassword } = useAuth();
const toast = useToast();

const current = ref("");
const next = ref("");
const repeat = ref("");
const formError = ref("");
const isSubmitting = ref(false);

watch(
  () => props.visible,
  () => {
    current.value = next.value = repeat.value = formError.value = "";
  }
);

async function handleSubmit() {
  if (next.value !== repeat.value) {
    formError.value = "Ulangi password baru tidak sama";
    return;
  }

  isSubmitting.value = true;
  formError.value = "";
  try {
    await changePassword(current.value, next.value);
    toast.success("Password diganti");
    emit("hide");
  } catch (err) {
    formError.value = apiError(err, "Gagal mengganti password");
  } finally {
    isSubmitting.value = false;
  }
}

const fieldClass =
  "mt-1.5 w-full px-4 py-2.5 border border-[#D9CBB0] rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-[#C9A24B]/40";
</script>

<template>
  <ChildModalWrapper
    :visible="visible"
    header-title="Ganti Password"
    width-class="w-full max-w-md"
    @hide="emit('hide')">
    <form
      @submit.prevent="handleSubmit"
      class="space-y-4 text-xs font-medium text-[#6B5D45]">
      <label class="block">
        Password Sekarang
        <input
          v-model="current"
          type="password"
          required
          autocomplete="current-password"
          :class="fieldClass" />
      </label>
      <label class="block">
        Password Baru (minimal 8 karakter)
        <input
          v-model="next"
          type="password"
          required
          minlength="8"
          maxlength="72"
          autocomplete="new-password"
          :class="fieldClass" />
      </label>
      <label class="block">
        Ulangi Password Baru
        <input
          v-model="repeat"
          type="password"
          required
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
</template>
