'use client';

import { CheckCircle, Play, X } from '@phosphor-icons/react';
import { AUTO_NEXT_SECONDS } from '@/lib/seriesPlayback';

export default function AutoNextOverlay({
  visible = false,
  nextEpisode = null,
  isSeriesFinale = false,
  autoNextEnabled = true,
  countdownSeconds = AUTO_NEXT_SECONDS,
  loadingNext = false,
  onPlayNow,
  onCancel,
}) {
  if (!visible) return null;

  const isFinale = isSeriesFinale || !nextEpisode;
  const safeTotal = AUTO_NEXT_SECONDS > 0 ? AUTO_NEXT_SECONDS : 1;
  const clampedCountdown = Number.isFinite(countdownSeconds) ? countdownSeconds : 0;
  const progressPercent = Math.max(
    0,
    Math.min(100, (clampedCountdown / safeTotal) * 100)
  );

  const statusLabel = loadingNext
    ? 'Memuat...'
    : autoNextEnabled
      ? `dalam ${Math.max(0, Math.ceil(clampedCountdown))} dtk`
      : 'Siap diputar';

  return (
    <div
      className="absolute inset-0 z-30 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4"
      role="dialog"
      aria-label={isFinale ? 'Semua episode selesai ditonton' : 'Episode berikutnya'}
    >
      <div className="w-full max-w-md rounded-lg bg-[#14181c] border border-white/[0.08] p-5 space-y-4">
        {isFinale ? (
          <div className="flex flex-col items-center text-center space-y-4 py-1">
            <CheckCircle
              weight="fill"
              className="w-10 h-10 text-[#00e054]"
              aria-hidden="true"
            />
            <div className="space-y-1">
              <h3 className="text-base font-semibold text-white">
                Semua episode selesai ditonton
              </h3>
              <p className="text-xs text-zinc-400">
                Anda telah mencapai akhir dari seri ini.
              </p>
            </div>
            <button
              type="button"
              onClick={() => onCancel?.()}
              aria-label="Tutup pemberitahuan selesai menonton"
              className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md text-sm font-medium bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] text-zinc-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
            >
              <X weight="bold" className="w-4 h-4" aria-hidden="true" />
              <span>Tutup</span>
            </button>
          </div>
        ) : (
          <>
            <div className="flex items-center justify-between gap-3">
              <span className="text-xs uppercase tracking-[0.14em] text-zinc-400 font-semibold">
                Episode Berikutnya
              </span>
              <span className="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-white/[0.06] border border-white/[0.08] text-zinc-200 tabular-nums">
                {statusLabel}
              </span>
            </div>

            <div className="space-y-1">
              <p className="text-base text-white font-semibold leading-snug">
                S{nextEpisode.seasonNumber} · E{nextEpisode.episodeNumber}
                {nextEpisode.episode?.name ? (
                  <span className="text-zinc-300 font-normal">
                    {' '}
                    — {nextEpisode.episode.name}
                  </span>
                ) : null}
              </p>
            </div>

            {autoNextEnabled && (
              <div
                className="h-1 bg-zinc-800 rounded-full overflow-hidden"
                aria-hidden="true"
              >
                <div
                  className="h-full bg-[#e11d48] transition-all duration-300"
                  style={{ width: `${progressPercent}%` }}
                />
              </div>
            )}

            <div className="flex items-center gap-2.5 pt-1">
              <button
                type="button"
                disabled={loadingNext}
                onClick={() => onPlayNow?.()}
                aria-label="Putar episode berikutnya sekarang"
                className="flex-1 inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md text-sm font-semibold bg-[#e11d48] hover:bg-[#be123c] disabled:opacity-50 disabled:cursor-not-allowed text-white transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
              >
                <Play weight="fill" className="w-4 h-4" aria-hidden="true" />
                <span>{loadingNext ? 'Memuat...' : 'Putar Sekarang'}</span>
              </button>

              <button
                type="button"
                onClick={() => onCancel?.()}
                aria-label="Batalkan putar otomatis episode berikutnya"
                className="inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-md text-sm font-medium bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] text-zinc-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
              >
                <X weight="bold" className="w-4 h-4" aria-hidden="true" />
                <span>Batal</span>
              </button>
            </div>
          </>
        )}
      </div>
    </div>
  );
}
