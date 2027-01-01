import { expect, test, type Page } from "@playwright/test";

// The browser demo as a visitor meets it: nothing paired, nothing logged in,
// everything inside the page.

const BANNER = "Demo: invented data. Nothing is saved, and reloading starts again.";
const UNAVAILABLE = "This isn't available in the browser demo. It needs Kishtin installed on a computer.";

async function open(page: Page, hash = ""): Promise<void> {
  await page.goto("./" + hash);
  await expect(page.getByText(BANNER)).toBeVisible({ timeout: 90_000 });
}

const card = (page: Page, table: string) => page.locator("article.card", { hasText: table });

async function logWalkIn(page: Page, temp: string, action: string): Promise<void> {
  await page.getByRole("button", { name: "Log check" }).first().click();
  await page.getByPlaceholder("0.0").fill(temp);
  const save = page.getByRole("button", { name: "Save record" });
  await expect(save).toBeDisabled();
  await page.getByLabel(/Corrective action/).fill(action);
  await save.click();
  await expect(save).toHaveCount(0);
}

test("opens on the Pass, logged in, with the banner and live updates", async ({ page }) => {
  await open(page);
  await expect(card(page, "Table 4")).toBeVisible();
  await expect(page.getByText("Synced")).toBeVisible();
  await expect(page).toHaveURL(/\/Kishtin\/demo\/#\/pass$/);
});

test("firing a course changes the pass without a reload", async ({ page }) => {
  await open(page);
  const nine = card(page, "Table 9");
  await nine.getByRole("button", { name: "Fire starters" }).click();
  await expect(nine.getByRole("button", { name: "Fire starters" })).toHaveCount(0);
});

test("a failed fridge check is recorded, and a reload starts again on the same page", async ({ page }) => {
  await open(page);
  await logWalkIn(page, "8", "Moved food to the prep fridge for the demo test");
  await page.getByRole("link", { name: "All records" }).or(page.getByRole("link", { name: "Records" })).first().click();
  await expect(page).toHaveURL(/#\/records/);
  await expect(page.getByText("Moved food to the prep fridge for the demo test").first()).toBeVisible();

  await page.reload();
  await expect(page.getByText(BANNER)).toBeVisible({ timeout: 90_000 });
  await expect(page).toHaveURL(/#\/records/);
  await expect(page.getByRole("heading", { name: "Records" }).first()).toBeVisible();
  await expect(page.getByText("Moved food to a working unit").first()).toBeVisible();
  await expect(page.getByText("for the demo test")).toHaveCount(0);
});

test("every sidebar page opens", async ({ page }) => {
  await open(page);
  const pages = [
    "pass", "stations", "orders", "voice", "reports", "today", "records", "catch-up", "paper", "books", "inspection",
    "exports", "verify", "setup/menu", "setup/allergens", "setup/scheduler", "setup/lists", "setup/limits",
    "setup/records", "setup/connections", "setup/connections/square", "setup/connections/sumup", "setup/staff",
    "setup/permissions", "setup/keys", "setup/backups", "setup/settings", "guides",
  ];
  for (const p of pages) {
    await page.evaluate((h) => (location.hash = h), `#/${p}`);
    await expect(page.locator("main h1, main h2").first(), p).toBeVisible();
    await page.waitForLoadState("networkidle");
    await expect(page.getByText("Something went wrong"), p).toHaveCount(0);
    await expect(page.getByText(/The server said 5\d\d/), p).toHaveCount(0);
  }
});

test("something the browser cannot do says so, and the demo carries on", async ({ page }) => {
  await open(page, "#/setup/backups");
  await expect(page.getByText(UNAVAILABLE).first()).toBeVisible();
  await page.getByRole("link", { name: "Pass", exact: true }).first().click();
  await expect(card(page, "Table 4")).toBeVisible();
});

test("after switching staff the login says how to get back in", async ({ page }) => {
  await open(page);
  await page.getByRole("button", { name: "Switch staff" }).click();
  await expect(page.getByText("Log back in as Máire Manager: PIN 9999, password kitchen-demo.")).toBeVisible();
  await page.getByText("Máire Manager", { exact: true }).click();
  for (const digit of "9999") await page.getByRole("button", { name: digit, exact: true }).click();
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(card(page, "Table 4")).toBeVisible();
});

test("a failed download says so and offers to try again", async ({ page }) => {
  await page.route("**/kishtin.wasm.bin*", (route) => route.abort());
  await page.goto("./");
  await expect(page.getByText("The demo could not start. It needs an up-to-date browser and a working connection.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Try again" })).toBeVisible();
});

test("asks nothing of any other site", async ({ page, baseURL }) => {
  const origin = new URL(baseURL!).origin;
  const elsewhere: string[] = [];
  page.context().on("request", (r) => {
    const u = new URL(r.url());
    if (u.protocol.startsWith("http") && u.origin !== origin) elsewhere.push(r.url());
  });
  await open(page);
  await logWalkIn(page, "9", "Moved food to a working unit");
  await page.getByRole("link", { name: "Pass", exact: true }).first().click();
  await expect(card(page, "Table 4")).toBeVisible();
  expect(elsewhere).toEqual([]);
});

test("on a phone the banner leaves Log check in reach", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await open(page);
  const log = page.getByRole("button", { name: "Log check" });
  await expect(log).toBeInViewport();
  await expect(page.getByText(BANNER)).toBeInViewport();
  await log.click();
  await expect(page.getByPlaceholder("0.0")).toBeVisible();
  // Nothing of the banner sits over the screen's own header.
  const banner = (await page.locator(".demo-banner").boundingBox())!;
  const header = (await page.locator("header.top").boundingBox())!;
  expect(header.y).toBeGreaterThanOrEqual(banner.y + banner.height - 1);
});

test("if Kishtin stops while the page is open, the demo says so", async ({ page }) => {
  await open(page);
  await page.workers()[0]!.evaluate(() => (self as unknown as Worker).postMessage({ type: "failed", message: "stopped" }));
  await expect(page.getByText("The demo could not start. It needs an up-to-date browser and a working connection.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Try again" })).toBeInViewport();
});
