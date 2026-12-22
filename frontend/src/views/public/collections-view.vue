<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { ArrowLeft } from "lucide-vue-next";
import SiteShell from "../../components/site/site-shell.vue";
import SiteStatus from "../../components/site/site-status.vue";
import CollectionCard from "../../components/site/collection-card.vue";
import PhotoLightbox from "../../components/site/photo-lightbox.vue";
import RichText from "../../components/site/rich-text.vue";
import SectionHeading from "../../components/site/section-heading.vue";
import SocialIcon from "../../components/site/social-icon.vue";
import {
  applySeo,
  mediaUrl,
  orderLabel,
  siteCollections,
  siteWhatsappLink,
  useSite,
} from "../../composables/site/useSite";

// Satu halaman untuk daftar koleksi, atau isi satu koleksi kalau ada id.
const route = useRoute();
const { content, hasError, load } = useSite();
const openPhoto = ref<number | null>(null);

const collections = computed(() =>
  content.value ? siteCollections(content.value) : []
);
const collection = computed(() =>
  collections.value.find((item) => item.id === route.params.id)
);
const whatsapp = computed(() =>
  content.value
    ? siteWhatsappLink(
        content.value.settings,
        collection.value &&
          `Hello, I would like to ask about ${collection.value.title}.`
      )
    : null
);

onMounted(async () => {
  window.scrollTo(0, 0);
  await load();
  if (content.value)
    applySeo(content.value.settings, collection.value?.title ?? "Collections");
});
</script>

<template>
  <SiteStatus v-if="!content" :has-error="hasError" @retry="load" />
  <SiteShell v-else :content="content">
    <div class="max-w-[1440px] mx-auto px-6 lg:px-10 py-14 lg:py-20">
      <template v-if="!route.params.id">
        <SectionHeading eyebrow="Our Icons" title="All Collections" />
        <p
          v-if="collections.length === 0"
          class="mt-14 text-center font-fell text-2xl">
          Our collections are coming soon.
        </p>
        <div
          v-else
          class="mt-14 grid grid-cols-2 lg:grid-cols-4 gap-x-4 gap-y-10 sm:gap-x-12 lg:gap-x-[60px]">
          <CollectionCard
            v-for="item in collections"
            :key="item.id"
            :item="item" />
        </div>
      </template>

      <template v-else>
        <RouterLink
          to="/collections"
          class="inline-flex items-center gap-2 py-2 mb-6 hover:underline">
          <ArrowLeft :size="18" />
          All collections
        </RouterLink>
        <p v-if="!collection" class="py-20 text-center font-fell text-2xl">
          This collection is not available.
        </p>
        <template v-else>
          <SectionHeading eyebrow="Our Icons" :title="collection.title" />
          <div
            v-if="collection.text"
            class="max-w-[860px] mx-auto mt-10 text-center font-fell text-xl sm:text-2xl leading-relaxed text-black">
            <RichText :text="collection.text" />
          </div>
          <p
            v-if="collection.photos.length === 0"
            class="mt-14 text-center font-fell text-2xl">
            Photos of this collection are coming soon.
          </p>
          <ul v-else class="mt-14 grid grid-cols-2 lg:grid-cols-3 gap-4 lg:gap-10">
            <li v-for="(photo, index) in collection.photos" :key="index">
              <button
                type="button"
                :aria-label="photo.caption || `Open photo ${index + 1}`"
                class="block w-full aspect-[262/347] overflow-hidden rounded-2xl shadow-lg bg-[#dfdcc4]"
                @click="openPhoto = index">
                <img
                  :src="mediaUrl(photo.url)"
                  alt=""
                  loading="lazy"
                  class="w-full h-full object-cover transition-transform duration-500 hover:scale-105" />
              </button>
              <p v-if="photo.caption" class="mt-3 text-center sm:text-lg">
                {{ photo.caption }}
              </p>
            </li>
          </ul>
          <PhotoLightbox v-model="openPhoto" :photos="collection.photos" />
          <div class="flex flex-wrap justify-center gap-4 mt-14">
            <RouterLink
              v-if="orderLabel(content.settings)"
              :to="{ path: '/order', query: { about: collection.title } }"
              class="px-7 py-3 rounded-full font-semibold bg-linear-to-r from-[#51251e] to-[#8a3524] text-white shadow-lg hover:brightness-125 transition">
              {{ orderLabel(content.settings) }}
            </RouterLink>
            <a
              v-if="whatsapp"
              :href="whatsapp"
              target="_blank"
              rel="noopener"
              class="inline-flex items-center gap-2 px-5 py-3 rounded-full bg-linear-to-r from-[#8f6208] to-[#6b2d22] text-white shadow-lg hover:brightness-110 transition">
              <SocialIcon name="whatsapp" class="w-5 h-5" />
              Ask about this icon
            </a>
          </div>
        </template>
      </template>
    </div>
  </SiteShell>
</template>
