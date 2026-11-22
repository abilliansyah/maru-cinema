'use client';

import { useEffect, useState } from 'react';
import Image from 'next/image';
import Link from 'next/link';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import { series } from '@/lib/api';
import {
  CaretLeft,
  CaretRight,
  Star,
  FilmSlate,
  Play,
} from '@phosphor-icons/react';

/* ─────────────────────────────────────────────
   SERIES CARD
───────────────────────────────────────────── */

function SeriesCard({ item }) {
  const poster = item.poster_url || item.poster_path || item.poster || item.image || null;
  const title = item.title || item.name || 'Untitled';
  const slug = item.slug || item.id;
  const seasons = item.number_of_seasons ?? item.total_seasons ?? item.seasons ?? null;
  const rating = item.vote_average ? parseFloat(item.vote_average).toFixed(1) : (item.rating ? parseFloat(item.rating).toFixed(1) : null);
  const firstAirYear = item.first_air_year || item.year || null;

  return (
    <Link
      href={`/series/${slug}`}
      className="group/card relative block overflow-hidden bg-zinc-900/50 rounded-lg border border-white/[0.08] cursor-pointer
                 transition-all duration-300 hover:scale-[1.03] hover:border-indigo-500/50 hover:shadow-2xl hover:shadow-indigo-950/40 hover:z-10
                 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
    >
      {/* Poster */}
      <div className="relative aspect-[2/3] overflow-hidden bg-zinc-950 rounded-t-lg">
        {poster ? (
          <Image
            src={poster}
            alt={title}
            fill
            sizes="(max-width: 640px) 33vw, (max-width: 1024px) 20vw, 14vw"
            className="object-cover transition-transform duration-500 group-hover/card:scale-108"
            unoptimized
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center">
            <FilmSlate weight="thin" className="w-10 h-10 text-zinc-600" aria-hidden="true" />
          </div>
        )}

        {/* Hover overlay */}
        <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/50 to-transparent opacity-0 group-hover/card:opacity-100 transition-opacity duration-300 flex items-center justify-center">
          <div className="p-3.5 rounded-full bg-gradient-to-tr from-indigo-600 to-rose-500 shadow-xl shadow-indigo-950/60 transform group-hover/card:scale-110 transition-transform duration-200">
            <Play weight="fill" className="w-5 h-5 text-white" aria-hidden="true" />
          </div>
        </div>

        {/* Rating badge — top left */}
        {rating && (
          <span className="absolute top-2 left-2 flex items-center gap-0.5 px-2 py-0.5 rounded-md bg-black/85 backdrop-blur-sm text-[11px] font-bold text-amber-400 border border-amber-400/30 shadow-lg">
            <Star weight="fill" className="w-3 h-3 text-amber-400" aria-hidden="true" />
            {rating}
          </span>
        )}

        {/* Season badge — top right */}
        {seasons !== null && (
          <span className="absolute top-2 right-2 px-2 py-0.5 rounded-md bg-black/85 backdrop-blur-sm text-[11px] font-semibold text-slate-200 border border-white/20 shadow-lg">
            S{seasons}
          </span>
        )}
      </div>

      {/* Title below poster */}
      <div className="p-3">
        <h3 className="text-white text-xs sm:text-sm font-semibold line-clamp-1 leading-snug group-hover/card:text-indigo-400 transition-colors duration-200">
          {title}
        </h3>
        {firstAirYear && (
          <p className="text-slate-400 text-xs mt-1 flex items-center gap-1.5 truncate">{firstAirYear}</p>
        )}
      </div>
    </Link>
  );
}

/* ─────────────────────────────────────────────
   PAGE
───────────────────────────────────────────── */

export default function SeriesCatalogPage() {
  const [seriesList, setSeriesList] = useState([]);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const limit = 24;

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError('');

    series
      .listWithPagination({ limit, page })
      .then((res) => {
        if (!active) return;
        setSeriesList(res.series || []);
        setTotalPages(res.totalPages || 1);
        setTotalCount(res.total || 0);
      })
      .catch((err) => {
        if (active) setError(err.message || 'Gagal memuat serial');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => { active = false; };
  }, [page]);

  const handlePageChange = (newPage) => {
    if (newPage < 1 || newPage > totalPages || newPage === page) return;
    setPage(newPage);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const getPageNumbers = () => {
    const pages = [];
    const maxButtons = 5;
    if (totalPages <= maxButtons + 2) {
      for (let i = 1; i <= totalPages; i++) pages.push(i);
      return pages;
    }
    pages.push(1);
    let start = Math.max(2, page - 1);
    let end = Math.min(totalPages - 1, page + 1);
    if (page <= 3) { start = 2; end = 4; }
    else if (page >= totalPages - 2) { start = totalPages - 3; end = totalPages - 1; }
    if (start > 2) pages.push('ellipsis-1');
    for (let i = start; i <= end; i++) pages.push(i);
    if (end < totalPages - 1) pages.push('ellipsis-2');
    pages.push(totalPages);
    return pages;
  };

  const startRecord = (page - 1) * limit + 1;
  const endRecord = Math.min(page * limit, totalCount);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black pt-14 pb-16">
        <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-10 py-8">

          {/* Page Header */}
          <div className="flex items-center justify-between mb-8">
            <div>
              <h1 className="text-3xl font-bold text-white tracking-tight">Serial TV</h1>
              <p className="text-slate-400 text-sm mt-1">Koleksi serial TV terbaik berkualitas HD</p>
            </div>
            {totalCount > 0 && !loading && (
              <span className="inline-flex items-center gap-1 px-3 py-1 rounded bg-zinc-900 border border-white/[0.06] text-xs text-slate-400 whitespace-nowrap">
                Menampilkan{' '}
                <span className="font-semibold text-[#E50914]">{startRecord}–{endRecord}</span>
                {' '}dari{' '}
                <span className="font-semibold text-white">{totalCount} serial</span>
              </span>
            )}
          </div>

          {/* Loading Skeleton */}
          {loading && (
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
              {Array.from({ length: 24 }).map((_, i) => (
                <div key={i} className="rounded overflow-hidden bg-zinc-900 border border-white/[0.04] animate-pulse">
                  <div className="aspect-[2/3] bg-zinc-800" />
                  <div className="p-2 space-y-1.5">
                    <div className="h-2.5 bg-zinc-800 rounded w-4/5" />
                    <div className="h-2.5 bg-zinc-800 rounded w-2/5" />
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* Error State */}
          {!loading && error && (
            <div className="py-20 text-center">
              <div className="max-w-sm mx-auto p-6 rounded bg-zinc-900 border border-white/[0.06] text-slate-400">
                <p className="font-semibold text-white mb-2">Terjadi Kesalahan</p>
                <p className="text-sm mb-5">{error}</p>
                <button
                  onClick={() => handlePageChange(page)}
                  className="px-5 py-2 bg-[#E50914] hover:bg-[#c4080f] text-white rounded text-sm font-medium transition-colors duration-200"
                >
                  Coba Lagi
                </button>
              </div>
            </div>
          )}

          {/* Series Grid + Pagination */}
          {!loading && !error && (
            <>
              {seriesList.length === 0 ? (
                <div className="py-20 text-center text-slate-500">
                  <p className="text-lg font-semibold text-white mb-1">Tidak Ada Serial</p>
                  <p className="text-sm">Belum ada serial yang tersedia saat ini.</p>
                </div>
              ) : (
                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
                  {seriesList.map((item) => (
                    <SeriesCard key={item.slug || item.id} item={item} />
                  ))}
                </div>
              )}

              {/* Pagination */}
              {totalPages > 1 && (
                <div className="mt-10 flex justify-center gap-2 flex-wrap">
                  {/* Prev */}
                  <button
                    onClick={() => handlePageChange(page - 1)}
                    disabled={page <= 1}
                    className="flex items-center gap-1.5 px-4 py-2 rounded bg-zinc-900 border border-white/[0.08] text-sm font-medium text-slate-300 hover:bg-zinc-800 hover:text-white disabled:opacity-30 disabled:cursor-not-allowed transition-colors duration-200"
                  >
                    <CaretLeft weight="bold" className="w-4 h-4" />
                    <span className="hidden sm:inline">Sebelumnya</span>
                  </button>

                  {/* Page Numbers */}
                  {getPageNumbers().map((p, idx) => {
                    if (typeof p === 'string') {
                      return (
                        <span key={`el-${idx}`} className="w-9 h-9 flex items-center justify-center text-slate-600 select-none text-sm">
                          …
                        </span>
                      );
                    }
                    const isActive = p === page;
                    return (
                      <button
                        key={p}
                        onClick={() => handlePageChange(p)}
                        className={`w-9 h-9 rounded text-sm font-semibold transition-colors duration-200 ${
                          isActive
                            ? 'bg-[#E50914] text-white'
                            : 'bg-zinc-900 border border-white/[0.08] text-slate-400 hover:text-white hover:bg-zinc-800'
                        }`}
                      >
                        {p}
                      </button>
                    );
                  })}

                  {/* Next */}
                  <button
                    onClick={() => handlePageChange(page + 1)}
                    disabled={page >= totalPages}
                    className="flex items-center gap-1.5 px-4 py-2 rounded bg-zinc-900 border border-white/[0.08] text-sm font-medium text-slate-300 hover:bg-zinc-800 hover:text-white disabled:opacity-30 disabled:cursor-not-allowed transition-colors duration-200"
                  >
                    <span className="hidden sm:inline">Selanjutnya</span>
                    <CaretRight weight="bold" className="w-4 h-4" />
                  </button>
                </div>
              )}
            </>
          )}

        </div>
      </main>
      <Footer />
    </>
  );
}
