import { ref } from "vue";
import api from "../../services/api";

// Pencatat kartu yang diselesaikan client lewat link (sama dengan backend).
export const APPROVED_BY_CLIENT = "Client (link)";

export type StepStatus = "todo" | "in_progress" | "done";

export interface BoardStep {
  step: string;
  status: StepStatus;
  updated_username: string;
}

export interface BoardUsage {
  id: number;
  step: string;
  product_name: string;
  unit: string;
  quantity: number;
  created_username: string;
}

export interface BoardItem {
  id: number;
  saint: string;
  size: string;
  material: string;
  style: string;
  notes: string;
  gold_leaf: boolean;
  raised_border: boolean;
  back_cover: string;
  hook: boolean;
  painter: string; // kosong berarti belum dibagi
  steps: BoardStep[];
  usages: BoardUsage[] | null;
}

export interface BoardRevision {
  id: number;
  number: number;
  item_id: number;
  comment: string;
  needs_fee: boolean;
  done_at: string | null;
  created_at: string;
}

export interface BoardOrder {
  id: number;
  client_name: string;
  status: string;
  deadline: string;
  notes: string;
  items: BoardItem[];
  photo_urls: string[];
  revisions: BoardRevision[];
  waiting_payment: boolean;
  is_untouched: boolean;
}

export interface PainterStock {
  product_id: number;
  name: string;
  unit: string;
  stock_role: string;
  min_stock: number;
  stock: number;
  purchase_unit: string;
  pack_size: number;
  is_active: boolean;
}

export function useWorkBoard() {
  const orders = ref<BoardOrder[]>([]);

  async function fetchOrders() {
    const response = await api.get("/painter/orders");
    orders.value = response.data.data || [];
  }

  async function assignPainter(itemId: number, painter: string) {
    await api.patch(`/commissions/items/${itemId}/painter`, { painter });
  }

  async function startOrder(orderId: number) {
    await api.post(`/painter/orders/${orderId}/start`);
  }

  async function cancelStart(orderId: number) {
    await api.post(`/painter/orders/${orderId}/cancel-start`);
  }

  async function moveStep(itemId: number, step: string, status: StepStatus) {
    await api.patch(`/painter/items/${itemId}/steps/${step}`, { status });
  }

  async function addGoldLeaf(
    itemId: number,
    payload: { product_id: number; sheets: number }
  ) {
    await api.post(`/painter/items/${itemId}/gold-leaf`, payload);
  }

  async function removeGoldLeaf(itemId: number, usageId: number) {
    await api.delete(`/painter/items/${itemId}/gold-leaf/${usageId}`);
  }

  async function completeRevision(orderId: number, revisionId: number) {
    await api.post(`/painter/orders/${orderId}/revisions/${revisionId}/done`);
  }

  return {
    orders,
    fetchOrders,
    startOrder,
    cancelStart,
    assignPainter,
    moveStep,
    addGoldLeaf,
    removeGoldLeaf,
    completeRevision,
  };
}

export function usePainterStock() {
  const stocks = ref<PainterStock[]>([]);

  async function fetchStocks() {
    const response = await api.get("/painter/stock");
    stocks.value = response.data.data || [];
  }

  async function consume(payload: {
    product_id: number;
    quantity: number;
    note: string;
  }) {
    await api.post("/painter/stock/use", payload);
  }

  return { stocks, fetchStocks, consume };
}
