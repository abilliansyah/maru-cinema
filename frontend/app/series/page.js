'use client';

import { Suspense, useCallback, useEffect, useMemo, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import SeriesCard from '@/components/SeriesCard';
import CatalogFilterBar from '@/components/CatalogFilterBar';
import { catalog, series } from '@/lib/api';
import {
  SERIES_SORT_OPTIONS,
  applyFilterPatch,
  buildCatalogQuery,
  parseCatalogSearchParams,
} from '@/lib/catalogFilters';
import { CaretLeft, CaretRight } from '@phosphor-icons/react';

function SeriesGridSkeleton() {
  return (
    <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
      {Array.from({ length: 24 }).map((_, i) => (
        <div key={i} className="rounded-lg overflow-hidden bg-[#14181c] border border-white/[0.08] animate-pulse">
          <div className="aspect-[2/3] bg-zinc-800" />
          <div className="p-3 space-y-2">
            <div className="h-3 bg-zinc-800 rounded w-4/5" />
            <div className="h-2.5 bg-zinc-800 rounded w-2/5" />
          </div>
        </div>
      ))}
    </div>
  );
}

function SeriesCatalogFallback() {
  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f] pt-16 pb-16">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div className="mb-8">
            <div className="h-8 w-40 rounded bg-zinc-800 animate-pulse" />
            <div className="h-4 w-64 rounded bg-zinc-800/70 mt-2 animate-pulse" />
          </div>
          <div className="h-28 rounded-lg bg-[#14181c] border border-white/[0.08] mb-6 animate-pulse" />
          <SeriesGridSkeleton />
        </div>
      </main>
      <Footer />
    </>
  );
}

function SeriesCatalogContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const state = useMemo(() => parseCatalogSearchParams(searchParams), [searchParams]);

  const [genres, setGenres] = useState([]);
  const [seriesList, setSeriesList] = useState([]);
  const [totalPages, setTotalPages] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [reloadKey, setReloadKey] = useState(0);
  const limit = 24;

  useEffect(() => {
    let active = true;
    catalog
      .genres('series')
      .then((res) => {
        if (!active) return;
        setGenres(Array.isArray(res) ? res : []);
      })
      .catch(() => {
        if (active) setGenres([]);
      });

    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    let active = true;
    let redirected = false;
    setLoading(true);
    setError('');

    series
      .listWithPagination({
        limit,
        page: state.page,
        genre: state.genre,
        year_from: state.yearFrom,
        year_to: state.yearTo,
        sort: state.sort,
      })
      .then((res) => {
        if (!active) return;
        const nextTotalPages = res.totalPages || 1;
        if (res.totalPages >= 1 && state.page > res.totalPages) {
          redirected = true;
          const next = applyFilterPatch(state, { page: res.totalPages });
          const qs = buildCatalogQuery(next);
          router.replace(qs ? `/series?${qs}` : '/series', { scroll: false });
          return;
        }
        setSeriesList(res.series || []);
        setTotalPages(nextTotalPages);
        setTotalCount(res.total || 0);
      })
      .catch((err) => {
        if (active) setError(err.message || 'Gagal memuat serial');
      })
      .finally(() => {
        if (active && !redirected) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [state, router, reloadKey]);

  const updateFilters = useCallback(
    (patch) => {
      const next = applyFilterPatch(state, patch);
      const qs = buildCatalogQuery(next);
      router.replace(qs ? `/series?${qs}` : '/series', { scroll: false });
    },
    [router, state]
  );

  const handleResetFilters = useCallback(() => {
    updateFilters({ genre: '', yearPreset: '', sort: '' });
  }, [updateFilters]);

  const handlePageChange = (newPage) => {
    const targetPage = Math.max(1, Math.min(totalPages, newPage));
    if (targetPage === state.page) return;
    updateFilters({ page: targetPage });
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
    let start = Math.max(2, state.page - 1);
    let end = Math.min(totalPages - 1, state.page + 1);
    if (state.page <= 3) {
      start = 2;
      end = 4;
    } else if (state.page >= totalPages - 2) {
      start = totalPages - 3;
      end = totalPages - 1;
    }
    if (start > 2) pages.push('ellipsis-1');
    for (let i = start; i <= end; i++) pages.push(i);
    if (end < totalPages - 1) pages.push('ellipsis-2');
    pages.push(totalPages);
    return pages;
  };

  const hasActiveFilter = Boolean(state.genre || state.yearFrom || state.yearTo || state.sort);
  const startRecord = (state.page - 1) * limit + 1;
  const endRecord = Math.min(state.page * limit, totalCount);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f] pt-16 pb-16">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8 py-8">

          {/* Page Header */}
          <div className="flex items-center justify-between mb-6 flex-wrap gap-3">
            <div>
              <h1 className="text-3xl font-bold text-white tracking-tight">Serial TV</h1>
              <p className="text-zinc-400 text-sm mt-1">Koleksi serial TV terbaik berkualitas HD</p>
            </div>
            {totalCount > 0 && seriesList.length > 0 && !loading && (
              <span className="inline-flex items-center gap-1 px-3 py-1.5 rounded-md bg-[#14181c] border border-white/[0.08] text-xs text-zinc-400 whitespace-nowrap tabular-nums">
                Menampilkan{' '}
                <span className="font-semibold text-rose-400">{startRecord}–{endRecord}</span>
                {' '}dari{' '}
                <span className="font-semibold text-white">{totalCount} serial</span>
              </span>
            )}
          </div>

          {/* Filter Bar */}
          <CatalogFilterBar
            genres={genres}
            selectedGenre={state.genre}
            selectedYearPreset={state.yearPreset}
            selectedSort={state.sort}
            sortOptions={SERIES_SORT_OPTIONS}
            hasActiveFilter={hasActiveFilter}
            onGenreChange={(slug) => updateFilters({ genre: slug })}
            onYearChange={(presetId) => updateFilters({ yearPreset: presetId })}
            onSortChange={(sort) => updateFilters({ sort })}
            onReset={handleResetFilters}
          />

          {/* Loading Skeleton */}
          {loading && <SeriesGridSkeleton />}

          {/* Error State */}
          {!loading && error && (
            <div className="py-20 text-center">
              <div className="max-w-sm mx-auto p-6 rounded-lg bg-[#14181c] border border-white/[0.08] text-zinc-400">
                <p className="font-semibold text-white mb-2">Terjadi Kesalahan</p>
                <p className="text-sm mb-5">{error}</p>
                <button
                  type="button"
                  onClick={() => setReloadKey((k) => k + 1)}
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
                <div className="py-20 text-center">
                  <div className="max-w-md mx-auto p-6 rounded-lg bg-[#14181c] border border-white/[0.08]">
                    <p className="text-lg font-semibold text-white mb-1">Tidak Ada Serial</p>
                    <p className="text-sm text-zinc-400">
                      {hasActiveFilter
                        ? 'Tidak ada serial TV yang cocok dengan filter ini.'
                        : 'Belum ada serial yang tersedia saat ini.'}
                    </p>
                    {hasActiveFilter && (
                      <button
                        type="button"
                        onClick={handleResetFilters}
                        className="mt-5 px-5 py-2 bg-[#e11d48] hover:bg-[#be123c] text-white rounded-md text-sm font-medium transition-colors"
                      >
                        Reset Filter
                      </button>
                    )}
                  </div>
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
                    type="button"
                    onClick={() => handlePageChange(state.page - 1)}
                    disabled={state.page <= 1}
                    className="flex items-center gap-1.5 px-4 py-2 rounded-md bg-[#14181c] border border-white/[0.08] text-sm font-medium text-zinc-300 hover:bg-zinc-800 hover:text-white disabled:opacity-30 disabled:cursor-not-allowed transition-colors duration-200"
                  >
                    <CaretLeft weight="bold" className="w-4 h-4" />
                    <span className="hidden sm:inline">Sebelumnya</span>
                  </button>

                  {/* Page Numbers */}
                  {getPageNumbers().map((p, idx) => {
                    if (typeof p === 'string') {
                      return (
                        <span key={`el-${idx}`} className="w-9 h-9 flex items-center justify-center text-zinc-600 select-none text-sm">
                          …
                        </span>
                      );
                    }
                    const isActive = p === state.page;
                    return (
                      <button
                        key={p}
                        type="button"
                        onClick={() => handlePageChange(p)}
                        className={`w-9 h-9 rounded-md text-sm font-semibold transition-colors duration-200 ${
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
                    type="button"
                    onClick={() => handlePageChange(state.page + 1)}
                    disabled={state.page >= totalPages}
                    className="flex items-center gap-1.5 px-4 py-2 rounded-md bg-[#14181c] border border-white/[0.08] text-sm font-medium text-zinc-300 hover:bg-zinc-800 hover:text-white disabled:opacity-30 disabled:cursor-not-allowed transition-colors duration-200"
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

export default function SeriesCatalogPage() {
  return (
    <Suspense fallback={<SeriesCatalogFallback />}>
      <SeriesCatalogContent />
    </Suspense>
  );
}
