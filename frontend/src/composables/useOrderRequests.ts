import { ref } from "vue";
import api from "../services/api";
import { backCoverLabels } from "../utils/pricing";

export interface OrderRequestItem {
  subject: string;
  saint_id: number | null;
  size_id: number | null;
  size_name: string;
  custom_length: number;
  custom_width: number;
  material_id: number | null;
  material_name: string;
  style_id: number | null;
  style_name: string;
  gold_leaf: boolean;
  raised_border: boolean;
  hook: boolean;
  back_cover: "" | "flannel" | "plain" | "motif";
  notes: string;
}

export interface OrderRequest {
  id: number;
  name: string;
  phone: string;
  email: string;
  address: string;
  city: string;
  country: string;
  items: OrderRequestItem[];
  photos: string[];
  deadline: string | null;
  notes: string;
  status: "new" | "accepted" | "rejected";
  reject_reason: string;
  commission_id: number | null;
  // null kalau pesanannya belum dibuat atau sudah dihapus.
  commission: { id: number; payment_status: string } | null;
  contacted_at: string | null;
  processed_username: string;
  created_at: string;
}

export interface OrderRequestDetail extends OrderRequest {
  matched_client_id: number | null;
}

// Pilihan yang belum diisi client ditandai supaya admin menanyakannya.
export function describeRequestItem(item: OrderRequestItem) {
  return [
    item.size_name ||
      (item.custom_length
        ? `Custom ${item.custom_length}x${item.custom_width} cm`
        : "Ukuran belum tahu"),
    item.material_name || "Bahan belum tahu",
    item.style_name || "Gaya belum tahu",
    item.gold_leaf && "Gold Leaf",
    item.raised_border && "Raised Border",
    item.hook && "Pengait",
    item.back_cover && backCoverLabels[item.back_cover],
  ]
    .filter(Boolean)
    .join(" · ");
}

const base = "/order-requests";
const requests = ref<OrderRequest[]>([]);
const newCount = ref(0);

export function useOrderRequests() {
  async function fetchRequests() {
    requests.value = (await api.get(base)).data.data || [];
    newCount.value = requests.value.filter((r) => r.status === "new").length;
  }

  async function fetchCount() {
    try {
      newCount.value = (await api.get(`${base}/count`)).data.data;
    } catch {
      // Hanya angka di menu; dicoba lagi pada pengecekan berikutnya.
    }
  }

  async function getRequest(id: number): Promise<OrderRequestDetail> {
    return (await api.get(`${base}/${id}`)).data.data;
  }

  async function acceptRequest(id: number, order: unknown) {
    await api.post(`${base}/${id}/accept`, order);
  }

  async function rejectRequest(id: number, reason: string) {
    await api.post(`${base}/${id}/reject`, { reason });
    await fetchRequests();
  }

  async function markContacted(id: number) {
    await api.post(`${base}/${id}/contacted`);
    await fetchRequests();
  }

  async function removeRequest(id: number) {
    await api.delete(`${base}/${id}`);
    await fetchRequests();
  }

  return {
    requests,
    newCount,
    fetchRequests,
    fetchCount,
    getRequest,
    acceptRequest,
    rejectRequest,
    markContacted,
    removeRequest,
  };
}
