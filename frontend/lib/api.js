/**
 * API Client for Film Streaming
 * Handles all communication with the Go backend API.
 */

const API_BASE_URL = '/api';

// One-time migration cleanup: remove any leftover JWT token from legacy localStorage auth.
if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
  try {
    localStorage.removeItem('auth_token');
  } catch {
    // Ignore storage access errors in restricted browser contexts.
  }
}

class APIError extends Error {
  constructor(message, status, data) {
    super(message);
    this.name = 'APIError';
    this.status = status;
    this.data = data;
    this.code = data && typeof data === 'object' ? data.code || null : null;
  }
}

/**
 * Generic fetch wrapper with error handling.
 */
async function fetchAPI(endpoint, options = {}) {
  const { includeHeaders = false, ...fetchOptions } = options;
  const url = `${API_BASE_URL}${endpoint}`;

  const config = {
    credentials: 'include',
    ...fetchOptions,
    headers: {
      'Content-Type': 'application/json',
      ...fetchOptions.headers,
    },
  };

  try {
    const response = await fetch(url, config);

    const isAuthCredentialEndpoint =
      endpoint === '/auth/login' || endpoint === '/auth/register';
    if (typeof window !== 'undefined' && response.status === 401 && !isAuthCredentialEndpoint) {
      window.dispatchEvent(new Event('auth:unauthorized'));
    }

    if (response.status === 204) {
      return null;
    }

    // Handle non-JSON responses
    const contentType = response.headers.get('content-type');
    if (!contentType || !contentType.includes('application/json')) {
      throw new APIError(
        'Invalid response format',
        response.status,
        await response.text()
      );
    }

    const data = await response.json();

    if (!response.ok) {
      throw new APIError(
        data.error || 'Request failed',
        response.status,
        data
      );
    }

    if (includeHeaders) {
      return { data, headers: response.headers };
    }

    return data;
  } catch (error) {
    if (error instanceof APIError) {
      throw error;
    }
    throw new APIError(
      error.message || 'Network error',
      0,
      null
    );
  }
}

/**
 * Auth API
 */
export const auth = {
  async register(email, password, displayName, remember = true) {
    return fetchAPI('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password, display_name: displayName, remember }),
    });
  },

  async login(email, password, remember = true) {
    return fetchAPI('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password, remember }),
    });
  },

  async logout() {
    try {
      await fetchAPI('/auth/logout', { method: 'POST' });
    } catch (_) {}
  },

  async me() {
    return fetchAPI('/auth/me');
  },

  async verifyEmail(token) {
    return fetchAPI('/auth/verify-email', {
      method: 'POST',
      body: JSON.stringify({ token }),
    });
  },

  async resendVerification() {
    return fetchAPI('/auth/verify-email/resend', {
      method: 'POST',
    });
  },

  async forgotPassword(email) {
    return fetchAPI('/auth/forgot-password', {
      method: 'POST',
      body: JSON.stringify({ email }),
    });
  },

  async resetPassword(token, newPassword) {
    return fetchAPI('/auth/reset-password', {
      method: 'POST',
      body: JSON.stringify({ token, new_password: newPassword }),
    });
  },
};

/**
 * Account & Security API
 */
export const account = {
  async changePassword(currentPassword, newPassword) {
    return fetchAPI('/account/password', {
      method: 'PUT',
      body: JSON.stringify({
        current_password: currentPassword,
        new_password: newPassword,
      }),
    });
  },

  async requestEmailChange(password, newEmail) {
    return fetchAPI('/account/email', {
      method: 'POST',
      body: JSON.stringify({
        password,
        new_email: newEmail,
      }),
    });
  },

  async confirmEmailChange(token) {
    return fetchAPI('/account/email/confirm', {
      method: 'POST',
      body: JSON.stringify({ token }),
    });
  },

  async sessions() {
    return fetchAPI('/account/sessions');
  },

  async revokeSession(id) {
    return fetchAPI(`/account/sessions/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  },

  async revokeOtherSessions() {
    return fetchAPI('/account/sessions', {
      method: 'DELETE',
    });
  },

  async deleteAccount(password, confirmUsername) {
    return fetchAPI('/account', {
      method: 'DELETE',
      body: JSON.stringify({
        password,
        confirm_username: confirmUsername,
      }),
    });
  },
};

/**
 * Catalog API
 */
export const catalog = {
  async list(params = {}) {
    const queryString = new URLSearchParams({
      limit: params.limit || 20,
      offset: params.offset || 0,
      ...(params.genre && { genre: params.genre }),
      ...(params.sort && { sort: params.sort }),
      ...(params.skip_total !== false && { skip_total: '1' }),
    }).toString();
    
    return fetchAPI(`/films?${queryString}`);
  },

  async genres(type = 'film') {
    const qs = buildQuery({ type: type || 'film' });
    return fetchAPI(`/genres${qs}`);
  },

  async listWithPagination(params = {}) {
    const limit = params.limit || 24;
    const page = Math.max(1, params.page || 1);
    const offset = (page - 1) * limit;
    const queryString = new URLSearchParams({
      limit,
      offset,
      ...(params.genre && { genre: params.genre }),
      ...(params.year && { year: params.year }),
      ...(params.year_from && { year_from: params.year_from }),
      ...(params.year_to && { year_to: params.year_to }),
      ...(params.sort && { sort: params.sort }),
    }).toString();

    const { data, headers } = await fetchAPI(`/films?${queryString}`, { includeHeaders: true });
    const totalCount = parseInt(headers.get('X-Total-Count') || '0', 10);
    const total = totalCount || (data ? data.length : 0);
    const totalPages = Math.max(1, Math.ceil(total / limit));

    return {
      films: data || [],
      total,
      page,
      limit,
      totalPages,
    };
  },

  async getBySlug(slug) {
    return fetchAPI(`/films/${slug}`);
  },

  async related(slug, limit = 12) {
    return fetchAPI(`/films/${encodeURIComponent(slug)}/related?limit=${encodeURIComponent(limit)}`);
  },

  async search(query) {
    const queryString = new URLSearchParams({ q: query }).toString();
    return fetchAPI(`/search?${queryString}`);
  },
};

/**
 * Playback API
 */
export const playback = {
  async getStreamURL(slug) {
    return fetchAPI(`/films/${slug}/playback`);
  },
};

/**
 * Series API
 */
export const series = {
  async list(filter = {}) {
    const params = new URLSearchParams();
    if (filter.genre) params.append('genre', filter.genre);
    if (filter.q) params.append('q', filter.q);
    if (filter.limit) params.append('limit', filter.limit);
    if (filter.offset) params.append('offset', filter.offset);

    const queryString = params.toString();
    const endpoint = queryString ? `/series?${queryString}` : '/series';
    return fetchAPI(endpoint);
  },

  async listWithPagination({ limit = 24, page = 1, genre, year, year_from, year_to, sort, q } = {}) {
    const safePage = Math.max(1, page || 1);
    const offset = (safePage - 1) * limit;
    const params = new URLSearchParams({ limit, offset, page: safePage });
    if (genre) params.append('genre', genre);
    if (year) params.append('year', year);
    if (year_from) params.append('year_from', year_from);
    if (year_to) params.append('year_to', year_to);
    if (sort) params.append('sort', sort);
    if (q) params.append('q', q);

    const { data, headers } = await fetchAPI(`/series?${params.toString()}`, { includeHeaders: true });
    const totalHeader = headers.get('X-Total-Count');
    const total = totalHeader ? parseInt(totalHeader, 10) : 0;
    const totalPages = total > 0 ? Math.ceil(total / limit) : 1;

    return {
      series: data || [],
      total,
      page: safePage,
      limit,
      totalPages,
    };
  },

  async getBySlug(slug) {
    return fetchAPI(`/series/${slug}`);
  },

  async related(slug, limit = 12) {
    return fetchAPI(`/series/${encodeURIComponent(slug)}/related?limit=${encodeURIComponent(limit)}`);
  },

  async getSeasonEpisodes(slug, season) {
    return fetchAPI(`/series/${slug}/seasons/${season}`);
  },

  async getEpisodeStream(slug, season, episode) {
    return fetchAPI(`/series/${slug}/seasons/${season}/episodes/${episode}/playback`);
  },
};

/**
 * Watchlist API
 */
export const watchlist = {
  async list() {
    return fetchAPI('/watchlist');
  },

  async add(filmSlug) {
    return fetchAPI(`/watchlist/${filmSlug}`, {
      method: 'POST',
    });
  },

  async remove(filmSlug) {
    return fetchAPI(`/watchlist/${filmSlug}`, {
      method: 'DELETE',
    });
  },

  async listSeries() {
    return fetchAPI('/watchlist/series');
  },

  async addSeries(seriesSlug) {
    return fetchAPI(`/watchlist/series/${seriesSlug}`, {
      method: 'POST',
    });
  },

  async removeSeries(seriesSlug) {
    return fetchAPI(`/watchlist/series/${seriesSlug}`, {
      method: 'DELETE',
    });
  },
};

/**
 * Admin API
 */
export const admin = {
  async getMirrors(adminKey) {
    return fetchAPI('/admin/idlix-mirrors', {
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async discoverMirrors(adminKey) {
    return fetchAPI('/admin/idlix-mirrors/discover', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async setMirror(adminKey, mirror) {
    return fetchAPI('/admin/idlix-mirrors/set', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
      body: JSON.stringify({ mirror }),
    });
  },

  async addMirror(adminKey, mirror, activate = true) {
    return fetchAPI('/admin/idlix-mirrors/add', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
      body: JSON.stringify({ mirror, activate }),
    });
  },

  async deleteMirror(adminKey, mirror) {
    return fetchAPI('/admin/idlix-mirrors', {
      method: 'DELETE',
      headers: { 'X-Admin-Key': adminKey },
      body: JSON.stringify({ mirror }),
    });
  },

  async getCookiesStatus(adminKey) {
    return fetchAPI('/admin/idlix-cookies', {
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async setCookies(adminKey, cookies) {
    return fetchAPI('/admin/idlix-cookies', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
      body: JSON.stringify({ cookies }),
    });
  },

  async clearCookies(adminKey) {
    return fetchAPI('/admin/idlix-cookies', {
      method: 'DELETE',
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async testCookies(adminKey) {
    return fetchAPI('/admin/idlix-cookies/test', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async getSyncStatus(adminKey) {
    return fetchAPI('/admin/sync/status', {
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async runSync(adminKey, payload = {}) {
    return fetchAPI('/admin/sync/run', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
      body: JSON.stringify(payload),
    });
  },

  async searchIDLIX(adminKey, query) {
    return fetchAPI(`/admin/idlix/search?q=${encodeURIComponent(query)}`, {
      headers: { 'X-Admin-Key': adminKey },
    });
  },

  async importIDLIX(adminKey, payload) {
    return fetchAPI('/admin/idlix/import', {
      method: 'POST',
      headers: { 'X-Admin-Key': adminKey },
      body: JSON.stringify(payload),
    });
  },
};

/**
 * Normalizes and interleaves film and series search results so TV series are
 * not crowded out in top-N previews while preserving prefix-match priority.
 */
export function mergeSearchResults(filmRes, seriesRes, query = '') {
  const filmItems = (Array.isArray(filmRes) ? filmRes : []).map((f) => ({
    ...f,
    type: 'film',
  }));
  const rawSeries = Array.isArray(seriesRes) ? seriesRes : seriesRes?.series || [];
  const seriesItems = rawSeries.map((s) => ({
    ...s,
    type: 'series',
    poster_url: s.poster_path || s.poster_url,
    release_year: s.first_air_year || s.release_year,
  }));

  const normalizedQuery = String(query || '').trim().toLowerCase();
  if (normalizedQuery) {
    const byPrefix = (a, b) => {
      const aMatch = (a.title || '').toLowerCase().startsWith(normalizedQuery) ? 1 : 0;
      const bMatch = (b.title || '').toLowerCase().startsWith(normalizedQuery) ? 1 : 0;
      return bMatch - aMatch;
    };
    filmItems.sort(byPrefix);
    seriesItems.sort(byPrefix);
  }

  const filmPrefixMatch =
    normalizedQuery &&
    filmItems.length > 0 &&
    (filmItems[0].title || '').toLowerCase().startsWith(normalizedQuery);
  const seriesPrefixMatch =
    normalizedQuery &&
    seriesItems.length > 0 &&
    (seriesItems[0].title || '').toLowerCase().startsWith(normalizedQuery);

  const first = !filmPrefixMatch && seriesPrefixMatch ? seriesItems : filmItems;
  const second = first === seriesItems ? filmItems : seriesItems;

  const merged = [];
  const maxLen = Math.max(first.length, second.length);
  for (let i = 0; i < maxLen; i++) {
    if (i < first.length) merged.push(first[i]);
    if (i < second.length) merged.push(second[i]);
  }
  return merged;
}

export const history = {
  async list(limit = 12) {
    return fetchAPI(`/history?limit=${encodeURIComponent(limit)}`);
  },

  async record({
    media_type,
    media_slug,
    title,
    poster_url,
    progress_seconds,
    duration_seconds,
    season_number = 0,
    episode_number = 0,
  }) {
    return fetchAPI('/history', {
      method: 'POST',
      body: JSON.stringify({
        media_type,
        media_slug,
        title,
        poster_url,
        progress_seconds,
        duration_seconds,
        season_number,
        episode_number,
      }),
    });
  },

  async remove(mediaType, slug) {
    return fetchAPI(`/history/${encodeURIComponent(mediaType)}/${encodeURIComponent(slug)}`, {
      method: 'DELETE',
    });
  },

  async getSeriesProgress(slug) {
    return fetchAPI(`/history/series/${encodeURIComponent(slug)}`);
  },
};

function buildQuery(params = {}) {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') {
      search.set(key, String(value));
    }
  }
  const qs = search.toString();
  return qs ? `?${qs}` : '';
}

/**
 * Profile API
 */
export const profile = {
  async get(username) {
    return fetchAPI(`/users/${encodeURIComponent(username)}`);
  },

  async updateMe(data) {
    return fetchAPI('/profile/me', {
      method: 'PATCH',
      body: JSON.stringify(data),
    });
  },

  async getLogs(username, params = {}) {
    const qs = buildQuery({
      filter: params.filter,
      media_type: params.media_type,
      sort: params.sort,
      limit: params.limit,
      offset: params.offset,
    });
    return fetchAPI(`/users/${encodeURIComponent(username)}/logs${qs}`);
  },

  async getLists(username, params = {}) {
    const qs = buildQuery({
      limit: params.limit,
      offset: params.offset,
    });
    return fetchAPI(`/users/${encodeURIComponent(username)}/lists${qs}`);
  },

  async updateFavorites(items) {
    return fetchAPI('/profile/me/favorites', {
      method: 'PUT',
      body: JSON.stringify({ items }),
    });
  },

  async getDiary(username, { year } = {}) {
    const qs = buildQuery({ year });
    return fetchAPI(`/users/${encodeURIComponent(username)}/diary${qs}`);
  },

  async getStats(username, { year } = {}) {
    const qs = buildQuery({ year });
    return fetchAPI(`/users/${encodeURIComponent(username)}/stats${qs}`);
  },
};

/**
 * Media Logs & Reviews API
 */
export const logs = {
  async getCommunity(type, slug) {
    return fetchAPI(`/media/${encodeURIComponent(type)}/${encodeURIComponent(slug)}/community`);
  },

  async getReviews(type, slug, params = {}) {
    const qs = buildQuery({
      sort: params.sort,
      limit: params.limit,
      offset: params.offset,
    });
    return fetchAPI(`/media/${encodeURIComponent(type)}/${encodeURIComponent(slug)}/reviews${qs}`);
  },

  async upsert(type, slug, data) {
    return fetchAPI(`/logs/${encodeURIComponent(type)}/${encodeURIComponent(slug)}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  },

  async remove(type, slug) {
    return fetchAPI(`/logs/${encodeURIComponent(type)}/${encodeURIComponent(slug)}`, {
      method: 'DELETE',
    });
  },

  async likeReview(logId) {
    return fetchAPI(`/reviews/${encodeURIComponent(logId)}/like`, {
      method: 'POST',
    });
  },

  async unlikeReview(logId) {
    return fetchAPI(`/reviews/${encodeURIComponent(logId)}/like`, {
      method: 'DELETE',
    });
  },
};

/**
 * Custom Lists API
 */
export const lists = {
  async browse(params = {}) {
    const qs = buildQuery({
      sort: params.sort,
      q: params.q,
      limit: params.limit,
      offset: params.offset,
    });
    return fetchAPI(`/lists${qs}`);
  },

  async mine() {
    return fetchAPI('/lists/me');
  },

  async create(data) {
    return fetchAPI('/lists', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  async get(id) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}`);
  },

  async update(id, data) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    });
  },

  async remove(id) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  },

  async addItem(id, data) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}/items`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  async removeItem(id, type, slug) {
    return fetchAPI(
      `/lists/${encodeURIComponent(id)}/items/${encodeURIComponent(type)}/${encodeURIComponent(slug)}`,
      { method: 'DELETE' }
    );
  },

  async reorder(id, items) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}/reorder`, {
      method: 'PUT',
      body: JSON.stringify({ items }),
    });
  },

  async like(id) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}/like`, {
      method: 'POST',
    });
  },

  async unlike(id) {
    return fetchAPI(`/lists/${encodeURIComponent(id)}/like`, {
      method: 'DELETE',
    });
  },
};

/**
 * Community Homepage Aggregation API
 */
export const community = {
  async mostLiked(limit = 16) {
    return fetchAPI(`/community/most-liked?limit=${encodeURIComponent(limit)}`);
  },

  async recentReviews(limit = 6) {
    return fetchAPI(`/community/recent-reviews?limit=${encodeURIComponent(limit)}`);
  },

  async popularLists(limit = 6) {
    return fetchAPI(`/community/popular-lists?limit=${encodeURIComponent(limit)}`);
  },
};

/**
 * Nobar Watch Party API
 */
export const nobar = {
  async createRoom({ media_type, media_slug, season_number = 0, episode_number = 0 } = {}) {
    return fetchAPI('/nobar/rooms', {
      method: 'POST',
      body: JSON.stringify({
        media_type,
        media_slug,
        season_number,
        episode_number,
      }),
    });
  },

  async getRoom(code) {
    return fetchAPI(`/nobar/rooms/${encodeURIComponent(code)}`);
  },

  async control(code, { action, position_sec = 0, season_number = 0, episode_number = 0 } = {}) {
    return fetchAPI(`/nobar/rooms/${encodeURIComponent(code)}/control`, {
      method: 'POST',
      body: JSON.stringify({
        action,
        position_sec,
        season_number,
        episode_number,
      }),
    });
  },

  async sendChat(code, text) {
    return fetchAPI(`/nobar/rooms/${encodeURIComponent(code)}/chat`, {
      method: 'POST',
      body: JSON.stringify({ text }),
    });
  },

  eventsUrl(code) {
    return `${API_BASE_URL}/nobar/rooms/${encodeURIComponent(code)}/events`;
  },
};

export { APIError };
