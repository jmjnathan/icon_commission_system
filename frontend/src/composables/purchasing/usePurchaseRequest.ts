import { ref } from "vue";
import api from "../../services/api";
import { formatQuantity } from "../../utils/format";

export interface PurchaseRequest {
  id: number;
  // null: barangnya belum ada di Master Data, namanya ditulis pelukis.
  product_id: number | null;
  item_name: string;
  quantity: number;
  unit: string;
  pack_size: number;
  stock: number;
  stock_unit: string;
  note: string;
  status: string;
  reject_reason: string;
  created_username: string;
  created_at: string;
  // Hanya dikirim ke admin.
  purchase_order_id?: number;
  document_no?: string;
  last_price?: number;
}

const statuses: Record<string, { label: string; badge: string }> = {
  pending: { label: "Menunggu admin", badge: "bg-[#C9A24B]/15 text-[#8A6D1F]" },
  draft: { label: "Disiapkan", badge: "bg-[#3B6FA8]/15 text-[#3B6FA8]" },
  ordered: { label: "Sudah dipesan", badge: "bg-[#3B6FA8]/15 text-[#3B6FA8]" },
  received: { label: "Sudah datang", badge: "bg-[#4C8C5B]/15 text-[#3B7348]" },
  closed: { label: "Selesai", badge: "bg-[#4C8C5B]/15 text-[#3B7348]" },
  rejected: { label: "Ditolak", badge: "bg-[#B23A32]/15 text-[#B23A32]" },
};

export function requestStatus(status: string) {
  return statuses[status] ?? statuses.pending;
}

// Permintaan yang barangnya belum datang dan belum ditolak.
export function isOpenRequest(request: PurchaseRequest) {
  return ["pending", "draft", "ordered"].includes(request.status);
}

// Gold leaf dibeli per pak walaupun stoknya dihitung per lembar.
export function purchaseUnit(unit: string, packSize: number, stockUnit: string) {
  return packSize > 1
    ? `pak (isi ${formatQuantity(packSize)} ${stockUnit})`
    : unit;
}

export function requestQuantity(request: PurchaseRequest) {
  const unit = purchaseUnit(request.unit, request.pack_size, request.stock_unit);
  return `${formatQuantity(request.quantity)} ${unit}`.trim();
}

export function usePurchaseRequest() {
  const requests = ref<PurchaseRequest[]>([]);

  async function load(url: string) {
    const response = await api.get(url);
    requests.value = response.data.data || [];
  }

  return {
    requests,
    fetchAll: () => load("/purchase-requests"),
    fetchForPainter: () => load("/painter/purchase-requests"),
    async create(payload: {
      product_id: number | null;
      item_name: string;
      quantity: number;
      note: string;
    }) {
      await api.post("/painter/purchase-requests", payload);
    },
    async removeOwn(id: number) {
      await api.delete(`/painter/purchase-requests/${id}`);
    },
    async link(id: number, productId: number) {
      await api.patch(`/purchase-requests/${id}`, { product_id: productId });
    },
    async reject(id: number, reason: string) {
      await api.post(`/purchase-requests/${id}/reject`, { reason });
    },
  };
}
