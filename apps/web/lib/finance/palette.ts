export const ACCENT = {
  primary: "rgb(125 211 252)",
  warm: "rgb(244 143 160)",
  positive: "rgb(110 231 183)",
} as const;

export const CATEGORY_COLORS = [
  "rgb(125 211 252)",
  "rgb(147 197 253)",
  "rgb(165 180 252)",
  "rgb(94 234 212)",
  "rgb(196 181 253)",
  "rgb(244 143 160)",
] as const;

export function ink(percent: number): string {
  return `color-mix(in oklch, var(--sky-ink) ${percent}%, transparent)`;
}

export function categoryColor(name: string): string {
  let hash = 0;
  for (let index = 0; index < name.length; index++) {
    hash = (hash * 31 + name.charCodeAt(index)) % 9973;
  }
  return CATEGORY_COLORS[hash % CATEGORY_COLORS.length];
}

export function roundTicks(max: number, count = 4): number[] {
  if (max <= 0) return [0];

  const raw = max / count;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  const step =
    [1, 2, 2.5, 5, 10]
      .map((factor) => factor * magnitude)
      .find((value) => value >= raw) ?? magnitude * 10;
  const ceiling = Math.ceil(max / step) * step;

  return Array.from(
    { length: Math.round(ceiling / step) + 1 },
    (_, index) => index * step,
  );
}
