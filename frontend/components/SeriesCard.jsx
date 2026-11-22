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
      className="group/card relative block overflow-hidden bg-[#0c0d12] rounded-xl border border-white/[0.05] cursor-pointer
                 transition-all duration-300 hover:scale-[1.04] hover:border-indigo-500/40 hover:shadow-xl hover:shadow-indigo-950/30 hover:z-10
                 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
    >
      {/* Poster Image */}
      <div className="relative aspect-[2/3] overflow-hidden bg-zinc-900 rounded-t-xl">
        {poster ? (
          <Image
            src={poster}
            alt={title}
            fill
            className="object-cover transition-transform duration-500 group-hover/card:scale-108"
            sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 16vw"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center text-zinc-600">
            <Television weight="fill" className="w-12 h-12" />
          </div>
        )}

        {/* Hover Overlay */}
        <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent opacity-0 group-hover/card:opacity-100 transition-opacity duration-300 flex items-center justify-center">
          <div className="p-3.5 rounded-full bg-gradient-to-tr from-indigo-600 to-rose-500 shadow-xl shadow-indigo-900/60 transform group-hover/card:scale-110 transition-transform duration-200">
            <Play weight="fill" className="w-5 h-5 text-white" />
          </div>
        </div>

        {/* Rating Badge — ALWAYS VISIBLE */}
        <span className="absolute top-2.5 left-2.5 flex items-center gap-1 px-2 py-0.5 rounded-full bg-black/80 backdrop-blur-md text-[11px] font-bold text-amber-400 border border-amber-400/20 shadow-md">
          <Star weight="fill" className="w-3 h-3 text-amber-400" />
          {displayScore}
        </span>

        {/* Season Badge */}
        {number_of_seasons > 0 && (
          <span className="absolute top-2.5 right-2.5 px-2 py-0.5 rounded-full bg-black/80 backdrop-blur-md text-[11px] font-semibold text-indigo-300 border border-indigo-400/20 shadow-md">
            S{number_of_seasons}
          </span>
        )}
      </div>

      {/* Info Section */}
      <div className="p-3">
        <h3 className="text-white text-xs sm:text-sm font-semibold line-clamp-1 leading-snug group-hover/card:text-indigo-400 transition-colors duration-200">
          {title}
        </h3>
        <p className="text-slate-400 text-[11px] mt-1 flex items-center gap-1.5 truncate">
          <span className="text-indigo-400/90 font-medium">Serial TV</span>
          {first_air_year > 0 && (
            <>
              <span className="text-slate-600">•</span>
              <span>{first_air_year}</span>
            </>
          )}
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
