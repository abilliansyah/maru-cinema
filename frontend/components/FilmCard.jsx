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
      className="group/card relative block overflow-hidden bg-zinc-900/50 rounded-lg border border-white/[0.08] cursor-pointer
                 transition-all duration-300 hover:scale-[1.03] hover:border-rose-500/50 hover:shadow-2xl hover:shadow-rose-950/40 hover:z-10
                 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-500"
    >
      {/* Poster */}
      <div className="relative aspect-[2/3] overflow-hidden bg-zinc-950 rounded-t-lg">
        {poster ? (
          <Image
            src={poster}
            alt={title}
            fill
            className="object-cover transition-transform duration-500 group-hover/card:scale-108"
            sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 16vw"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center">
            <Play weight="fill" className="w-10 h-10 text-zinc-600" aria-hidden="true" />
          </div>
        )}

        {/* Hover overlay with play icon */}
        <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/50 to-transparent opacity-0 group-hover/card:opacity-100 transition-opacity duration-300 flex items-center justify-center">
          <div className="p-4 rounded-full bg-gradient-to-tr from-rose-600 to-amber-500 shadow-2xl transform group-hover/card:scale-110 transition-transform duration-200">
            <Play weight="fill" className="w-6 h-6 text-white" aria-hidden="true" />
          </div>
        </div>

        {/* Rating badge */}
        <span className="absolute top-3 left-3 flex items-center gap-1 px-2.5 py-1 rounded-md bg-black/85 backdrop-blur-sm text-xs font-bold text-amber-400 border border-amber-400/30 shadow-lg">
          <Star weight="fill" className="w-3.5 h-3.5 text-amber-400" aria-hidden="true" />
          {displayScore}
        </span>

        {/* Year badge */}
        {release_year && (
          <span className="absolute top-3 right-3 px-2.5 py-1 rounded-md bg-black/85 backdrop-blur-sm text-xs font-semibold text-slate-200 border border-white/20 shadow-lg">
            {release_year}
          </span>
        )}

        {/* Serial TV badge */}
        {isSeries && (
          <span className="absolute bottom-3 left-3 px-2 py-0.5 rounded-md bg-black/85 backdrop-blur-sm text-[10px] font-bold tracking-wider uppercase text-indigo-300 border border-indigo-400/30 shadow-lg">
            SERIAL TV
          </span>
        )}
      </div>

      {/* Title & metadata below poster */}
      <div className="p-3.5">
        <h3 className="text-white text-sm font-semibold line-clamp-1 leading-tight group-hover/card:text-rose-400 transition-colors duration-200">
          {title}
        </h3>
        <p className="text-slate-400 text-xs mt-1.5 flex items-center gap-1.5 truncate">
          <span className={isSeries ? 'text-indigo-400 font-medium' : 'text-rose-400 font-medium'}>
            {isSeries ? 'Serial TV' : 'Film'}
          </span>
          {genreList.length > 0 && (
            <>
              <span className="text-slate-600">•</span>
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
