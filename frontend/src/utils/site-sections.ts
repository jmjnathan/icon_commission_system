import type {
  SectionType,
  SiteItem,
  SiteSection,
} from "../composables/site/useSite";

type FieldKind = "text" | "textarea" | "image" | "rating";

interface Field<Key> {
  key: Key;
  label: string;
  kind: FieldKind;
}

type SectionField = Field<
  | "eyebrow"
  | "title"
  | "accent"
  | "subtitle"
  | "text"
  | "image"
  | "button_label"
>;
export type ItemField = Field<
  "title" | "subtitle" | "text" | "image" | "rating"
>;

interface SectionDefinition {
  label: string;
  description: string;
  fields: SectionField[];
  photosLabel?: string;
  items?: {
    label: string;
    addLabel: string;
    fields: ItemField[];
    photosLabel?: string;
  };
}

const text = <K,>(key: K, label: string) => ({ key, label, kind: "text" as const });
const area = <K,>(key: K, label: string) => ({
  key,
  label,
  kind: "textarea" as const,
});
const image = <K,>(key: K, label: string) => ({
  key,
  label,
  kind: "image" as const,
});
const heading = [
  text("eyebrow" as const, "Judul kecil"),
  text("title" as const, "Judul"),
];

// Menentukan nama dan isian tiap jenis bagian di editor.
export const sectionDefinitions: Record<SectionType, SectionDefinition> = {
  hero: {
    label: "Pembuka",
    description: "Judul besar dan satu gambar ikon",
    fields: [
      text("eyebrow", "Tulisan kecil di atas judul"),
      text("title", "Judul"),
      text("accent", "Judul miring"),
      text("subtitle", "Subjudul"),
      area("text", "Keterangan"),
      image("image", "Gambar"),
    ],
  },
  collections: {
    label: "Koleksi Ikon",
    description: "Kategori ikon beserta galeri fotonya",
    fields: [...heading, text("button_label", "Tulisan link ke semua koleksi")],
    items: {
      label: "Koleksi",
      addLabel: "Tambah koleksi",
      fields: [
        text("title", "Nama koleksi"),
        image("image", "Gambar sampul"),
        area("text", "Keterangan"),
      ],
      photosLabel: "Foto dalam koleksi",
    },
  },
  quote: {
    label: "Kutipan",
    description: "Satu kutipan di tengah halaman",
    fields: [area("text", "Kutipan"), text("subtitle", "Sumber")],
  },
  testimonials: {
    label: "Testimoni",
    description: "Ulasan dari client",
    fields: [...heading, text("button_label", "Tulisan tombol tampilkan lagi")],
    items: {
      label: "Testimoni",
      addLabel: "Tambah testimoni",
      fields: [
        text("title", "Nama"),
        text("subtitle", "Kota"),
        { key: "rating", label: "Bintang", kind: "rating" },
        area("text", "Isi testimoni"),
        image("image", "Foto"),
      ],
    },
  },
  commission: {
    label: "Cara Memesan",
    description: "Langkah pemesanan, carousel, dan tombol WhatsApp",
    fields: [
      ...heading,
      area("text", "Pengantar"),
      text("subtitle", "Tulisan di atas tombol"),
      text("button_label", "Tulisan tombol WhatsApp"),
    ],
    items: {
      label: "Langkah",
      addLabel: "Tambah langkah",
      fields: [text("title", "Judul"), area("text", "Penjelasan")],
    },
    photosLabel: "Foto carousel",
  },
  story: {
    label: "Cerita Kami",
    description: "Foto, cerita, dan akun media sosial",
    fields: [
      ...heading,
      image("image", "Foto"),
      area("text", "Cerita"),
      text("subtitle", "Ajakan di atas media sosial"),
    ],
  },
  gallery: {
    label: "Galeri Foto",
    description: "Kumpulan foto yang bisa diperbesar",
    fields: heading,
    photosLabel: "Foto",
  },
  text: {
    label: "Teks",
    description: "Judul dan paragraf",
    fields: [...heading, area("text", "Isi")],
  },
  faq: {
    label: "Tanya Jawab",
    description: "Pertanyaan yang sering ditanyakan",
    fields: heading,
    items: {
      label: "Pertanyaan",
      addLabel: "Tambah pertanyaan",
      fields: [text("title", "Pertanyaan"), area("text", "Jawaban")],
    },
  },
};

const newId = (prefix: string) =>
  `${prefix}-${Math.random().toString(36).slice(2, 10)}`;

export function newSection(type: SectionType): SiteSection {
  return {
    id: newId(type),
    type,
    hidden: false,
    eyebrow: "",
    title: "",
    accent: "",
    subtitle: "",
    text: "",
    image: "",
    button_label: "",
    items: [],
    photos: [],
  };
}

export function newItem(): SiteItem {
  return {
    id: newId("item"),
    title: "",
    subtitle: "",
    text: "",
    image: "",
    rating: 5,
    photos: [],
  };
}

export function sectionName(section: SiteSection) {
  return (
    section.eyebrow || section.title || sectionDefinitions[section.type].label
  );
}

export function moveInList(list: unknown[], from: number, to: number) {
  if (to < 0 || to >= list.length) return;
  list.splice(to, 0, ...list.splice(from, 1));
}
