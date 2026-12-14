'use client';

import { ChartBar, Star } from '@phosphor-icons/react';
import { MONTH_LABELS_ID, formatWatchDuration } from '@/lib/profileHelpers';

export default function ProfileStatsTab({
  stats = null,
  loading = false,
  error = '',
  year = 0,
  onYearChange,
  onRetry,
}) {
  const availableYears = Array.isArray(stats?.available_years)
    ? stats.available_years
    : [];
  const topGenres = Array.isArray(stats?.top_genres) ? stats.top_genres : [];
  const decades = Array.isArray(stats?.decades) ? stats.decades : [];
  const monthlyRaw = Array.isArray(stats?.monthly_activity)
    ? stats.monthly_activity
    : [];

  const monthCounts = new Map();
  for (const item of monthlyRaw) {
    if (item && Number.isInteger(item.month) && item.month >= 1 && item.month <= 12) {
      monthCounts.set(item.month, Number(item.count) || 0);
    }
  }
  const months = Array.from({ length: 12 }, (_, idx) => {
    const month = idx + 1;
    return {
      month,
      label: MONTH_LABELS_ID[idx],
      count: monthCounts.get(month) || 0,
    };
  });

  const maxGenreCount = Math.max(
    1,
    ...topGenres.map((g) => Number(g?.count) || 0)
  );
  const maxDecadeCount = Math.max(
    1,
    ...decades.map((d) => Number(d?.count) || 0)
  );
  const maxMonthCount = Math.max(1, ...months.map((m) => m.count));

  const isEmpty = !stats || stats.total_watched === 0;

  return (
    <section aria-label="Statistik Tontonan" className="space-y-5">
      {/* Top Bar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <ChartBar
            size={20}
            weight="duotone"
            className="text-[#e11d48] shrink-0"
            aria-hidden="true"
          />
          <h2 className="text-base sm:text-lg font-semibold text-zinc-100">
            Statistik Tontonan
          </h2>
        </div>

        <select
          aria-label="Filter tahun statistik"
          value={year}
          onChange={(e) => onYearChange?.(Number(e.target.value))}
          disabled={loading}
          className="rounded-md bg-[#14181c] border border-white/[0.08] px-3 py-1.5 text-xs sm:text-sm text-zinc-200 focus:outline-none focus:ring-2 focus:ring-[#e11d48] disabled:opacity-60"
        >
          <option value={0}>Semua Waktu</option>
          {availableYears.map((y) => (
            <option key={y} value={y}>
              {y}
            </option>
          ))}
        </select>
      </div>

      {/* Loading Skeleton */}
      {loading && (
        <div aria-label="Memuat statistik tontonan" className="space-y-5">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
            {[0, 1, 2, 3].map((idx) => (
              <div
                key={idx}
                className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 space-y-2.5 animate-pulse"
              >
                <div className="h-3 w-24 rounded bg-white/[0.06]" />
                <div className="h-7 w-20 rounded bg-white/[0.06]" />
              </div>
            ))}
          </div>
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
            {[0, 1].map((idx) => (
              <div
                key={idx}
                className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-5 h-52 animate-pulse"
              />
            ))}
          </div>
          <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-5 h-48 animate-pulse" />
        </div>
      )}

      {/* Error State */}
      {!loading && error && (
        <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-6 text-center space-y-3">
          <p className="text-sm text-zinc-300">{error}</p>
          {typeof onRetry === 'function' && (
            <button
              type="button"
              onClick={onRetry}
              className="inline-flex items-center justify-center px-4 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-xs sm:text-sm font-medium text-white transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
            >
              Coba Lagi
            </button>
          )}
        </div>
      )}

      {/* Empty State */}
      {!loading && !error && isEmpty && (
        <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-8 text-center">
          <p className="text-sm text-zinc-400">
            Belum ada data statistik tontonan.
          </p>
        </div>
      )}

      {/* Stats Content */}
      {!loading && !error && !isEmpty && (
        <div className="space-y-5">
          {/* 4 KPI Cards */}
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
            <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 space-y-1.5">
              <p className="text-xs font-medium text-zinc-400">Total Ditonton</p>
              <p className="text-2xl font-bold text-white tabular-nums">
                {stats.total_watched}
              </p>
            </div>

            <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 space-y-1.5">
              <p className="text-xs font-medium text-zinc-400">Film &amp; Serial</p>
              <p className="text-sm sm:text-base font-semibold text-white tabular-nums">
                {stats.film_count} Film · {stats.series_count} Serial
              </p>
            </div>

            <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 space-y-1">
              <p className="text-xs font-medium text-zinc-400">Total Jam Film</p>
              <p className="text-xl sm:text-2xl font-bold text-white tabular-nums">
                {formatWatchDuration(stats.total_film_minutes)}
              </p>
              <p className="text-[11px] text-zinc-500">Durasi film tercatat</p>
            </div>

            <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 space-y-1.5">
              <p className="text-xs font-medium text-zinc-400">
                Rata-rata Rating
              </p>
              <div className="flex items-center gap-1.5">
                <Star
                  size={18}
                  weight="fill"
                  className="text-[#f59e0b] shrink-0"
                  aria-hidden="true"
                />
                <span className="text-2xl font-bold text-white tabular-nums">
                  {stats.average_rating > 0
                    ? stats.average_rating.toFixed(2)
                    : '—'}
                </span>
              </div>
            </div>
          </div>

          {/* 2-Column Genre & Decade Breakdown */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
            {/* Genre Terfavorit */}
            <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-5 space-y-4">
              <h3 className="text-sm font-semibold text-zinc-100">
                Genre Terfavorit
              </h3>

              {topGenres.length === 0 ? (
                <p className="text-xs text-zinc-400">Belum ada data genre.</p>
              ) : (
                <div className="space-y-3">
                  {topGenres.map((genre) => {
                    const count = Number(genre.count) || 0;
                    const widthPct = Math.max(
                      4,
                      Math.round((count / maxGenreCount) * 100)
                    );
                    return (
                      <div key={genre.slug || genre.name} className="space-y-1">
                        <div className="flex items-center justify-between gap-2 text-xs">
                          <span className="font-medium text-zinc-200 truncate">
                            {genre.name}
                          </span>
                          <div className="flex items-center gap-2.5 shrink-0 tabular-nums">
                            {genre.average_rating > 0 && (
                              <span className="inline-flex items-center gap-1 text-zinc-400">
                                <Star
                                  size={12}
                                  weight="fill"
                                  className="text-[#f59e0b]"
                                  aria-hidden="true"
                                />
                                <span>{genre.average_rating.toFixed(1)}</span>
                              </span>
                            )}
                            <span className="font-semibold text-zinc-100">
                              {count}
                            </span>
                          </div>
                        </div>
                        <div className="h-2 w-full rounded-sm bg-white/[0.06] overflow-hidden">
                          <div
                            className="h-full rounded-sm bg-[#e11d48]"
                            style={{ width: `${widthPct}%` }}
                          />
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>

            {/* Distribusi Dekade */}
            <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-5 space-y-4">
              <h3 className="text-sm font-semibold text-zinc-100">
                Distribusi Dekade
              </h3>

              {decades.length === 0 ? (
                <p className="text-xs text-zinc-400">Belum ada data dekade.</p>
              ) : (
                <div className="space-y-3">
                  {decades.map((decade) => {
                    const count = Number(decade.count) || 0;
                    const widthPct = Math.max(
                      4,
                      Math.round((count / maxDecadeCount) * 100)
                    );
                    return (
                      <div
                        key={decade.decade ?? decade.label}
                        className="space-y-1"
                      >
                        <div className="flex items-center justify-between gap-2 text-xs">
                          <span className="font-medium text-zinc-200 tabular-nums">
                            {decade.label}
                          </span>
                          <span className="font-semibold text-zinc-100 tabular-nums">
                            {count}
                          </span>
                        </div>
                        <div className="h-2 w-full rounded-sm bg-white/[0.06] overflow-hidden">
                          <div
                            className="h-full rounded-sm bg-zinc-500"
                            style={{ width: `${widthPct}%` }}
                          />
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </div>

          {/* Monthly Activity Card */}
          <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-5 space-y-4">
            <h3 className="text-sm font-semibold text-zinc-100">
              Aktivitas Bulanan ({stats.activity_year})
            </h3>

            <div className="h-32 flex items-end gap-1.5 sm:gap-2">
              {months.map((m) => {
                const heightPct =
                  m.count > 0
                    ? Math.max(6, Math.round((m.count / maxMonthCount) * 100))
                    : 0;
                return (
                  <div
                    key={m.month}
                    className="flex-1 h-full flex flex-col items-center justify-end gap-1.5 min-w-0"
                    title={`${m.label}: ${m.count} tontonan`}
                  >
                    <span className="text-[10px] font-medium text-zinc-400 tabular-nums leading-none">
                      {m.count}
                    </span>
                    <div className="w-full flex-1 flex items-end">
                      <div
                        className={
                          m.count > 0
                            ? 'w-full rounded-t-sm bg-[#e11d48] min-h-[4px]'
                            : 'w-full rounded-t-sm bg-white/[0.06] h-[4px]'
                        }
                        style={
                          m.count > 0 ? { height: `${heightPct}%` } : undefined
                        }
                      />
                    </div>
                    <span className="text-[10px] sm:text-[11px] font-medium text-zinc-400 leading-none">
                      {m.label}
                    </span>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      )}
    </section>
  );
}
