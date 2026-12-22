import { ref } from "vue";
import api from "../services/api";

export interface OwnerWithdrawal {
  id: number;
  document_no: string;
  date: string;
  // Bulan laba yang diambil, YYYY-MM.
  period: string;
  amount: number;
  from_bank: string;
  from_number: string;
  from_holder: string;
  to_bank: string;
  to_number: string;
  to_holder: string;
  reference_no: string;
  proof_urls: string[];
  notes: string;
  period_income: number;
  period_expense: number;
  withdrawn_earlier: number;
  created_username: string;
}

export type WithdrawalPayload = Omit<
  OwnerWithdrawal,
  | "id"
  | "document_no"
  | "period_income"
  | "period_expense"
  | "withdrawn_earlier"
  | "created_username"
>;

export interface ProfitSummary {
  period: string;
  income: number;
  expense: number;
  profit: number;
  withdrawn: number;
  available: number;
  balance: number;
}

const base = "/cashflow/withdrawals";
const withdrawals = ref<OwnerWithdrawal[]>([]);

export function periodLabel(period: string) {
  const [year, month] = period.split("-").map(Number);
  return new Date(year, month - 1, 1).toLocaleDateString("id-ID", {
    month: "long",
    year: "numeric",
  });
}

export function accountLabel(bank: string, number: string, holder: string) {
  return [[bank, number].filter(Boolean).join(" "), holder]
    .filter(Boolean)
    .join(" a.n. ");
}

export function useWithdrawals() {
  async function fetchWithdrawals() {
    const response = await api.get(base);
    withdrawals.value = response.data.data || [];
  }

  async function getWithdrawal(id: number): Promise<OwnerWithdrawal> {
    return (await api.get(`${base}/${id}`)).data.data;
  }

  async function getSummary(
    period: string,
    excludeId?: number
  ): Promise<ProfitSummary> {
    const response = await api.get(`${base}/summary`, {
      params: { period, exclude_id: excludeId },
    });
    return response.data.data;
  }

  async function saveWithdrawal(payload: WithdrawalPayload, id?: number) {
    if (id) await api.put(`${base}/${id}`, payload);
    else await api.post(base, payload);
    await fetchWithdrawals();
  }

  async function removeWithdrawal(id: number) {
    await api.delete(`${base}/${id}`);
    await fetchWithdrawals();
  }

  return {
    withdrawals,
    fetchWithdrawals,
    getWithdrawal,
    getSummary,
    saveWithdrawal,
    removeWithdrawal,
  };
}
