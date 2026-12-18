import { fileURLToPath } from "node:url";
import { test, expect } from "@playwright/test";

const name = 'North & South "Class A" <Holdings>';
const sector = "Research & Development";
const article = { title: "Outlook <revised> & notes", url: "https://news.example/brief?a=1&b=2" };
const contact = { title: "Contact the news desk", url: "mailto:desk@example.org" };
const archive = { title: "Archive report", link: "http://news.example/archive" };
const company = {
  symbol: "NS", name, price: 18.5, quarter_trend: -2.25, quarter_closes: [20, 19, 18],
  news: [article, contact, archive], top_insiders: [{ name: 'A. "AJ" Jones', shares: 1500 }],
};
const dashboard = {
  as_of: "2026-09-18", total_companies: 2, available_sectors: [sector],
  sectors: [{ name: sector, companies: [
    company,
    { ...company, symbol: "WX", price: null, quarter_trend: null, news: [contact, { title: "Local brief", url: "/brief" }] },
  ] }],
};

test("static dashboard renders literal text, working links and the quarterly sparkline", async ({ page }) => {
  await page.route("**/api/dashboard?*", (route) => route.fulfill({ json: dashboard }));
  await page.goto("/static/dashboard.html");

  const rows = page.locator(".sector-table tbody tr");
  await expect(rows).toHaveCount(2);
  const row = rows.first();
  await expect(row.locator(".company-name")).toHaveText(name);
  await expect(row.locator(".company-name")).toHaveAttribute("title", name);
  await expect(row.locator(".price-cell")).toHaveText("$18.50");
  await expect(row.locator(".insiders")).toHaveText('A. "AJ" Jones — 1.5K');
  await expect(row.getByRole("link", { name: article.title })).toHaveAttribute("href", article.url);
  await expect(row.getByRole("link", { name: archive.title })).toHaveAttribute("href", archive.link);
  await expect(row.getByText(contact.title, { exact: true })).toBeVisible();
  await expect(row.getByRole("link")).toHaveCount(2);
  const spark = row.locator("svg.sparkline");
  await expect(spark.locator("path")).toHaveAttribute("d", /Z$/);
  await expect(spark.locator("polyline")).toHaveAttribute("points", "2.0,2.0 50.0,16.0 98.0,30.0");
  await expect(row.locator(".trend-badge.down")).toHaveText("-2.25%");
  await expect(rows.last().locator(".price-cell .muted")).toHaveText("—");
  await expect(rows.last().getByRole("link")).toHaveCount(0);

  await page.getByLabel("Sector").selectOption(sector);
  await page.getByLabel("Limit").fill("5");
  const filter = page.waitForRequest((req) => new URL(req.url()).searchParams.get("sector") === sector);
  await page.getByRole("button", { name: "Apply" }).click();
  expect(new URL((await filter).url()).searchParams.get("limit")).toBe("5");
  await expect(rows).toHaveCount(2);
  await expect(page.getByLabel("Sector")).toHaveValue(sector);
});

test("React news links leave stock navigation and both charts intact", async ({ page, context }) => {
  await page.route("**/api/dashboard", (route) => route.fulfill({ json: dashboard }));
  await context.route("https://news.example/**", (route) => route.fulfill({ body: "Article" }));
  await page.goto("/");

  const rows = page.locator("tr[data-row]");
  const link = rows.first().getByRole("link", { name: article.title });
  await expect(link).toHaveAttribute("href", article.url);
  await expect(link).toHaveAttribute("rel", /noopener/);
  await expect(rows.first().locator("svg polyline")).toHaveAttribute("stroke", "#ef4444");
  // Enter on a news link should open the article, even with a keyboard-selected row.
  await page.keyboard.press("j");
  await link.focus();
  const opened = page.waitForEvent("popup");
  await page.keyboard.press("Enter");
  const popup = await opened;
  await expect(popup).toHaveURL(article.url);
  await popup.close();
  await expect(page).not.toHaveURL(/stock=/);

  await expect(rows.last().getByText(contact.title, { exact: true })).toBeVisible();
  await expect(rows.last().getByRole("link")).toHaveCount(0);
  await rows.first().getByText(name, { exact: true }).click();
  const drawer = page.getByRole("complementary", { name: "Details for NS" });
  await expect(page).toHaveURL(/[?&]stock=NS/);
  const priceChart = drawer.locator("svg").filter({ hasText: "$20.00" });
  await expect(priceChart.locator("polyline")).toHaveAttribute("stroke", "#ef4444");
  await expect(drawer.getByRole("link", { name: article.title })).toHaveAttribute("href", article.url);
  await expect(drawer.getByRole("link", { name: archive.title })).toHaveAttribute("href", archive.link);
  await expect(drawer.getByText(contact.title, { exact: true })).toBeVisible();
  await expect(drawer.getByRole("link")).toHaveCount(2);
});

test("static scan renders literal summaries and replaces filtered results on rerun", async ({ page }) => {
  // Go redirects /static/index.html; load the real scan page at a test-only URL.
  await page.route("**/scan-fixture", (route) => route.fulfill({
    path: fileURLToPath(new URL("../../static/index.html", import.meta.url)),
    contentType: "text/html",
  }));
  const signal = {
    ticker: "North <A>", current_shares_sold: 2500, baseline_mean: 1500,
    baseline_std: 230, volume_z_score: 3.25, is_anomaly: true,
  };
  const other = { ...signal, ticker: "South", volume_z_score: 1.5, is_anomaly: false };
  let signals = [signal, other];
  await page.route("**/api/scan?*", (route) => route.fulfill({ json: {
    date_from: "Sep <estimated>", date_to: "Oct", records_count: 7, tickers_count: 2,
    anomalies_count: signals.filter(s => s.is_anomaly).length, all_signals: signals,
  } }));
  await page.goto("/scan-fixture");
  const run = page.getByRole("button", { name: "Run Scan" });
  await run.click();
  await expect(page.locator("#stats .stat-value")).toHaveText(["2", "7", "1", "Sep <estimated> → Oct"]);
  const anomalies = page.locator("#anomaliesTable");
  await expect(anomalies.locator("tbody tr")).toHaveCount(1);
  await expect(anomalies.getByRole("cell")).toHaveText(["North <A>", "2.5K", "1.5K", "230", "3.25"]);
  await expect(anomalies.locator(".z-very-high")).toHaveText("3.25");
  await expect(page.locator("#signalsTable tbody tr")).toHaveCount(2);

  signals = [other];
  await run.click();
  await expect(anomalies).toHaveText("None detected");
  await expect(page.locator("#signalsTable .ticker")).toHaveText("South");
  await expect(page.locator("#stats .success")).toHaveText("0");
});
