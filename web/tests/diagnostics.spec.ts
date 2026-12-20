import { test, expect } from "./fixture";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  reducedMotion: "reduce",
});

test("diagnostics stream in place, then group verified mirrors in candidate order", async ({
  page,
  signedIn: base,
}) => {
  await page.setViewportSize({ width: 360, height: 760 });
  // route.fulfill buffers its entire response. Drive the browser's stream in
  // separate chunks so intermediate states don't depend on wall-clock timing.
  await page.addInitScript(() => {
    const fetch = window.fetch.bind(window);
    window.fetch = async (url, init) => {
      if (url !== "/api/v1/doctor") return fetch(url, init);
      const type = "application/x-ndjson";
      if (new Headers(init?.headers).get("Accept") !== type)
        throw new Error("Missing stream request");
      const stream = new ReadableStream({
        start(controller) {
          window.addEventListener("probe-chunk", (event) => {
            const part = (event as CustomEvent).detail;
            if (part === null) controller.close();
            else controller.enqueue(new TextEncoder().encode(part));
          });
        },
      });
      return new Response(stream, { headers: { "Content-Type": type } });
    };
  });
  const send = (part: string | null) =>
    page.evaluate(
      (detail) =>
        window.dispatchEvent(new CustomEvent("probe-chunk", { detail })),
      part,
    );
  const domains = ["a", "b", "c", "d"].map((name) => `https://${name}.example`);
  const result = (index: number, verified = false) =>
    JSON.stringify({
      index,
      check: {
        domain: domains[index],
        status: "healthy",
        http_status: 200,
        final_url: verified ? domains[index] : undefined,
      },
    }) + "\n";

  await page.goto(base + "/doctor");
  await page.getByRole("button", { name: "Check mirrors" }).click();
  await send(JSON.stringify({ domains }) + "\n");
  const progress = page.getByRole("progressbar");
  const names = page.locator(".probe strong");
  const apply = page.getByRole("button", { name: "Use mirror" });
  await expect(progress).toHaveAttribute("aria-valuemax", "4");
  await expect(names).toHaveText(domains);
  await expect(page.getByText("Proxy settings")).toHaveCount(0);
  const chunk = result(3, true);
  await send(chunk.slice(0, 12));
  await send(chunk.slice(12) + result(0));
  await expect(progress).toHaveAttribute("aria-valuenow", "2");
  await expect(page.getByText("1 available")).toBeVisible();
  await expect(page.getByText("Unverified response")).toBeVisible();
  await expect(apply).toBeDisabled();
  await expect(names).toHaveText(domains);
  await send(result(1, true) + result(2));
  await send(null);
  await expect(page.getByText("2 of 4 reachable")).toBeVisible();
  await expect(names).toHaveText([
    domains[1],
    domains[3],
    domains[0],
    domains[2],
  ]);
  await expect(apply.first()).toBeEnabled();
  await expect(progress).toHaveCount(0);
  expect(
    await page.evaluate(() => document.body.scrollWidth <= innerWidth),
  ).toBe(true);
});

test("diagnostics show interrupted checks and allow a clean retry", async ({
  page,
  signedIn: base,
}) => {
  const domain = "https://books.example";
  const header = JSON.stringify({ domains: [domain] }) + "\n";
  const result = JSON.stringify({
    index: 0,
    check: { domain, status: "network_error" },
  });
  const bodies = [header, header + result + "\n" + result, header + result];
  await page.route("**/api/v1/doctor", (r) =>
    r.fulfill({
      contentType: "application/x-ndjson",
      body: bodies.shift(),
    }),
  );
  await page.goto(base + "/doctor");
  const start = page.getByRole("button", { name: "Check mirrors" });
  for (let i = 0; i < 2; i++) {
    await start.click();
    await expect(page.getByRole("alert")).toContainText("interrupted");
    await expect(page.getByText("Proxy settings")).toHaveCount(0);
  }
  await start.click();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(page.getByText("0 of 1 reachable")).toBeVisible();
  await expect(page.getByText("Proxy settings")).toBeVisible();
});

test.describe("server proxy", () => {
  test.use({
    dotenv: "ZLIB_PROXY=http://proxy.example:3128",
    viewport: { width: 320, height: 720 },
  });
  test("proxy sources can be changed and restored without exposing addresses", async ({
    page,
    signedIn: base,
  }) => {
    const source = page.getByRole("combobox", {
      name: "Z-Library proxy",
      exact: true,
    });
    const save = page.getByRole("button", { name: "Save", exact: true });
    const input = page.getByLabel("Z-Library proxy URL");
    const discard = page.getByRole("button", { name: "Discard changes" });
    const check = async (expected: string) => {
      await expect(source).toHaveValue(expected);
      const result = await page.request.get(base + "/api/v1/settings");
      const settings = await result.json();
      expect(settings.proxySource).toBe(expected);
      expect(settings.proxyEnv).toBe(true);
      expect(JSON.stringify(settings)).not.toContain("proxy.example");
    };
    const commit = async (expected: string) => {
      await save.click();
      await expect(discard).toHaveCount(0);
      await expect(save).toBeEnabled();
      await check(expected);
    };
    await page.goto(base + "/settings/network");
    await check("environment");
    await expect(input).toHaveCount(0);
    await source.selectOption("custom");
    await expect(save).toBeDisabled();
    await input.fill("socks5://custom.proxy.example:1080");
    await discard.click();
    await check("environment");
    await source.selectOption("custom");
    await input.fill("http://custom.proxy.example:3128");
    await commit("custom");
    await expect(input).toHaveValue("");
    await source.selectOption("system");
    await expect(
      page.getByText("Saving removes the custom proxy URL."),
    ).toBeVisible();
    await commit("system");
    await page.reload();
    await check("system");
    await source.selectOption("environment");
    await commit("environment");
    await page.goto(base + "/doctor");
    await expect(page.locator(".diagnostic-overview dd").last()).toHaveText(
      "Environment",
    );
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(320);
  });
});
