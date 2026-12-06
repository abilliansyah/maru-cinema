'use client';

import { Suspense, useEffect, useState, useRef } from 'react';
import { useSearchParams, useRouter } from 'next/navigation';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import FilmCard from '@/components/FilmCard';
import { catalog, series as seriesApi } from '@/lib/api';
import { MagnifyingGlass, ArrowRight, X } from '@phosphor-icons/react';

// ── Skeleton card ─────────────────────────────────────────────────────────────
function SkeletonCard() {
  return (
    <div className="overflow-hidden bg-zinc-900/60 rounded-xl border border-white/[0.06] animate-pulse">
      <div className="aspect-[2/3] bg-zinc-800/80" />
      <div className="p-3 space-y-2">
        <div className="h-3.5 bg-zinc-800 rounded w-4/5" />
        <div className="h-2.5 bg-zinc-800 rounded w-2/5" />
      </div>
    </div>
  );
}

// ── Empty / idle state ────────────────────────────────────────────────────────
function EmptyState({ query, onSuggestClick }) {
  const suggestions = ['Inception', 'The Odyssey', 'Spider-Man', 'Barbie', 'Avengers'];
  return (
    <div className="flex flex-col items-center justify-center py-24 text-center max-w-md mx-auto">
      <div className="p-5 rounded-full bg-zinc-900/80 border border-white/[0.08] mb-5 shadow-xl">
        <MagnifyingGlass weight="thin" className="w-12 h-12 text-rose-500" />
      </div>
      <h2 className="text-xl font-bold text-white mb-2 font-cinematic tracking-wide">
        {query ? `Tidak ada hasil untuk "${query}"` : 'Cari Film & Serial TV'}
      </h2>
      <p className="text-slate-400 text-sm mb-6 leading-relaxed">
        {query
          ? 'Coba gunakan kata prediksi lain atau periksa ejaan judul film.'
          : 'Ketik judul atau potongan kata (seperti "ince" untuk Inception).'}
      </p>

      {/* Populer suggestions */}
      <div className="w-full">
        <p className="text-xs font-semibold text-slate-500 uppercase tracking-wider mb-3">
          Coba kata kunci populer:
        </p>
        <div className="flex flex-wrap justify-center gap-2">
          {suggestions.map((s) => (
            <button
              key={s}
              onClick={() => onSuggestClick(s)}
              className="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-rose-500/20 hover:border-rose-500/40 border border-white/[0.08] text-xs font-medium text-slate-300 hover:text-white transition-all hover:scale-105"
            >
              🔍 {s}
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}

function SearchContent() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const initialQuery = searchParams.get('q')?.trim() || '';

  const [inputVal, setInputVal] = useState(initialQuery);
  const [query, setQuery] = useState(initialQuery);
  const [films, setFilms] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Sync state if URL query changes
  useEffect(() => {
    const q = searchParams.get('q')?.trim() || '';
    setQuery(q);
    setInputVal(q);
  }, [searchParams]);

  useEffect(() => {
    let active = true;
    if (query.length < 2) {
      setFilms([]);
      setLoading(false);
      setError('');
      return () => { active = false; };
    }

    setLoading(true);
    setError('');
    Promise.all([
      catalog.search(query),
      seriesApi.list({ q: query, limit: 20 }).catch(() => []),
    ])
      .then(([filmRes, seriesRes]) => {
        if (!active) return;
        const filmItems = (Array.isArray(filmRes) ? filmRes : []).map((f) => ({
          ...f,
          type: 'film',
        }));
        const rawSeries = Array.isArray(seriesRes) ? seriesRes : seriesRes?.series || [];
        const seriesItems = rawSeries.map((s) => ({
          ...s,
          type: 'series',
          poster_url: s.poster_path || s.poster_url,
          release_year: s.first_air_year || s.release_year,
        }));
        setFilms([...filmItems, ...seriesItems]);
      })
      .catch((err) => { if (active) setError(err.message || 'Gagal mencari film & serial.'); })
      .finally(() => { if (active) setLoading(false); });

    return () => { active = false; };
  }, [query]);

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!inputVal.trim()) return;
    router.push(`/search?q=${encodeURIComponent(inputVal.trim())}`);
  };

  const handleSelectSuggestion = (sug) => {
    setInputVal(sug);
    router.push(`/search?q=${encodeURIComponent(sug)}`);
  };

  // Extract distinct prediction suggestions from top matching films
  const topMatch = films.length > 0 ? films[0] : null;
  const isPrefixMatch = topMatch && topMatch.title.toLowerCase().startsWith(query.toLowerCase()) && topMatch.title.toLowerCase() !== query.toLowerCase();

  const predictionSuggestions = Array.from(
    new Set(
      films
        .map((f) => f.title)
        .filter((t) => t && t.toLowerCase() !== query.toLowerCase())
        .slice(0, 5)
    )
  );

  const hasResults = !loading && !error && films.length > 0;
  const showEmpty  = !loading && !error && (query.length < 2 || films.length === 0);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#07080b] pb-20 pt-20">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-10">

          {/* Search bar on page */}
          <div className="max-w-2xl mx-auto mb-8 pt-4">
            <form onSubmit={handleSubmit} className="relative flex items-center">
              <MagnifyingGlass weight="bold" className="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-rose-500 pointer-events-none" />
              <input
                type="text"
                value={inputVal}
                onChange={(e) => setInputVal(e.target.value)}
                placeholder="Cari film, serial (contoh: ince untuk Inception)..."
                className="w-full pl-12 pr-28 py-3.5 bg-zinc-900/90 border border-white/[0.12] rounded-full text-base text-white placeholder-slate-500 focus:outline-none focus:border-rose-500 focus:ring-2 focus:ring-rose-500/40 shadow-2xl transition-all"
              />
              {inputVal && (
                <button
                  type="button"
                  onClick={() => setInputVal('')}
                  className="absolute right-20 top-1/2 -translate-y-1/2 p-1 text-slate-400 hover:text-white"
                >
                  <X weight="bold" className="w-4 h-4" />
                </button>
              )}
              <button
                type="submit"
                className="absolute right-2 top-1/2 -translate-y-1/2 px-5 py-2 rounded-full bg-gradient-to-r from-rose-600 to-amber-500 hover:from-rose-500 hover:to-amber-400 text-white text-xs font-bold transition-all shadow-md"
              >
                Cari
              </button>
            </form>
          </div>

          {/* Title & Prediction Bar */}
          {query && (
            <div className="mb-6">
              <div className="flex items-center justify-between flex-wrap gap-2 mb-3">
                <h1 className="text-xl sm:text-2xl font-bold text-white flex items-center gap-2">
                  <span className="w-1.5 h-6 rounded-full bg-gradient-to-b from-rose-500 to-amber-400" />
                  <span>Hasil Pencarian:</span>
                  <span className="text-rose-400 font-black">&ldquo;{query}&rdquo;</span>
                </h1>
                {hasResults && (
                  <span className="px-3.5 py-1 rounded-full bg-zinc-900/90 border border-white/[0.08] text-xs font-semibold text-slate-300">
                    {films.length} hasil Film &amp; Serial TV ditemukan
                  </span>
                )}
              </div>

              {/* Prediksi kata pencarian selanjutnya */}
              {predictionSuggestions.length > 0 && (
                <div className="p-3.5 sm:p-4 rounded-2xl bg-gradient-to-r from-rose-950/40 via-zinc-900/60 to-zinc-900/30 border border-rose-500/20 backdrop-blur-md flex flex-wrap items-center gap-2.5 sm:gap-3">
                  <div className="flex items-center gap-1.5 text-rose-400 text-xs sm:text-sm font-bold">
                    <span>Prediksi Kata Kunci Selanjutnya:</span>
                  </div>

                  <div className="flex flex-wrap items-center gap-2">
                    {predictionSuggestions.map((sug) => {
                      const isTop = topMatch && topMatch.title === sug;
                      return (
                        <button
                          key={sug}
                          onClick={() => handleSelectSuggestion(sug)}
                          className={`flex items-center gap-1.5 px-3.5 py-1 rounded-full text-xs font-semibold transition-all hover:scale-105 ${
                            isTop
                              ? 'bg-rose-500 text-white shadow-md shadow-rose-600/40 border border-rose-400'
                              : 'bg-white/[0.06] hover:bg-white/[0.12] border border-white/[0.1] text-slate-200'
                          }`}
                        >
                          <MagnifyingGlass weight="bold" className={`w-3 h-3 ${isTop ? 'text-white' : 'text-rose-400'}`} />
                          <span>{sug}</span>
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Error notice */}
          {error && (
            <div className="py-12 text-center">
              <p className="text-red-400 text-sm">{error}</p>
            </div>
          )}

          {/* Loading skeleton */}
          {loading && (
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
              {Array.from({ length: 12 }).map((_, i) => <SkeletonCard key={i} />)}
            </div>
          )}

          {/* Results grid */}
          {hasResults && (
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
              {films.map((film) => (
                <FilmCard key={`${film.type || 'film'}-${film.slug}`} film={film} />
              ))}
            </div>
          )}

          {/* Empty / idle state */}
          {showEmpty && <EmptyState query={query} onSuggestClick={handleSelectSuggestion} />}

        </div>
      </main>
      <Footer />
    </>
  );
}

export default function SearchPage() {
  return (
    <Suspense
      fallback={
        <>
          <Navbar />
          <main className="min-h-screen bg-[#07080b] pb-20 pt-20">
            <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-10">
              <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4 pt-16">
                {Array.from({ length: 12 }).map((_, i) => <SkeletonCard key={i} />)}
              </div>
            </div>
          </main>
          <Footer />
        </>
      }
    >
      <SearchContent />
    </Suspense>
  );
}
