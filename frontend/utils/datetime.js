/**
 * 日期时间工具（前端）
 * 目标：生成带时区偏移的 RFC3339 字符串，避免 toISOString() 转 UTC 造成时差问题
 */

function pad2(n) {
  return String(n).padStart(2, "0");
}

/**
 * 把 Date 转成 RFC3339（带本地时区偏移）
 * 例：2026-04-20T14:30:00+08:00
 */
export function toRFC3339Local(d) {
  const y = d.getFullYear();
  const m = pad2(d.getMonth() + 1);
  const day = pad2(d.getDate());
  const hh = pad2(d.getHours());
  const mm = pad2(d.getMinutes());
  const ss = pad2(d.getSeconds());

  // getTimezoneOffset(): 本地时间 - UTC（分钟）。东八区返回 -480
  const offsetMin = -d.getTimezoneOffset();
  const sign = offsetMin >= 0 ? "+" : "-";
  const abs = Math.abs(offsetMin);
  const offH = pad2(Math.floor(abs / 60));
  const offM = pad2(abs % 60);

  return `${y}-${m}-${day}T${hh}:${mm}:${ss}${sign}${offH}:${offM}`;
}

/**
 * 从 YYYY-MM-DD 与 HH:mm 构造本地 Date
 */
export function parseLocalDateTime(dateStr, timeStr) {
  // 这里用 new Date(year, monthIndex, day, hour, minute) 构造本地时间，避免浏览器差异
  const parts = (dateStr || "").split("-").map((x) => Number(x));
  const tparts = (timeStr || "").split(":").map((x) => Number(x));
  if (parts.length !== 3 || tparts.length < 2) return null;
  const [y, m, d] = parts;
  const [hh, mm] = tparts;
  return new Date(y, m - 1, d, hh, mm, 0);
}

