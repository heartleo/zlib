import AxeBuilder from "@axe-core/playwright";
import { test, expect } from "./fixture";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  reducedMotion: "reduce",
});

const book = {
  id: "17:fixture",
  name: "Atlas of the Coast",
  extension: "epub",
  size: "2 MB",
  authors: ["Example Author"],
  language: "English",
  year: "2026",
};

test.beforeEach(async ({ page }) => {
  await page.route("**/api/v1/settings", async (route) => {
    const result = await route.fetch();
    const data = await result.json();
    await route.fulfill({
      json: { ...data, signedIn: true, domains: ["https://books.example"] },
    });
  });
  await page.route("**/api/v1/profile", (r) =>
    r.fulfill({
      json: {
        name: "Reader",
        quota_known: true,
        daily_allowed: 10,
        daily_remaining: 5,
      },
    }),
  );
  await page.route("**/api/v1/favorites/ids", (r) =>
    r.fulfill({ json: { added: [], hidden: [] } }),
  );
  await page.route("**/api/v1/books/**", (r) =>
    r.fulfill({ json: { books: [book], total_pages: 1, page: 1 } }),
  );
  await page.route("**/api/v1/book/**", (r) => r.fulfill({ json: book }));
});

test("delivery links configure missing destinations before any download", async ({
  page,
  signedIn: base,
}) => {
  const downloads: string[] = [];
  await page.route("**/api/v1/download/**", (r) => {
    downloads.push(r.request().url());
    return r.fulfill({ json: true });
  });
  await page.setViewportSize({ width: 320, height: 660 });
  for (const [target, label] of [
    ["kindle", "Set up Kindle"],
    ["weread", "Connect WeRead"],
  ]) {
    await page.goto(base + "/popular");
    await page.getByRole("button", { name: /Atlas of the Coast/ }).click();
    const dialog = page.getByRole("dialog");
    await expect(
      dialog.getByRole("link", { name: "Example Author" }),
    ).toBeInViewport();
    await expect(
      dialog.getByRole("button", { name: "Download to device", exact: true }),
    ).toBeInViewport();
    await dialog.getByRole("link", { name: label }).click();
    await expect(page).toHaveURL(base + "/settings/" + target);
    await page.getByRole("button", { name: "Back to book" }).click();
    await expect(page).toHaveURL(base + "/popular");
    await expect(page.getByRole("dialog")).toContainText(book.name);
    await page.keyboard.press("Escape");
  }
  expect(downloads).toEqual([]);
});

test("help, commands, and disconnect are keyboard accessible", async ({
  page,
  signedIn: base,
}) => {
  await page.goto(base);
  const help = page.getByRole("button", { name: "Help", exact: true });
  await help.focus();
  await page.keyboard.press("?");
  await expect(page.getByRole("dialog")).toContainText("/files");
  await page.keyboard.press("Escape");
  await expect(help).toBeFocused();
  const search = page.getByRole("searchbox");
  await search.focus();
  await page.keyboard.press("?");
  await expect(search).toHaveValue("?");
  const commands = page.getByRole("button", { name: /Commands/ });
  await expect(commands).toHaveText(/^Commands (Ctrl|⌘) K$/);
  await expect(commands).toHaveAccessibleName((await commands.textContent())!);
  await commands.click();
  await page.keyboard.press("Escape");
  await expect(commands).toBeFocused();
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await page.getByRole("button", { name: "Disconnect Z-Library" }).click();
  await expect(page.getByRole("button", { name: "Cancel" })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(base + "/settings/account");
});

test("changing sections preserves unsaved settings until explicitly discarded", async ({
  page,
  signedIn: base,
}) => {
  await page.goto(base + "/settings/appearance");
  await page.getByLabel("Palette").selectOption("rose");
  await page.getByRole("link", { name: "Domain", exact: true }).click();
  const confirm = page.getByRole("dialog");
  await expect(confirm).toContainText("Discard");
  await page.keyboard.press("Escape");
  await expect(page.getByLabel("Palette")).toHaveValue("rose");
  await page.setViewportSize({ width: 375, height: 812 });
  await page
    .getByRole("combobox", { name: "Settings sections" })
    .selectOption("domain");
  await confirm.getByRole("button", { name: "Discard changes" }).click();
  await expect(page).toHaveURL(base + "/settings/domain");
  await expect(page.locator("html")).toHaveAttribute("data-palette", "teal");
});

test("book and command controls have readable names, roles and contrast", async ({
  page,
  signedIn: base,
}) => {
  await page.goto(base);
  const audit = async () => {
    const report = await new AxeBuilder({ page })
      .withTags([
        "wcag2a",
        "wcag2aa",
        "wcag21a",
        "wcag21aa",
        "wcag22aa",
        "best-practice",
      ])
      .analyze();
    expect(
      report.violations.map((rule) => ({
        id: rule.id,
        targets: rule.nodes.map((node) => node.target),
      })),
    ).toEqual([]);
  };
  const card = page.getByRole("button", { name: /Atlas of the Coast/ }).first();
  await expect(card).toBeVisible();
  await audit();
  await card.click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await audit();
  await page.keyboard.press("Escape");
  await page.keyboard.press("Control+k");
  await expect(page.getByRole("combobox")).toBeVisible();
  await audit();
  await page.keyboard.press("Escape");
  await page.route("**/api/v1/books/history**", (r) =>
    r.fulfill({ json: { books: [book], page: 1, total_pages: 3 } }),
  );
  await page.goto(base + "/history");
  await expect(
    page.getByRole("button", { name: "Previous page" }),
  ).toBeVisible();
  await audit();
});

test("settings stays reachable on short screens and through config aliases", async ({
  page,
  signedIn: base,
}) => {
  await page.setViewportSize({ width: 1120, height: 560 });
  await page.goto(base + "/doctor");
  const link = page.getByRole("link", { name: "Settings", exact: true });
  await expect(link).toBeInViewport({ ratio: 1 });
  await link.click();
  await expect(page).toHaveURL(base + "/settings/account");
  for (const path of ["/config", "/settings", "/config/appearance"]) {
    await page.goto(base + path);
    await expect(page).toHaveURL(
      base +
        (path.includes("appearance")
          ? "/settings/appearance"
          : "/settings/account"),
    );
  }
  await page.keyboard.press("Control+k");
  const field = page.getByRole("dialog").getByRole("combobox");
  await field.fill("/config");
  await expect(page.getByRole("option", { name: /settings/i })).toHaveCount(1);
  await field.press("Enter");
  await expect(page).toHaveURL(base + "/settings/account");
  await page.setViewportSize({ width: 320, height: 560 });
  await page.getByRole("button", { name: "Menu", exact: true }).click();
  await expect(link).toBeInViewport({ ratio: 1 });
});

test("keep the cover frame while waiting for books, artwork, and fallbacks", async ({
  page,
  signedIn: base,
}) => {
  let showBooks!: () => void;
  let showImages!: () => void;
  const list = new Promise<void>((resolve) => {
    showBooks = resolve;
  });
  const covers = new Promise<void>((resolve) => {
    showImages = resolve;
  });
  await page.route("**/api/v1/books/popular**", async (route) => {
    await list;
    await route.fulfill({
      json: {
        books: ["real", "broken", "missing"].map((kind, i) => ({
          ...book,
          id: String(20 + i) + ":fixture",
          cover: i < 2 ? "/" + kind + ".svg" : "",
        })),
        total_pages: 1,
        page: 1,
      },
    });
  });
  await page.route(/\/(real|broken)\.svg$/, async (route) => {
    await covers;
    if (route.request().url().endsWith("broken.svg")) {
      await route.fulfill({ status: 404, body: "" });
    } else {
      await route.fulfill({
        contentType: "image/svg+xml",
        body: '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="30"><rect width="20" height="30" fill="teal"/></svg>',
      });
    }
  });
  try {
    await page.goto(base + "/popular", { waitUntil: "domcontentloaded" });
    const loading = page.locator('.books[aria-busy="true"]');
    await expect(loading.locator(".cover").first()).toBeVisible();
    await expect(loading.locator(".caption").first()).toBeVisible();
    await page.getByLabel("List view").click();
    await expect(loading).toHaveClass(/list/);
    const placeholder = await loading.locator(".cover").first().boundingBox();
    showBooks();
    const jackets = page.locator("article .cover");
    await expect(jackets).toHaveCount(3);
    await expect(jackets.locator('[data-slot="skeleton"]')).toHaveCount(2);
    await expect(jackets.nth(2).locator("strong")).toHaveText(book.name);
    const pending = await jackets.first().boundingBox();
    expect(pending!.width).toBeCloseTo(placeholder!.width, 2);
    expect(pending!.height).toBeCloseTo(placeholder!.height, 2);
    showImages();
    await expect(jackets.locator('[data-slot="skeleton"]')).toHaveCount(0);
    await expect(jackets.first().locator("img")).toBeVisible();
    await expect(jackets.nth(1).locator("strong")).toHaveText(book.name);
    expect(await jackets.first().boundingBox()).toEqual(pending);
  } finally {
    showBooks();
    showImages();
  }
});

test("quick theme follows the effective appearance, saves only the mode and preserves drafts", async ({
  page,
  signedIn: base,
}) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.setViewportSize({ width: 320, height: 660 });
  await page.goto(base + "/config/appearance");
  const html = page.locator("html");
  const palette = page.getByLabel("Palette");
  const theme = page.getByRole("combobox", { name: "Theme", exact: true });
  const light = page.getByRole("button", { name: "Switch to light mode" });
  const dark = page.getByRole("button", { name: "Switch to dark mode" });
  await expect(light).toBeInViewport();
  await palette.selectOption("rose");
  const saved = page.waitForResponse(
    (r) =>
      r.url().endsWith("/settings/theme") && r.request().method() === "PATCH",
  );
  await light.click();
  expect((await saved).ok()).toBe(true);
  await expect(html).toHaveAttribute("data-theme", "light");
  await expect(theme).toHaveValue("light");
  await expect(palette).toHaveValue("rose");
  await expect(html).toHaveAttribute("data-palette", "rose");
  await expect(dark).toBeInViewport();
  await page.getByRole("button", { name: "Discard changes" }).click();
  await page.reload();
  await expect(palette).toHaveValue("teal");
  await expect(theme).toHaveValue("light");
  await theme.selectOption("dark");
  await expect(light).toBeInViewport();
  await theme.selectOption("light");
  await page.route("**/api/v1/settings/theme", (r) =>
    r.fulfill({ status: 500, json: { error: "save_failed" } }),
  );
  await dark.click();
  await expect(
    page.getByRole("status").filter({ hasText: "Cannot save" }),
  ).toBeVisible();
  await expect(html).toHaveAttribute("data-theme", "light");
  await expect(theme).toHaveValue("light");
});

test("partial favorites recover in place and paged filters explain their scope", async ({
  page,
  signedIn: base,
}) => {
  let attempts = 0;
  await page.route("**/api/v1/books/favorites**", (r) =>
    r.fulfill({
      json: {
        books: [book],
        page: 1,
        total_pages: attempts ? 2 : 1,
        partial: attempts++ === 0,
      },
    }),
  );
  await page.goto(base + "/favorites");
  await expect(page.getByText(/Showing favorites saved/)).toBeVisible();
  await page.getByRole("button", { name: "Retry" }).click();
  await expect(page.getByText(/Showing favorites saved/)).toHaveCount(0);
  await expect(page.getByText("1 book on this page")).toBeVisible();
  await page.getByLabel("Filter current list").fill("Nothing here");
  await expect(page.getByText("No matches on this page.")).toBeVisible();
});

test("dashboard separates saved editions with and without a download", async ({
  page,
  signedIn: base,
}) => {
  await page.route("**/api/v1/books/favorites**", (r) =>
    r.fulfill({
      json: {
        books: [book, { ...book, id: "2:fixture", name: "Second Edition" }],
        page: 1,
        total_pages: 1,
      },
    }),
  );
  await page.goto(base + "/dashboard");
  await expect(page.getByText("1 of 2 downloaded")).toBeVisible();
  await expect(page.locator("article")).toContainText("Second Edition");
  await page.getByRole("button", { name: "Downloaded", exact: true }).click();
  await expect(page.locator("article")).toContainText(book.name);
});

test("browse another shelf without leaving Discover or losing keyboard access", async ({
  page,
  signedIn: base,
}) => {
  await page.route("**/api/v1/books/popular**", (r) =>
    r.fulfill({
      json: {
        page: 1,
        total_pages: 1,
        books: Array.from({ length: 12 }, (_, i) => ({
          ...book,
          id: i + ":fixture",
          name: "Volume " + (i + 1),
        })),
      },
    }),
  );
  await page.setViewportSize({ width: 1440, height: 880 });
  await page.goto(base);
  const next = page.getByRole("button", { name: "Next books in Popular now" });
  const prev = page.getByRole("button", {
    name: "Previous books in Popular now",
  });
  await expect(prev).toBeDisabled();
  const last = page.getByRole("button", { name: /Volume 12/ });
  await expect(last).not.toBeInViewport();
  await next.focus();
  await page.keyboard.press("Enter");
  await expect(last).toBeInViewport({ ratio: 0.95 });
  await expect(next).toBeDisabled();
  await prev.click();
  await expect(prev).toBeDisabled();
  await expect(page).toHaveURL(base + "/");
  await expect(
    page.getByRole("button", { name: "Next books in Picked for you" }),
  ).toHaveCount(0);
});

test("About is the only place that suggests starring the project", async ({
  page,
  signedIn: base,
}) => {
  const repo = "https://github.com/heartleo/zlib";
  await page.goto(base);
  await expect(page.getByRole("searchbox")).toBeVisible();
  await expect(page.locator('a[href*="github.com"]')).toHaveCount(0);
  await page.goto(base + "/settings/about");
  const star = page.getByRole("link", { name: "Star on GitHub" });
  await expect(page.locator(".about-project p")).toHaveCount(0);
  await expect(page.locator('a[href*="github.com"]')).toHaveCount(1);
  await expect(star).toHaveAttribute("href", repo);
  await expect(star).toHaveAttribute("target", "_blank");
  await expect(star).toHaveAttribute("rel", /noreferrer/);
  await page.context().route(repo, (route) =>
    route.fulfill({
      contentType: "text/html",
      body: "<title>Project</title>",
    }),
  );
  const [project] = await Promise.all([
    page.waitForEvent("popup"),
    star.click(),
  ]);
  await expect(project).toHaveURL(repo);
  expect(await project.evaluate(() => window.opener === null)).toBe(true);
  await project.close();
  await page.setViewportSize({ width: 320, height: 690 });
  await expect(star).toBeInViewport({ ratio: 1 });
  await page.getByRole("button", { name: "Menu", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(page.locator('.rail a[href*="github.com"]')).toHaveCount(0);
});
