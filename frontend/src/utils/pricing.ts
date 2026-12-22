// Harga ikon: harga dasar ukuran + gold leaf + raised border.
// Semua angkanya dari Master Data > Ukuran.

export interface PricedSize {
  id: number;
  size: string;
  status: string;
  base_price: number;
  gold_leaf_price: number | null;
  raised_border_price: number | null;
}

export interface Quote {
  base: number;
  // null berarti tidak tersedia untuk ukuran ini.
  goldLeaf: number | null;
  raisedBorder: number | null;
}

// Sama dengan batas di backend: custom hanya di atas Small (10x12 cm).
export const CUSTOM_MIN_AREA = 10 * 12;
export const CUSTOM_MAX_SIDE = 300;
const ROUNDING = 5000;

// Batas "di atas Small" dan "di atas 6R" pada aturan harga tambahan: lewat
// sedikit saja sudah memakai harga tambahan ukuran berikutnya.
const ADD_ON_STEPS = [CUSTOM_MIN_AREA, 15 * 20];

export function areaOf(size: string): number | null {
  const match = size
    .replace(/,/g, ".")
    .match(/^\s*(\d+(?:\.\d+)?)\s*(?:cm)?\s*[x×]\s*(\d+(?:\.\d+)?)\s*(?:cm)?\s*$/i);
  return match ? Number(match[1]) * Number(match[2]) : null;
}

export function isActive(size: { status: string }) {
  return size.status.toLowerCase() === "active";
}

// Ukuran aktif yang sudah berharga, dari yang terkecil.
function priceList(sizes: PricedSize[]) {
  return sizes
    .filter((s) => isActive(s) && s.base_price > 0)
    .map((s) => ({ ...s, area: areaOf(s.size) ?? 0 }))
    .filter((s) => s.area > 0)
    .sort((a, b) => a.area - b.area)
    .filter((s, i, all) => i === 0 || s.area > all[i - 1].area);
}

export function quoteStandard(size: PricedSize): Quote | null {
  if (!(size.base_price > 0)) return null;
  return {
    base: size.base_price,
    goldLeaf: size.gold_leaf_price,
    raisedBorder: size.raised_border_price,
  };
}

// Harga custom ditarik lurus menurut luas (cm²) di antara dua ukuran terdekat
// pada daftar harga, lalu dibulatkan ke Rp 5.000. Di atas ukuran terbesar
// kenaikannya mengikuti dua ukuran terakhir. Harga tambahannya mengikuti
// ukuran terbesar yang sudah dicapai (lihat juga ADD_ON_STEPS).
export function quoteCustom(
  sizes: PricedSize[],
  length: number | null,
  width: number | null
): Quote | null {
  if (!length || !width || customSizeError(length, width)) return null;

  const list = priceList(sizes);
  if (list.length < 2) return null;

  const area = length * width;
  const found = list.findIndex((s) => s.area >= area);
  const upperIndex = Math.max(found === -1 ? list.length - 1 : found, 1);
  const lower = list[upperIndex - 1];
  const upper = list[upperIndex];
  const perArea =
    (upper.base_price - lower.base_price) / (upper.area - lower.area);
  const base = lower.base_price + (area - lower.area) * perArea;

  let tier = list.reduce((last, s, i) => (s.area <= area ? i : last), 0);
  if (area > list[tier].area && ADD_ON_STEPS.includes(list[tier].area))
    tier = Math.min(tier + 1, list.length - 1);

  return {
    base: Math.round(base / ROUNDING) * ROUNDING,
    goldLeaf: list[tier].gold_leaf_price,
    raisedBorder: list[tier].raised_border_price,
  };
}

export function customSizeError(length: number | null, width: number | null) {
  if (!length || !width || length < 0 || width < 0)
    return "Isi panjang dan lebar";
  if (length > CUSTOM_MAX_SIDE || width > CUSTOM_MAX_SIDE)
    return `Paling besar ${CUSTOM_MAX_SIDE} cm per sisi`;
  if (length * width <= CUSTOM_MIN_AREA)
    return "Ukuran custom harus lebih besar dari Small (10x12 cm)";
  return "";
}

export function addOnLabel(item: { gold_leaf: boolean; raised_border: boolean }) {
  return [
    item.gold_leaf && "Gold Leaf",
    item.raised_border && "Raised Border",
  ]
    .filter(Boolean)
    .join(" + ");
}
