'use client';

import Link from 'next/link';
import Image from 'next/image';
import { FilmStrip, Heart, LockSimple, Stack } from '@phosphor-icons/react';
import { getUserInitials } from '@/lib/communityHelpers';

const COLLAGE_SLOTS = [0, 1, 2, 3];
const Z_CLASSES = ['z-40', 'z-30', 'z-20', 'z-10'];

export default function ListCollageCard({ list }) {
  if (!list) return null;

  const posters = Array.isArray(list.poster_urls) ? list.poster_urls.slice(0, 4) : [];
  const authorUsername = list.author?.username || '';
  const authorDisplay = list.author?.display_name || authorUsername || 'Pengguna';
  const initials = getUserInitials(authorDisplay);
  const itemCount = Number(list.item_count) || 0;
  const likeCount = Number(list.like_count) || 0;
  const isPrivate = list.is_public === false;
  const listHref = `/lists/${encodeURIComponent(list.id)}`;

  return (
    <article className="group/list rounded-xl bg-[#14181c]/90 hover:bg-[#192026] border border-white/[0.08] hover:border-white/[0.16] p-3.5 transition-all duration-200 flex flex-col">
      {/* 4-Poster Letterboxd Overlapping Collage */}
      <Link
        href={listHref}
        className="group/collage relative block rounded-lg overflow-hidden bg-[#090a0f] p-1.5 border border-white/[0.06] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
        aria-label={`Buka list ${list.title}`}
      >
        <div className="flex items-center">
          {COLLAGE_SLOTS.map((slotIndex) => {
            const posterUrl = posters[slotIndex];
            return (
              <div
                key={slotIndex}
                className={`relative flex-1 aspect-[2/3] rounded-md overflow-hidden bg-[#101419] ring-1 ring-black/80 border border-white/[0.08] shadow-md ${
                  Z_CLASSES[slotIndex]
                } ${slotIndex > 0 ? '-ml-3' : ''}`}
              >
                {posterUrl ? (
                  <Image
                    src={posterUrl}
                    alt={`${list.title} poster ${slotIndex + 1}`}
                    fill
                    sizes="(max-width: 640px) 25vw, 120px"
                    className="object-cover transition-transform duration-300 group-hover/list:scale-105"
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center bg-gradient-to-b from-[#161b22] to-[#0c0f14]">
                    <FilmStrip
                      size={18}
                      weight="duotone"
                      className="text-zinc-700/70"
                      aria-hidden="true"
                    />
                  </div>
                )}
              </div>
            );
          })}
        </div>

        {/* Ranked indicator badge */}
        {list.is_ranked && (
          <span className="absolute top-2.5 right-2.5 z-50 px-2 py-0.5 rounded-md backdrop-blur-md bg-black/65 border border-white/10 text-[10px] font-semibold uppercase tracking-[0.12em] text-[#00e054]">
            Peringkat
          </span>
        )}
      </Link>

      {/* Title & Private Pill */}
      <div className="mt-3 flex items-center justify-between gap-2">
        <Link
          href={listHref}
          className="text-sm font-bold text-white group-hover/list:text-[#fb7185] transition-colors line-clamp-1 min-w-0"
        >
          {list.title}
        </Link>

        {isPrivate && (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-zinc-800/90 border border-white/10 text-[10px] font-semibold uppercase tracking-[0.1em] text-zinc-300 shrink-0">
            <LockSimple size={10} weight="fill" aria-hidden="true" />
            Privat
          </span>
        )}
      </div>

      {/* Author & Metadata Footer */}
      <div className="mt-2 pt-2 border-t border-white/[0.06] flex items-center justify-between gap-2 text-xs text-zinc-400">
        {authorUsername ? (
          <Link
            href={`/u/${encodeURIComponent(authorUsername)}`}
            className="inline-flex items-center gap-1.5 min-w-0 hover:text-white transition-colors"
          >
            <span className="w-5 h-5 rounded-full bg-gradient-to-br from-[#e11d48]/75 to-zinc-800 border border-white/15 flex items-center justify-center text-[9px] font-bold text-white shrink-0">
              {initials}
            </span>
            <span className="truncate font-medium">@{authorUsername}</span>
          </Link>
        ) : (
          <span className="truncate text-zinc-500">{authorDisplay}</span>
        )}

        <div className="flex items-center gap-2.5 shrink-0 tabular-nums text-[11px]">
          <span className="inline-flex items-center gap-1 text-zinc-400">
            <Stack size={13} aria-hidden="true" />
            {itemCount} judul
          </span>
          <span className="inline-flex items-center gap-1 text-zinc-300">
            <Heart
              size={13}
              weight={list.liked_by_me ? 'fill' : 'regular'}
              className={list.liked_by_me ? 'text-[#e11d48]' : 'text-[#fb7185]/80'}
              aria-hidden="true"
            />
            {likeCount}
          </span>
        </div>
      </div>
    </article>
  );
}
