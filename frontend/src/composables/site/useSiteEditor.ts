import { ref } from "vue";
import api from "../../services/api";
import type { SiteContent } from "./useSite";

export interface EditorState {
  content: SiteContent;
  version: number;
  has_changes: boolean;
  draft_username: string;
  draft_updated_at: string;
  published_username: string;
  published_at: string;
}

export interface SiteRevision {
  id: number;
  created_username: string;
  created_at: string;
}

export interface SiteMedia {
  id: number;
  url: string;
  name: string;
}

const media = ref<SiteMedia[]>([]);
const isPickerOpen = ref(false);
const isPickMultiple = ref(false);
let resolvePick: ((urls: string[]) => void) | null = null;

export function useSiteEditor() {
  const read = async (request: Promise<{ data: { data: EditorState } }>) =>
    (await request).data.data;

  return {
    loadEditor: () => read(api.get("/site")),
    saveDraft: (content: SiteContent, version: number) =>
      read(api.put("/site/draft", { content, version })),
    publish: (version: number) => read(api.post("/site/publish", { version })),
    discardDraft: (version: number) =>
      read(api.post("/site/discard", { version })),
    restoreRevision: (id: number, version: number) =>
      read(api.post(`/site/revisions/${id}/restore`, { version })),
    async loadRevisions(): Promise<SiteRevision[]> {
      return (await api.get("/site/revisions")).data.data || [];
    },
  };
}

// Satu jendela Media dipakai semua isian gambar.
export function useMediaPicker() {
  async function loadMedia() {
    media.value = (await api.get("/site/media")).data.data || [];
  }

  async function uploadMedia(file: File): Promise<SiteMedia> {
    const form = new FormData();
    form.append("file", file);
    const item: SiteMedia = (await api.post("/site/media", form)).data.data;
    media.value = [item, ...media.value];
    return item;
  }

  async function deleteMedia(id: number) {
    await api.delete(`/site/media/${id}`);
    media.value = media.value.filter((item) => item.id !== id);
  }

  function pickMedia(multiple = false): Promise<string[]> {
    isPickMultiple.value = multiple;
    isPickerOpen.value = true;
    return new Promise((resolve) => (resolvePick = resolve));
  }

  function finishPick(urls: string[] = []) {
    isPickerOpen.value = false;
    resolvePick?.(urls);
    resolvePick = null;
  }

  return {
    media,
    isPickerOpen,
    isPickMultiple,
    loadMedia,
    uploadMedia,
    deleteMedia,
    pickMedia,
    finishPick,
  };
}
