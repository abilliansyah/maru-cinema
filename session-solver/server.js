import express from "express";
import { chromium } from "playwright";

const app = express();
const PORT = process.env.PORT || 3000;
const SOLVE_TIMEOUT_MS = Number(process.env.SOLVE_TIMEOUT_MS || 45000);
const RAW_PROXY_URL = (process.env.IDLIX_PROXY_URL || process.env.PROXY_URL || "").trim();
const BASE_COOKIE_HEADER = (process.env.IDLIX_BASE_COOKIE || "").trim();
const DEFAULT_UA =
  process.env.IDLIX_USER_AGENT ||
  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";

let activeSolve = null;

function buildPlaywrightProxy(rawUrl) {
  if (!rawUrl) return undefined;
  const u = new URL(rawUrl);
  const cfg = { server: `${u.protocol}//${u.host}` };
  if (u.username) cfg.username = decodeURIComponent(u.username);
  if (u.password) cfg.password = decodeURIComponent(u.password);
  return cfg;
}

function parseCookieHeader(header, targetUrl) {
  if (!header) return [];
  const u = new URL(targetUrl);
  return header
    .split(";")
    .map((part) => part.trim())
    .filter(Boolean)
    .map((part) => {
      const idx = part.indexOf("=");
      if (idx <= 0) return null;
      return {
        name: part.slice(0, idx).trim(),
        value: part.slice(idx + 1).trim(),
        domain: u.hostname,
        path: "/",
      };
    })
    .filter(Boolean);
}

function mergeCookieHeaders(baseHeader, freshCookies) {
  const map = new Map();
  for (const c of parseCookieHeader(baseHeader, "https://z4.idlixku.com")) {
    map.set(c.name, c.value);
  }
  for (const c of freshCookies) {
    if (c?.name) map.set(c.name, c.value);
  }
  return Array.from(map.entries())
    .map(([k, v]) => `${k}=${v}`)
    .join("; ");
}

async function solveSession(targetUrl) {
  const startedAt = Date.now();
  const proxy = buildPlaywrightProxy(RAW_PROXY_URL);
  console.log(`[solver] start url=${targetUrl} proxy=${proxy ? proxy.server : "direct"}`);

  const browser = await chromium.launch({
    headless: true,
    proxy,
    args: [
      "--no-sandbox",
      "--disable-setuid-sandbox",
      "--disable-dev-shm-usage",
      "--disable-blink-features=AutomationControlled",
    ],
  });

  try {
    const context = await browser.newContext({
      userAgent: DEFAULT_UA,
      locale: "id-ID",
      timezoneId: "Asia/Jakarta",
      viewport: { width: 1366, height: 768 },
      extraHTTPHeaders: {
        "Accept-Language": "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7",
      },
    });

    const seedCookies = parseCookieHeader(BASE_COOKIE_HEADER, targetUrl);
    if (seedCookies.length > 0) {
      await context.addCookies(seedCookies);
    }

    const page = await context.newPage();
    await page.addInitScript(() => {
      Object.defineProperty(navigator, "webdriver", { get: () => undefined });
    });

    const response = await page.goto(targetUrl, {
      waitUntil: "domcontentloaded",
      timeout: SOLVE_TIMEOUT_MS,
    });

    const deadline = Date.now() + Math.min(SOLVE_TIMEOUT_MS, 20000);
    let cookies = [];
    let title = "";
    let isBlocked = false;

    while (Date.now() < deadline) {
      cookies = await context.cookies(targetUrl);
      title = await page.title().catch(() => "");
      const lowerTitle = title.toLowerCase();

      if (lowerTitle.includes("attention required")) {
        isBlocked = true;
        break;
      }

      const isChallenge = lowerTitle.includes("just a moment");
      const hasClearance = cookies.some((c) => c.name === "cf_clearance");
      if (!isChallenge && (hasClearance || cookies.length > 0)) {
        break;
      }
      await page.waitForTimeout(1500);
    }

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

    const cookieHeader = mergeCookieHeaders(BASE_COOKIE_HEADER, cookies);
    const cookieNames = cookies.map((c) => c.name);
    const hasClearance = cookieNames.includes("cf_clearance");

    console.log(
      `[solver] done in ${Date.now() - startedAt}ms | pageStatus=${response ? response.status() : 0} | title="${title}" | hasClearance=${hasClearance} | cookies=[${cookieNames.join(",")}] | apiProbeStatus=${apiProbe.status}`
    );

    if (isBlocked || apiProbe.status === 403) {
      return {
        ok: false,
        error: `Cloudflare blocked request (title="${title}", apiProbeStatus=${apiProbe.status})`,
        url: page.url(),
        status: response ? response.status() : 0,
        title,
        hasClearance,
        apiProbeStatus: apiProbe.status,
      };
    }

    return {
      ok: true,
      url: page.url(),
      status: response ? response.status() : 0,
      title,
      hasClearance,
      apiProbeStatus: apiProbe.status,
      userAgent: DEFAULT_UA,
      cookie: cookieHeader,
      cookieCount: cookies.length,
    };
  } finally {
    await browser.close();
  }
}

app.get("/health", (_req, res) => {
  res.json({ status: "ok", proxyConfigured: Boolean(RAW_PROXY_URL) });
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
    if (!result.ok) {
      return res.status(502).json(result);
    }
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
  console.log(`session-solver listening on http://0.0.0.0:${PORT} (proxy=${RAW_PROXY_URL ? "configured" : "direct"})`);
});