const exact = new Intl.NumberFormat("en-IN", {
  style: "currency",
  currency: "INR",
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

const rounded = new Intl.NumberFormat("en-IN", {
  style: "currency",
  currency: "INR",
  maximumFractionDigits: 0,
});

const plain = new Intl.NumberFormat("en-IN", { maximumFractionDigits: 0 });

export function toMajor(minor: number): number {
  return minor / 100;
}

export function formatMinor(minor: number): string {
  return exact.format(minor / 100);
}

export function formatMinorRounded(minor: number): string {
  return rounded.format(minor / 100);
}

export function formatCount(value: number): string {
  return plain.format(value);
}

export function basisToPercent(basis: number): number {
  return Math.round(basis / 10) / 10;
}

export function formatCompact(minor: number): string {
  const major = minor / 100;
  if (major === 0) return "₹0";
  if (Math.abs(major) >= 10_000_000)
    return `₹${(major / 10_000_000).toFixed(1).replace(/\.0$/, "")}Cr`;
  if (Math.abs(major) >= 100_000)
    return `₹${(major / 100_000).toFixed(1).replace(/\.0$/, "")}L`;
  if (Math.abs(major) >= 1_000)
    return `₹${(major / 1_000).toFixed(1).replace(/\.0$/, "")}k`;
  return `₹${Math.round(major)}`;
}
