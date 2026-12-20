import { test, expect } from "./fixture";
import { join } from "node:path";
import { randomUUID } from "node:crypto";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  viewport: { width: 1440, height: 900 },
});

test("bootstrap, settings, zlib discovery, TUI search parity, and mobile discovery", async ({
  page,
  request,
  library: { base, token },
}, info) => {
  test.setTimeout(120000);
  page.setDefaultTimeout(8000);
  const shotPath = (name: string) =>
    process.env.ZLIB_VERIFY_SHOTS_DIR
      ? join(process.env.ZLIB_VERIFY_SHOTS_DIR, name)
      : info.outputPath(name);

  const password = randomUUID();
  const reader = randomUUID();

  await page.goto(base);
  await expect(
    page.getByRole("heading", { name: "Set up your library" }),
  ).toBeVisible();
  await page.screenshot({ path: shotPath("verify-setup.png") });
  // Check the embedded production build, including cache behavior on upgrades.
  const entry = await page.locator("script[type=module]").getAttribute("src");
  expect(entry).toMatch(/^\/assets\/index-[\w-]+\.js$/);
  const bundle = await request.get(base + entry);
  expect(bundle.headers()["cache-control"]).toContain("immutable");
  expect((await request.get(base + "/assets/")).status()).toBe(404);
  expect(
    (await request.get(base + "/settings/account")).headers()["cache-control"],
  ).toBe("no-store");

  await page.locator("[name=Token]").fill(token);
  await page.locator("[name=Password]").fill(password);
  await page.getByRole("button", { name: "Create admin password" }).click();
  await expect(
    page.getByRole("heading", { name: "Connect Z-Library" }),
  ).toBeVisible();

  await expect(
    page.locator(".rail a[href='/settings/opds'], .rail a[href='/files']"),
  ).toHaveCount(0);
  await page.getByRole("link", { name: "Settings", exact: true }).click();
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
    cover: "/api/v1/book/" + b.id + "/cover",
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

  let pauseSave: Promise<void> | undefined;
  await page.route("**/api/v1/settings", async (route) => {
    const res = await route.fetch();
    const data = await res.json();
    if (route.request().method() === "GET") {
      await route.fulfill({
        json: {
          ...data,
          signedIn: true,
          domain: "https://z-lib.example",
          weRead: true,
          configured: { ...data.configured, SMTP: true },
          options: {
            ...data.options,
            Kindle: {
              to: "reader@kindle.com",
              from: "you@example.com",
              smtp_host: "smtp.example.com",
              smtp_port: 465,
              smtp_security: "tls",
            },
          },
        },
      });
      return;
    }
    await pauseSave;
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

  const deliveries: string[] = [];
  await page.route("**/api/v1/download/**", async (r) => {
    const { target } = r.request().postDataJSON();
    deliveries.push(target);
    if (target === "browser")
      return r.fulfill({
        body: "fixture",
        headers: {
          "Content-Disposition": "attachment; filename=fixture.epub",
        },
      });
    return r.fulfill({
      json: target === "server" ? { path: "fixture.epub" } : true,
    });
  });
  await page.route("**/api/v1/book/**", (r) => r.fulfill({ json: books[0] }));

  await page.route("**/api/v1/history/**", async (r) => {
    if (r.request().method() === "DELETE") {
      const ref = decodeURIComponent(r.request().url().split("/history/")[1]);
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

  // Verify that the system theme follows the browser.
  await page.emulateMedia({ colorScheme: "dark" });

  // 1. Discover Dashboard
  await page.goto(base);
  await expect(page.getByText("The River Atlas").first()).toBeVisible();
  await expect(page.getByText("Popular now")).toBeVisible();
  await expect(page.getByText("Picked for you")).toBeVisible();
  await expect(page.getByText("of 10 downloads left today")).toBeVisible();
  await page.screenshot({ path: shotPath("verify-dashboard-dark.png") });
  await page.emulateMedia({ colorScheme: "light" });
  await page.screenshot({
    path: shotPath("verify-dashboard-light.png"),
    animations: "disabled",
  });
  await page.emulateMedia({ colorScheme: "dark" });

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

  await page.getByRole("button", { name: "Filters", exact: true }).click();
  await advSection.getByRole("button", { name: "Save as default" }).click();
  await expect(page.getByText("Search defaults saved")).toBeVisible();
  searchQueries.length = 0;
  await page.goto(base + "/search?q=River");
  await expect
    .poll(() => {
      const params = new URLSearchParams(searchQueries.at(-1));
      return ["from", "to", "count", "language"].map((k) => params.get(k));
    })
    .toEqual(["2020", "2025", "50", "english,chinese"]);

  // A layout toggle owns its arrow keys, even on a paginated search.
  await expect(page.getByText("The River Atlas").first()).toBeVisible();
  const beforeArrow = page.url();
  await page.getByLabel("Grid view").press("ArrowRight");
  await expect(page.getByLabel("List view")).toBeFocused();
  expect.soft(page.url()).toBe(beforeArrow);

  // Command search inherits defaults. Choosing a format overrides only it.
  for (const format of ["", "PDF"]) {
    const term = format ? "River PDF" : "River defaults";
    await page.keyboard.press("Control+k");
    const command = page.getByRole("dialog", { name: "Command palette" });
    if (format) await command.getByRole("button", { name: format }).click();
    await command.getByRole("combobox").fill(term);
    const request = page.waitForRequest(
      (r) =>
        r.url().includes("/books/search?") &&
        new URL(r.url()).searchParams.get("q") === term,
    );
    await command.getByRole("combobox").press("Enter");
    const query = new URL((await request).url()).searchParams;
    expect
      .soft(["format", "from", "count", "language"].map((k) => query.get(k)))
      .toEqual([
        format.toLowerCase() || "epub,pdf",
        "2020",
        "50",
        "english,chinese",
      ]);
  }

  // Saving slow preferences must not navigate away from a newer route.
  await page.goto(base + "/search?q=River&advanced=1");
  await page.getByLabel("From year").fill("2021");
  let release!: () => void;
  pauseSave = new Promise<void>((resolve) => {
    release = resolve;
  });
  const pending = page.waitForRequest(
    (r) => r.url().endsWith("/settings") && r.method() === "PUT",
  );
  await advSection.getByRole("button", { name: "Save as default" }).click();
  await pending;
  await page.getByRole("link", { name: "Favorites", exact: true }).click();
  await expect(page).toHaveURL(base + "/favorites");
  release();
  await expect(page.getByText("Search defaults saved")).toBeVisible();
  expect.soft(page.url()).toBe(base + "/favorites");
  await page.goto(base + "/search?q=River");

  // 3. Book details & Favorite toggle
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

  const downloading = page.waitForEvent("download");
  await dialog
    .getByRole("button", { name: "Download to device", exact: true })
    .click();
  expect((await downloading).suggestedFilename()).toBe("fixture.epub");
  for (const name of ["Kindle", "WeRead", "Download to server"]) {
    await dialog.getByRole("button", { name, exact: true }).click();
  }
  await expect
    .poll(() => deliveries)
    .toEqual(["browser", "kindle", "weread", "server"]);
  await dialog.getByRole("button", { name: "Favorite", exact: true }).click();
  await expect(dialog.getByRole("button", { name: "Favorited" })).toBeVisible();
  await page.keyboard.press("Escape");

  await page.route("**/api/v1/book/*/cover", (route) =>
    route.fulfill({
      contentType: "image/svg+xml",
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="100" height="150"><rect width="100" height="150" fill="teal"/></svg>',
    }),
  );
  // 4. Command Palette (Ctrl+K)
  await page.keyboard.press("Control+k");
  const palette = page.getByRole("dialog", {
    name: "Command palette",
  });
  await expect(palette).toBeVisible();
  await palette.getByRole("combobox").fill("/hist");
  await page.screenshot({ path: shotPath("verify-palette-dark.png") });
  await palette.getByRole("combobox").press("Enter");
  await expect(page).toHaveURL(/\/history$/);

  // 5. History Feed & Delete Confirmation
  await expect(page.getByRole("heading", { name: "Downloads" })).toBeVisible();
  await expect(page.getByText("2026-12-01")).toBeVisible();
  for (const layout of ["List view", "Grid view"]) {
    await page.getByLabel(layout).click();
    const images = page.locator("article .cover img");
    await expect(images).toHaveCount(historyList.length);
    await expect
      .poll(() =>
        images.evaluateAll((nodes) =>
          nodes.every((img) => (img as HTMLImageElement).naturalWidth > 0),
        ),
      )
      .toBe(true);
  }
  const openHistory = page.locator(".book-open-btn").first();
  await openHistory.focus();
  await openHistory.press("Enter");
  await expect(
    page.getByRole("button", { name: "Close", exact: true }),
  ).toBeFocused();
  const removeFromDetail = page
    .getByRole("dialog")
    .getByRole("button", { name: "Delete history entry", exact: true });
  await removeFromDetail.focus();
  await removeFromDetail.press("Enter");
  await expect(
    page.getByRole("button", { name: "Cancel", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(removeFromDetail).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(openHistory).toBeFocused();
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
  await page.goto(base + "/files");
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
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: "Menu", exact: true }),
  ).toBeFocused();
  await page.getByRole("button", { name: "Menu", exact: true }).click();
  await page.getByRole("link", { name: "Settings" }).click();
  const sections = page.getByRole("combobox", { name: "Settings sections" });
  await sections.selectOption("appearance");
  const swatch = page.getByRole("combobox", { name: "Palette" });
  await swatch.selectOption("rose");
  await expect(page.locator("html")).toHaveAttribute("data-palette", "rose");
  await page
    .getByRole("combobox", { name: "Theme", exact: true })
    .selectOption("light");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(
    page.getByText("Unsaved changes", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Discard changes" }).click();
  await expect(swatch).toHaveValue("teal");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "system");
  await swatch.selectOption("rose");
  await sections.selectOption("security");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Discard changes" })
    .click();
  await expect(page.locator("html")).toHaveAttribute("data-palette", "teal");
  await sections.selectOption("appearance");
  // Persist every combination through the Go settings API, including
  // system mode with the browser still emulating a dark OS.
  for (const mode of ["dark", "light", "system"]) {
    const backgrounds = new Set<string>();
    for (const color of ["Teal", "Indigo", "Amber", "Rose"]) {
      await page
        .getByRole("combobox", { name: "Theme", exact: true })
        .selectOption(mode);
      await swatch.selectOption(color.toLowerCase());
      const save = page.getByRole("button", { name: "Save", exact: true });
      await save.click();
      await expect(page.getByText("Settings saved")).toBeVisible();
      await page.reload();
      await expect(swatch).toHaveValue(color.toLowerCase());
      const html = page.locator("html");
      await expect(html).toHaveAttribute("data-palette", color.toLowerCase());
      await expect(html).toHaveAttribute("data-theme", mode);
      await expect(html).toHaveCSS(
        "color-scheme",
        mode === "system" ? "dark" : mode,
      );
      backgrounds.add(
        await save.evaluate((el) => getComputedStyle(el).backgroundColor),
      );
      await page.screenshot({
        path: shotPath(`verify-${mode}-${color}.png`),
        animations: "disabled",
      });
    }
    expect(backgrounds.size).toBe(4);
  }
  await swatch.selectOption("indigo");
  await page.getByLabel("Language").selectOption("zh");
  await page.getByRole("combobox", { name: "Theme" }).selectOption("light");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByRole("heading", { name: "外观" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await page.screenshot({ path: shotPath("verify-mobile-light.png") });

  // Light-mode desktop screenshot of polished BookDetailModal
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto(base);
  await expect(page.locator("html")).toHaveAttribute("data-palette", "indigo");
  await page.getByText("The River Atlas").first().click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.screenshot({ path: shotPath("verify-detail-light.png") });
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "退出管理端" }).click();
  await expect(page.locator('[name="Password"]')).toBeVisible();
  await page.locator('[name="Password"]').fill(password);
  await page.locator(".gate form >button").click();
  await expect(page.getByRole("searchbox")).toBeVisible();
});
