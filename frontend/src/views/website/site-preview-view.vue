<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from "vue";
import SiteShell from "../../components/site/site-shell.vue";
import SiteSection from "../../components/site/site-section.vue";
import {
  visibleMenu,
  type SiteContent,
} from "../../composables/site/useSite";

// Dibuka di dalam iframe editor; isinya draf yang sedang diketik.
const content = ref<SiteContent | null>(null);
const selected = ref("");

function handleMessage(event: MessageEvent) {
  if (event.origin !== location.origin || event.source !== window.parent) return;
  if (event.data?.type !== "site-content") return;
  content.value = event.data.content;
  if (event.data.selected === selected.value) return;
  selected.value = event.data.selected;
  nextTick(() =>
    document
      .getElementById(selected.value)
      ?.scrollIntoView({ behavior: "smooth" })
  );
}

// Klik memilih bagian untuk diedit, bukan membuka link.
function handleClick(event: MouseEvent) {
  const target = event.target as HTMLElement;
  if (target.closest("a")) {
    event.preventDefault();
    event.stopPropagation();
  }
  const id = target.closest<HTMLElement>("[data-section]")?.dataset.section;
  if (!id) return;
  selected.value = id;
  window.parent.postMessage({ type: "site-select", id }, location.origin);
}

onMounted(() => {
  window.addEventListener("message", handleMessage);
  window.parent.postMessage({ type: "site-ready" }, location.origin);
});
onUnmounted(() => window.removeEventListener("message", handleMessage));
</script>

<template>
  <div class="site-preview" @click.capture="handleClick">
    <SiteShell v-if="content" :content="content">
      <SiteSection
        v-for="section in content.sections.filter((s) => !s.hidden)"
        :key="section.id"
        :section="section"
        :settings="content.settings"
        :menu="visibleMenu(content)"
        :class="{ 'is-selected': section.id === selected }"
        preview />
    </SiteShell>
  </div>
</template>

<style scoped>
.site-preview :deep([data-section]) {
  cursor: pointer;
}
.site-preview :deep([data-section]:hover) {
  outline: 2px dashed #c9943a;
  outline-offset: -2px;
}
.site-preview :deep(.is-selected) {
  outline: 3px solid #7a1f2b;
  outline-offset: -3px;
}
</style>
