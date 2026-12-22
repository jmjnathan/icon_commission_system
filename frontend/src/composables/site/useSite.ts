import axios from "axios";
import { ref } from "vue";
import api from "../../services/api";
import { whatsappNumber } from "../../utils/whatsapp";

export interface SitePhoto {
  url: string;
  caption: string;
}

export interface SiteItem {
  id: string;
  title: string;
  subtitle: string;
  text: string;
  image: string;
  rating: number;
  photos: SitePhoto[];
}

export type SectionType =
  | "hero"
  | "collections"
  | "quote"
  | "testimonials"
  | "commission"
  | "story"
  | "gallery"
  | "text"
  | "faq";

export interface SiteSection {
  id: string;
  type: SectionType;
  hidden: boolean;
  eyebrow: string;
  title: string;
  accent: string;
  subtitle: string;
  text: string;
  image: string;
  button_label: string;
  items: SiteItem[];
  photos: SitePhoto[];
}

export interface SiteLink {
  label: string;
  url: string;
}

export interface SiteSettings {
  brand: string;
  tagline: string;
  logo: string;
  seo_title: string;
  seo_description: string;
  whatsapp: string;
  whatsapp_message: string;
  footer_text: string;
  // Belum ada di isi halaman yang disimpan sebelum form pemesanan dibuat.
  order_label?: string;
  order_closed?: boolean;
  menu: SiteLink[];
  socials: SiteLink[];
}

export interface SiteContent {
  settings: SiteSettings;
  sections: SiteSection[];
}

// Gambar disimpan tanpa alamat server supaya tetap jalan saat domainnya pindah.
export function mediaUrl(path: string) {
  return path.startsWith("/uploads/") ? `${api.defaults.baseURL}${path}` : path;
}

// null kalau pemesanan sedang ditutup.
export const orderLabel = (settings: SiteSettings) =>
  settings.order_closed ? null : settings.order_label || "Order Now";

export function siteWhatsappLink(settings: SiteSettings, message?: string) {
  const number = whatsappNumber(settings.whatsapp);
  if (!number) return null;
  const text = encodeURIComponent(message ?? settings.whatsapp_message);
  return `https://wa.me/${number}${text ? `?text=${text}` : ""}`;
}

// Bagian berisi daftar yang masih kosong tidak ditampilkan ke pengunjung.
export function isEmptySection(section: SiteSection) {
  if (section.type === "gallery") return section.photos.length === 0;
  return (
    ["collections", "testimonials", "faq"].includes(section.type) &&
    section.items.length === 0
  );
}

export const isVisibleSection = (section: SiteSection) =>
  !section.hidden && !isEmptySection(section);

export function siteCollections(content: SiteContent) {
  return content.sections
    .filter((section) => section.type === "collections" && !section.hidden)
    .flatMap((section) => section.items);
}

export function applySeo(settings: SiteSettings, pageTitle?: string) {
  const title = settings.seo_title || settings.brand;
  document.title = pageTitle ? `${pageTitle} | ${settings.brand}` : title;
  let meta = document.querySelector<HTMLMetaElement>(
    'meta[name="description"]'
  );
  if (!meta) {
    meta = document.createElement("meta");
    meta.name = "description";
    document.head.append(meta);
  }
  meta.content = settings.seo_description;
}

const content = ref<SiteContent | null>(null);
const hasError = ref(false);

export function useSite() {
  async function load() {
    hasError.value = false;
    try {
      // Tanpa instance api: pesan alert-nya bukan untuk pengunjung.
      const response = await axios.get(`${api.defaults.baseURL}/public/site`);
      content.value = response.data.data;
    } catch {
      hasError.value = !content.value;
    }
  }

  return { content, hasError, load };
}

// Menu ke bagian yang disembunyikan atau masih kosong tidak ikut tampil.
export function visibleMenu(content: SiteContent) {
  const anchors = content.sections
    .filter(isVisibleSection)
    .map((section) => `#${section.id}`);
  return content.settings.menu.filter(
    (link) => !link.url.startsWith("#") || anchors.includes(link.url)
  );
}
