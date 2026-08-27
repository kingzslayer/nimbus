export type Range = { from: string; to: string };

const MONTH = new Intl.DateTimeFormat("en-IN", {
  month: "long",
  timeZone: "Asia/Kolkata",
});
const DAY = new Intl.DateTimeFormat("en-IN", {
  day: "numeric",
  month: "short",
  timeZone: "Asia/Kolkata",
});

export function isoDate(date: Date): string {
  return date.toLocaleDateString("en-CA", { timeZone: "Asia/Kolkata" });
}

export function monthToDate(now = new Date()): Range {
  return {
    from: isoDate(new Date(now.getFullYear(), now.getMonth(), 1)),
    to: isoDate(now),
  };
}

export function previousMonth(now = new Date()): Range {
  const start = new Date(now.getFullYear(), now.getMonth() - 1, 1);
  const end = new Date(now.getFullYear(), now.getMonth(), 0);
  return { from: isoDate(start), to: isoDate(end) };
}

export function monthName(iso: string): string {
  return MONTH.format(new Date(`${iso}T00:00:00`));
}

export function dayLabel(iso: string): string {
  return DAY.format(new Date(iso));
}

export function relativeTime(iso: string): string {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return "never";

  const seconds = Math.max(0, Math.round((Date.now() - then) / 1000));
  if (seconds < 60) return "just now";

  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `${minutes} minute${minutes === 1 ? "" : "s"} ago`;

  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours} hour${hours === 1 ? "" : "s"} ago`;

  const days = Math.round(hours / 24);
  return `${days} day${days === 1 ? "" : "s"} ago`;
}

export type RangeKey = "7d" | "30d" | "month" | "90d" | "year";

export const RANGES: { key: RangeKey; label: string }[] = [
  { key: "7d", label: "7 days" },
  { key: "30d", label: "30 days" },
  { key: "month", label: "This month" },
  { key: "90d", label: "90 days" },
  { key: "year", label: "This year" },
];

export const DEFAULT_RANGE: RangeKey = "month";

export function isRangeKey(value: string | undefined): value is RangeKey {
  return RANGES.some((range) => range.key === value);
}

export function resolveRange(key: RangeKey, now = new Date()): Range {
  switch (key) {
    case "7d":
      return lastDays(6, now);
    case "30d":
      return lastDays(29, now);
    case "90d":
      return lastDays(89, now);
    case "year":
      return {
        from: isoDate(new Date(now.getFullYear(), 0, 1)),
        to: isoDate(now),
      };
    default:
      return monthToDate(now);
  }
}

export function rangeLabel(key: RangeKey, range: Range): string {
  if (key === "month") return `${monthName(range.from)} so far`;
  if (key === "year")
    return `${new Date(`${range.from}T00:00:00`).getFullYear()} so far`;
  return RANGES.find((item) => item.key === key)?.label ?? "This window";
}

export function precedingWindow(range: Range): Range {
  const from = new Date(`${range.from}T00:00:00`);
  const to = new Date(`${range.to}T00:00:00`);
  const days = Math.max(
    1,
    Math.round((to.getTime() - from.getTime()) / 86_400_000) + 1,
  );

  const end = new Date(from);
  end.setDate(end.getDate() - 1);

  const start = new Date(end);
  start.setDate(start.getDate() - days + 1);

  return { from: isoDate(start), to: isoDate(end) };
}

function lastDays(days: number, now = new Date()): Range {
  const start = new Date(now);
  start.setDate(start.getDate() - days);
  return { from: isoDate(start), to: isoDate(now) };
}
