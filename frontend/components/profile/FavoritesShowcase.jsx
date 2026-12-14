'use client';

import Image from 'next/image';
import Link from 'next/link';
import { FilmSlate, PencilSimple, Plus, Television } from '@phosphor-icons/react';
import { getMediaHref } from '@/lib/communityHelpers';

export default function FavoritesShowcase({
  favorites = [],
  isOwner = false,
  onEdit,
}) {
  const hasFavorites = Array.isArray(favorites) && favorites.length > 0;
  if (!isOwner && !hasFavorites) {
    return null;
  }

  const safeFavorites = hasFavorites ? favorites.slice(0, 4) : [];
  const slots = isOwner
    ? [0, 1, 2, 3]
    : safeFavorites.map((_, index) => index);

  return (
    <section
      aria-label="4 Favorit"
      className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-5 space-y-4"
    >
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-2.5 min-w-0">
          <span
            className="w-1 h-4 bg-[#e11d48] rounded-sm shrink-0"
            aria-hidden="true"
          />
          <div className="min-w-0">
            <h2 className="text-sm sm:text-base font-semibold text-zinc-100 leading-tight">
              4 Favorit
            </h2>
            <p className="text-xs text-zinc-400">Film &amp; serial pilihan</p>
          </div>
        </div>

        {isOwner && (
          <button
            type="button"
            onClick={onEdit}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] text-xs font-medium text-zinc-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
          >
            <PencilSimple className="w-3.5 h-3.5" aria-hidden="true" />
            <span>Atur Favorit</span>
          </button>
        )}
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3.5">
        {slots.map((slotIndex) => {
          const item = safeFavorites[slotIndex];

          if (item) {
            const isSeries = item.media_type === 'series';
            const href = getMediaHref(item.media_type, item.media_slug);

            return (
              <Link
                key={`${item.media_type}-${item.media_slug}-${slotIndex}`}
                href={href}
                className="group block space-y-2 rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
              >
                <div className="relative aspect-[2/3] overflow-hidden rounded-lg bg-[#0b0c0f] border border-white/[0.08] group-hover:border-white/25 transition-colors">
                  {item.poster_url ? (
                    <Image
                      src={item.poster_url}
                      alt={item.title || 'Poster favorit'}
                      fill
                      className="object-cover"
                      sizes="(max-width: 640px) 50vw, 25vw"
                    />
                  ) : (
                    <div className="w-full h-full flex items-center justify-center text-zinc-600">
                      {isSeries ? (
                        <Television className="w-8 h-8" aria-hidden="true" />
                      ) : (
                        <FilmSlate className="w-8 h-8" aria-hidden="true" />
                      )}
                    </div>
                  )}

                  {isSeries && (
                    <span className="absolute top-2 left-2 px-1.5 py-0.5 rounded bg-black/85 border border-white/10 text-[10px] font-semibold uppercase tracking-wide text-zinc-200">
                      Serial TV
                    </span>
                  )}
                </div>

                <div className="space-y-0.5 px-0.5">
                  <p className="text-xs sm:text-sm font-medium text-zinc-100 group-hover:text-white line-clamp-1">
                    {item.title}
                  </p>
                  {item.release_year ? (
                    <p className="text-xs text-zinc-400 tabular-nums">
                      {item.release_year}
                    </p>
                  ) : null}
                </div>
              </Link>
            );
          }

          if (isOwner) {
            return (
              <button
                key={`empty-slot-${slotIndex}`}
                type="button"
                onClick={onEdit}
                aria-label={`Pilih favorit slot ${slotIndex + 1}`}
                className="flex flex-col items-center justify-center gap-2 aspect-[2/3] rounded-lg border border-dashed border-white/[0.15] hover:border-[#e11d48]/60 bg-[#0b0c0f]/50 text-zinc-400 hover:text-zinc-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
              >
                <Plus className="w-5 h-5" aria-hidden="true" />
                <span className="text-xs font-medium">Pilih Favorit</span>
              </button>
            );
          }

          return null;
        })}
      </div>
    </section>
  );
}
