interface Payable {
  total_price: number;
  payments?: { amount: number }[];
}

export function totalPaid(commission: Payable) {
  return (commission.payments || []).reduce((sum, p) => sum + p.amount, 0);
}

export function remainingAmount(commission: Payable) {
  return Math.max(commission.total_price - totalPaid(commission), 0);
}

interface WithMaterials {
  items?: { materials?: { total_cost: number }[] }[];
}

// null berarti bahannya belum dicatat, jadi untungnya belum bisa dihitung.
export function materialCost(commission: WithMaterials): number | null {
  const materials = (commission.items || []).flatMap((i) => i.materials || []);
  if (materials.length === 0) return null;
  return materials.reduce((sum, m) => sum + m.total_cost, 0);
}

const typeLabels: Record<string, string> = {
  dp: "DP",
  cicilan: "Cicilan",
  pelunasan: "Pelunasan",
};

export function paymentTypeLabel(type: string) {
  return typeLabels[type] || type;
}
