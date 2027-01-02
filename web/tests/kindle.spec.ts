import { test, expect } from "./fixture";

test.use({
  launchOptions: { channel: process.env.ZLIB_BROWSER || undefined },
  locale: "en-US",
  reducedMotion: "reduce",
});

test("Kindle devices validate, save and retain their IDs across edits", async ({
  page,
  signedIn: base,
}) => {
  const add = page.getByRole("button", { name: "Add device" });
  const save = page.getByRole("button", { name: "Save", exact: true });
  const name = page.getByLabel("Device name");
  const email = page.getByLabel("Kindle email");
  const defaults = page.getByLabel("Default device", { exact: true });
  const read = async () =>
    (await (await page.request.get(base + "/api/v1/settings")).json()).options
      .Kindle;
  const commit = async () => {
    await save.click();
    await expect(page.getByText("Settings saved")).toBeVisible();
    await page.reload();
  };

  await page.goto(base + "/settings/kindle");
  await add.click();
  await expect(defaults).toBeChecked();
  for (const blank of ["", "   "]) {
    await name.fill(blank);
    await expect(save).toBeDisabled();
    await expect(page.getByRole("alert")).toContainText(
      "1–64 printable characters",
    );
  }
  await name.fill("Desk");
  await email.fill("reader@kindle.com");
  await add.click();
  await expect(defaults.last()).not.toBeChecked();
  await name.last().fill(" desk ");
  await email.last().fill("READER@kindle.com");
  await expect(page.getByRole("alert")).toContainText("different name");
  await expect(save).toBeDisabled();
  await name.last().fill(" Travel ");
  await expect(page.getByRole("alert")).toContainText("different email");
  await email.last().fill("test@example.com");
  await defaults.first().uncheck();
  await expect(page.getByRole("alert")).toContainText("at least one default");
  await expect(save).toBeDisabled();
  await defaults.last().check();
  await page.getByLabel("Sender").fill("user@example.com");
  await page.getByLabel("SMTP host").fill("smtp.example.com");
  await page.getByRole("combobox", { name: "Port" }).selectOption("465");
  await page.getByLabel("SMTP password").fill("fixture-smtp");
  await commit();
  const { to, devices } = await read();
  expect(to).toBe("");
  expect(devices).toEqual([
    {
      id: expect.stringMatching(/^[a-zA-Z0-9_-]{1,64}$/),
      name: "Desk",
      email: "reader@kindle.com",
      default: false,
    },
    {
      id: expect.stringMatching(/^[a-zA-Z0-9_-]{1,64}$/),
      name: "Travel",
      email: "test@example.com",
      default: true,
    },
  ]);
  expect(devices[0].id).not.toBe(devices[1].id);
  await page.setViewportSize({ width: 320, height: 720 });
  await expect(name.last()).toHaveValue("Travel");
  await page.screenshot({
    path: test.info().outputPath("kindle-settings.png"),
    fullPage: true,
  });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(320);
  await name.last().fill("Pocket");
  await email.last().fill("user@example.org");
  await page.getByRole("button", { name: "Remove" }).first().click();
  await expect(page.getByRole("button", { name: "Remove" })).toHaveCount(0);
  await commit();
  expect((await read()).devices).toEqual([
    { ...devices[1], name: "Pocket", email: "user@example.org" },
  ]);
  await add.click();
  await page.getByRole("button", { name: "Discard changes" }).click();
  await expect(name).toHaveCount(1);
  await expect(name).toHaveValue("Pocket");
});

test("the server's Kindle limit controls validation, the count and Add device", async ({
  page,
  signedIn: base,
}) => {
  await page.route("**/api/v1/settings", async (route) => {
    const data = await (await route.fetch()).json();
    data.maxKindleDevices = 2;
    data.options.Kindle.devices = ["Desk", "Pocket", "Travel"].map(
      (name, i) => ({
        id: name,
        name,
        email: `user${i}@example.com`,
        default: i === 0,
      }),
    );
    await route.fulfill({ json: data });
  });
  await page.goto(base + "/settings/kindle");
  const add = page.getByRole("button", { name: "Add device" });
  const remove = page.getByRole("button", { name: "Remove" }).last();
  await expect(page.getByRole("alert")).toContainText("2 Kindle devices");
  await expect(
    page.getByRole("button", { name: "Save", exact: true }),
  ).toBeDisabled();
  await remove.click();
  await expect(page.getByText("2 / 2", { exact: true })).toBeVisible();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(add).toBeDisabled();
  await remove.click();
  await expect(add).toBeEnabled();
});

test.describe("Kindle devices in the server environment", () => {
  test.use({
    locale: "zh-CN",
    dotenv: [
      'ZLIB_KINDLE_DEVICES=[{"name":"Desk","email":"reader@kindle.com","default":true},{"name":"Travel","email":"test@example.com"}]',
      "ZLIB_KINDLE_FROM=user@example.com",
      "ZLIB_SMTP_HOST=smtp.example.com",
      "ZLIB_SMTP_PORT=465",
      "ZLIB_SMTP_PWD=fixture-smtp",
    ].join("\n"),
  });
  test("shows names, addresses and defaults in a read-only list", async ({
    page,
    signedIn: base,
  }) => {
    await page.goto(base + "/settings/kindle");
    const panel = page.locator(".preferences section");
    for (const text of [
      "已配置 Kindle 推送",
      "Desk（默认）",
      "reader@kindle.com",
      "Travel",
      "test@example.com",
    ]) {
      await expect(panel.getByText(text, { exact: true })).toBeVisible();
    }
    await expect(panel.locator("input, select, button")).toHaveCount(0);
  });
});

test("adding to a legacy address preserves it as the default device", async ({
  page,
  signedIn: base,
}) => {
  await page.addInitScript(() => {
    Object.defineProperty(crypto, "randomUUID", { value: undefined });
  });
  let legacy = true;
  await page.route("**/api/v1/settings", async (route) => {
    if (route.request().method() === "PUT") legacy = false;
    const response = await route.fetch();
    if (!legacy) return route.fulfill({ response });
    const data = await response.json();
    data.options.Kindle = {
      to: "reader@kindle.com",
      from: "user@example.com",
      smtp_host: "smtp.example.com",
      smtp_port: 465,
    };
    await route.fulfill({ json: data });
  });
  await page.goto(base + "/settings/kindle");
  await expect(page.getByLabel("Kindle email")).toHaveValue(
    "reader@kindle.com",
  );
  await page.getByRole("button", { name: "Add device" }).click();
  await page.getByLabel("Device name").last().fill("Desk");
  await page.getByLabel("Kindle email").last().fill("test@example.com");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Settings saved")).toBeVisible();
  const settings = await (
    await page.request.get(base + "/api/v1/settings")
  ).json();
  expect(settings.options.Kindle).toMatchObject({
    to: "",
    devices: [
      {
        id: "legacy",
        name: "Kindle",
        email: "reader@kindle.com",
        default: true,
      },
      {
        id: expect.stringMatching(/^[a-zA-Z0-9_-]{1,64}$/),
        name: "Desk",
        email: "test@example.com",
        default: false,
      },
    ],
  });
});
