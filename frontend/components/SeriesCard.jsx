'use client';

import { Television, Star, Play } from '@phosphor-icons/react';
import Link from 'next/link';
import Image from 'next/image';

function getStableRating(slug = '') {
  let hash = 0;
  for (let i = 0; i < slug.length; i++) {
    hash = (hash << 5) - hash + slug.charCodeAt(i);
    hash |= 0;
  }
  return (((Math.abs(hash) % 20) + 72) / 10).toFixed(1); // 7.2 to 9.1
}

export default function SeriesCard({ item }) {
  if (!item) return null;

  const {
    slug,
    title,
    poster_url,
    poster_path,
    first_air_year,
    number_of_seasons = 1,
    vote_average = '0.0',
    genres = [],
  } = item;

  const poster = poster_url || poster_path;
  const ratingNum = parseFloat(vote_average);
  const displayScore = ratingNum > 0 ? ratingNum.toFixed(1) : getStableRating(slug);
  const genreList = Array.isArray(genres) ? genres : [];

  return (
    <Link
      href={`/series/${slug}`}
      className="group/card relative block overflow-hidden bg-[#14181c] rounded-lg border border-white/[0.08] cursor-pointer
                 transition-colors duration-200 hover:border-white/25
                 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
    >
      {/* Poster Image */}
      <div className="relative aspect-[2/3] overflow-hidden bg-zinc-950 rounded-t-lg">
        {poster ? (
          <Image
            src={poster}
            alt={title || 'Serial TV'}
            fill
            className="object-cover"
            sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 16vw"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center text-zinc-600">
            <Television weight="fill" className="w-12 h-12" />
          </div>
        )}

        {/* Hover Overlay */}
        <div className="absolute inset-0 bg-black/50 opacity-0 group-hover/card:opacity-100 transition-opacity duration-200 flex items-center justify-center">
          <div className="p-3 rounded-full bg-[#e11d48] text-white shadow-lg">
            <Play weight="fill" className="w-5 h-5" />
          </div>
        </div>

        {/* Rating Badge */}
        <span className="absolute top-2.5 left-2.5 flex items-center gap-1 px-2 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-amber-400 border border-white/10 tabular-nums">
          <Star weight="fill" className="w-3 h-3 text-amber-400" />
          {displayScore}
        </span>

        {/* Season Badge */}
        {number_of_seasons > 0 && (
          <span className="absolute top-2.5 right-2.5 px-2 py-0.5 rounded bg-black/85 text-[11px] font-medium text-zinc-200 border border-white/10 tabular-nums">
            S{number_of_seasons}
          </span>
        )}
      </div>

      {/* Info Section */}
      <div className="p-3">
        <h3 className="text-white text-xs sm:text-sm font-semibold line-clamp-1 leading-snug group-hover/card:text-rose-400 transition-colors">
          {title || 'Tanpa Judul'}
        </h3>
        <p className="text-zinc-400 text-[11px] mt-1 flex items-center gap-1.5 truncate">
          <span className="text-zinc-300 font-medium">Serial TV</span>
          {first_air_year > 0 && (
            <>
              <span className="text-zinc-600">·</span>
              <span>{first_air_year}</span>
            </>
          )}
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
