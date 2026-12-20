import { request } from "../api";

export type Probe = {
  domain: string;
  status?: string;
  http_status?: number;
  final_url?: string;
};

// Only the server's verified origin qualifies a mirror, even for HTTP 200.
function availableFirst(rows: Probe[]) {
  return rows.sort((a, b) => Number(!!b.final_url) - Number(!!a.final_url));
}

export async function checkMirrors(
  signal: AbortSignal,
  update: (rows: Probe[]) => void,
) {
  const accept = "application/x-ndjson";
  const response = await request("doctor", undefined, "GET", {
    signal,
    accept,
  });
  const interrupted = new Error("diagnostics_interrupted");
  if (!response.headers.get("Content-Type")?.includes(accept)) {
    // Older servers return the full array.
    const rows = await response.json().catch(() => null);
    if (!Array.isArray(rows)) throw interrupted;
    return availableFirst(rows);
  }
  if (!response.body) throw interrupted;
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  let pending = "";
  let rows: Probe[] | undefined;
  try {
    for (;;) {
      const { value, done } = await reader.read();
      const lines = (pending + (value ?? "")).split("\n");
      pending = done ? "" : lines.pop()!;
      for (const line of lines) {
        if (!line.trim()) continue;
        const record = JSON.parse(line);
        if (!rows) {
          const domains: unknown = record.domains;
          if (
            !Array.isArray(domains) ||
            !domains.every((domain) => typeof domain === "string")
          )
            throw interrupted;
          rows = domains.map((domain) => ({ domain }));
        } else {
          const { index, check } = record;
          if (
            !Number.isInteger(index) ||
            !rows[index] ||
            rows[index].status ||
            rows[index].domain !== check.domain ||
            typeof check.status !== "string" ||
            !check.status
          ) {
            throw interrupted;
          }
          rows[index] = check;
        }
        update(rows.slice());
      }
      if (done) break;
    }
    if (!rows || rows.some((row) => !row.status)) throw interrupted;
    return availableFirst(rows);
  } catch {
    void reader.cancel().catch(() => {});
    throw interrupted;
  }
}
