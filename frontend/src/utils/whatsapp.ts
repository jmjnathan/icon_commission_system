import type { Commission } from "../composables/commission/useCommission";
import { studio } from "../config/studio";
import { formatRupiah } from "./format";
import { remainingAmount } from "./payment";
import { cekResiLink, isLinkLocalOnly, trackingLink } from "./tracking";

// null kalau nomornya tidak bisa dipakai. Nomor lokal (08..) dianggap Indonesia.
export function whatsappNumber(phone: string | undefined): string | null {
  const digits = (phone ?? "").replace(/\D/g, "");
  const number = digits.startsWith("0")
    ? `62${digits.slice(1)}`
    : digits.startsWith("8")
    ? `62${digits}`
    : digits;
  return number.length >= 10 && number.length <= 15 ? number : null;
}

const statusText: Record<string, string> = {
  pending: "sudah kami terima dan menunggu giliran dikerjakan",
  in_progress: "sedang dikerjakan",
  completed: "sudah selesai dikerjakan",
  delivered: "sudah dikirim",
};

// Membuka chat dengan pesan siap kirim; pengguna tetap menekan kirim sendiri.
export function whatsappLink(commission: Commission): string | null {
  const number = whatsappNumber(commission.client?.phone);
  const status = statusText[commission.status];
  if (!number || !status) return null;

  const icons = (commission.items ?? [])
    .map((item) => item.saint?.name)
    .filter(Boolean)
    .join(", ");
  const remaining = remainingAmount(commission);

  const lines = [
    `Halo ${commission.client.name},`,
    "",
    `Pesanan ikon #${commission.id}${icons ? ` (${icons})` : ""} ${status}.`,
  ];
  if (remaining > 0) lines.push(`Sisa tagihan: ${formatRupiah(remaining)}.`);
  if (commission.status === "delivered" && commission.tracking_number)
    lines.push(
      `Resi ${[commission.courier, commission.tracking_number]
        .filter(Boolean)
        .join(" ")}: ${cekResiLink(commission.tracking_number)}`
    );
  // Link localhost tidak akan terbuka di HP client.
  if (commission.share_token && !isLinkLocalOnly)
    lines.push(`Pantau progresnya di ${trackingLink(commission.share_token)}`);
  lines.push("", `Terima kasih,`, studio.name);

  return `https://wa.me/${number}?text=${encodeURIComponent(lines.join("\n"))}`;
}
