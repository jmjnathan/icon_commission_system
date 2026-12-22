const words = [
  "",
  "satu",
  "dua",
  "tiga",
  "empat",
  "lima",
  "enam",
  "tujuh",
  "delapan",
  "sembilan",
  "sepuluh",
  "sebelas",
];

function spell(n: number): string {
  const join = (head: string, rest: number) =>
    rest === 0 ? head : `${head} ${spell(rest)}`;

  if (n < 12) return words[n];
  if (n < 20) return `${words[n - 10]} belas`;
  if (n < 100) return join(`${words[Math.floor(n / 10)]} puluh`, n % 10);
  if (n < 200) return join("seratus", n - 100);
  if (n < 1000) return join(`${words[Math.floor(n / 100)]} ratus`, n % 100);
  if (n < 2000) return join("seribu", n - 1000);
  if (n < 1e6) return join(`${spell(Math.floor(n / 1000))} ribu`, n % 1000);
  if (n < 1e9) return join(`${spell(Math.floor(n / 1e6))} juta`, n % 1e6);
  if (n < 1e12) return join(`${spell(Math.floor(n / 1e9))} miliar`, n % 1e9);
  return join(`${spell(Math.floor(n / 1e12))} triliun`, n % 1e12);
}

export function terbilang(amount: number) {
  const n = Math.round(amount);
  return `${n === 0 ? "nol" : spell(n)} rupiah`;
}
