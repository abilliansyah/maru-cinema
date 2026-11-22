'use client';

import Link from 'next/link';
import { ArrowRight } from '@phosphor-icons/react';
import FilmCard from './FilmCard';

function CardSkeleton() {
  return (
    <div className="overflow-hidden bg-zinc-900 rounded animate-pulse">
      <div className="aspect-[2/3] bg-zinc-800" />
      <div className="p-2 space-y-1.5">
        <div className="h-3 bg-zinc-800 rounded w-4/5" />
        <div className="h-2.5 bg-zinc-800 rounded w-2/5" />
      </div>
    </div>
  );
}

export default function FilmGrid({
  title,
  films = [],
  showAll = false,
  loading = false,
  viewAllHref = '/films',
}) {
  const displayFilms = showAll ? films : films.slice(0, 18);

  return (
    <section className="py-7 bg-[#07080b]">
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">

        {/* Header */}
        {title && (
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2.5">
              <span className="w-1.5 h-5 rounded-full bg-gradient-to-b from-rose-500 to-amber-400" />
              <h2 className="text-base sm:text-lg font-bold text-white tracking-tight">{title}</h2>
            </div>
            {!showAll && !loading && films.length > 18 && (
              <Link
                href={viewAllHref}
                className="flex items-center gap-1.5 text-xs font-medium text-slate-400 hover:text-rose-400 transition-colors duration-150"
              >
                Lihat Semua
                <ArrowRight weight="bold" className="w-3 h-3" aria-hidden="true" />
              </Link>
            )}
          </div>
        )}

        {/* Grid — 3 kolom mobile, sampai 7 desktop */}
        <div className="grid grid-cols-3 sm:grid-cols-4 md:grid-cols-5 lg:grid-cols-6 xl:grid-cols-7 gap-2 sm:gap-3">
          {loading
            ? Array.from({ length: 18 }).map((_, i) => <CardSkeleton key={i} />)
            : displayFilms.length > 0
              ? displayFilms.map((film) => <FilmCard key={film.slug} film={film} />)
              : (
                <div className="col-span-full text-center py-16 text-slate-600 text-sm">
                  Belum ada film tersedia
                </div>
              )
          }
        </div>

      </div>
    </section>
  );
}
