'use client';

import { useRef } from 'react';
import Link from 'next/link';
import { CaretLeft, CaretRight, ArrowRight } from '@phosphor-icons/react';
import SeriesCard from './SeriesCard';

export default function SeriesRow({ title, items = [], loading = false }) {
  const scrollRef = useRef(null);
  const scroll = (dir) => scrollRef.current?.scrollBy({
    left: dir === 'left' ? -700 : 700,
    behavior: 'smooth',
  });

  if (!loading && items.length === 0) return null;

  return (
    <section className="py-6 bg-black">
      <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-10">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-base sm:text-lg font-bold text-white tracking-tight">{title}</h2>
          <Link
            href="/series"
            className="flex items-center gap-1 text-xs text-slate-400 hover:text-indigo-400 transition-colors"
          >
            Lihat Semua
            <ArrowRight weight="bold" className="w-3 h-3" />
          </Link>
        </div>

        {loading ? (
          <div className="flex gap-3 overflow-hidden">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="flex-shrink-0 w-32 sm:w-40 md:w-44 animate-pulse">
                <div className="aspect-[2/3] rounded-xl bg-zinc-900" />
                <div className="mt-2 h-3 bg-zinc-900 rounded w-4/5" />
              </div>
            ))}
          </div>
        ) : (
          <div className="relative group/row">
            <button
              onClick={() => scroll('left')}
              aria-label="Geser kiri"
              className="absolute left-0 top-1/2 -translate-y-1/2 -translate-x-3 z-20
                         w-9 h-9 rounded-full bg-black/90 border border-white/[0.1]
                         text-white flex items-center justify-center
                         opacity-0 group-hover/row:opacity-100 hover:bg-zinc-800
                         transition-all duration-200 hidden md:flex shadow-xl"
            >
              <CaretLeft weight="bold" className="w-4 h-4" />
            </button>
            <button
              onClick={() => scroll('right')}
              aria-label="Geser kanan"
              className="absolute right-0 top-1/2 -translate-y-1/2 translate-x-3 z-20
                         w-9 h-9 rounded-full bg-black/90 border border-white/[0.1]
                         text-white flex items-center justify-center
                         opacity-0 group-hover/row:opacity-100 hover:bg-zinc-800
                         transition-all duration-200 hidden md:flex shadow-xl"
            >
              <CaretRight weight="bold" className="w-4 h-4" />
            </button>
            <div
              ref={scrollRef}
              className="flex gap-3 overflow-x-auto"
              style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' }}
            >
              {items.map((item) => (
                <div key={item.slug} className="flex-shrink-0 w-32 sm:w-40 md:w-44">
                  <SeriesCard item={item} />
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </section>
  );
}
