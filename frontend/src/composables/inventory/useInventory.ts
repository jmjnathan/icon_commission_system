import { ref } from "vue";
import api from "../../services/api";

export interface StockItem {
  product_id: number;
  name: string;
  unit: string;
  min_stock: number;
  stock: number;
}

export interface StockMovement {
  id: number;
  type: "receive" | "usage" | "return" | "adjustment" | "consumption";
  quantity: number;
  commission_id: number | null;
  note: string;
  created_username: string;
  created_at: string;
}

export function useInventory() {
  const items = ref<StockItem[]>([]);
  const isLoading = ref(false);

  async function fetchAll() {
    isLoading.value = true;
    try {
      const response = await api.get("/inventory/stock");
      items.value = response.data.data || [];
    } finally {
      isLoading.value = false;
    }
  }

  async function getMovements(productId: number): Promise<StockMovement[]> {
    const response = await api.get(`/inventory/stock/${productId}/movements`);
    return response.data.data || [];
  }

  async function adjust(payload: {
    product_id: number;
    actual_quantity: number;
    note: string;
  }) {
    await api.post("/inventory/adjustments", payload);
    await fetchAll();
  }

  return { items, isLoading, fetchAll, getMovements, adjust };
}
