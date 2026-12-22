export function formatRupiah(value: number) {
  return `Rp ${value.toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;
}

export function formatQuantity(value: number) {
  return value.toLocaleString("id-ID", { maximumFractionDigits: 6 });
}

export function formatDate(value: string) {
  return new Date(value).toLocaleDateString("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

// YYYY-MM-DD menurut waktu lokal. toISOString() memakai UTC, jadi di Indonesia
// hasilnya bisa mundur satu hari.
export function toDateInput(date = new Date()) {
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${date.getFullYear()}-${month}-${day}`;
}

export function apiError(err: any, fallback: string): string {
  return err?.response?.data?.message || err?.response?.data?.error || fallback;
}
