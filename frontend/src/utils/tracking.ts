export const couriers = [
  "JNE",
  "J&T Express",
  "SiCepat",
  "AnterAja",
  "POS Indonesia",
  "TIKI",
  "Ninja Xpress",
  "Lion Parcel",
  "Wahana",
  "ID Express",
];

// Membuka cekresi.com dengan nomor resi yang sudah terisi.
export function cekResiLink(trackingNumber: string) {
  return `https://cekresi.com/?noresi=${encodeURIComponent(trackingNumber)}`;
}

// Alamat yang dibagikan ke client. VITE_PUBLIC_URL dipakai kalau admin membuka
// aplikasi dari alamat lain (misalnya localhost).
const publicUrl = (
  import.meta.env.VITE_PUBLIC_URL || window.location.origin
).replace(/\/+$/, "");

export function trackingLink(token: string) {
  return `${publicUrl}/pantau/${token}`;
}

export const isLinkLocalOnly = ["localhost", "127.0.0.1"].includes(
  new URL(publicUrl).hostname
);
