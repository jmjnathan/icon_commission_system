<script setup lang="ts">
import { nextTick, onMounted } from "vue";
import { useRoute } from "vue-router";
import SiteShell from "../../components/site/site-shell.vue";
import SiteSection from "../../components/site/site-section.vue";
import SiteStatus from "../../components/site/site-status.vue";
import {
  applySeo,
  isVisibleSection,
  useSite,
  visibleMenu,
} from "../../composables/site/useSite";

const route = useRoute();
const { content, hasError, load } = useSite();

onMounted(async () => {
  await load();
  if (!content.value) return;
  applySeo(content.value.settings);
  // Bagiannya baru ada setelah isi halaman dimuat.
  await nextTick();
  if (route.hash) document.getElementById(route.hash.slice(1))?.scrollIntoView();
  else window.scrollTo(0, 0);
});
</script>

<template>
  <SiteShell v-if="content" :content="content">
    <SiteSection
      v-for="section in content.sections.filter(isVisibleSection)"
      :key="section.id"
      :section="section"
      :settings="content.settings"
      :menu="visibleMenu(content)" />
  </SiteShell>
  <SiteStatus v-else :has-error="hasError" @retry="load" />
</template>
