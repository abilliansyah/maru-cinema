'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { BookmarkSimple, Play } from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import FilmCard from '@/components/FilmCard';
import { useAuth } from '@/hooks/useAuth';
import { watchlist } from '@/lib/api';

/* ─── Skeleton ─────────────────────────────────────────────────────────── */
function WatchlistSkeleton() {
  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f] pt-20 pb-16">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">
          {/* Header skeleton */}
          <div className="mb-6">
            <div className="h-6 w-40 bg-zinc-800 rounded animate-pulse" />
          </div>
          {/* Grid skeleton */}
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
            {Array.from({ length: 12 }).map((_, i) => (
              <div key={i} className="bg-zinc-900 animate-pulse rounded overflow-hidden">
                <div className="aspect-[2/3] bg-zinc-800" />
                <div className="p-2 space-y-1.5">
                  <div className="h-3 bg-zinc-800 rounded w-4/5" />
                  <div className="h-3 bg-zinc-800 rounded w-3/5" />
                </div>
              </div>
            ))}
          </div>
        </div>
      </main>
    </>
  );
}

/* ─── Empty State ───────────────────────────────────────────────────────── */
function EmptyWatchlist() {
  return (
    <div className="flex flex-col items-center justify-center py-24 text-center gap-5">
      <div className="w-20 h-20 rounded-full bg-zinc-900 border border-white/[0.06] flex items-center justify-center">
        <BookmarkSimple weight="thin" className="w-10 h-10 text-zinc-600" />
      </div>
      <div>
        <h2 className="text-lg font-bold text-white mb-1">Daftar tonton kosong</h2>
        <p className="text-slate-400 text-sm max-w-xs mx-auto leading-relaxed">
          Mulai tambahkan film favorit ke daftar tonton agar mudah diakses nanti.
        </p>
      </div>
      <Link
        href="/"
        className="inline-flex items-center gap-2 px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors"
      >
        <Play weight="fill" className="w-4 h-4" />
        Jelajahi Film
      </Link>
    </div>
  );
}

/* ─── Main Page ─────────────────────────────────────────────────────────── */
export default function WatchlistPage() {
  const router = useRouter();
  const { isAuthenticated, loading: authLoading } = useAuth();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!authLoading && !isAuthenticated) {
      router.push('/login?redirect=/watchlist');
    }
  }, [isAuthenticated, authLoading, router]);

  useEffect(() => {
    if (!isAuthenticated) {
      setItems([]);
      setLoading(false);
      return;
    }

    let active = true;
    async function loadWatchlist() {
      try {
        setLoading(true);
        setError(null);
        const [filmsData, seriesData] = await Promise.all([
          watchlist.list(),
          watchlist.listSeries().catch(() => []),
        ]);

        const normalizedFilms = Array.isArray(filmsData) ? filmsData : [];
        const normalizedSeries = (Array.isArray(seriesData) ? seriesData : []).map((s) => ({
          ...s,
          type: 'series',
          poster_url: s.poster_path || s.poster_url,
          release_year: s.first_air_year || s.release_year,
        }));

        if (active) {
          setItems([...normalizedFilms, ...normalizedSeries]);
        }
      } catch (err) {
        if (active) {
          setError(err.message || 'Gagal memuat daftar tonton');
        }
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    loadWatchlist();
    return () => {
      active = false;
    };
  }, [isAuthenticated]);

  if (authLoading || loading) return <WatchlistSkeleton />;

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f] pt-20 pb-16">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">
          {/* ── Header ──────────────────────────────────────────────── */}
          <div className="mb-6 flex items-center gap-3">
            <h1 className="text-xl font-bold text-white">Daftar Tonton</h1>
            {items.length > 0 && (
              <span className="px-2 py-0.5 rounded bg-zinc-800 border border-white/[0.06] text-slate-400 text-xs font-semibold">
                {items.length}
              </span>
            )}
          </div>

          {/* Error */}
          {error && (
            <div className="mb-6 p-3 rounded bg-red-950/40 border border-red-800/40 text-red-400 text-sm">
              {error}
            </div>
          )}

          {/* ── Content ─────────────────────────────────────────────── */}
          {items.length === 0 ? (
            <EmptyWatchlist />
          ) : (
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">
              {items.map((item) => (
                <FilmCard key={`${item.type || 'film'}-${item.slug}`} film={item} />
              ))}
            </div>
          )}
        </div>
      </main>
      <Footer />
    </>
  );
}
