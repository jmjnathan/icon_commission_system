// Merapikan angka yang sedang diketik ke format Indonesia: titik pemisah
// ribuan, koma untuk desimal.
export function groupTyped(raw: string, maxDecimals: number) {
  const [whole, ...rest] = raw.replace(/[^\d,]/g, "").split(",");
  const digits = whole
    .replace(/^0+(?=\d)/, "")
    .replace(/\B(?=(\d{3})+(?!\d))/g, ".");
  return rest.length > 0 && maxDecimals > 0
    ? `${digits || "0"},${rest.join("").slice(0, maxDecimals)}`
    : digits;
}

export function parseNumber(text: string): number | null {
  const value = parseFloat(text.replace(/\./g, "").replace(",", "."));
  return isNaN(value) ? null : value;
}

// Menulis ulang isi input tanpa memindahkan kursor dari angka yang diketik.
export function groupInput(input: HTMLInputElement, maxDecimals: number) {
  const caret = input.selectionStart ?? input.value.length;
  const after = input.value.slice(caret).replace(/[^\d,]/g, "").length;
  input.value = groupTyped(input.value, maxDecimals);

  let position = input.value.length;
  for (let left = after; left > 0 && position > 0; position--)
    if (input.value[position - 1] !== ".") left--;
  input.setSelectionRange(position, position);
  return input.value;
}
