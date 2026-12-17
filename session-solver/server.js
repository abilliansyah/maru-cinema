import express from "express";
import { chromium } from "playwright";

const app = express();
const PORT = process.env.PORT || 3000;
const SOLVE_TIMEOUT_MS = Number(process.env.SOLVE_TIMEOUT_MS || 45000);

let activeSolve = null;

async function solveSession(targetUrl) {
  const startedAt = Date.now();
  console.log(`[solver] start url=${targetUrl}`);

  const browser = await chromium.launch({
    headless: true,
    args: [
      "--no-sandbox",
      "--disable-setuid-sandbox",
      "--disable-dev-shm-usage",
      "--disable-blink-features=AutomationControlled",
    ],
  });

  try {
    const context = await browser.newContext({
      locale: "id-ID",
      timezoneId: "Asia/Jakarta",
      viewport: { width: 1366, height: 768 },
    });

    const page = await context.newPage();

    await page.addInitScript(() => {
      Object.defineProperty(navigator, "webdriver", { get: () => undefined });
    });

    const response = await page.goto(targetUrl, {
      waitUntil: "domcontentloaded",
      timeout: SOLVE_TIMEOUT_MS,
    });

    const deadline = Date.now() + SOLVE_TIMEOUT_MS;
    let cookies = [];
    let title = "";

    while (Date.now() < deadline) {
      cookies = await context.cookies(targetUrl);
      const hasClearance = cookies.some((c) => c.name === "cf_clearance");
      title = await page.title().catch(() => "");
      const isChallenge =
        title.toLowerCase().includes("just a moment") ||
        title.toLowerCase().includes("attention required");

      if (hasClearance || (!isChallenge && cookies.length > 0)) {
        break;
      }
      await page.waitForTimeout(1500);
    }

    // Tes langsung endpoint API dari dalam browser Playwright (TLS & IP yang sama)
    const apiProbe = await page
      .evaluate(async (base) => {
        try {
          const r = await fetch(`${base.replace(/\/$/, "")}/api/movies?page=1`, {
            headers: { Accept: "application/json, text/plain, */*" },
          });
          return { status: r.status, ok: r.ok };
        } catch (e) {
          return { status: 0, ok: false, error: String(e) };
        }
      }, targetUrl)
      .catch((e) => ({ status: 0, ok: false, error: String(e) }));

    const userAgent = await page.evaluate(() => navigator.userAgent);
    const cookieHeader = cookies.map((c) => `${c.name}=${c.value}`).join("; ");
    const cookieNames = cookies.map((c) => c.name);
    const hasClearance = cookieNames.includes("cf_clearance");

    console.log(
      `[solver] done in ${Date.now() - startedAt}ms | pageStatus=${response ? response.status() : 0} | title="${title}" | hasClearance=${hasClearance} | cookies=[${cookieNames.join(",")}] | apiProbeStatus=${apiProbe.status}`
    );

    return {
      ok: true,
      url: page.url(),
      status: response ? response.status() : 0,
      title,
      hasClearance,
      apiProbeStatus: apiProbe.status,
      userAgent,
      cookie: cookieHeader,
      cookieCount: cookies.length,
    };
  } finally {
    await browser.close();
  }
}

app.get("/health", (_req, res) => {
  res.json({ status: "ok" });
});

app.get("/session", async (req, res) => {
  const targetUrl = req.query.url;
  if (!targetUrl || typeof targetUrl !== "string") {
    return res.status(400).json({ ok: false, error: "Query param ?url= wajib diisi" });
  }

  try {
    if (!activeSolve) {
      activeSolve = solveSession(targetUrl).finally(() => {
        activeSolve = null;
      });
    }
    const result = await activeSolve;
    res.json(result);
  } catch (err) {
    console.error(`[solver] error url=${targetUrl}:`, err);
    res.status(500).json({
      ok: false,
      error: err instanceof Error ? err.message : String(err),
    });
  }
});

app.listen(PORT, "0.0.0.0", () => {
  console.log(`session-solver listening on http://0.0.0.0:${PORT}`);
});