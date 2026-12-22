import { ref } from "vue";
import api from "../../services/api";

export interface CommissionProgress {
  id: number;
  commission_item_id: number | null;
  stage: string;
  file_url: string;
  note: string;
  created_username: string;
  created_at: string;
}

export const progressStages = [
  { value: "persiapan_media", label: "Persiapan Media" },
  { value: "raised_border", label: "Raised Border" },
  { value: "linen", label: "Apply Linen" },
  { value: "gesso", label: "Gesso & Amplas" },
  { value: "sketsa", label: "Sketsa" },
  { value: "gold_leaf", label: "Gold Leaf" },
  { value: "warna_dasar", label: "Warna Dasar" },
  { value: "warna_terang_1", label: "Warna Terang 1" },
  { value: "warna_terang_2", label: "Warna Terang 2" },
  { value: "warna_terang_3", label: "Warna Terang 3" },
  { value: "highlight", label: "Highlight" },
  { value: "revisi", label: "Koreksi & Revisi" },
  { value: "varnish", label: "Varnish" },
  { value: "pengait", label: "Pasang Pengait" },
  { value: "sampul_belakang", label: "Sampul Belakang" },
  { value: "pengemasan", label: "Pengemasan" },
  { value: "dikirim", label: "Dikirim" },
];

// Tahap pada foto dari sebelum ada papan kerja.
const legacyLabels: Record<string, string> = {
  pewarnaan: "Pewarnaan",
  finishing: "Finishing",
  selesai: "Selesai",
};

export function stageLabel(value: string) {
  return progressStages.find((stage) => stage.value === value)?.label ?? legacyLabels[value] ?? value;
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
    payload: {
      stage: string;
      file_url: string;
      note: string;
      item_id?: number;
    }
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
