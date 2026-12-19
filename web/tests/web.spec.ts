import { test, expect } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { randomUUID } from "node:crypto";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  viewport: { width: 1440, height: 900 },
});

test("bootstrap, settings, BookOrbit UI, TUI search parity, and mobile discovery", async ({
  page,
  request,
}, info) => {
  test.setTimeout(120000);
  page.setDefaultTimeout(8000);
  const root = mkdtempSync(join(tmpdir(), "zlib-e2e-"));
  const exe = join(root, process.platform === "win32" ? "zlib.exe" : "zlib");
  execFileSync("go", ["build", "-o", exe, "../cmd/zlib"]);
  const env = {
    PATH: process.env.PATH,
    SystemRoot: process.env.SystemRoot,
    USERPROFILE: root,
    ZLIB_DATA_DIR: root,
    ZLIB_DOWNLOAD_DIR: join(root, "books"),
    LANG: "en_US.UTF-8",
  };
  const child = spawn(exe, ["serve", "--addr", "127.0.0.1:0"], {
    cwd: root,
    env,
    stdio: ["ignore", "ignore", "pipe"],
  });
  let logs = "";
  child.stderr.on("data", (b) => {
    logs += b;
  });
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));

  const shotPath = (name: string) =>
    process.env.ZLIB_VERIFY_SHOTS_DIR
      ? join(process.env.ZLIB_VERIFY_SHOTS_DIR, name)
      : info.outputPath(name);

  try {
    await expect
      .poll(() => logs.includes("Web UI:"), { timeout: 15000 })
      .toBe(true);
    const base = logs.match(/Web UI: (http:\/\/[^\s]+)\//)![1];
    const token = logs.match(/setup token: (\S+)/)![1];
    const password = randomUUID();
    const reader = randomUUID();

    await page.goto(base);
    await expect(
      page.getByRole("heading", { name: "Set up your library" }),
    ).toBeVisible();
    await page.screenshot({ path: shotPath("verify-setup.png") });

    await page.locator("[name=Token]").fill(token);
    await page.locator("[name=Password]").fill(password);
    await page.getByRole("button", { name: "Continue" }).click();
    await expect(
      page.getByRole("heading", { name: "Connect Z-Library" }),
    ).toBeVisible();

    await page.getByRole("link", { name: "OPDS" }).click();
    await page.getByLabel("Enable OPDS").check();
    await page.locator("input[type=password]").fill(reader);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Settings saved")).toBeVisible();

    const opds = base + "/opds/";
    expect((await request.get(opds)).status()).toBe(401);
    const xml = await request.get(opds, {
      headers: {
        authorization:
          "Basic " + Buffer.from("zlib:" + reader).toString("base64"),
      },
    });
    expect(await xml.text()).toContain(opds + "popular");
    await page.reload();
    await expect(page.getByLabel("Enable OPDS")).toBeChecked();

    const books = [
      {
        name: "The River Atlas",
        id: "101:fixture",
        authors: [
          "[US] Example Author (Long Multi-Translator Edition); Translator One, Translator Two, Translator Three",
        ],
        extension: "epub",
        year: "2025",
        size: "2.4 MB",
        rating: "4.8",
        quality: "5.0",
        language: "English",
        publisher: "Harbor Press",
        edition: "2nd Edition",
        pages: "384",
        isbn_13: "9780000000101",
        categories: "Cartography, Essays",
        description:
          "First paragraph introducing the river atlas.<br><br>Second paragraph with &ldquo;quoted&rdquo; insights &amp; detailed field notes spanning multiple centuries of exploration, hydrography, and cartographic craft across continents.<br>Third paragraph continuing with additional historical context, coastal settlements, delta ecosystems, and archival plates reproduced from nineteenth-century maritime surveys for careful reading.<br>Fourth paragraph adding extended commentary on watershed conservation and modern river engineering.",
      },
      {
        name: "An Evening in June",
        id: "102:fixture",
        authors: ["Clara Finch"],
        extension: "pdf",
        year: "2024",
        size: "6.1 MB",
        language: "English",
      },
      {
        name: "Notes on Color",
        id: "103:fixture",
        authors: ["Kenji Sato"],
        extension: "mobi",
        year: "2023",
        size: "1.8 MB",
        language: "Japanese",
      },
      {
        name: "Northbound",
        id: "104:fixture",
        authors: ["Astrid Lind"],
        extension: "azw3",
        year: "2022",
        size: "3.0 MB",
        language: "English",
      },
      {
        name: "The Greenhouse",
        id: "105:fixture",
        authors: ["Example Author"],
        extension: "epub",
        year: "2021",
        size: "1.5 MB",
        language: "English",
      },
      {
        name: "A Small Universe",
        id: "106:fixture",
        authors: ["Elena Vance"],
        extension: "fb2",
        year: "2020",
        size: "980 KB",
        language: "English",
      },
    ];

    const favoriteAdded = new Set<string>();
    const searchQueries: string[] = [];
    let historyList = books.slice(0, 3).map((b, i) => ({
      ...b,
      date: i === 0 ? "2026-12-01" : "2026-11-28",
    }));
    let serverFiles = [
      {
        path: "Books/The River Atlas.epub",
        name: "The River Atlas.epub",
        extension: "EPUB",
        size: 2457600,
        mod_time: "2026-12-10T10:00:00Z",
      },
    ];

    await page.route("**/api/v1/settings", async (route) => {
      const res = await route.fetch();
      const data = await res.json();
      if (route.request().method() === "GET") {
        await route.fulfill({
          json: { ...data, signedIn: true, domain: "https://z-lib.example" },
        });
        return;
      }
      await route.fulfill({ json: data });
    });

    await page.route("**/api/v1/profile", (r) =>
      r.fulfill({
        json: {
          name: "Neon",
          email: "reader@example.com",
          daily_amount: 2,
          daily_remaining: 8,
          daily_allowed: 10,
          quota_known: true,
          premium: true,
          confirmed: true,
        },
      }),
    );

    await page.route("**/api/v1/favorites/ids", (r) =>
      r.fulfill({
        json: { added: [...favoriteAdded], hidden: [] },
      }),
    );

    await page.route("**/api/v1/favorite/**", async (r) => {
      const ref = decodeURIComponent(r.request().url().split("/favorite/")[1]);
      const body = r.request().postDataJSON() as { add: boolean };
      if (body.add) favoriteAdded.add(ref);
      else favoriteAdded.delete(ref);
      await r.fulfill({ json: true });
    });

    await page.route("**/api/v1/books/**", (r) =>
      r.fulfill({ json: { books, total_pages: 1, page: 1 } }),
    );

    await page.route("**/api/v1/books/history**", (r) =>
      r.fulfill({ json: { books: historyList, total_pages: 1, page: 1 } }),
    );

    await page.route("**/api/v1/books/search**", (r) => {
      const u = new URL(r.request().url());
      searchQueries.push(u.search);
      const fmtFilter = (u.searchParams.get("format") || "")
        .split(",")
        .filter(Boolean);
      const filtered = fmtFilter.length
        ? books.filter((b) => fmtFilter.includes(b.extension))
        : books;
      return r.fulfill({ json: { books: filtered, total_pages: 3, page: 1 } });
    });

    await page.route("**/api/v1/book/**", (r) => r.fulfill({ json: books[0] }));

    await page.route("**/api/v1/history/**", async (r) => {
      if (r.request().method() === "DELETE") {
        const ref = decodeURIComponent(
          r.request().url().split("/history/")[1],
        );
        historyList = historyList.filter((b) => b.id !== ref);
        await r.fulfill({ json: true });
        return;
      }
      await r.continue();
    });

    await page.route("**/api/v1/files", async (r) => {
      if (r.request().method() === "DELETE") {
        const body = r.request().postDataJSON() as { path: string };
        serverFiles = serverFiles.filter((f) => f.path !== body.path);
        await r.fulfill({ json: true });
        return;
      }
      await r.fulfill({ json: { files: serverFiles, root: "/downloads" } });
    });

    await page.route("**/api/v1/doctor", (r) =>
      r.fulfill({
        json: [
          {
            domain: "https://z-lib.example",
            status: "healthy",
            http_status: 200,
            final_url: "https://z-lib.example",
          },
        ],
      }),
    );

    // Emulate dark OS color scheme so "system" theme renders BookOrbit cosmic dark
    await page.emulateMedia({ colorScheme: "dark" });

    // 1. Discover Dashboard
    await page.goto(base);
    await expect(page.getByText("The River Atlas").first()).toBeVisible();
    await expect(page.getByText("Popular now")).toBeVisible();
    await expect(page.getByText("Picked for you")).toBeVisible();
    await expect(page.getByText("of 10 downloads left today")).toBeVisible();
    await page.screenshot({ path: shotPath("verify-dashboard-dark.png") });

    // 2. Search Workspace & Multi-Filter TUI Parity
    await page.getByRole("searchbox").fill("River");
    await page.getByRole("searchbox").press("Enter");
    await expect(
      page.getByRole("heading", { name: "Search results" }),
    ).toBeVisible();

    // Open advanced Filters panel
    await page.getByRole("button", { name: /Filters/i }).click();
    // Toggle EPUB & PDF formats (multi-select)
    const advSection = page.locator(".adv-filters-panel");
    await advSection.getByRole("button", { name: "EPUB" }).click();
    await advSection.getByRole("button", { name: "PDF" }).click();
    // Toggle English & Chinese languages
    await advSection.getByRole("button", { name: "English" }).click();
    await advSection.getByRole("button", { name: "Chinese" }).click();
    // Test invalid year range inline validation
    await page.getByLabel("From year").fill("2025");
    await page.getByLabel("To year").fill("2020");
    await page.getByRole("button", { name: "Apply filters" }).click();
    await expect(
      page.getByText("From year must be less than or equal to To year."),
    ).toBeVisible();

    // Fix year range, set exact match, sort order, and page size 50
    await page.getByLabel("From year").fill("2020");
    await page.getByLabel("To year").fill("2025");
    await page.getByLabel("Exact phrase match").check();
    await page.getByLabel("Sort order").selectOption("popular");
    await advSection.getByRole("button", { name: "50", exact: true }).click();
    await page.getByRole("button", { name: "Apply filters" }).click();

    await expect
      .poll(() =>
        searchQueries.some(
          (s) =>
            s.includes("format=epub%2Cpdf") &&
            s.includes("language=english%2Cchinese") &&
            s.includes("from=2020") &&
            s.includes("to=2025") &&
            s.includes("exact=true") &&
            s.includes("order=popular") &&
            s.includes("count=50"),
        ),
      )
      .toBe(true);
    await expect(page.locator(".active-chips-bar")).toBeVisible();
    await page.screenshot({ path: shotPath("verify-search-dark.png") });
    await page.reload();
    await expect(page.locator(".active-chips-bar")).toBeVisible();
    await expect(page).toHaveURL(/format=epub%2Cpdf/);

    // 3. Book Detail 3-Column Modal & Favorite toggle
    await page.getByText("The River Atlas").first().click();
    const dialog = page.getByRole("dialog");
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Harbor Press")).toBeVisible();
    await expect(dialog.getByText("2nd Edition")).toBeVisible();
    await expect(dialog.getByText("9780000000101")).toBeVisible();
    await expect(dialog.getByText("Quality 5.0")).toBeVisible();
    await expect(dialog.getByText("<br>", { exact: false })).toHaveCount(0);
    await expect(dialog.getByRole("button", { name: "Show more" })).toBeVisible();
    await page.screenshot({ path: shotPath("verify-detail-dark.png") });
    await dialog.getByRole("button", { name: "Show more" }).click();
    await expect(dialog.getByRole("button", { name: "Show less" })).toBeVisible();

    await dialog.getByRole("button", { name: "Favorite", exact: true }).click();
    await expect(dialog.getByRole("button", { name: "Favorited" })).toBeVisible();
    await page.keyboard.press("Escape");

    // 4. Command Palette (Ctrl+K)
    await page.keyboard.press("Control+k");
    const palette = page.getByRole("dialog", {
      name: "Command palette",
    });
    await expect(palette).toBeVisible();
    await palette.getByRole("textbox").fill("/hist");
    await page.screenshot({ path: shotPath("verify-palette-dark.png") });
    await palette.getByRole("textbox").press("Enter");
    await expect(page).toHaveURL(/\/history$/);

    // 5. History Feed & Delete Confirmation
    await expect(page.getByRole("heading", { name: "Downloads" })).toBeVisible();
    await expect(page.getByText("2026-12-01")).toBeVisible();
    await page.screenshot({ path: shotPath("verify-history-dark.png") });
    await page
      .getByRole("button", { name: "Delete history entry" })
      .first()
      .click();
    await expect(
      page.getByRole("heading", { name: "Delete history entry?" }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Delete", exact: true }).click();
    await expect(page.getByText("History entry deleted")).toBeVisible();

    // 6. Server Files View
    await page.getByRole("link", { name: "Server files" }).click();
    await expect(
      page.getByRole("heading", { name: "Server library" }),
    ).toBeVisible();
    await expect(
      page.getByText("The River Atlas.epub", { exact: true }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Delete The River Atlas.epub" })
      .click();
    await page.getByRole("button", { name: "Delete", exact: true }).click();
    await expect(page.getByText("File deleted")).toBeVisible();

    // 7. Diagnostics Mirror Probe
    await page.getByRole("link", { name: "Diagnostics" }).click();
    await page.getByRole("button", { name: "Check mirrors" }).click();
    await expect(page.getByText("1 of 1 reachable")).toBeVisible();

    // 8. Mobile Viewport & Theme/Language Switching
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto(base);
    await expect(page.getByText("Popular now")).toBeVisible();
    await page.screenshot({ path: shotPath("verify-mobile-dark.png") });
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(390);

    await page.getByRole("button", { name: "Menu", exact: true }).click();
    await page.getByRole("link", { name: "Settings" }).click();
    await page.getByRole("link", { name: "Appearance" }).click();
    await page.getByLabel("Language").selectOption("zh");
    await page.getByRole("combobox", { name: "Theme" }).selectOption("light");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByRole("heading", { name: "外观" })).toBeVisible();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await page.screenshot({ path: shotPath("verify-mobile-light.png") });

    // Light-mode desktop screenshot of polished BookDetailModal
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto(base);
    await page.getByText("The River Atlas").first().click();
    await expect(page.getByRole("dialog")).toBeVisible();
    await page.screenshot({ path: shotPath("verify-detail-light.png") });
    await page.keyboard.press("Escape");

    expect(errors).toEqual([]);
  } finally {
    child.kill();
  }
});
