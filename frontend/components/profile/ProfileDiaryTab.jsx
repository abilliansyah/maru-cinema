'use client';

import { useState } from 'react';
import Image from 'next/image';
import Link from 'next/link';
import {
  CalendarBlank,
  ChatText,
  FilmSlate,
  Heart,
  Television,
  Warning,
} from '@phosphor-icons/react';
import StarRating from '@/components/community/StarRating';
import { getMediaHref } from '@/lib/communityHelpers';
import { groupDiaryByMonth } from '@/lib/profileHelpers';

function parseDay(watchedDate) {
  if (typeof watchedDate !== 'string') return '—';
  const match = /^\d{4}-\d{2}-(\d{2})/.exec(watchedDate.trim());
  return match ? match[1] : '—';
}

export default function ProfileDiaryTab({
  diary = null,
  loading = false,
  error = '',
  year = 0,
  onYearChange,
  onRetry,
}) {
  const [revealedIds, setRevealedIds] = useState(() => new Set());

  const availableYears = Array.isArray(diary?.available_years)
    ? diary.available_years
    : [];
  const groups = groupDiaryByMonth(diary?.entries);

  const toggleReveal = (entryKey) => {
    setRevealedIds((prev) => {
      const next = new Set(prev);
      if (next.has(entryKey)) {
        next.delete(entryKey);
      } else {
        next.add(entryKey);
      }
      return next;
    });
  };

  return (
    <section aria-label="Diary Tontonan" className="space-y-5">
      {/* Top Bar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <CalendarBlank
            size={20}
            weight="duotone"
            className="text-[#e11d48] shrink-0"
            aria-hidden="true"
          />
          <h2 className="text-base sm:text-lg font-semibold text-zinc-100">
            Diary Tontonan
          </h2>
        </div>

        <select
          aria-label="Filter tahun diary"
          value={year}
          onChange={(e) => onYearChange?.(Number(e.target.value))}
          disabled={loading}
          className="rounded-md bg-[#14181c] border border-white/[0.08] px-3 py-1.5 text-xs sm:text-sm text-zinc-200 focus:outline-none focus:ring-2 focus:ring-[#e11d48] disabled:opacity-60"
        >
          <option value={0}>Semua Tahun</option>
          {availableYears.map((y) => (
            <option key={y} value={y}>
              {y}
            </option>
          ))}
        </select>
      </div>

      {/* Loading Skeleton */}
      {loading && (
        <div
          aria-label="Memuat diary tontonan"
          className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] overflow-hidden divide-y divide-white/[0.06]"
        >
          {[0, 1, 2, 3].map((idx) => (
            <div
              key={idx}
              className="flex items-center gap-3.5 p-4 animate-pulse"
            >
              <div className="w-11 h-7 rounded bg-white/[0.06] shrink-0" />
              <div className="w-10 aspect-[2/3] rounded bg-white/[0.06] shrink-0" />
              <div className="flex-1 space-y-2">
                <div className="h-4 w-48 max-w-full rounded bg-white/[0.06]" />
                <div className="h-3 w-28 rounded bg-white/[0.06]" />
              </div>
            </div>
          ))}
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
      {!loading && !error && groups.length === 0 && (
        <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-8 text-center">
          <p className="text-sm text-zinc-400">
            {year > 0
              ? `Tidak ada catatan di tahun ${year}.`
              : 'Belum ada catatan tontonan di diary.'}
          </p>
        </div>
      )}

      {/* Grouped Month Lists */}
      {!loading && !error && groups.length > 0 && (
        <div className="space-y-6">
          {groups.map((group) => (
            <div key={group.key} className="space-y-2.5">
              <div className="flex items-center justify-between px-1">
                <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-400">
                  {group.label}
                </h3>
                <span className="px-2 py-0.5 rounded bg-white/[0.06] border border-white/[0.08] text-[11px] font-medium text-zinc-300 tabular-nums">
                  {group.entries.length} catatan
                </span>
              </div>

              <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] overflow-hidden divide-y divide-white/[0.06]">
                {group.entries.map((entry, idx) => {
                  const entryKey =
                    entry.id ??
                    `${entry.media_type}-${entry.media_slug}-${entry.watched_date}-${idx}`;
                  const href = getMediaHref(entry.media_type, entry.media_slug);
                  const isSeries = entry.media_type === 'series';
                  const hasReviewText =
                    Boolean(entry.has_review) &&
                    typeof entry.review_text === 'string' &&
                    entry.review_text.trim().length > 0;
                  const isSpoilerHidden =
                    Boolean(entry.contains_spoiler) &&
                    !revealedIds.has(entryKey);

                  return (
                    <article
                      key={entryKey}
                      className="flex items-start gap-3.5 p-3.5 sm:p-4 hover:bg-white/[0.02] transition-colors"
                    >
                      {/* Day Box */}
                      <div className="w-11 shrink-0 text-center pt-1">
                        <span className="tabular-nums text-lg font-bold text-white leading-none">
                          {parseDay(entry.watched_date)}
                        </span>
                      </div>

                      {/* Mini Poster */}
                      <Link
                        href={href}
                        aria-label={entry.title || 'Lihat detail judul'}
                        className="relative w-10 aspect-[2/3] rounded overflow-hidden bg-zinc-900 border border-white/[0.08] shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
                      >
                        {entry.poster_url ? (
                          <Image
                            src={entry.poster_url}
                            alt={entry.title || 'Poster'}
                            fill
                            sizes="40px"
                            className="object-cover"
                          />
                        ) : (
                          <div className="w-full h-full flex items-center justify-center text-zinc-600">
                            {isSeries ? (
                              <Television size={16} aria-hidden="true" />
                            ) : (
                              <FilmSlate size={16} aria-hidden="true" />
                            )}
                          </div>
                        )}
                      </Link>

                      {/* Entry Details */}
                      <div className="min-w-0 flex-1 space-y-1.5">
                        <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                          <Link
                            href={href}
                            className="text-sm sm:text-[15px] font-semibold text-zinc-100 hover:text-[#e11d48] transition-colors line-clamp-1"
                          >
                            {entry.title}
                          </Link>
                          {entry.release_year > 0 && (
                            <span className="text-xs text-zinc-400 tabular-nums shrink-0">
                              {entry.release_year}
                            </span>
                          )}
                          {isSeries && (
                            <span className="px-1.5 py-0.5 rounded bg-white/[0.06] border border-white/[0.08] text-[10px] font-semibold uppercase tracking-wide text-zinc-300 shrink-0">
                              Serial TV
                            </span>
                          )}
                        </div>

                        {(entry.rating != null || entry.liked || entry.has_review) && (
                          <div className="flex flex-wrap items-center gap-2.5">
                            {entry.rating != null && (
                              <StarRating
                                value={entry.rating}
                                readOnly
                                size={14}
                              />
                            )}
                            {entry.liked && (
                              <Heart
                                size={14}
                                weight="fill"
                                className="text-[#e11d48] shrink-0"
                                aria-label="Disukai"
                              />
                            )}
                            {entry.has_review && (
                              <span
                                className="inline-flex items-center gap-1 text-[11px] text-zinc-400"
                                title="Memiliki review"
                              >
                                <ChatText size={13} aria-hidden="true" />
                                <span>Review</span>
                              </span>
                            )}
                          </div>
                        )}

                        {hasReviewText && (
                          <div className="pt-1">
                            {isSpoilerHidden ? (
                              <button
                                type="button"
                                onClick={() => toggleReveal(entryKey)}
                                className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md bg-white/[0.04] hover:bg-white/[0.08] border border-white/[0.08] text-xs font-medium text-amber-400 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
                              >
                                <Warning size={14} aria-hidden="true" />
                                <span>
                                  Tampilkan review (mengandung spoiler)
                                </span>
                              </button>
                            ) : (
                              <div className="space-y-1.5">
                                <p className="text-xs sm:text-sm text-zinc-300 leading-relaxed whitespace-pre-line">
                                  {entry.review_text}
                                </p>
                                {entry.contains_spoiler && (
                                  <button
                                    type="button"
                                    onClick={() => toggleReveal(entryKey)}
                                    className="text-[11px] font-medium text-zinc-400 hover:text-zinc-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48] rounded"
                                  >
                                    Sembunyikan spoiler
                                  </button>
                                )}
                              </div>
                            )}
                          </div>
                        )}
                      </div>
                    </article>
                  );
                })}
              </div>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}
