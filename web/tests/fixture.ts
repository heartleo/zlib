import { test as base, expect } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { randomUUID } from "node:crypto";

type Library = { base: string; token: string; downloads: string };

// Build once per worker. Each server still gets private state, logs and cookies.
export const test = base.extend<
  { library: Library; signedIn: string; dotenv: string },
  { executable: string }
>({
  executable: [
    async ({}, use) => {
      const root = mkdtempSync(join(tmpdir(), "zlib-bin-"));
      try {
        const exe = join(
          root,
          process.platform === "win32" ? "zlib.exe" : "zlib",
        );
        execFileSync("go", ["build", "-o", exe, "../cmd/zlib"]);
        await use(exe);
      } finally {
        rmSync(root, { recursive: true, force: true });
      }
    },
    { scope: "worker", timeout: 120000 },
  ],
  dotenv: ["", { option: true }],
  library: async ({ executable, page, dotenv }, use) => {
    const root = mkdtempSync(join(tmpdir(), "zlib-web-"));
    const downloads = join(root, "books");
    if (dotenv) writeFileSync(join(root, ".env"), dotenv, { mode: 0o600 });
    const child = spawn(executable, ["serve", "--addr", "127.0.0.1:0"], {
      cwd: root,
      env: {
        PATH: process.env.PATH,
        SystemRoot: process.env.SystemRoot,
        USERPROFILE: root,
        ZLIB_DATA_DIR: root,
        ZLIB_DOWNLOAD_DIR: downloads,
        LANG: "en_US.UTF-8",
      },
      stdio: ["ignore", "ignore", "pipe"],
    });
    const closed = once(child, "close");
    let logs = "";
    child.stderr.on("data", (chunk) => (logs += chunk));
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    try {
      await expect
        .poll(() => logs.includes("Web UI:"), { timeout: 15000 })
        .toBe(true);
      const base = logs.match(/Web UI: (http:\/\/[^\s]+)\//)![1];
      const token = logs.match(/setup token: (\S+)/)![1];
      await use({ base, token, downloads });
      expect(errors).toEqual([]);
    } finally {
      child.kill();
      await closed;
      rmSync(root, { recursive: true, force: true });
    }
  },
  signedIn: async ({ library, page }, use) => {
    const response = await page.request.post(library.base + "/api/v1/session", {
      headers: { "X-Zlib-Web": "1" },
      data: { token: library.token, password: randomUUID() },
    });
    expect(response.status()).toBe(200);
    await use(library.base);
  },
});
export { expect };
