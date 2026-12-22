<script setup lang="ts">
import { computed, ref } from "vue";
import { Menu, X } from "lucide-vue-next";
import {
  mediaUrl,
  orderLabel,
  visibleMenu,
  type SiteContent,
} from "../../composables/site/useSite";
import SiteLink from "./site-link.vue";
import SocialIcon from "./social-icon.vue";
import defaultLogo from "../../assets/logo.png";

const props = defineProps<{ content: SiteContent }>();
const settings = computed(() => props.content.settings);
const logo = computed(() => mediaUrl(settings.value.logo) || defaultLogo);
const isMenuOpen = ref(false);

const menu = computed(() => visibleMenu(props.content));
const order = computed(() => orderLabel(settings.value));
const year = new Date().getFullYear();
</script>

<template>
  <div class="site-page min-h-screen flex flex-col text-[#192a3a]">
    <header class="sticky top-3 lg:top-4 z-30 px-3 lg:px-6 pointer-events-none">
      <!-- Menu HP ikut di dalam panel ini supaya kacanya menyatu. -->
      <div
        data-section="settings"
        class="max-w-[1560px] mx-auto rounded-[28px] border border-white/70 bg-white/55 backdrop-blur-xl backdrop-saturate-150 shadow-[0_8px_32px_rgba(81,37,30,.14),inset_0_1px_0_rgba(255,255,255,.8)] pointer-events-auto">
        <div
          class="px-4 sm:px-6 lg:px-8 h-20 lg:h-24 flex items-center justify-between gap-6">
          <SiteLink to="/" class="flex items-center gap-3 sm:gap-5">
            <img
              :src="logo"
              alt=""
              class="w-14 h-14 lg:w-[72px] lg:h-[72px] shrink-0 rounded-full object-cover shadow-md" />
            <span class="text-black">
              <span class="block text-xl sm:text-2xl xl:text-[32px] leading-tight">
                {{ settings.brand }}
              </span>
              <span class="block text-sm sm:text-base xl:text-lg italic font-light">
                {{ settings.tagline }}
              </span>
            </span>
          </SiteLink>
          <nav
            aria-label="Main"
            class="hidden lg:flex items-center gap-1 xl:gap-2 xl:text-lg font-semibold text-black">
            <SiteLink
              v-for="link in menu"
              :key="link.label + link.url"
              :to="link.url"
              class="px-3 xl:px-5 py-3 rounded-full whitespace-nowrap transition"
              :class="
                link.url === '/login'
                  ? 'border border-[#51251e]/40 hover:bg-white/70'
                  : 'hover:bg-white/70'
              ">
              {{ link.label }}
            </SiteLink>
            <SiteLink
              v-if="order"
              to="/order"
              class="ml-1 xl:ml-2 px-5 xl:px-7 py-3 rounded-full whitespace-nowrap bg-linear-to-r from-[#51251e] to-[#8a3524] text-white shadow-md hover:brightness-125 transition">
              {{ order }}
            </SiteLink>
          </nav>
          <button
            v-if="menu.length || order"
            type="button"
            class="p-3 -mr-2 lg:hidden"
            :aria-label="isMenuOpen ? 'Close menu' : 'Open menu'"
            :aria-expanded="isMenuOpen"
            @click="isMenuOpen = !isMenuOpen">
            <X v-if="isMenuOpen" :size="28" />
            <Menu v-else :size="28" />
          </button>
        </div>
        <nav
          v-if="isMenuOpen"
          aria-label="Main"
          class="lg:hidden px-4 pb-3 border-t border-white/60">
          <SiteLink
            v-for="link in menu"
            :key="link.label + link.url"
            :to="link.url"
            class="block py-3 text-lg font-semibold"
            @click="isMenuOpen = false">
            {{ link.label }}
          </SiteLink>
          <SiteLink
            v-if="order"
            to="/order"
            class="block my-2 py-3.5 rounded-full text-center text-lg font-semibold bg-linear-to-r from-[#51251e] to-[#8a3524] text-white shadow-md"
            @click="isMenuOpen = false">
            {{ order }}
          </SiteLink>
        </nav>
      </div>
    </header>

    <main class="flex-1"><slot /></main>

    <footer
      data-section="settings"
      class="bg-linear-to-br from-[#5d2d24] via-[#3e2723] to-[#192a3a] text-white">
      <div
        class="max-w-[1440px] mx-auto px-6 lg:px-10 pt-14 pb-20 grid gap-12 md:grid-cols-[2fr_1fr_1fr]">
        <div>
          <div class="flex items-center gap-5">
            <img
              :src="logo"
              alt=""
              class="w-16 h-16 rounded-full object-cover bg-white" />
            <div>
              <p class="text-[25px] leading-tight">{{ settings.brand }}</p>
              <p class="text-[15px] italic font-light">
                {{ settings.tagline }}
              </p>
            </div>
          </div>
          <p
            v-if="settings.footer_text"
            class="mt-6 max-w-sm font-fell text-lg text-white/80 whitespace-pre-line">
            {{ settings.footer_text }}
          </p>
        </div>
        <nav v-if="menu.length" aria-label="Footer">
          <h2 class="font-fell text-2xl text-[#d9a545]">Navigate</h2>
          <SiteLink
            v-for="link in menu"
            :key="link.label + link.url"
            :to="link.url"
            class="block w-fit mt-3 text-white/85 hover:text-white hover:underline">
            {{ link.label }}
          </SiteLink>
        </nav>
        <div v-if="settings.socials.length">
          <h2 class="font-fell text-2xl text-[#d9a545]">Follow Us</h2>
          <SiteLink
            v-for="link in settings.socials"
            :key="link.label + link.url"
            :to="link.url"
            class="flex w-fit items-center gap-2 mt-3 text-white/85 hover:text-white hover:underline">
            <SocialIcon
              :name="link.url.includes('instagram.com') ? 'instagram' : 'link'"
              class="w-5 h-5" />
            {{ link.label }}
          </SiteLink>
        </div>
      </div>
      <p
        class="max-w-[1440px] mx-auto px-6 lg:px-10 py-6 border-t border-white/15 text-sm text-white/70">
        © {{ year }} {{ settings.brand }}
      </p>
    </footer>
  </div>
</template>

<style scoped>
/* Satu gradasi untuk seluruh halaman, jadi antarbagian tidak ada garis potong
   walaupun urutannya diubah dari editor. */
.site-page {
  background:
    radial-gradient(48rem 40rem at 92% 3%, #f0cf8f99, transparent 70%),
    radial-gradient(44rem 40rem at 0% 14%, #bcd6e080, transparent 70%),
    radial-gradient(52rem 46rem at 100% 34%, #e9b9a073, transparent 70%),
    radial-gradient(50rem 46rem at 0% 54%, #efcd8c80, transparent 70%),
    radial-gradient(50rem 46rem at 100% 74%, #b9d3dd80, transparent 70%),
    linear-gradient(to bottom, #fffdf8, #f8eedb 30%, #f4e6d6 60%, #f0dfbb);
}
</style>
