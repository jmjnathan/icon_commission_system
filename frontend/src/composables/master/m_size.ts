import { ref } from "vue";
import api from "../../services/api";

export interface MasterSize {
  id: number;
  name: string;
  size: string;
  status: string;
  base_price: number;
  gold_leaf_price: number | null;
  raised_border_price: number | null;
  back_motif_price: number | null;
  created_at: string;
  created_username: string;
}

export type MasterSizePayload = Pick<
  MasterSize,
  | "name"
  | "size"
  | "base_price"
  | "gold_leaf_price"
  | "raised_border_price"
  | "back_motif_price"
>;

const items = ref<MasterSize[]>([]);
const isLoading = ref(false);
const errorMessage = ref("");

export function useMasterSize() {
  async function fetchAll() {
    isLoading.value = true;
    errorMessage.value = "";
    try {
      const response = await api.get("/master/get-sizes");
      items.value = response.data.data || [];
    } catch (err: any) {
      errorMessage.value = err.response?.data?.error || "Gagal memuat data";
    } finally {
      isLoading.value = false;
    }
  }

  async function create(payload: MasterSizePayload) {
    await api.post("/master/create-sizes", payload);
    await fetchAll();
  }

  async function update(
    id: number,
    payload: MasterSizePayload & { status: string }
  ) {
    await api.put(`/master/sizes/edit/${id}`, payload);
    await fetchAll();
  }

  async function remove(id: number) {
    await api.delete(`/master/size/delete/${id}`);
    await fetchAll();
  }

  return { items, isLoading, errorMessage, fetchAll, create, update, remove };
}
