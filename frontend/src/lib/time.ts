/** Times are shown in the viewer's local zone. UTC is available on hover and in detail dialogs. */

const local = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

export function formatLocal(value: Date | string): string {
  const d = typeof value === "string" ? new Date(value) : value;
  return Number.isNaN(d.getTime()) ? "Unknown" : local.format(d);
}

export function formatUtc(value: Date | string): string {
  const d = typeof value === "string" ? new Date(value) : value;
  if (Number.isNaN(d.getTime())) return "Unknown";
  return `${d.toISOString().replace("T", " ").slice(0, 19)} UTC`;
}

/** "23 h", "40 min", "5 min" for time remaining. Rounded down, never negative. */
export function formatRemaining(ms: number): string {
  const minutes = Math.max(0, Math.floor(ms / 60_000));
  if (minutes >= 60) return `${Math.floor(minutes / 60)} h`;
  return `${Math.max(minutes, 1)} min`;
}
