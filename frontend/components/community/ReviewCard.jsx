'use client';

import { useState } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import { Eye, FilmSlate, Heart, WarningCircle } from '@phosphor-icons/react';
import StarRating from './StarRating';
import {
  formatRelativeDate,
  getMediaHref,
  getUserInitials,
} from '@/lib/communityHelpers';

export default function ReviewCard({
  review,
  onToggleLike,
  showMedia = true,
}) {
  const [spoilerRevealed, setSpoilerRevealed] = useState(false);

  if (!review) return null;

  const authorUsername = review.author?.username || 'pengguna';
  const authorDisplay = review.author?.display_name || authorUsername;
  const initials = getUserInitials(authorDisplay || authorUsername);
  const mediaHref = getMediaHref(review.media_type, review.media_slug);
  const dateLabel = formatRelativeDate(review.watched_at || review.created_at);
  const isSpoilerHidden = Boolean(review.contains_spoiler) && !spoilerRevealed;
  const likeCount = Number(review.like_count) || 0;
  const likedByMe = Boolean(review.liked_by_me);

  return (
    <article className="group rounded-xl bg-[#14181c]/90 hover:bg-[#192026] border border-white/[0.08] p-4 transition-colors duration-200">
      <div className="flex gap-3.5">
        {/* Mini 2:3 Poster */}
        {showMedia && (
          <Link
            href={mediaHref}
            className="relative w-16 sm:w-[72px] shrink-0 aspect-[2/3] rounded-lg overflow-hidden bg-zinc-950 border border-white/[0.08] ring-1 ring-black/60 self-start transition-transform duration-200 hover:scale-[1.03]"
            aria-label={review.title || 'Lihat detail judul'}
          >
            {review.poster_url ? (
              <Image
                src={review.poster_url}
                alt={review.title || 'Poster'}
                fill
                sizes="72px"
                className="object-cover"
              />
            ) : (
              <div className="w-full h-full flex items-center justify-center bg-[#090a0f]">
                <FilmSlate
                  size={22}
                  weight="duotone"
                  className="text-zinc-600"
                  aria-hidden="true"
                />
              </div>
            )}
          </Link>
        )}

        {/* Review Content */}
        <div className="min-w-0 flex-1 flex flex-col">
          {/* Media title & release year */}
          {showMedia && review.title && (
            <div className="flex items-baseline gap-2 mb-1.5 min-w-0">
              <Link
                href={mediaHref}
                className="text-sm sm:text-[15px] font-bold text-white hover:text-[#fb7185] transition-colors line-clamp-1"
              >
                {review.title}
              </Link>
              {review.release_year > 0 && (
                <span className="text-xs text-zinc-500 font-medium shrink-0 tabular-nums">
                  {review.release_year}
                </span>
              )}
            </div>
          )}

          {/* Author row + rating + liked badge */}
          <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
            <Link
              href={`/u/${encodeURIComponent(authorUsername)}`}
              className="inline-flex items-center gap-2 group/author min-w-0"
            >
              <span className="w-6 h-6 rounded-full bg-gradient-to-br from-[#e11d48]/80 to-zinc-800 border border-white/15 flex items-center justify-center text-[10px] font-bold text-white shrink-0">
                {initials}
              </span>
              <span className="text-xs font-semibold text-zinc-200 group-hover/author:text-white transition-colors truncate">
                @{authorUsername}
              </span>
            </Link>

            {review.rating !== null && review.rating !== undefined && (
              <StarRating value={review.rating} size={14} readOnly />
            )}

            {review.liked && (
              <span
                className="inline-flex items-center text-[#fb7185]"
                title="Disukai penulis"
                aria-label="Disukai penulis"
              >
                <Heart size={14} weight="fill" aria-hidden="true" />
              </span>
            )}

            {dateLabel && (
              <span className="text-[11px] text-zinc-500 ml-auto shrink-0">
                {dateLabel}
              </span>
            )}
          </div>

          {/* Review text with spoiler guard */}
          {review.review_text && (
            <div className="relative mt-2.5">
              {isSpoilerHidden ? (
                <button
                  type="button"
                  onClick={() => setSpoilerRevealed(true)}
                  className="relative w-full text-left rounded-lg overflow-hidden border border-amber-500/20 bg-[#090a0f]/70 px-3 py-2.5 group/spoiler cursor-pointer transition-colors hover:border-amber-400/40"
                >
                  <p
                    className="text-sm text-zinc-300 leading-relaxed line-clamp-3 blur-sm select-none pointer-events-none opacity-45"
                    aria-hidden="true"
                  >
                    {review.review_text}
                  </p>
                  <div className="absolute inset-0 flex items-center justify-center gap-1.5 px-3 bg-black/45 backdrop-blur-[2px]">
                    <WarningCircle
                      size={15}
                      weight="fill"
                      className="text-amber-400 shrink-0"
                      aria-hidden="true"
                    />
                    <span className="text-xs font-medium text-amber-200 group-hover/spoiler:text-white transition-colors">
                      Mengandung spoiler — klik untuk menampilkan
                    </span>
                  </div>
                </button>
              ) : (
                <div className="space-y-1.5">
                  {review.contains_spoiler && (
                    <span className="inline-flex items-center gap-1 text-[10px] uppercase tracking-[0.12em] font-semibold text-amber-400/90">
                      <Eye size={12} aria-hidden="true" />
                      Spoiler ditampilkan
                    </span>
                  )}
                  <p className="text-sm text-zinc-300 leading-relaxed whitespace-pre-line break-words">
                    {review.review_text}
                  </p>
                </div>
              )}
            </div>
          )}

          {/* Footer: interactive review like button */}
          <div className="mt-3 pt-2.5 border-t border-white/[0.06] flex items-center justify-between gap-2">
            <button
              type="button"
              onClick={() => typeof onToggleLike === 'function' && onToggleLike(review)}
              disabled={typeof onToggleLike !== 'function'}
              aria-pressed={likedByMe}
              aria-label={likedByMe ? 'Batal sukai review' : 'Sukai review'}
              className={`inline-flex items-center gap-1.5 text-xs font-medium rounded-md px-2 py-1 -ml-2 transition-colors ${
                likedByMe
                  ? 'text-[#fb7185] bg-[#e11d48]/10 hover:bg-[#e11d48]/20'
                  : 'text-zinc-400 hover:text-zinc-200 hover:bg-white/[0.05]'
              } ${typeof onToggleLike !== 'function' ? 'cursor-default opacity-80' : 'cursor-pointer'}`}
            >
              <Heart
                size={14}
                weight={likedByMe ? 'fill' : 'regular'}
                className={likedByMe ? 'text-[#e11d48]' : 'text-zinc-400'}
                aria-hidden="true"
              />
              <span className="tabular-nums">
                {likeCount > 0 ? `${likeCount} suka` : 'Suka'}
              </span>
            </button>
          </div>
        </div>
      </div>
    </article>
  );
}
