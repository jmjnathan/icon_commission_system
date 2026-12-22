<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute } from "vue-router";
import axios from "axios";
import { CircleCheck, ImagePlus, Plus, Trash2, X } from "lucide-vue-next";
import api from "../../services/api";
import SiteShell from "../../components/site/site-shell.vue";
import SiteStatus from "../../components/site/site-status.vue";
import SectionHeading from "../../components/site/section-heading.vue";
import { applySeo, useSite } from "../../composables/site/useSite";
import { toDateInput } from "../../utils/format";
import { CUSTOM_MAX_SIDE, CUSTOM_MIN_AREA } from "../../utils/pricing";
import { whatsappNumber } from "../../utils/whatsapp";

interface Option {
  id: number;
  name: string;
}
interface SizeOption extends Option {
  size: string;
  gold_leaf: boolean;
  raised_border: boolean;
  back_motif: boolean;
}
interface Options {
  subjects: Option[];
  sizes: SizeOption[];
  materials: Option[];
  styles: Option[];
}

const maxItems = 5;
const maxPhotos = 3;
const maxPhotoSize = 10 * 1024 * 1024;

const route = useRoute();
const { content, hasError, load } = useSite();
const options = ref<Options | null>(null);
const optionsError = ref(false);

async function loadAll() {
  optionsError.value = false;
  try {
    await Promise.all([
      load(),
      axios
        .get(`${api.defaults.baseURL}/public/order-options`)
        .then((response) => (options.value = response.data.data)),
    ]);
  } catch {
    optionsError.value = true;
  }
  if (content.value) applySeo(content.value.settings, "Order");
}
onMounted(() => {
  window.scrollTo(0, 0);
  loadAll();
});

let nextKey = 0;
const newIcon = (notes = "") => ({
  key: nextKey++,
  subject: "",
  // Angka untuk ukuran dari daftar, "custom", atau kosong kalau belum tahu.
  size: "" as number | "custom" | "",
  custom_length: null as number | null,
  custom_width: null as number | null,
  material_id: null as number | null,
  style_id: null as number | null,
  gold_leaf: false,
  raised_border: false,
  hook: false,
  back_cover: "",
  notes,
});
type Icon = ReturnType<typeof newIcon>;

const about = typeof route.query.about === "string" ? route.query.about : "";
const icons = ref<Icon[]>([
  newIcon(about ? `From the collection: ${about.slice(0, 150)}` : ""),
]);
const form = ref({
  name: "",
  phone: "",
  email: "",
  city: "",
  country: "Indonesia",
  address: "",
  deadline: "",
  notes: "",
  website: "",
});
const today = toDateInput();

const sizeOf = (icon: Icon) =>
  options.value?.sizes.find((size) => size.id === icon.size);

// Pilihan tambahan yang tidak ada untuk ukuran itu tidak ditawarkan.
const isOffered = (
  icon: Icon,
  key: "gold_leaf" | "raised_border" | "back_motif"
) => sizeOf(icon)?.[key] ?? true;

const photos = ref<{ file: File; url: string }[]>([]);
const error = ref("");

function addPhotos(event: Event) {
  const input = event.target as HTMLInputElement;
  error.value = "";
  for (const file of Array.from(input.files ?? [])) {
    if (photos.value.length >= maxPhotos) break;
    if (file.size > maxPhotoSize) {
      error.value = `${file.name} is larger than 10 MB.`;
      continue;
    }
    photos.value.push({ file, url: URL.createObjectURL(file) });
  }
  input.value = "";
}
function removePhoto(index: number) {
  URL.revokeObjectURL(photos.value[index].url);
  photos.value.splice(index, 1);
}
onUnmounted(() => photos.value.forEach((p) => URL.revokeObjectURL(p.url)));

function findProblem() {
  if (!whatsappNumber(form.value.phone))
    return "Please enter a valid WhatsApp number, for example 081234567890 or +1 415 555 0100.";
  for (const [index, icon] of icons.value.entries()) {
    if (icon.size !== "custom") continue;
    const length = icon.custom_length || 0;
    const width = icon.custom_width || 0;
    if (
      length * width <= CUSTOM_MIN_AREA ||
      Math.max(length, width) > CUSTOM_MAX_SIDE
    )
      return `Icon ${index + 1}: a custom size must be larger than 10x12 cm and at most ${CUSTOM_MAX_SIDE} cm per side.`;
  }
  return "";
}

const isSending = ref(false);
const sent = ref<{ id: number; name: string; phone: string } | null>(null);

async function submit() {
  error.value = findProblem();
  if (error.value) return;

  isSending.value = true;
  const body = new FormData();
  body.append(
    "data",
    JSON.stringify({
      ...form.value,
      items: icons.value.map(({ key: _key, size, ...icon }) => ({
        ...icon,
        size_id: typeof size === "number" ? size : null,
        custom_length: size === "custom" ? icon.custom_length : 0,
        custom_width: size === "custom" ? icon.custom_width : 0,
      })),
    })
  );
  photos.value.forEach((photo) => body.append("photos", photo.file));
  try {
    const response = await axios.post(
      `${api.defaults.baseURL}/public/order-requests`,
      body
    );
    sent.value = {
      id: response.data.data.id,
      name: form.value.name,
      phone: form.value.phone,
    };
    window.scrollTo(0, 0);
  } catch (err: any) {
    const message: string = err.response?.data?.error ?? "";
    error.value = message
      ? message.charAt(0).toUpperCase() + message.slice(1)
      : "Your request could not be sent. Please check your connection and try again.";
  } finally {
    isSending.value = false;
  }
}

const isClosed = computed(() => content.value?.settings.order_closed);

const panelClass =
  "p-6 sm:p-9 rounded-[28px] border border-white/80 bg-white/50 shadow-[0_16px_50px_rgba(81,37,30,.1)]";
const inputClass =
  "mt-1.5 w-full px-4 py-3 rounded-xl border border-[#cbb48c] bg-white/85 text-base text-[#192a3a] placeholder-[#7b7567] focus:outline-none focus:ring-2 focus:ring-[#a8701c]/50";
</script>

<template>
  <SiteStatus
    v-if="!content || (!options && !isClosed)"
    :has-error="hasError || optionsError"
    @retry="loadAll" />
  <SiteShell v-else :content="content">
    <div class="max-w-[960px] mx-auto px-4 sm:px-6 py-14 lg:py-20">
      <div v-if="sent" class="text-center" :class="panelClass" role="status">
        <CircleCheck :size="56" class="mx-auto text-[#3f7a4e]" />
        <h1 class="mt-5 font-fell text-4xl sm:text-5xl">
          Thank you, {{ sent.name }}!
        </h1>
        <p class="max-w-xl mx-auto mt-5 text-lg leading-relaxed">
          We have received your request<template v-if="sent.id">
            (no. {{ sent.id }})</template
          >. We will review it and message you on WhatsApp at
          <b>{{ sent.phone }}</b> to confirm the details, the price and the down
          payment.
        </p>
        <RouterLink
          to="/"
          class="inline-block mt-8 px-8 py-3.5 rounded-full bg-linear-to-r from-[#51251e] to-[#8a3524] text-white font-semibold shadow-lg hover:brightness-125 transition">
          Back to home
        </RouterLink>
      </div>

      <div v-else-if="isClosed" class="text-center" :class="panelClass">
        <h1 class="font-fell text-4xl">Orders are closed for now</h1>
        <p class="mt-4 text-lg">
          We are not taking new orders at the moment. Please come back later.
        </p>
      </div>

      <template v-else-if="options">
        <SectionHeading eyebrow="Commission" title="Order Your Icon" />
        <p class="max-w-2xl mx-auto mt-8 mb-10 text-center text-lg">
          Tell us what you have in mind. We will review your request and confirm
          the price and down payment with you on WhatsApp. Nothing is charged
          here.
        </p>

        <form class="space-y-6 font-medium" @submit.prevent="submit">
          <fieldset
            v-for="(icon, index) in icons"
            :key="icon.key"
            :class="panelClass">
            <legend class="sr-only">Icon {{ index + 1 }}</legend>
            <div class="flex items-center justify-between mb-5">
              <h2 class="font-fell text-3xl font-normal">Icon {{ index + 1 }}</h2>
              <button
                v-if="icons.length > 1"
                type="button"
                class="flex items-center gap-2 p-2 text-[#8a2a20] hover:underline"
                @click="icons.splice(index, 1)">
                <Trash2 :size="18" /> Remove
              </button>
            </div>
            <div class="grid gap-5 sm:grid-cols-2">
              <label class="sm:col-span-2">
                Who or what should be painted? *
                <input
                  v-model="icon.subject"
                  required
                  maxlength="200"
                  list="order-subjects"
                  placeholder="Choose from the list or type your own"
                  :class="inputClass" />
              </label>
              <label>
                Size
                <select v-model="icon.size" :class="inputClass">
                  <option value="">Not sure, please advise</option>
                  <option
                    v-for="size in options.sizes"
                    :key="size.id"
                    :value="size.id">
                    {{ size.name }} ({{ size.size }} cm)
                  </option>
                  <option value="custom">Custom size</option>
                </select>
              </label>
              <label>
                Style
                <select v-model="icon.style_id" :class="inputClass">
                  <option :value="null">Not sure, please advise</option>
                  <option
                    v-for="style in options.styles"
                    :key="style.id"
                    :value="style.id">
                    {{ style.name }}
                  </option>
                </select>
              </label>
              <template v-if="icon.size === 'custom'">
                <label>
                  Length (cm) *
                  <input
                    v-model.number="icon.custom_length"
                    type="number"
                    min="1"
                    :max="CUSTOM_MAX_SIDE"
                    step="any"
                    required
                    :class="inputClass" />
                </label>
                <label>
                  Width (cm) *
                  <input
                    v-model.number="icon.custom_width"
                    type="number"
                    min="1"
                    :max="CUSTOM_MAX_SIDE"
                    step="any"
                    required
                    :class="inputClass" />
                </label>
              </template>
              <label>
                Board material
                <select v-model="icon.material_id" :class="inputClass">
                  <option :value="null">Not sure, please advise</option>
                  <option
                    v-for="material in options.materials"
                    :key="material.id"
                    :value="material.id">
                    {{ material.name }}
                  </option>
                </select>
              </label>
              <label>
                Back finish
                <select v-model="icon.back_cover" :class="inputClass">
                  <option value="">Not sure, please advise</option>
                  <option value="flannel">Flannel cloth</option>
                  <option value="plain">Plain paint</option>
                  <option v-if="isOffered(icon, 'back_motif')" value="motif">
                    Painted motif (extra cost)
                  </option>
                </select>
              </label>
              <div class="sm:col-span-2 flex flex-wrap gap-x-8 gap-y-3">
                <label
                  v-if="isOffered(icon, 'gold_leaf')"
                  class="flex items-center gap-2.5">
                  <input v-model="icon.gold_leaf" type="checkbox" class="w-5 h-5 accent-[#7a3a22]" />
                  Gold leaf (extra cost)
                </label>
                <label
                  v-if="isOffered(icon, 'raised_border')"
                  class="flex items-center gap-2.5">
                  <input v-model="icon.raised_border" type="checkbox" class="w-5 h-5 accent-[#7a3a22]" />
                  Raised border (extra cost)
                </label>
                <label class="flex items-center gap-2.5">
                  <input v-model="icon.hook" type="checkbox" class="w-5 h-5 accent-[#7a3a22]" />
                  Wall hook
                </label>
              </div>
              <label class="sm:col-span-2">
                Notes for this icon
                <textarea
                  v-model="icon.notes"
                  rows="2"
                  maxlength="2000"
                  :class="inputClass"></textarea>
              </label>
            </div>
          </fieldset>
          <datalist id="order-subjects">
            <option
              v-for="subject in options.subjects"
              :key="subject.id"
              :value="subject.name"></option>
          </datalist>
          <button
            v-if="icons.length < maxItems"
            type="button"
            class="flex items-center gap-2 mx-auto px-6 py-3 rounded-full border border-white/80 bg-white/60 shadow-sm font-semibold hover:bg-white/90 transition"
            @click="icons.push(newIcon())">
            <Plus :size="20" /> Add another icon
          </button>

          <section :class="panelClass">
            <h2 class="mb-5 font-fell text-3xl font-normal">Your Details</h2>
            <div class="grid gap-5 sm:grid-cols-2">
              <label>
                Full name *
                <input v-model="form.name" required maxlength="200" autocomplete="name" :class="inputClass" />
              </label>
              <label>
                WhatsApp number *
                <input
                  v-model="form.phone"
                  required
                  type="tel"
                  maxlength="30"
                  autocomplete="tel"
                  placeholder="081234567890"
                  :class="inputClass" />
              </label>
              <label>
                City *
                <input v-model="form.city" required maxlength="200" autocomplete="address-level2" :class="inputClass" />
              </label>
              <label>
                Country *
                <input v-model="form.country" required maxlength="200" autocomplete="country-name" :class="inputClass" />
              </label>
              <label>
                Email
                <input v-model="form.email" type="email" maxlength="200" autocomplete="email" :class="inputClass" />
              </label>
              <label>
                Needed by
                <input v-model="form.deadline" type="date" :min="today" :class="inputClass" />
              </label>
              <label class="sm:col-span-2">
                Shipping address
                <textarea v-model="form.address" rows="2" maxlength="2000" autocomplete="street-address" :class="inputClass"></textarea>
              </label>
              <label class="sm:col-span-2">
                Anything else we should know?
                <textarea v-model="form.notes" rows="3" maxlength="2000" :class="inputClass"></textarea>
              </label>
              <!-- Jebakan bot: tidak terlihat dan dilewati pembaca layar. -->
              <input
                v-model="form.website"
                name="website"
                tabindex="-1"
                autocomplete="off"
                aria-hidden="true"
                class="absolute -left-[9999px]" />
            </div>

            <p class="mt-6">Reference photos (up to {{ maxPhotos }})</p>
            <div class="flex flex-wrap gap-3 mt-2">
              <div
                v-for="(photo, index) in photos"
                :key="photo.url"
                class="relative w-24 h-24 overflow-hidden rounded-xl border border-[#cbb48c]">
                <img :src="photo.url" :alt="photo.file.name" class="w-full h-full object-cover" />
                <button
                  type="button"
                  :aria-label="`Remove ${photo.file.name}`"
                  class="absolute top-1 right-1 p-1 rounded-full bg-black/65 text-white"
                  @click="removePhoto(index)">
                  <X :size="16" />
                </button>
              </div>
              <label
                v-if="photos.length < maxPhotos"
                class="flex flex-col items-center justify-center gap-1 w-24 h-24 rounded-xl border-2 border-dashed border-[#a8875a] text-sm cursor-pointer hover:bg-white/60 focus-within:ring-2 focus-within:ring-[#a8701c]/50">
                <ImagePlus :size="24" /> Add
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/webp,image/gif"
                  multiple
                  class="sr-only"
                  aria-label="Add reference photos"
                  @change="addPhotos" />
              </label>
            </div>
          </section>

          <p
            v-if="error"
            role="alert"
            class="p-4 rounded-xl border border-[#b23a32]/40 bg-[#fbeae6] text-[#8a2a20]">
            {{ error }}
          </p>
          <button
            type="submit"
            :disabled="isSending"
            class="w-full py-4 rounded-full bg-linear-to-r from-[#51251e] to-[#8a3524] text-white text-lg font-semibold shadow-lg hover:brightness-125 disabled:opacity-60 transition">
            {{ isSending ? "Sending..." : "Send Order Request" }}
          </button>
        </form>
      </template>
    </div>
  </SiteShell>
</template>
