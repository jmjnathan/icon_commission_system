import { ref } from "vue";
import api from "../../services/api";

export interface GoodsReceipt {
  id: number;
  document_no: string;
  purchase_order: { document_no: string; vendor_name: string };
  received_date: string;
  remark: string;
  items: { id: number; product_name: string; quantity: number }[];
  created_username: string;
}

export function useGoodsReceipt() {
  const receipts = ref<GoodsReceipt[]>([]);
  const isLoading = ref(false);

  async function fetchReceipts() {
    isLoading.value = true;
    try {
      const response = await api.get("/goods-receipts");
      receipts.value = response.data.data || [];
    } finally {
      isLoading.value = false;
    }
  }

  async function receive(
    purchaseOrderId: number,
    payload: {
      received_date: string;
      remark: string;
      items: { purchase_order_item_id: number; quantity: number }[];
    }
  ) {
    await api.post(`/purchase-order/${purchaseOrderId}/receipts`, payload);
  }

  return { receipts, isLoading, fetchReceipts, receive };
}
