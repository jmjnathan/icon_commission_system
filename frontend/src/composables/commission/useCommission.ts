import { ref } from "vue";
import api from "../../services/api";

export interface CommissionItem {
  id: number;
  saint: { name: string };
  size: { name: string; size: string };
  material: { name: string };
  style: { name: string };
  price: number;
  notes: string;
  saint_id: number;
  size_id: number | null;
  custom_length: number;
  custom_width: number;
  gold_leaf: boolean;
  raised_border: boolean;
  hook: boolean;
  back_cover: string;
  painter_username: string;
  // null: tidak dipilih, atau pesanan lama yang rinciannya belum dicatat.
  gold_leaf_price: number | null;
  raised_border_price: number | null;
  back_motif_price: number | null;
  steps?: { step: string; status: string }[];
  material_id: number;
  style_id: number;
  materials?: CommissionMaterial[];
}

export interface CommissionMaterial {
  id: number;
  material_component_variant_id: number;
  quantity: number;
  unit_price: number;
  total_cost: number;
  remark: string;
  product_id: number | null;
  material_component_variant?: {
    specification: string;
    unit: string;
    length: number;
    width: number;
    thickness: number;
    material_component?: { name: string };
  };
}

export interface CommissionRevision {
  id: number;
  commission_item_id: number;
  comment: string;
  paid: boolean;
  fee: number | null; // null pada revisi berbayar berarti belum ditentukan
  done_at: string | null;
  created_at: string;
}

export interface CommissionPhoto {
  id: number;
  file_url: string;
}

export interface CommissionPayment {
  id: number;
  amount: number;
  payment_type: string;
  method: string;
  paid_at: string;
  notes: string;
}

export interface Commission {
  id: number;
  client_id: number;
  client: {
    name: string;
    phone: string;
    address: string;
    city: string;
    province: string;
    postal_code: string;
  };
  order_date: string;
  deadline: string;
  notes: string;
  status: string;
  subtotal: number;
  discount_type: string;
  discount_value: number;
  revision_fee: number;
  total_price: number;
  payment_status: string;
  items: CommissionItem[];
  photos?: CommissionPhoto[];
  payments?: CommissionPayment[];
  revisions?: CommissionRevision[];
  courier: string;
  tracking_number: string;
  shipped_at: string | null;
  share_token: string | null;
}

const commissions = ref<Commission[]>([]);
const isLoading = ref(false);
const errorMessage = ref("");

export function useCommission() {
  async function fetchAll() {
    isLoading.value = true;
    errorMessage.value = "";
    try {
      const response = await api.get("/commissions/get-list");
      commissions.value = response.data.data || [];
    } catch (err: any) {
      errorMessage.value =
        err.response?.data?.error || "Gagal memuat data komisi";
    } finally {
      isLoading.value = false;
    }
  }

  async function create(payload: any) {
    await api.post("/commissions/create", payload);
    await fetchAll();
  }

  async function getById(id: number): Promise<Commission> {
    const response = await api.get(`/commissions/${id}`);
    return response.data.data;
  }

  async function update(id: number, payload: any) {
    await api.put(`/commissions/edit/${id}`, payload);
    await fetchAll();
  }

  async function updateStatus(id: number, status: string) {
    await api.patch(`/commissions/edit/${id}/status`, { status });
    await fetchAll();
  }

  async function updateShipping(
    id: number,
    payload: { courier: string; tracking_number: string }
  ) {
    await api.patch(`/commissions/${id}/shipping`, payload);
    await fetchAll();
  }

  async function share(id: number) {
    await api.post(`/commissions/${id}/share`);
    await fetchAll();
  }

  async function unshare(id: number) {
    await api.delete(`/commissions/${id}/share`);
    await fetchAll();
  }

  async function cancel(id: number, returnMaterials: boolean) {
    await api.patch(`/commissions/edit/${id}/status`, {
      status: "cancelled",
      return_materials: returnMaterials,
    });
    await fetchAll();
  }

  async function remove(id: number) {
    await api.delete(`/commissions/delete/${id}`);
    await fetchAll();
  }

  async function addPayment(
    commissionId: number,
    payload: {
      amount: number;
      payment_type: string;
      method: string;
      notes?: string;
      paid_at?: string;
    }
  ) {
    await api.post(`/commissions/${commissionId}/payments`, payload);
    await fetchAll();
  }

  async function setRevisionFee(id: number, revisionId: number, fee: number) {
    await api.patch(`/commissions/${id}/revisions/${revisionId}`, { fee });
    await fetchAll();
  }

  async function removeRevision(id: number, revisionId: number) {
    await api.delete(`/commissions/${id}/revisions/${revisionId}`);
    await fetchAll();
  }

  async function removePayment(commissionId: number, paymentId: number) {
    await api.delete(`/commissions/${commissionId}/payments/${paymentId}`);
    await fetchAll();
  }

  return {
    commissions,
    isLoading,
    errorMessage,
    fetchAll,
    getById,
    create,
    update,
    cancel,
    remove,
    updateStatus,
    updateShipping,
    share,
    unshare,
    addPayment,
    removePayment,
    setRevisionFee,
    removeRevision,
  };
}
