import { ref } from "vue";
import api from "../../services/api";

export interface CommissionProgress {
  id: number;
  stage: string;
  file_url: string;
  note: string;
  created_username: string;
  created_at: string;
}

export const progressStages = [
  { value: "sketsa", label: "Sketsa" },
  { value: "warna_dasar", label: "Warna Dasar" },
  { value: "pewarnaan", label: "Pewarnaan" },
  { value: "gold_leaf", label: "Gold Leaf" },
  { value: "finishing", label: "Finishing" },
  { value: "selesai", label: "Selesai" },
];

export function stageLabel(value: string) {
  return progressStages.find((stage) => stage.value === value)?.label ?? value;
}

export function useProgress() {
  const photos = ref<CommissionProgress[]>([]);
  // Dipakai supaya jawaban pesanan sebelumnya tidak menimpa yang sedang dibuka.
  let currentId = 0;

  async function fetchProgress(commissionId: number) {
    if (currentId !== commissionId) photos.value = [];
    currentId = commissionId;
    const response = await api.get(`/commissions/${commissionId}/progress`);
    if (currentId === commissionId) photos.value = response.data.data || [];
  }

  async function add(
    commissionId: number,
    payload: { stage: string; file_url: string; note: string }
  ) {
    await api.post(`/commissions/${commissionId}/progress`, payload);
  }

  async function remove(
    commissionId: number,
    progressId: number,
    asPainter = false
  ) {
    const base = asPainter ? "/painter/orders" : "/commissions";
    await api.delete(`${base}/${commissionId}/progress/${progressId}`);
  }

  return { photos, fetchProgress, add, remove };
}
