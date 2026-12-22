import type {
  Commission,
  CommissionItem,
} from "../composables/commission/useCommission";
import type {
  OrderRequest,
  OrderRequestItem,
} from "../composables/useOrderRequests";
import { studio } from "../config/studio";
import { formatDate, formatRupiah } from "./format";
import { backCoverLabels, priceLines } from "./pricing";

// Pesan WhatsApp untuk permintaan dari website. *...* tampil tebal di WhatsApp.

const maxNote = 300;
const note = (text: string) => {
  const clean = text.trim();
  return clean.length > maxNote ? `${clean.slice(0, maxNote)}…` : clean;
};

// Tanpa kata "Belakang", karena barisnya sudah berlabel "Sisi belakang".
const backCover = (value: string) =>
  (backCoverLabels[value] ?? value).replace(/^Belakang /, "");

function orderItemLines(item: CommissionItem, index: number) {
  // Sama dengan rincian di invoice; baris pertamanya harga ikon tanpa tambahan.
  const prices = priceLines(item);
  const extra = (chosen: boolean, amount: number | null) =>
    chosen
      ? `Ya${prices && amount ? ` (+${formatRupiah(amount)})` : ""}`
      : "Tidak";
  const lines = [
    `*${index + 1}. ${item.saint?.name}*`,
    `- Ukuran: ${item.size?.name} (${item.size?.size} cm)`,
    `- Bahan: ${item.material?.name}`,
    `- Gaya: ${item.style?.name}`,
    `- Gold leaf: ${extra(item.gold_leaf, item.gold_leaf_price)}`,
    `- Raised border: ${extra(item.raised_border, item.raised_border_price)}`,
  ];
  if (item.back_cover) {
    const price = item.back_cover === "motif" && prices && item.back_motif_price;
    lines.push(
      `- Sisi belakang: ${backCover(item.back_cover)}${price ? ` (+${formatRupiah(price)})` : ""}`
    );
  }
  lines.push(`- Pengait: ${extra(item.hook, null)}`);
  if (item.notes?.trim()) lines.push(`- Catatan: ${note(item.notes)}`);
  if (prices && prices[0].amount < item.price)
    lines.push(`- Harga dasar: ${formatRupiah(prices[0].amount)}`);
  lines.push(`Harga: *${formatRupiah(item.price)}*`, "");
  return lines;
}

export function confirmationMessage(
  name: string,
  order: Commission,
  downPayment: number,
  account: string
) {
  const discount = order.subtotal + order.revision_fee - order.total_price;
  const isAdjusted = discount > 0 || order.revision_fee > 0;
  return [
    `Halo ${name},`,
    "",
    `Terima kasih sudah memesan di ${studio.name}. Permintaan Anda sudah kami periksa. Berikut rincian pesanan *#${order.id}*:`,
    "",
    ...order.items.flatMap(orderItemLines),
    ...(isAdjusted ? [`Subtotal: ${formatRupiah(order.subtotal)}`] : []),
    ...(order.revision_fee > 0
      ? [`Biaya revisi: ${formatRupiah(order.revision_fee)}`]
      : []),
    ...(discount > 0 ? [`Diskon: -${formatRupiah(discount)}`] : []),
    `*Total: ${formatRupiah(order.total_price)}*`,
    `Perkiraan selesai: ${formatDate(order.deadline)}`,
    ...(order.notes?.trim() ? [`Catatan: ${note(order.notes)}`] : []),
    "",
    `Kalau sudah sesuai, mohon balas pesan ini dan transfer DP sebesar *${formatRupiah(downPayment)}* ke:`,
    account.trim(),
    "",
    "Mohon kirim bukti transfernya di chat ini. Pengerjaan kami mulai setelah DP diterima.",
    "",
    "Terima kasih,",
    studio.name,
  ].join("\n");
}

const unknown = "belum ditentukan";

function requestItemLines(item: OrderRequestItem, index: number) {
  const size =
    item.size_name ||
    (item.custom_length
      ? `Custom ${item.custom_length}x${item.custom_width} cm`
      : unknown);
  return [
    `*${index + 1}. ${item.subject}*`,
    `- Ukuran: ${size}`,
    `- Bahan: ${item.material_name || unknown}`,
    `- Gaya: ${item.style_name || unknown}`,
    `- Gold leaf: ${item.gold_leaf ? "Ya" : "Tidak"}`,
    `- Raised border: ${item.raised_border ? "Ya" : "Tidak"}`,
    `- Sisi belakang: ${item.back_cover ? backCover(item.back_cover) : unknown}`,
    `- Pengait: ${item.hook ? "Ya" : "Tidak"}`,
    ...(item.notes.trim() ? [`- Catatan: ${note(item.notes)}`] : []),
    "",
  ];
}

// Sebelum pesanannya dibuat: mencocokkan isian form, belum ada harga.
export function questionMessage(request: OrderRequest) {
  const lines = request.items.flatMap(requestItemLines);
  const isIncomplete = lines.some((line) => line.endsWith(`: ${unknown}`));
  return [
    `Halo ${request.name},`,
    "",
    `Kami dari ${studio.name}. Terima kasih atas permintaan pesanan ikonnya. Berikut rincian yang kami terima:`,
    "",
    ...lines,
    ...(request.deadline
      ? [`Diinginkan selesai: ${formatDate(request.deadline)}`]
      : []),
    ...(request.notes.trim() ? [`Catatan: ${note(request.notes)}`] : []),
    ...(request.deadline || request.notes.trim() ? [""] : []),
    isIncomplete
      ? `Apakah rinciannya sudah benar? Untuk yang masih "${unknown}", mohon beri tahu pilihan Anda, atau kami bantu sarankan.`
      : "Apakah rinciannya sudah benar? Setelah itu kami kirimkan harga dan DP-nya.",
    "",
    "Terima kasih,",
    studio.name,
  ].join("\n");
}
