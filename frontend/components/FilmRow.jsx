'use client';

import { useRef } from 'react';
import { CaretLeft, CaretRight, ArrowRight } from '@phosphor-icons/react';
import Link from 'next/link';
import FilmCard from './FilmCard';

const SCROLL_PX = 700;

// ── Skeleton item ─────────────────────────────────────────────────────────────
function RowSkeleton() {
  return (
    <div className="flex gap-3 overflow-hidden">
      {Array.from({ length: 8 }).map((_, i) => (
        <div key={i} className="flex-shrink-0 w-32 sm:w-40 md:w-44 animate-pulse">
          <div className="aspect-[2/3] rounded bg-zinc-900" />
          <div className="mt-2 h-3 bg-zinc-900 rounded w-4/5" />
          <div className="mt-1 h-2 bg-zinc-900 rounded w-2/5" />
        </div>
      ))}
    </div>
  );
}

export default function FilmRow({ title, films = [], loading = false, viewAllHref }) {
  const scrollRef = useRef(null);

  const scroll = (dir) => {
    scrollRef.current?.scrollBy({
      left: dir === 'left' ? -SCROLL_PX : SCROLL_PX,
      behavior: 'smooth',
    });
  };

  if (!loading && films.length === 0) return null;

  return (
    <section className="py-7 bg-[#07080b]">
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">

        {/* Section header — MARU cinema: clean typography with accent bar */}
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center gap-2.5">
            <span className="w-1.5 h-5 rounded-full bg-gradient-to-b from-rose-500 to-amber-400" />
            <h2 className="text-base sm:text-lg font-bold text-white tracking-tight">
              {title}
            </h2>
          </div>
          {viewAllHref && !loading && (
            <Link
              href={viewAllHref}
              className="flex items-center gap-1.5 text-xs font-medium text-slate-400 hover:text-rose-400 transition-colors duration-150"
            >
              Lihat Semua
              <ArrowRight weight="bold" className="w-3 h-3" />
            </Link>
          )}
        </div>

        {/* Loading skeleton */}
        {loading ? (
          <RowSkeleton />
        ) : (
          <div className="relative group/row">
            {/* Left arrow */}
            <button
              onClick={() => scroll('left')}
              aria-label="Geser kiri"
              className="absolute left-0 top-1/2 -translate-y-1/2 -translate-x-3 z-20
                         w-9 h-9 rounded-full bg-[#0c0d12]/90 border border-white/[0.12]
                         text-white flex items-center justify-center
                         opacity-0 group-hover/row:opacity-100 hover:bg-rose-950/80 hover:border-rose-500/50
                         transition-all duration-200 hidden md:flex shadow-xl"
            >
              <CaretLeft weight="bold" className="w-4 h-4" aria-hidden="true" />
            </button>

            {/* Right arrow */}
            <button
              onClick={() => scroll('right')}
              aria-label="Geser kanan"
              className="absolute right-0 top-1/2 -translate-y-1/2 translate-x-3 z-20
                         w-9 h-9 rounded-full bg-[#0c0d12]/90 border border-white/[0.12]
                         text-white flex items-center justify-center
                         opacity-0 group-hover/row:opacity-100 hover:bg-rose-950/80 hover:border-rose-500/50
                         transition-all duration-200 hidden md:flex shadow-xl"
            >
              <CaretRight weight="bold" className="w-4 h-4" aria-hidden="true" />
            </button>

            {/* Fade edges */}
            <div className="pointer-events-none absolute left-0 inset-y-0 w-8 bg-gradient-to-r from-[#07080b] to-transparent z-10 hidden md:block" aria-hidden="true" />
            <div className="pointer-events-none absolute right-0 inset-y-0 w-8 bg-gradient-to-l from-[#07080b] to-transparent z-10 hidden md:block" aria-hidden="true" />

            {/* Scrollable row */}
            <div
              ref={scrollRef}
              className="flex gap-3 overflow-x-auto"
              style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' }}
            >
              {films.map((film) => (
                <div key={film.slug} className="flex-shrink-0 w-32 sm:w-40 md:w-44">
                  <FilmCard film={film} />
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </section>
  );
}
