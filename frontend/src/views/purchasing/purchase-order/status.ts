const statuses: Record<string, { label: string; badge: string }> = {
  draft: { label: "DRAFT", badge: "bg-[#C9A24B]/15 text-[#9A761F]" },
  ordered: { label: "DIPESAN", badge: "bg-[#3B6FA8]/15 text-[#3B6FA8]" },
  received: { label: "DITERIMA", badge: "bg-[#4C8C5B]/15 text-[#4C8C5B]" },
  closed: { label: "DITUTUP", badge: "bg-[#8A7A60]/15 text-[#6B5D45]" },
  cancelled: { label: "DIBATALKAN", badge: "bg-[#B23A32]/15 text-[#B23A32]" },
};

export function purchaseOrderStatus(status: string) {
  return (
    statuses[status] ?? {
      label: status.toUpperCase(),
      badge: "bg-[#8A7A60]/15 text-[#6B5D45]",
    }
  );
}
