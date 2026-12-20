import { expect, test } from "./fixture";

test.use({
  locale: "en-US",
  viewport: { width: 1920, height: 900 },
  launchOptions: {
    channel: process.env.ZLIB_BROWSER || undefined,
    ignoreDefaultArgs: ["--hide-scrollbars"],
  },
});

test("settings navigation stays put across short and scrolling pages", async ({
  page,
  signedIn: base,
}) => {
  await page.goto(base + "/settings/download");
  const nav = page.getByRole("navigation", { name: "Settings sections" });
  await expect(nav).toBeVisible();
  const positions = () =>
    page
      .locator(".rail.desktop nav a, .preferences nav a, .toolbar > button")
      .evaluateAll((nodes) =>
        nodes.map((n) => {
          const { x, y } = n.getBoundingClientRect();
          return [x, y];
        }),
      );
  const initial = await positions();
  await nav.getByText("Metadata").click();
  await expect(page.getByLabel("Result limit")).toBeVisible();
  expect.soft(await positions()).toEqual(initial);
  await page.keyboard.press("?");
  await expect(page.getByRole("dialog")).toBeVisible();
  expect(await positions()).toEqual(initial);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.evaluate(() => window.scrollTo(0, 160));
  await expect
    .poll(() => page.evaluate(() => window.scrollY))
    .toBeGreaterThan(0);
  expect.soft(await positions()).toEqual(initial);
  for (const tab of await nav.getByRole("link").allTextContents()) {
    await nav.getByText(tab, { exact: true }).click();
    await expect(
      page.getByRole("heading", { name: tab, exact: true }),
    ).toBeVisible();
    expect(await positions()).toEqual(initial);
  }
  await page.setViewportSize({ width: 1100, height: 600 });
  const last = nav.getByText("About");
  await expect(last).toBeInViewport({ ratio: 1 });
  await page.setViewportSize({ width: 1100, height: 480 });
  await nav.getByText("Metadata").click();
  await expect(page.getByLabel("Result limit")).toBeVisible();
  const short = await positions();
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await expect
    .poll(() => page.evaluate(() => window.scrollY))
    .toBeGreaterThan(0);
  expect(await positions()).toEqual(short);
  await last.scrollIntoViewIfNeeded();
  await expect(last).toBeInViewport({ ratio: 1 });
  await nav.getByText("Network").click();
  await expect(last).toBeInViewport({ ratio: 1 });
  await expect(page.getByRole("heading", { name: "Network" })).toBeInViewport();
});
