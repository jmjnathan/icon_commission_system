import { ref } from "vue";
import api from "../../services/api";

export interface ClientApi {
  id: number;
  name: string;
  nickname: string;
  phone: string;
  alternate_phone: string;
  email: string;
  instagram_handle: string;
  address: string;
  city: string;
  province: string;
  postal_code: string;
  country: string;
  denomination: string;
  parish_name: string;
  patron_saint_preference: string;
  preferred_payment_method: string;
  notes: string;
  total_orders: number;
  created_at: string;
  created_username: string;
}

export type ClientPayload = Omit<
  ClientApi,
  "id" | "total_orders" | "created_at" | "created_username"
>;

const items = ref<ClientApi[]>([]);
const isLoading = ref(false);
const errorMessage = ref("");

export function useClientApi() {
  async function fetchAll() {
    isLoading.value = true;
    errorMessage.value = "";
    try {
      const response = await api.get("/master/get-clients");
      items.value = response.data.data || [];
    } catch (err: any) {
      errorMessage.value = err.response?.data?.error || "Gagal memuat data";
    } finally {
      isLoading.value = false;
    }
  }

  async function create(payload: ClientPayload) {
    await api.post("/master/create-clients", payload);
    await fetchAll();
  }

  async function update(id: number, payload: ClientPayload) {
    await api.put(`/master/clients/edit/${id}`, payload);
    await fetchAll();
  }

  async function remove(id: number) {
    await api.delete(`/master/clients/delete/${id}`);
    await fetchAll();
  }

  return { items, isLoading, errorMessage, fetchAll, create, update, remove };
}
