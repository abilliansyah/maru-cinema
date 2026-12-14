'use client';

import { useRef } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import {
  CaretLeft,
  CaretRight,
  FilmSlate,
  Play,
  Television,
  X,
} from '@phosphor-icons/react';
import {
  buildContinueWatchingHref,
  computeProgressPercent,
  formatRemainingMinutes,
  isEpisodeCompleted,
} from '@/lib/seriesPlayback';

const SCROLL_PX = 700;

export default function ContinueWatchingRow({ items = [], onRemove }) {
  const scrollRef = useRef(null);

  if (!Array.isArray(items) || items.length === 0) {
    return null;
  }

  const scroll = (dir) => {
    scrollRef.current?.scrollBy({
      left: dir === 'left' ? -SCROLL_PX : SCROLL_PX,
      behavior: 'smooth',
    });
  };

  return (
    <section className="py-7 bg-[#0b0c0f] border-t border-white/[0.06]">
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center gap-2.5">
            <span className="w-1 h-5 rounded-sm bg-[#e11d48]" />
            <h2 className="text-base sm:text-lg font-bold text-white tracking-tight">
              Lanjutkan Menonton
            </h2>
          </div>
        </div>

        <div className="relative group/row">
          <button
            type="button"
            onClick={() => scroll('left')}
            aria-label="Geser kiri"
            className="absolute left-0 top-1/2 -translate-y-1/2 -translate-x-3 z-20
                       w-9 h-9 rounded-full bg-[#0c0d12]/90 border border-white/[0.12]
                       text-white flex items-center justify-center
                       opacity-0 group-hover/row:opacity-100 hover:bg-rose-950/80 hover:border-rose-500/50
                       transition-all duration-200 hidden md:flex cursor-pointer"
          >
            <CaretLeft weight="bold" className="w-4 h-4" aria-hidden="true" />
          </button>

          <button
            type="button"
            onClick={() => scroll('right')}
            aria-label="Geser kanan"
            className="absolute right-0 top-1/2 -translate-y-1/2 translate-x-3 z-20
                       w-9 h-9 rounded-full bg-[#0c0d12]/90 border border-white/[0.12]
                       text-white flex items-center justify-center
                       opacity-0 group-hover/row:opacity-100 hover:bg-rose-950/80 hover:border-rose-500/50
                       transition-all duration-200 hidden md:flex cursor-pointer"
          >
            <CaretRight weight="bold" className="w-4 h-4" aria-hidden="true" />
          </button>

          <div
            ref={scrollRef}
            className="flex gap-3 overflow-x-auto"
            style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' }}
          >
            {items.map((item) => {
              const percent = computeProgressPercent(
                item.progress_seconds,
                item.duration_seconds
              );
              const isCompleted = isEpisodeCompleted(
                item.progress_seconds,
                item.duration_seconds
              );
              const remainingLabel = formatRemainingMinutes(
                item.progress_seconds,
                item.duration_seconds
              );
              const isSeries = item.media_type === 'series';
              const showEpisodeBadge =
                isSeries &&
                Number(item.season_number) > 0 &&
                Number(item.episode_number) > 0;
              const fallbackLabel = isSeries ? 'Serial TV' : 'Film';

              return (
                <div
                  key={`${item.media_type}-${item.media_slug}`}
                  className="relative w-44 sm:w-52 shrink-0 rounded-lg overflow-hidden bg-[#14181c] border border-white/[0.08] hover:border-white/25 transition-colors group/card"
                >
                  <button
                    type="button"
                    onClick={(e) => {
                      e.preventDefault();
                      e.stopPropagation();
                      onRemove?.(item);
                    }}
                    aria-label={`Hapus ${item.title || 'tayangan'} dari riwayat`}
                    className="absolute top-2 right-2 z-20 bg-black/80 hover:bg-[#e11d48] text-zinc-200 hover:text-white rounded-md p-1.5 transition-colors cursor-pointer md:opacity-0 md:group-hover/card:opacity-100 md:group-focus-within/card:opacity-100 focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
                  >
                    <X weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
                  </button>

                  <Link
                    href={buildContinueWatchingHref(item)}
                    className="block focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48] focus-visible:ring-inset"
                  >
                    <div className="relative aspect-[2/3] bg-zinc-900 overflow-hidden">
                      {item.poster_url ? (
                        <Image
                          src={item.poster_url}
                          alt={item.title || 'Poster'}
                          fill
                          sizes="(max-width: 640px) 176px, 208px"
                          className="object-cover"
                        />
                      ) : (
                        <div className="w-full h-full flex items-center justify-center">
                          {isSeries ? (
                            <Television
                              weight="duotone"
                              className="w-10 h-10 text-zinc-600"
                              aria-hidden="true"
                            />
                          ) : (
                            <FilmSlate
                              weight="duotone"
                              className="w-10 h-10 text-zinc-600"
                              aria-hidden="true"
                            />
                          )}
                        </div>
                      )}

                      {showEpisodeBadge && (
                        <span className="absolute top-2 left-2 px-2 py-0.5 rounded bg-black/85 border border-white/15 text-[11px] font-semibold text-white tabular-nums">
                          {`S${item.season_number} · E${item.episode_number}`}
                        </span>
                      )}

                      <div className="absolute inset-0 bg-black/45 opacity-0 group-hover/card:opacity-100 transition-opacity duration-200 flex items-center justify-center">
                        <div className="p-3 rounded-full bg-[#e11d48] text-white">
                          <Play weight="fill" className="w-5 h-5" aria-hidden="true" />
                        </div>
                      </div>

                      <div className="absolute inset-x-0 bottom-0 h-1 bg-zinc-800">
                        <div
                          className={`h-full ${isCompleted ? 'bg-[#00e054]' : 'bg-[#e11d48]'}`}
                          style={{ width: `${percent}%` }}
                        />
                      </div>
                    </div>

                    <div className="p-3">
                      <h3 className="text-white text-sm font-semibold line-clamp-1 leading-tight group-hover/card:text-rose-400 transition-colors">
                        {item.title}
                      </h3>
                      {isCompleted ? (
                        <p className="text-xs font-medium text-[#00e054] mt-1 tabular-nums">
                          Selesai
                        </p>
                      ) : (
                        <p className="text-xs text-zinc-400 mt-1 tabular-nums truncate">
                          {remainingLabel || fallbackLabel}
                        </p>
                      )}
                    </div>
                  </Link>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </section>
  );
}
