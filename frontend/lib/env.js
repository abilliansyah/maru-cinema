/**
 * Client and Server Environment Configuration Validator
 */

export function validateEnv() {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL;
  const tmdbKeys = process.env.TMDB_API_KEYS || process.env.TMDB_API_KEY;

  const warnings = [];

  if (!apiUrl && typeof window === 'undefined') {
    warnings.push('NEXT_PUBLIC_API_URL is not set. Defaulting to http://localhost:8080');
  }

  if (!tmdbKeys && typeof window === 'undefined') {
    warnings.push('TMDB_API_KEYS is not set. TMDB metadata and fallback posters will be disabled.');
  }

  if (warnings.length > 0 && process.env.NODE_ENV !== 'production') {
    warnings.forEach((w) => console.warn(`[MARU Env Warning] ${w}`));
  }

  return {
    apiUrl: apiUrl || 'http://localhost:8080',
    hasTMDB: !!tmdbKeys,
  };
}

export const env = validateEnv();
