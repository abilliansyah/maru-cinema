/**
 * Formats a browser User-Agent string into a concise Indonesian device label
 * such as "Chrome di Windows", "Safari di iPhone", or "Firefox di Linux".
 */
export function deviceLabel(userAgent) {
  if (!userAgent || typeof userAgent !== 'string' || !userAgent.trim()) {
    return 'Perangkat tidak dikenal';
  }

  const ua = userAgent;

  let browser = '';
  if (/Edg(?:A|iOS)?\/|Edge\//i.test(ua)) {
    browser = 'Edge';
  } else if (/OPR\/|Opera/i.test(ua)) {
    browser = 'Opera';
  } else if (/Firefox\/|FxiOS\//i.test(ua)) {
    browser = 'Firefox';
  } else if (/Chrome\/|CriOS\//i.test(ua)) {
    browser = 'Chrome';
  } else if (/Safari\//i.test(ua)) {
    browser = 'Safari';
  }

  let os = '';
  if (/iPhone/i.test(ua)) {
    os = 'iPhone';
  } else if (/iPad/i.test(ua)) {
    os = 'iPad';
  } else if (/Android/i.test(ua)) {
    os = 'Android';
  } else if (/Windows/i.test(ua)) {
    os = 'Windows';
  } else if (/Macintosh|Mac OS X/i.test(ua)) {
    os = 'macOS';
  } else if (/Linux|X11/i.test(ua)) {
    os = 'Linux';
  }

  if (browser && os) {
    return `${browser} di ${os}`;
  }
  if (browser) {
    return browser;
  }
  if (os) {
    return os;
  }

  return 'Perangkat tidak dikenal';
}
