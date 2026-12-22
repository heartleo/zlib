import { readFile } from "node:fs/promises";
import { test, expect } from "./fixture";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  reducedMotion: "reduce",
});

const book = {
  id: "764:fixture",
  name: "Coastal Atlas",
  extension: "epub",
  size: "4 MB",
};
const path = "Books/Coastal Atlas (2).epub";
const cliName = "沿岸图集 + Atlas; volume 2+3.epub";
const bytes = Buffer.from("fixture\0\nbinary\x01");
const payload = {
  body: bytes,
  headers: {
    "Content-Type": "application/octet-stream",
    "Content-Disposition":
      "attachment; filename*=UTF-8''Coastal%20Atlas%20%282%29.epub",
  },
};

test.beforeEach(async ({ page }) => {
  await page.route("**/api/v1/settings", async (r) => {
    const result = await r.fetch();
    const data = await result.json();
    data.signedIn = true;
    data.options.Kindle.to = "reader@kindle.com";
    data.configured.SMTP = true;
    data.weRead = true;
    await r.fulfill({ json: data });
  });
  await page.route("**/api/v1/books/**", (r) =>
    r.fulfill({ json: { books: [book], page: 1, total_pages: 1 } }),
  );
  await page.route("**/api/v1/book/**", (r) => r.fulfill({ json: book }));
  await page.route("**/api/v1/profile", (r) =>
    r.fulfill({
      json: { quota_known: true, daily_remaining: 2, daily_allowed: 10 },
    }),
  );
});

test("unconfirmed WeRead imports prompt a shelf check without retrying", async ({
  page,
  signedIn: base,
}) => {
  let attempts = 0;
  await page.route("**/api/v1/download/**", (route) => {
    attempts++;
    return route.fulfill({ status: 502, json: { error: "weread_unconfirmed" } });
  });
  await page.goto(base + "/popular");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "WeRead", exact: true }).click();
  await expect(dialog.getByRole("alert")).toContainText(
    "Check your shelf before retrying",
  );
  expect(attempts).toBe(1);
});

test("download to this device preserves the attachment and spends no second quota on a saved copy", async ({
  page,
  signedIn: base,
}) => {
  const upstream: string[] = [];
  const forwarded: unknown[] = [];
  const files = [
    {
      name: "Coastal Atlas (2).epub",
      path,
      size: bytes.length,
      extension: "epub",
    },
    {
      name: "Coastal Atlas.epub",
      path: "Books/Coastal Atlas.epub",
      size: 10,
      extension: "epub",
    },
  ];
  await page.route("**/api/v1/files", (r) => r.fulfill({ json: { files } }));
  await page.route("**/api/v1/files/deliver", (r) => {
    forwarded.push(r.request().postDataJSON());
    return r.fulfill({ json: true });
  });
  await page.route("**/api/v1/files/download?**", (r) => {
    expect(new URL(r.request().url()).searchParams.get("path")).toBe(path);
    return r.fulfill(payload);
  });
  await page.route("**/api/v1/download/**", (r) => {
    const { target } = r.request().postDataJSON();
    upstream.push(target);
    return target === "browser"
      ? r.fulfill({
          ...payload,
          headers: {
            ...payload.headers,
            "X-Zlib-Filename": encodeURIComponent(cliName).replaceAll(
              "%2B",
              "+",
            ),
          },
        })
      : r.fulfill({ json: { path, filename: cliName } });
  });
  await page.setViewportSize({ width: 375, height: 812 });
  await page.goto(base + "/popular");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  const dialog = page.getByRole("dialog");
  const download = async () => {
    const ready = page.waitForEvent("download");
    await dialog.getByText("Download to device", { exact: true }).click();
    const attachment = await ready;
    expect(attachment.suggestedFilename()).toBe(cliName);
    expect(await readFile(await attachment.path())).toEqual(bytes);
  };
  await download();
  await dialog.getByRole("button", { name: "Download to server" }).click();
  await expect(dialog).toContainText(path);
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  await download();
  await dialog.getByRole("button", { name: "Kindle" }).click();
  await expect.poll(() => forwarded).toEqual([{ path, target: "kindle" }]);
  expect(upstream).toEqual(["browser", "server"]);
  await dialog.getByRole("link", { name: /Coastal Atlas/ }).click();
  await expect(page.getByLabel("Filter saved files")).toHaveValue(path);
  await expect(
    page.getByRole("button", { name: /^Delete Coastal Atlas/ }),
  ).toHaveCount(1);
});

test("the two Chinese download actions target this device and the server on a narrow phone", async ({
  page,
  signedIn: base,
}) => {
  await page.route("**/api/v1/settings", async (r) => {
    const data = await (await r.fetch()).json();
    data.signedIn = true;
    data.options.Locale = "zh";
    await r.fulfill({ json: data });
  });
  const requests: string[] = [];
  await page.route("**/api/v1/download/**", (r) => {
    const { target } = r.request().postDataJSON();
    requests.push(target);
    return target === "browser"
      ? r.fulfill(payload)
      : r.fulfill({ json: { path, filename: cliName } });
  });
  await page.setViewportSize({ width: 320, height: 660 });
  await page.goto(base + "/popular");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  const dialog = page.getByRole("dialog");
  const local = dialog.getByRole("button", { name: "下载到本地", exact: true });
  const server = dialog.getByRole("button", {
    name: "下载到服务器",
    exact: true,
  });
  for (const button of [local, server]) {
    await expect(button).toBeInViewport({ ratio: 1 });
    expect(await button.evaluate((b) => b.scrollWidth <= b.clientWidth)).toBe(
      true,
    );
  }
  expect((await local.boundingBox())?.y).toBe((await server.boundingBox())?.y);
  const ready = page.waitForEvent("download");
  await local.click();
  expect((await ready).suggestedFilename()).toBe("Coastal Atlas (2).epub");
  expect(requests).toEqual(["browser"]);
  await server.click();
  await expect(dialog).toContainText(path);
  expect(requests).toEqual(["browser", "server"]);
});

test("a partial response cannot reach the download manager or finish a streamed file", async ({
  page,
  signedIn: base,
}) => {
  const downloads: string[] = [];
  page.on("download", (download) =>
    downloads.push(download.suggestedFilename()),
  );
  await page.addInitScript(() => {
    let requests = 0;
    const original = window.fetch;
    window.fetch = async (...args) => {
      if (!String(args[0]).startsWith("/api/v1/download/"))
        return original(...args);
      const length = ++requests === 1 ? 1024 : 64 * 1024 * 1024;
      return new Response("partial", {
        headers: {
          "Content-Length": String(length),
          "X-Zlib-Filename": "test.epub",
        },
      });
    };
    Object.defineProperty(window, "showSaveFilePicker", {
      value: async () => ({
        createWritable: async () =>
          new WritableStream({
            close() {
              document.body.dataset.write = "closed";
            },
            abort() {
              document.body.dataset.write = "aborted";
            },
          }),
      }),
    });
  });
  await page.goto(base + "/popular");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  const button = page.getByRole("button", { name: "Download to device" });
  await button.click();
  await expect(page.getByRole("alert")).toContainText("Download interrupted");
  await button.click();
  await expect(page.locator("body")).toHaveAttribute("data-write", "aborted");
  await expect(page.getByRole("alert")).toContainText("Download interrupted");
  expect(downloads).toEqual([]);
});

test("a known incompatible file never starts a remote transfer", async ({
  page,
  signedIn: base,
}) => {
  const djvu = { ...book, extension: "djvu" };
  let attempts = 0;
  await page.route("**/api/v1/book/**", (r) => r.fulfill({ json: djvu }));
  await page.route("**/api/v1/download/**", (r) => {
    attempts++;
    return r.fulfill({ json: true });
  });
  await page.goto(base + "/popular");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("DJVU");
  await expect(
    dialog.getByText(/does not support|not supported/),
  ).toBeVisible();
  await expect(
    dialog.getByRole("button", { name: /Kindle|WeRead/ }),
  ).toHaveCount(0);
  expect(attempts).toBe(0);
});

test("reopening a book during transfer cannot start a duplicate and failures refresh quota", async ({
  page,
  signedIn: base,
}) => {
  let requests = 0;
  let resume!: () => void;
  const gate = new Promise<void>((resolve) => {
    resume = resolve;
  });
  await page.route("**/api/v1/download/**", async (r) => {
    requests++;
    await gate;
    await r.fulfill({ status: 502, json: { error: "delivery_failed" } });
  });
  await page.goto(base + "/popular");
  const open = page.getByRole("button", { name: /Coastal Atlas/ });
  const send = page.getByRole("dialog").getByRole("button", { name: "Kindle" });
  try {
    await open.click();
    await send.click();
    await expect.poll(() => requests).toBe(1);
    await page.keyboard.press("Escape");
    await open.click();
    await expect(send).toBeDisabled();
    const refresh = page.waitForRequest("**/api/v1/profile");
    resume();
    await refresh;
    await expect(send).toBeEnabled();
    expect(requests).toBe(1);
  } finally {
    resume();
  }
});

test("large files stream under the CLI filename in a browser with a save picker", async ({
  page,
  signedIn: base,
}) => {
  const name = "Atlas + Index.pdf";
  await page.addInitScript(
    ({ name }) => {
      const original = window.fetch;
      const size = 64 * 1024 * 1024;
      window.fetch = async (...args) => {
        if (!String(args[0]).startsWith("/api/v1/download/"))
          return original(...args);
        // Generate bytes on demand so this test also exercises backpressure.
        const chunk = new Uint8Array(1024 * 1024);
        let produced = 0;
        return new Response(
          new ReadableStream({
            pull(controller) {
              if (produced >= size) {
                controller.close();
                return;
              }
              controller.enqueue(chunk);
              produced += chunk.byteLength;
            },
          }),
          {
            headers: {
              "Content-Length": String(size),
              "X-Zlib-Filename": encodeURIComponent(name),
            },
          },
        );
      };
      Object.defineProperty(window, "showSaveFilePicker", {
        value: async ({ suggestedName }: { suggestedName: string }) => {
          document.body.dataset.chosen = suggestedName;
          let received = 0;
          return {
            createWritable: async () =>
              new WritableStream<Uint8Array>({
                write(chunk) {
                  received += chunk.byteLength;
                },
                close() {
                  document.body.dataset.received = String(received);
                },
              }),
          };
        },
      });
    },
    { name },
  );
  await page.goto(base + "/popular");
  await page.getByRole("button", { name: /Coastal Atlas/ }).click();
  await page.getByRole("button", { name: "Download to device" }).click();
  await expect(page.locator("body")).toHaveAttribute("data-chosen", name);
  await expect(page.locator("body")).toHaveAttribute(
    "data-received",
    String(64 * 1024 * 1024),
  );
  await expect(
    page.getByText("Saved to this device", { exact: true }),
  ).toBeVisible();
});
