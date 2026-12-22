import { expect, test } from "./fixture";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  reducedMotion: "reduce",
});

test("WeRead resumes verification without replacing the QR code", async ({
  page,
  signedIn: base,
}) => {
  let starts = 0;
  await page.route("**/api/v1/weread/start", (route) => {
    starts++;
    return route.fulfill({ json: { url: "https://example.com/confirm" } });
  });
  await page.route("**/api/v1/weread/confirm", (route) => {
    const { otp } = route.request().postDataJSON();
    return route.fulfill({
      json: otp === "123456" ? true : { needsCode: true, incorrect: !!otp },
    });
  });
  await page.goto(base + "/settings/weread");
  await page.getByRole("button", { name: "Get login QR code" }).click();
  const finish = page.getByRole("button", { name: "Finish authorization" });
  await finish.click();
  const code = page.getByLabel("Verification code on your phone");
  await expect(code).toHaveAttribute("type", "password");
  await expect(finish).toBeDisabled();
  await code.fill("111111");
  await finish.click();
  await expect(page.getByText("Incorrect code. Try again.")).toBeVisible();
  await expect(code).toHaveValue("");
  await code.fill("123456");
  await expect(page.getByText("Incorrect code. Try again.")).toBeHidden();
  await finish.click();
  await expect(finish).toBeHidden();
  expect(starts).toBe(1);
});

test("WeRead clears expired and declined tickets", async ({
  page,
  signedIn: base,
}) => {
  await page.route("**/api/v1/weread/start", (route) =>
    route.fulfill({ json: { url: "https://example.com/confirm" } }),
  );
  await page.goto(base + "/settings/weread");
  for (const [status, error, message] of [
    [410, "weread_expired", "The WeRead QR code expired"],
    [409, "weread_declined", "You declined the login in WeChat"],
  ] as const) {
    await page.route("**/api/v1/weread/confirm", (route) =>
      route.fulfill({ status, json: { error } }),
    );
    await page.getByRole("button", { name: "Get login QR code" }).click();
    const finish = page.getByRole("button", { name: "Finish authorization" });
    await finish.click();
    await expect(page.getByText(message)).toBeVisible();
    await expect(finish).toBeHidden();
    await expect(page.locator("svg title", { hasText: "WeRead authorization" })).toHaveCount(0);
  }
});

test("library and settings deep links work on desktop and mobile", async ({
  page,
  library: { downloads },
  signedIn: base,
}) => {
  test.setTimeout(120000);
  page.setDefaultTimeout(8000);
  // Use the real file API, including a file beyond the old 500-entry limit.
  mkdirSync(downloads, { recursive: true });
  for (let i = 0; i <= 500; i++) {
    writeFileSync(join(downloads, `volume-${i}.epub`), "fixture");
  }
  // Keep real web authentication, settings, metadata and storage offline.
  await page.route("**/api/v1/settings", async (route) => {
    const response = await route.fetch();
    const settings = await response.json();
    await route.fulfill({
      json: {
        ...settings,
        proxyEnv: true,
        proxySource: "environment",
        signedIn: true,
        domain: "https://books.example",
        domains: ["https://reading-room-for-an-extra-long-mirror.example"],
      },
    });
  });
  await page.route("**/api/v1/profile", (route) =>
    route.fulfill({
      json: {
        name: "Reader",
        email: "reader@example.com",
        quota_known: true,
        daily_allowed: 10,
        daily_remaining: 9,
      },
    }),
  );
  await page.route("**/api/v1/favorites/ids", (route) =>
    route.fulfill({ json: { added: [], hidden: [] } }),
  );
  await page.route("**/api/v1/books/**", (route) => {
    const url = new URL(route.request().url());
    const feed = url.pathname.split("/").pop();
    const pageNumber = Number(url.searchParams.get("page") || 1);
    const book = {
      id: `${100 + pageNumber}:fixture`,
      name: `Atlas of ${feed} ${pageNumber}`,
      authors: ["Example Author"],
      extension: "epub",
      year: "2025",
    };
    return route.fulfill({
      json: {
        books: [book],
        page: pageNumber,
        total_pages: feed === "history" ? 2 : 1,
      },
    });
  });
  await page.route("**/api/v1/doctor", (route) =>
    route.fulfill({
      json: [
        {
          domain: "https://books.example",
          final_url: "https://books.example",
          status: "healthy",
          http_status: 200,
        },
      ],
    }),
  );

  // Native OS pickers do not expose option geometry to the page.
  const canMeasurePicker = await page.evaluate(
    () =>
      CSS.supports(
        "(appearance: base-select) and selector(::picker(select))",
      ) && matchMedia("(forced-colors: none)").matches,
  );
  const checkPickers = async (context: string) => {
    if (!canMeasurePicker) return;
    for (const select of await page.locator("select:visible:enabled").all()) {
      const value = await select.inputValue();
      await select.click();
      const options = page.locator("select:open option");
      await expect(options.first()).toBeVisible();
      const clipped = await options.evaluateAll((items) =>
        items
          .filter((option) => {
            const { left, right } = option.getBoundingClientRect();
            return (
              left < 0 ||
              right > document.documentElement.clientWidth ||
              option.scrollWidth > option.clientWidth + 1 ||
              option.scrollHeight > option.clientHeight + 1
            );
          })
          .map((option) => option.textContent),
      );
      expect
        .soft(clipped, `${context} options outside viewport or clipped`)
        .toEqual([]);
      await page.keyboard.press("Escape");
      await expect(page.locator("select:open")).toHaveCount(0);
      await expect(select).toHaveValue(value);
    }
  };
  const sections = {
    Account: page.getByText("reader@example.com", { exact: true }),
    Domain: page.getByLabel("Trusted mirror"),
    Network: page.getByLabel("Download retries"),
    Search: page.getByLabel("Results per page"),
    Download: page.getByLabel("Server subfolder"),
    Metadata: page.getByRole("group", { name: "Sources in order" }),
    Kindle: page.getByLabel("SMTP host"),
    WeRead: page.getByRole("button", { name: "Get login QR code" }),
    OPDS: page.getByLabel("Enable OPDS"),
    Appearance: page.getByRole("combobox", { name: "Theme" }),
    Security: page.getByLabel("Current password"),
    About: page.getByRole("link", { name: "Star on GitHub", exact: true }),
  };
  for (const width of [1440, 375]) {
    await page.setViewportSize({ width, height: width === 375 ? 812 : 900 });
    const visit = async (path: string, verify: () => Promise<void>) => {
      await test.step(`${width}px ${path}`, async () => {
        await page.goto(base + path);
        await verify();
        await expect(page).toHaveURL(base + path);
        const overflow = await page.evaluate(async () => {
          await document.fonts.ready;
          return (
            document.documentElement.scrollWidth -
            document.documentElement.clientWidth
          );
        });
        expect
          .soft(overflow, `${width}px ${path} horizontal overflow`)
          .toBeLessThanOrEqual(0);
        await checkPickers(`${width}px ${path}`);
      });
    };

    await visit("/", async () => {
      await expect(page.getByRole("searchbox")).toBeVisible();
      await expect(
        page.getByRole("button", { name: /Atlas of popular/ }),
      ).toBeVisible();
      await expect(
        page.getByRole("button", { name: /Atlas of recommended/ }),
      ).toBeVisible();
    });
    await visit("/search?advanced=1", async () => {
      await expect(page.getByLabel("From year")).toBeVisible();
      await expect(page.getByLabel("To year")).toBeVisible();
    });
    await visit("/search?q=Atlas", async () => {
      await expect(
        page.getByRole("heading", { name: "Search results" }),
      ).toBeVisible();
      await expect(
        page.getByRole("button", { name: /Atlas of search/ }),
      ).toBeVisible();
    });
    for (const feed of ["popular", "recommended", "favorites", "history"]) {
      await visit("/" + feed, async () => {
        const cards = page.getByRole("article");
        await expect(cards).toHaveCount(1);
        await expect(cards).toContainText("Atlas of " + feed);
        const filter = page.getByLabel("Filter current list");
        await filter.fill("missing");
        await expect(cards).toHaveCount(0);
        await filter.fill("Author");
        await expect(cards).toHaveCount(1);
      });
    }
    if (width === 1440) {
      await page.getByLabel("Filter current list").fill("missing");
      await page.getByRole("link", { name: "Favorites", exact: true }).click();
      await expect(page.getByLabel("Filter current list")).toHaveValue("");
      await expect(page.getByRole("article")).toHaveCount(1);
      const input = page.getByLabel("Filter current list");
      await input.fill("nothing");
      await page
        .getByRole("button", { name: "Clear filter", exact: true })
        .click();
      await expect(input).toBeFocused();
    }
    await visit("/files", async () => {
      const deletes = page.getByRole("button", { name: /^Delete volume-/ });
      await expect(deletes).toHaveCount(50);
      await page.getByRole("button", { name: "Next page" }).click();
      await expect(page.getByText("2 / 11")).toBeVisible();
      await page.getByLabel("Filter saved files").fill("volume-500.epub");
      await expect(deletes).toHaveCount(1);
      await expect(
        page.getByRole("link", { name: "Download to device", exact: true }),
      ).toHaveAttribute("href", "/api/v1/files/download?path=volume-500.epub");
    });
    await visit("/doctor", async () => {
      await page.getByRole("button", { name: "Check mirrors" }).click();
      await expect(page.getByText("1 of 1 reachable")).toBeVisible();
    });
    for (const [name, control] of Object.entries(sections)) {
      await visit("/settings/" + name.toLowerCase(), async () => {
        await expect(
          page.getByRole("heading", { name, level: 2, exact: true }),
        ).toBeVisible();
        await expect(control).toBeVisible();
      });
    }
    await page.goto(base + "/profile");
    await expect(page).toHaveURL(base + "/settings/account");
    await expect(sections.Account).toBeVisible();
    if (width === 375) {
      await page
        .getByRole("combobox", { name: "Settings sections" })
        .selectOption("network");
      await expect(page).toHaveURL(base + "/settings/network");
      await expect(sections.Network).toBeVisible();
    } else {
      await page.keyboard.press("Control+k");
      const command = page
        .getByRole("dialog", { name: "Command palette" })
        .getByRole("combobox");
      await command.fill("/files");
      await command.press("Enter");
      await expect(page).toHaveURL(base + "/files");
      await expect(page.getByLabel("Filter saved files")).toBeVisible();
    }
    await visit("/dashboard", async () => {
      await expect(
        page.getByRole("heading", {
          name: "Dashboard",
          level: 1,
          exact: true,
        }),
      ).toBeVisible();
      const downloads = page.locator('[data-stat="downloads"]');
      const favorites = page.locator('[data-stat="favorites"]');
      await expect(downloads).toContainText("Downloads");
      await expect(downloads.locator(".stat-total [aria-hidden]")).toHaveText(
        "1",
      );
      await expect(favorites).toContainText("Favorites");
      await expect(favorites.locator(".stat-total [aria-hidden]")).toHaveText(
        "1",
      );
      await page.getByRole("button", { name: "Load more downloads" }).click();
      await expect(downloads.locator(".stat-total [aria-hidden]")).toHaveText(
        "2",
      );
      await expect(
        page.getByText("All favorites appear in downloads"),
      ).toBeVisible();
      await expect(favorites.locator(".stat-total [aria-hidden]")).toHaveText(
        "1",
      );
    });
  }
  // Exercise the real preference store with disposable local settings.
  const select = (name: string) =>
    page.getByRole("combobox", { name, exact: true });
  const check = (name: string) =>
    page.getByRole("checkbox", { name, exact: true });
  const save = async () => {
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Settings saved")).toBeVisible();
    await page.reload();
  };
  await page.goto(base + "/settings/domain");
  await select("Trusted mirror").selectOption({ index: 1 });
  const mirror = select("Trusted mirror");
  await expect(mirror).toHaveValue(
    "https://reading-room-for-an-extra-long-mirror.example",
  );
  expect(
    await mirror.evaluate((el) => el.scrollHeight - el.clientHeight),
  ).toBeLessThanOrEqual(1);
  await page.getByRole("button", { name: "Discard changes" }).click();
  await expect(mirror).toHaveValue("");
  await select("Trusted mirror").selectOption("custom");
  await expect(page.getByLabel("Trusted HTTPS address")).toBeVisible();
  await select("Trusted mirror").selectOption("");
  await expect(page.getByLabel("Trusted HTTPS address")).toHaveCount(0);
  await page.goto(base + "/settings/network");
  await select("Download retries").selectOption("0");
  await save();
  await expect(select("Download retries")).toHaveValue("0");
  await page.goto(base + "/settings/search");
  const languages = page.getByText("Default languages", { exact: true });
  const formats = page.getByText("Default formats", { exact: true });
  await languages.click();
  await check("English").check();
  await check("Chinese").check();
  await check("All languages").check();
  await expect(check("English")).not.toBeChecked();
  await check("Chinese").check();
  await formats.click();
  await check("EPUB").check();
  await check("PDF").check();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(375);
  await select("From year").selectOption("2020");
  await select("To year").selectOption("2019");
  await expect(page.getByRole("alert")).toBeVisible();
  await select("From year").selectOption("custom");
  await page.getByLabel("Custom from year").fill("1890");
  await select("Results per page").selectOption("36");
  await check("Exact match by default").check();
  await save();
  await languages.click();
  await expect(check("Chinese")).toBeChecked();
  await languages.click();
  await formats.click();
  await expect(check("EPUB")).toBeChecked();
  await expect(check("PDF")).toBeChecked();
  await expect(select("Results per page")).toHaveValue("36");
  await expect(page.getByLabel("Custom from year")).toHaveValue("1890");
  await expect(check("Exact match by default")).toBeChecked();
  await page.screenshot({
    path: test.info().outputPath("verify-settings-search.png"),
    fullPage: true,
  });
  await page.goto(base + "/settings/download");
  await select("File name").selectOption("custom");
  await page.getByLabel("Custom pattern").fill("{title} [{authors}]");
  await save();
  await expect(page.getByLabel("Custom pattern")).toHaveValue(
    "{title} [{authors}]",
  );
  await select("File name").selectOption("title-author");
  await expect(page.getByLabel("Custom pattern")).toHaveCount(0);
  await page.goto(base + "/settings/kindle");
  await select("Port").selectOption("custom");
  await page.getByLabel("Custom port").fill("2525");
  await select("Port").selectOption("465");
  await expect(page.getByLabel("Custom port")).toHaveCount(0);
  await expect(
    select("SMTP encryption").locator("option:checked"),
  ).toContainText("TLS");
  await page.goto(base + "/settings/metadata");
  await check("Open Library").check();
  await check("Google Books").check();
  const saveMetadata = async (field: string) => {
    await page
      .locator("form")
      .filter({ has: page.locator('[name="' + field + '"]') })
      .getByRole("button", { name: "Save", exact: true })
      .click();
    await expect(page.getByText("Saved", { exact: true })).toBeVisible();
    await page.reload();
  };
  await select("Result limit").selectOption("30");
  const resultForm = page
    .locator("form")
    .filter({ has: select("Result limit") });
  await resultForm.getByRole("button", { name: "Discard changes" }).click();
  await expect(select("Result limit")).toHaveValue("");
  await expect(check("Google Books")).toBeChecked();
  await saveMetadata("sources");
  await expect(check("Open Library")).toBeChecked();
  await expect(check("Google Books")).toBeChecked();
  await select("Result limit").selectOption("20");
  await saveMetadata("results");
  await expect(select("Result limit")).toHaveValue("20");
  await page.screenshot({
    path: test.info().outputPath("verify-settings-metadata.png"),
    fullPage: true,
  });
});

test.describe("server-managed Kindle settings", () => {
  test.use({
    dotenv: [
      "ZLIB_KINDLE_TO=reader@kindle.com",
      "ZLIB_KINDLE_FROM=user@example.com",
      "ZLIB_SMTP_HOST=smtp.example.com",
      "ZLIB_SMTP_PORT=465",
      "ZLIB_SMTP_PWD=fixture-smtp",
    ].join("\n"),
  });

  test("reads .env without sending the password to the browser", async ({
    page,
    signedIn: base,
  }) => {
    const response = await page.request.get(base + "/api/v1/settings");
    expect(await response.text()).not.toContain("fixture-smtp");
    await page.goto(base + "/settings/kindle");
    const panel = page.locator(".preferences section");
    await expect(panel.getByText("Ready to send")).toBeVisible();
    for (const text of [
      "reader@kindle.com",
      "user@example.com",
      "smtp.example.com",
      "465",
      "TLS",
      "Configured",
    ]) {
      await expect(panel.getByText(text, { exact: true })).toBeVisible();
    }
    await expect(panel.locator("input, select, button")).toHaveCount(0);
    await page.setViewportSize({ width: 320, height: 720 });
    await expect(panel.getByText("Ready to send")).toBeVisible();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(320);
  });
});

test.describe("incomplete Kindle environment", () => {
  test.use({
    dotenv: "ZLIB_KINDLE_TO=reader@kindle.com\nZLIB_SMTP_PWD=fixture-smtp",
    locale: "zh-CN",
    colorScheme: "dark",
    viewport: { width: 375, height: 750 },
  });

  test("identifies missing server settings even with a recipient and password", async ({
    page,
    signedIn: base,
  }) => {
    await page.goto(base + "/settings/kindle");
    await expect(page.getByText("请检查 Kindle 配置")).toBeVisible();
    for (const name of [
      "ZLIB_KINDLE_FROM",
      "ZLIB_SMTP_HOST",
      "ZLIB_SMTP_PORT",
    ]) {
      await expect(page.getByText(name, { exact: true })).toBeVisible();
    }
    await expect(page.getByText("ZLIB_SMTP_PWD")).toHaveCount(0);
  });
});
