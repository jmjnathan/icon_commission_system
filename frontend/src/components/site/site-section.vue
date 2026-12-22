<script setup lang="ts">
import { computed, ref } from "vue";
import { ChevronDown, ChevronLeft, ChevronRight } from "lucide-vue-next";
import {
  isEmptySection,
  mediaUrl,
  orderLabel,
  siteWhatsappLink,
  type SiteLink as SiteMenuLink,
  type SiteSection,
  type SiteSettings,
} from "../../composables/site/useSite";
import CollectionCard from "./collection-card.vue";
import PhotoLightbox from "./photo-lightbox.vue";
import RichText from "./rich-text.vue";
import SectionHeading from "./section-heading.vue";
import SiteLink from "./site-link.vue";
import SocialIcon from "./social-icon.vue";

const props = defineProps<{
  section: SiteSection;
  settings: SiteSettings;
  preview?: boolean;
  menu?: SiteMenuLink[];
}>();

const maxCollections = 8;
const testimonialStep = 4;
const shownTestimonials = ref(testimonialStep);

const slide = ref(0);
const currentSlide = computed(
  () => props.section.photos[slide.value % props.section.photos.length]
);
function moveSlide(step: number) {
  const count = props.section.photos.length;
  slide.value = (slide.value + step + count) % count;
}

const order = computed(() => orderLabel(props.settings));

// Tombol pembuka: pemesanan, lalu menu pertama yang menuju suatu bagian.
const heroLinks = computed(() =>
  [
    ...(order.value ? [{ label: order.value, url: "/order" }] : []),
    ...(props.menu ?? []).filter((link) => link.url.startsWith("#")),
  ].slice(0, 2)
);

const openPhoto = ref<number | null>(null);
const whatsapp = computed(() => siteWhatsappLink(props.settings));

// Tanpa foto dan tombol, langkah pemesanan memakai seluruh lebar halaman.
const hasCommissionAside = computed(
  () =>
    props.preview ||
    !!currentSlide.value ||
    !!(whatsapp.value && props.section.button_label)
);

</script>

<template>
  <section
    :id="section.id"
    :data-section="section.id"
    class="scroll-mt-24 lg:scroll-mt-28"
    :class="{
      'bg-linear-to-br from-[#192a3a] via-[#3d2530] to-[#6b2d22] text-[#fbf0d6]':
        section.type === 'quote',
    }">
    <div
      v-if="section.type === 'hero'"
      class="max-w-[1440px] mx-auto px-6 lg:px-10 py-14 lg:py-10 lg:min-h-[calc(100vh-7rem)] grid items-center gap-14 lg:grid-cols-[1.35fr_1fr]">
      <div>
        <p
          v-if="section.eyebrow"
          class="flex items-center gap-3 text-sm sm:text-2xl lg:text-lg xl:text-2xl font-light text-[#1d6e96]">
          <span class="w-10 sm:w-16 h-px shrink-0 bg-[#c9943a]"></span>
          {{ section.eyebrow }}
        </p>
        <h1 class="mt-6 font-fell leading-none">
          <span class="block text-[42px] sm:text-[68px] lg:text-[60px] xl:text-[80px] 2xl:text-[88px]">{{ section.title }}</span>
          <em
            v-if="section.accent"
            class="block w-fit mt-2 py-2 pr-4 bg-linear-to-r from-[#51251e] via-[#8a3524] to-[#a8701c] bg-clip-text text-[46px] sm:text-[88px] lg:text-[74px] xl:text-[100px] 2xl:text-[112px] text-transparent">
            {{ section.accent }}
          </em>
        </h1>
        <p v-if="section.subtitle" class="mt-6 font-fell text-3xl sm:text-[34px]">
          {{ section.subtitle }}
        </p>
        <div
          v-if="section.text"
          class="mt-9 max-w-[600px] font-fell text-xl sm:text-2xl leading-snug">
          <RichText :text="section.text" />
        </div>
        <div v-if="heroLinks.length" class="flex flex-wrap gap-3 sm:gap-4 mt-10">
          <SiteLink
            v-for="(link, index) in heroLinks"
            :key="link.label + link.url"
            :to="link.url"
            class="px-6 sm:px-8 py-3.5 sm:py-4 rounded-full sm:text-lg font-semibold transition"
            :class="
              index === 0
                ? 'bg-linear-to-r from-[#51251e] to-[#8a3524] text-white shadow-lg hover:brightness-125'
                : 'border border-white/80 bg-white/50 shadow-sm hover:bg-white/80'
            ">
            {{ link.label }}
          </SiteLink>
        </div>
      </div>
      <div
        v-if="section.image"
        class="w-fit max-w-full mx-auto lg:mr-0 p-3 sm:p-4 rounded-[32px] border border-white/80 bg-white/40 shadow-[0_30px_80px_-20px_rgba(81,37,30,.55)]">
        <img
          :src="mediaUrl(section.image)"
          :alt="[section.title, section.accent].filter(Boolean).join(' ')"
          class="w-full max-w-[468px] lg:w-auto lg:max-w-full lg:h-[clamp(420px,calc(100vh-14rem),600px)] object-cover rounded-[20px]" />
      </div>
    </div>

    <div v-else class="max-w-[1440px] mx-auto px-6 lg:px-10 py-16 lg:py-24">
      <SectionHeading
        v-if="section.type !== 'quote'"
        :eyebrow="section.eyebrow"
        :title="section.title" />

      <p
        v-if="preview && isEmptySection(section)"
        class="mt-10 p-8 border-2 border-dashed border-[#c9943a]/60 text-center">
        Bagian ini belum ada isinya, jadi belum tampil ke pengunjung.
      </p>

      <template v-else-if="section.type === 'collections'">
        <div
          class="mt-12 lg:mt-20 flex flex-wrap justify-center gap-x-4 gap-y-10 sm:gap-x-12 lg:gap-x-[60px]">
          <CollectionCard
            v-for="item in section.items.slice(0, maxCollections)"
            :key="item.id"
            :item="item"
            class="w-[calc(50%-0.5rem)] sm:w-[calc(50%-1.5rem)] lg:w-[calc(25%-45px)]" />
        </div>
        <p v-if="section.button_label" class="mt-14 text-center">
          <RouterLink
            to="/collections"
            class="inline-block px-7 py-3 rounded-full border border-white/80 bg-white/50 shadow-sm sm:text-lg hover:bg-white/80 transition-colors">
            {{ section.button_label }}
          </RouterLink>
        </p>
      </template>

      <figure
        v-else-if="section.type === 'quote'"
        class="max-w-[1080px] mx-auto py-8 text-center font-fell">
        <blockquote class="text-xl sm:text-2xl leading-snug italic">
          <RichText :text="section.text" />
        </blockquote>
        <figcaption v-if="section.subtitle" class="mt-6 text-lg sm:text-xl">
          {{ section.subtitle }}
        </figcaption>
      </figure>

      <template v-else-if="section.type === 'testimonials'">
        <ul class="mt-12 lg:mt-16 space-y-6">
          <li
            v-for="item in section.items.slice(0, shownTestimonials)"
            :key="item.id"
            class="flex gap-5 sm:gap-7 p-5 sm:p-7 rounded-3xl border border-white/80 bg-white/50 shadow-[0_8px_30px_rgba(81,37,30,.08)] lg:w-[54%] lg:even:ml-auto">
            <img
              v-if="item.image"
              :src="mediaUrl(item.image)"
              alt=""
              loading="lazy"
              class="w-14 h-14 sm:w-[100px] sm:h-[100px] shrink-0 rounded-full object-cover" />
            <span
              v-else
              aria-hidden="true"
              class="flex items-center justify-center w-14 h-14 sm:w-[100px] sm:h-[100px] shrink-0 rounded-full bg-linear-to-br from-[#f6e3b4] to-[#e3b878] font-fell text-2xl sm:text-4xl">
              {{ item.title.charAt(0) }}
            </span>
            <div class="flex-1 min-w-0">
              <div class="flex flex-wrap items-center justify-between gap-x-4">
                <p class="text-lg sm:text-xl">
                  {{ [item.title, item.subtitle].filter(Boolean).join(" - ") }}
                </p>
                <p
                  v-if="item.rating"
                  role="img"
                  :aria-label="`${item.rating} out of 5 stars`"
                  class="text-2xl sm:text-3xl leading-none text-[#c9943a]">
                  {{ "★".repeat(item.rating) }}
                </p>
              </div>
              <div class="mt-3 sm:text-lg leading-snug">
                <RichText :text="item.text" />
              </div>
            </div>
          </li>
        </ul>
        <p
          v-if="section.items.length > shownTestimonials"
          class="mt-12 text-center">
          <button
            type="button"
            class="px-7 py-3 rounded-full border border-white/80 bg-white/50 shadow-sm font-fell text-xl hover:bg-white/80 transition-colors"
            @click="shownTestimonials += testimonialStep">
            {{ section.button_label || "SHOW MORE" }}
          </button>
        </p>
      </template>

      <div
        v-else-if="section.type === 'commission'"
        class="mt-12 text-black"
        :class="
          hasCommissionAside
            ? 'grid gap-12 lg:grid-cols-[1fr_360px] lg:gap-16'
            : 'max-w-[1160px] mx-auto'
        ">
        <div class="font-fell text-xl sm:text-2xl leading-snug">
          <RichText :text="section.text" />
          <ol class="grid gap-5 sm:grid-cols-2 mt-9">
            <li
              v-for="(item, index) in section.items"
              :key="item.id"
              class="p-6 sm:p-7 rounded-3xl border border-white/80 bg-white/50 shadow-[0_8px_30px_rgba(81,37,30,.08)]">
              <span
                class="flex items-center justify-center w-12 h-12 shrink-0 rounded-full bg-linear-to-br from-[#b67f22] to-[#7a3a22] text-white shadow-md">
                {{ index + 1 }}
              </span>
              <div class="mt-5">
                <h3 class="text-2xl sm:text-[28px]">{{ item.title }}</h3>
                <div class="mt-2 text-lg sm:text-[22px]"><RichText :text="item.text" /></div>
              </div>
            </li>
          </ol>
          <p v-if="order" class="mt-10 text-center">
            <SiteLink
              to="/order"
              class="inline-block px-10 py-4 rounded-full font-sans text-lg font-semibold bg-linear-to-r from-[#51251e] to-[#8a3524] text-white shadow-lg hover:brightness-125 transition">
              {{ order }}
            </SiteLink>
          </p>
        </div>
        <div
          v-if="hasCommissionAside"
          class="w-full max-w-[360px] mx-auto text-center">
          <div
            v-if="currentSlide"
            class="relative aspect-[316/402] overflow-hidden rounded-2xl shadow-[0_16px_40px_-10px_rgba(81,37,30,.4)] bg-[#dfdcc4]"
            aria-roledescription="carousel">
            <img
              :src="mediaUrl(currentSlide.url)"
              :alt="currentSlide.caption"
              class="w-full h-full object-cover" />
            <p
              v-if="currentSlide.caption"
              class="absolute bottom-0 inset-x-0 px-3 pt-8 pb-3 bg-linear-to-t from-black/70 to-transparent text-white">
              {{ currentSlide.caption }}
            </p>
            <template v-if="section.photos.length > 1">
              <button
                type="button"
                aria-label="Previous photo"
                class="absolute left-2 top-1/2 -translate-y-1/2 p-2 rounded-full bg-black/45 text-white hover:bg-black/70"
                @click="moveSlide(-1)">
                <ChevronLeft :size="22" />
              </button>
              <button
                type="button"
                aria-label="Next photo"
                class="absolute right-2 top-1/2 -translate-y-1/2 p-2 rounded-full bg-black/45 text-white hover:bg-black/70"
                @click="moveSlide(1)">
                <ChevronRight :size="22" />
              </button>
            </template>
          </div>
          <p
            v-else-if="preview"
            class="p-8 border-2 border-dashed border-[#c9943a]/60">
            Foto carousel belum dipilih.
          </p>
          <template v-if="whatsapp && section.button_label">
            <p
              v-if="section.subtitle"
              class="mt-4 font-fell text-2xl text-[#8f6212]">
              {{ section.subtitle }}
            </p>
            <a
              :href="whatsapp"
              target="_blank"
              rel="noopener"
              class="inline-flex items-center gap-2 mt-4 px-4 py-3 rounded-full bg-linear-to-r from-[#8f6208] to-[#6b2d22] text-white shadow-lg hover:brightness-110 transition">
              <SocialIcon name="whatsapp" class="w-5 h-5" />
              {{ section.button_label }}
            </a>
          </template>
          <p
            v-else-if="preview"
            class="mt-4 p-4 border-2 border-dashed border-[#c9943a]/60">
            Tombol WhatsApp tampil setelah nomornya diisi di Pengaturan.
          </p>
        </div>
      </div>

      <div v-else-if="section.type === 'story'" class="max-w-[1160px] mx-auto mt-12 lg:mt-16 p-6 sm:p-10 lg:p-14 rounded-[32px] border border-white/80 bg-white/45 shadow-[0_16px_50px_rgba(81,37,30,.1)] text-black">
        <div class="flex flex-col lg:flex-row gap-10 lg:gap-14">
          <img
            v-if="section.image"
            :src="mediaUrl(section.image)"
            :alt="section.title"
            loading="lazy"
            class="w-full max-w-[322px] h-fit mx-auto lg:mx-0 shrink-0 aspect-[322/400] object-cover rounded-2xl shadow-[0_16px_40px_-10px_rgba(81,37,30,.4)]" />
          <div
            class="flex-1 font-fell text-xl sm:text-2xl leading-relaxed sm:leading-9">
            <RichText :text="section.text" />
          </div>
        </div>
        <div
          v-if="settings.socials.length"
          class="mt-10 pt-8 border-t border-[#a8701c]/25 font-fell text-lg sm:text-xl">
          <p>{{ section.subtitle }}</p>
          <div class="flex flex-wrap gap-x-8 gap-y-3 mt-3">
            <SiteLink
              v-for="link in settings.socials"
              :key="link.label + link.url"
              :to="link.url"
              class="flex items-center gap-2 hover:underline">
              <SocialIcon
                :name="link.url.includes('instagram.com') ? 'instagram' : 'link'"
                class="w-6 h-6" />
              {{ link.label }}
            </SiteLink>
          </div>
        </div>
      </div>

      <template v-else-if="section.type === 'gallery'">
        <div class="mt-12 grid grid-cols-2 lg:grid-cols-4 gap-4 lg:gap-6">
          <button
            v-for="(photo, index) in section.photos"
            :key="photo.url + index"
            type="button"
            :aria-label="photo.caption || `Open photo ${index + 1}`"
            class="aspect-square overflow-hidden rounded-2xl shadow-md bg-[#dfdcc4]"
            @click="openPhoto = index">
            <img
              :src="mediaUrl(photo.url)"
              alt=""
              loading="lazy"
              class="w-full h-full object-cover transition-transform duration-500 hover:scale-105" />
          </button>
        </div>
        <PhotoLightbox v-model="openPhoto" :photos="section.photos" />
      </template>

      <div
        v-else-if="section.type === 'text'"
        class="max-w-[860px] mx-auto mt-10 font-fell text-xl sm:text-2xl leading-relaxed text-black">
        <RichText :text="section.text" />
      </div>

      <div
        v-else-if="section.type === 'faq'"
        class="max-w-[860px] mx-auto mt-10 space-y-4">
        <details
          v-for="item in section.items"
          :key="item.id"
          class="group px-5 sm:px-7 rounded-2xl border border-white/80 bg-white/50 shadow-sm">
          <summary
            class="flex items-center justify-between gap-4 py-5 cursor-pointer list-none font-fell text-xl sm:text-2xl [&::-webkit-details-marker]:hidden">
            {{ item.title }}
            <ChevronDown
              :size="22"
              class="shrink-0 transition-transform group-open:rotate-180" />
          </summary>
          <div class="pb-6 text-lg leading-relaxed text-black">
            <RichText :text="item.text" />
          </div>
        </details>
      </div>
    </div>
  </section>
</template>
