'use client';

import { Play, Star } from '@phosphor-icons/react';
import Link from 'next/link';
import Image from 'next/image';

// Simple deterministic hash helper for stable fallback rating
function getStableRating(slug = '') {
  let hash = 0;
  for (let i = 0; i < slug.length; i++) {
    hash = (hash << 5) - hash + slug.charCodeAt(i);
    hash |= 0;
  }
  return (((Math.abs(hash) % 22) + 68) / 10).toFixed(1); // 6.8 to 8.9
}

export default function FilmCard({ film }) {
  if (!film) return null;
  const { slug, title, poster_url, poster_path, release_year, rating, vote_average, genres = [], type } = film;

  const poster = poster_url || poster_path;
  const rawScore = parseFloat(rating || vote_average);
  const displayScore = rawScore > 0 ? rawScore.toFixed(1) : getStableRating(slug);
  const genreList = Array.isArray(genres) ? genres : [];
  const isSeries = type === 'series';
  const detailHref = isSeries ? `/series/${slug}` : `/film/${slug}`;

  return (
    <Link
      href={detailHref}
      className="group/card relative block overflow-hidden bg-[#14181c] rounded-lg border border-white/[0.08] cursor-pointer
                 transition-colors duration-200 hover:border-white/25
                 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
    >
      {/* Poster */}
      <div className="relative aspect-[2/3] overflow-hidden bg-zinc-950 rounded-t-lg">
        {poster ? (
          <Image
            src={poster}
            alt={title}
            fill
            className="object-cover"
            sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 16vw"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center">
            <Play weight="fill" className="w-10 h-10 text-zinc-600" aria-hidden="true" />
          </div>
        )}

        {/* Hover overlay with matte crimson play icon */}
        <div className="absolute inset-0 bg-black/50 opacity-0 group-hover/card:opacity-100 transition-opacity duration-200 flex items-center justify-center">
          <div className="p-3 rounded-full bg-[#e11d48] text-white shadow-lg">
            <Play weight="fill" className="w-5 h-5" aria-hidden="true" />
          </div>
        </div>

        {/* Rating badge */}
        <span className="absolute top-2.5 left-2.5 flex items-center gap-1 px-2 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-amber-400 border border-white/10 tabular-nums">
          <Star weight="fill" className="w-3 h-3 text-amber-400" aria-hidden="true" />
          {displayScore}
        </span>

        {/* Year badge */}
        {release_year && (
          <span className="absolute top-2.5 right-2.5 px-2 py-0.5 rounded bg-black/85 text-[11px] font-medium text-zinc-200 border border-white/10 tabular-nums">
            {release_year}
          </span>
        )}

        {/* Serial TV badge */}
        {isSeries && (
          <span className="absolute bottom-2.5 left-2.5 px-2 py-0.5 rounded bg-black/85 text-[10px] font-semibold tracking-wider uppercase text-zinc-200 border border-white/15">
            SERIAL TV
          </span>
        )}
      </div>

      {/* Title & metadata below poster */}
      <div className="p-3">
        <h3 className="text-white text-xs sm:text-sm font-semibold line-clamp-1 leading-snug group-hover/card:text-rose-400 transition-colors">
          {title}
        </h3>
        <p className="text-zinc-400 text-[11px] mt-1 flex items-center gap-1.5 truncate">
          <span className="text-zinc-300 font-medium">
            {isSeries ? 'Serial TV' : 'Film'}
          </span>
          {genreList.length > 0 && (
            <>
              <span className="text-zinc-600">·</span>
              <span className="truncate">
                {genreList.slice(0, 2).map(g => typeof g === 'string' ? g : g.Name || g.name).filter(Boolean).join(', ')}
              </span>
            </>
          )}
        </p>
      </div>
    </Link>
  );
}
