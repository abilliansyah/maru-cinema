'use client';

import { useEffect, useState } from 'react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import SeriesCard from '@/components/SeriesCard';
import { series } from '@/lib/api';
import { CaretLeft, CaretRight } from '@phosphor-icons/react';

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
      <main className="min-h-screen bg-[#0b0c0f] pt-16 pb-16">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8 py-8">

          {/* Page Header */}
          <div className="flex items-center justify-between mb-8 flex-wrap gap-3">
            <div>
              <h1 className="text-3xl font-bold text-white tracking-tight">Serial TV</h1>
              <p className="text-zinc-400 text-sm mt-1">Koleksi serial TV terbaik berkualitas HD</p>
            </div>
            {totalCount > 0 && !loading && (
              <span className="inline-flex items-center gap-1 px-3 py-1 rounded-md bg-[#14181c] border border-white/[0.08] text-xs text-zinc-400 whitespace-nowrap tabular-nums">
                Menampilkan{' '}
                <span className="font-semibold text-rose-400">{startRecord}–{endRecord}</span>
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
                  className="px-5 py-2 bg-[#e11d48] hover:bg-[#be123c] text-white rounded-md text-sm font-medium transition-colors"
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
                            ? 'bg-[#e11d48] text-white'
                            : 'bg-[#14181c] border border-white/[0.08] text-zinc-400 hover:text-white hover:bg-zinc-800'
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
