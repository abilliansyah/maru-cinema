'use client';

import { useCallback, useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Image from 'next/image';
import Link from 'next/link';
import {
  Play,
  BookmarkSimple,
  ShareNetwork,
  Star,
  Clock,
  Calendar,
  ArrowLeft,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import { catalog, logs } from '@/lib/api';
import { useAuth } from '@/hooks/useAuth';
import { useWatchlist } from '@/hooks/useWatchlist';
import MediaActionBar from '@/components/community/MediaActionBar';
import CommunityReviewsSection from '@/components/community/CommunityReviewsSection';

/* ─── Skeleton ─────────────────────────────────────────────────────────── */
function FilmDetailSkeleton() {
  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black">
        {/* Backdrop skeleton */}
        <div className="relative h-[55vh] bg-zinc-900 animate-pulse" />

        <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-8 -mt-32 relative z-10 pb-16">
          <div className="flex flex-col sm:flex-row gap-6">
            {/* Poster skeleton */}
            <div className="w-36 sm:w-48 shrink-0 aspect-[2/3] rounded bg-zinc-800 animate-pulse" />

            {/* Info skeleton */}
            <div className="flex flex-col justify-end gap-3 flex-1 pb-2">
              <div className="h-9 bg-zinc-800 rounded animate-pulse w-3/4" />
              <div className="h-5 bg-zinc-800 rounded animate-pulse w-1/2" />
              <div className="flex gap-2">
                {[1, 2, 3].map((i) => (
                  <div key={i} className="h-6 w-16 bg-zinc-800 rounded animate-pulse" />
                ))}
              </div>
              <div className="space-y-2 mt-1">
                <div className="h-3.5 bg-zinc-800 rounded animate-pulse w-full" />
                <div className="h-3.5 bg-zinc-800 rounded animate-pulse w-5/6" />
                <div className="h-3.5 bg-zinc-800 rounded animate-pulse w-4/6" />
                <div className="h-3.5 bg-zinc-800 rounded animate-pulse w-3/6" />
              </div>
              <div className="flex gap-3 mt-2">
                <div className="h-11 w-40 bg-zinc-800 rounded animate-pulse" />
                <div className="h-11 w-36 bg-zinc-800 rounded animate-pulse" />
              </div>
            </div>
          </div>
        </div>
      </main>
    </>
  );
}

function formatDuration(runtimeMin) {
  if (!runtimeMin || runtimeMin <= 0) return '';
  const hours = Math.floor(runtimeMin / 60);
  const minutes = runtimeMin % 60;
  if (hours > 0 && minutes > 0) return `${hours} jam ${minutes} mnt`;
  if (hours > 0) return `${hours} jam`;
  return `${minutes} mnt`;
}

/* ─── Main Page ─────────────────────────────────────────────────────────── */
export default function FilmDetailPage() {
  const params = useParams();
  const router = useRouter();
  const { isAuthenticated } = useAuth();
  const { isInWatchlist, addToWatchlist, removeFromWatchlist } = useWatchlist();

  const [film, setFilm] = useState(null);
  const [tmdb, setTmdb] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [watchlistLoading, setWatchlistLoading] = useState(false);
  const [communityStats, setCommunityStats] = useState(null);
  const [communityRefreshKey, setCommunityRefreshKey] = useState(0);
  const [logModalOpen, setLogModalOpen] = useState(false);

  const fetchCommunityStats = useCallback(async () => {
    if (!params.slug) return;
    try {
      const stats = await logs.getCommunity('film', params.slug);
      setCommunityStats(stats);
    } catch {
      // Community stats are non-blocking for film detail rendering
    }
  }, [params.slug]);

  const refreshCommunity = useCallback(async () => {
    await fetchCommunityStats();
    setCommunityRefreshKey((k) => k + 1);
  }, [fetchCommunityStats]);

  useEffect(() => {
    async function fetchFilm() {
      try {
        setLoading(true);
        setError(null);
        const data = await catalog.getBySlug(params.slug);
        setFilm(data);

        // Fetch TMDB rating & logo
        if (data?.title) {
          fetch(`/api/tmdb?title=${encodeURIComponent(data.title)}&year=${data.release_year || ''}&type=movie`)
            .then((r) => (r.ok ? r.json() : null))
            .then((t) => { if (t) setTmdb(t); })
            .catch(() => {});
        }
      } catch (err) {
        setError(err.message);
      } finally {
        setLoading(false);
      }
    }

    if (params.slug) {
      fetchFilm();
    }
  }, [params.slug]);

  useEffect(() => {
    if (params.slug) {
      fetchCommunityStats();
    }
  }, [params.slug, isAuthenticated, fetchCommunityStats]);

  const handleWatchlistToggle = async () => {
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }

    try {
      setWatchlistLoading(true);
      if (isInWatchlist(film.slug)) {
        await removeFromWatchlist(film.slug);
      } else {
        await addToWatchlist(film.slug);
      }
    } catch (err) {
      console.error('Failed to toggle watchlist:', err);
    } finally {
      setWatchlistLoading(false);
    }
  };

  if (loading) return <FilmDetailSkeleton />;

  if (error || !film) {
    return (
      <>
        <Navbar />
        <main className="min-h-screen bg-black flex items-center justify-center px-4">
          <div className="text-center max-w-md">
            <div className="w-16 h-16 rounded-full bg-zinc-900 border border-white/[0.06] flex items-center justify-center mx-auto mb-5">
              <Play weight="fill" className="w-7 h-7 text-zinc-600" />
            </div>
            <h2 className="text-xl font-bold text-white mb-2">Film Tidak Ditemukan</h2>
            <p className="text-slate-400 text-sm mb-6">{error || 'Film yang Anda cari tidak tersedia.'}</p>
            <Link
              href="/"
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded bg-[#E50914] hover:bg-red-500 text-white font-semibold text-sm transition-colors duration-200"
            >
              <ArrowLeft weight="bold" className="w-4 h-4" />
              Kembali ke Beranda
            </Link>
          </div>
        </main>
        <Footer />
      </>
    );
  }

  const inWatchlist = isInWatchlist(film.slug);
  const backdropSrc = film.poster_url || film.poster_path || null;

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black">
        {/* ── Hero / Backdrop ──────────────────────────────────────── */}
        <div className="relative h-[60vh] overflow-hidden">
          {/* Blurred background image - Lebih terang */}
          {backdropSrc && (
            <Image
              src={backdropSrc}
              alt={film.title}
              fill
              className="object-cover object-top opacity-70 blur-sm scale-110"
              priority
            />
          )}

          {/* Gradient overlays - IDLIX style (lebih terang) */}
          <div className="absolute inset-0 bg-gradient-to-t from-black via-black/50 to-transparent" />
          <div className="absolute inset-0 bg-gradient-to-r from-black/85 via-black/60 to-transparent" />
        </div>

        {/* ── Content (overlapping the backdrop) ───────────────────── */}
        <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-8 -mt-36 relative z-10 pb-16">
          <div className="flex flex-col sm:flex-row gap-6 items-start sm:items-end">
            {/* ── Poster ── */}
            <div className="w-36 sm:w-48 shrink-0 aspect-[2/3] rounded overflow-hidden shadow-2xl border border-white/[0.06] relative">
              {backdropSrc ? (
                <Image
                  src={backdropSrc}
                  alt={film.title}
                  fill
                  className="object-cover"
                  priority
                />
              ) : (
                <div className="w-full h-full bg-zinc-800 flex items-center justify-center">
                  <Play weight="fill" className="w-10 h-10 text-zinc-600" />
                </div>
              )}
            </div>

            {/* ── Film Info ── */}
            <div className="flex flex-col gap-2.5 flex-1">
              {/* Category Badge — No emoji */}
              <div className="flex items-center gap-2 mb-1">
                <span className="inline-flex items-center px-3 py-1 rounded-full bg-rose-500/20 text-rose-300 border border-rose-500/30 text-[11px] font-bold tracking-widest uppercase shadow-sm">
                  FILM
                </span>
              </div>

              {/* Tagline */}
              {tmdb?.tagline && (
                <p className="italic font-serif text-slate-300 text-xs sm:text-sm tracking-wide drop-shadow">
                  {tmdb.tagline}
                </p>
              )}

              {/* Title / Logo TMDB */}
              {tmdb?.logoUrl ? (
                <div className="my-1">
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img
                    src={tmdb.logoUrl}
                    alt={film.title}
                    className="max-h-20 sm:max-h-24 max-w-[280px] sm:max-w-[360px] object-contain object-left filter drop-shadow-[0_4px_16px_rgba(0,0,0,0.9)]"
                  />
                </div>
              ) : (
                <h1 className="font-cinematic text-3xl sm:text-4xl font-black text-white tracking-[0.1em] uppercase leading-tight drop-shadow">
                  {film.title}
                </h1>
              )}

              {/* Meta row */}
              <div className="flex flex-wrap items-center gap-3 text-slate-300 text-xs sm:text-sm font-medium">
                {(tmdb?.rating || film.vote_average > 0) && (
                  <span className="flex items-center gap-1 text-amber-400 font-bold px-2 py-0.5 rounded-full bg-amber-400/10 border border-amber-400/20">
                    <Star weight="fill" className="w-3.5 h-3.5 text-amber-400" />
                    {(tmdb?.rating || (typeof film.vote_average === 'number' ? film.vote_average.toFixed(1) : film.vote_average))}
                  </span>
                )}
                {film.release_year && (
                  <span className="flex items-center gap-1 text-slate-300 font-semibold">
                    <Calendar weight="bold" className="w-4 h-4" />
                    {film.release_year}
                  </span>
                )}
                {film.runtime_min > 0 && (
                  <span className="flex items-center gap-1 text-slate-300">
                    <Clock weight="bold" className="w-4 h-4" />
                    {formatDuration(film.runtime_min) || `${film.runtime_min} menit`}
                  </span>
                )}
              </div>

              {/* Genre chips */}
              {film.genres && film.genres.length > 0 && (
                <div className="flex flex-wrap gap-1.5">
                  {film.genres.map((genre) => (
                    <span
                      key={genre}
                      className="bg-white/[0.05] border border-white/[0.08] text-xs text-slate-300 px-3 py-1 rounded-full backdrop-blur-sm"
                    >
                      {genre}
                    </span>
                  ))}
                </div>
              )}

              {/* Synopsis */}
              {film.synopsis && (
                <p className="text-slate-300 text-sm leading-relaxed line-clamp-4 max-w-2xl">
                  {film.synopsis}
                </p>
              )}

              {/* CTA Buttons */}
              <div className="flex flex-wrap gap-3 pt-2">
                {/* Tonton Sekarang */}
                <Link
                  href={`/watch/${film.slug}`}
                  className="inline-flex items-center gap-2 px-7 py-3 rounded-full bg-gradient-to-r from-rose-600 via-rose-500 to-amber-500 hover:from-rose-500 hover:to-amber-400 text-white font-bold text-sm transition-all duration-200 hover:scale-105 active:scale-95 shadow-xl shadow-rose-900/40"
                >
                  <Play weight="fill" className="w-4 h-4" />
                  Tonton Sekarang
                </Link>

                {/* Watchlist */}
                <button
                  onClick={handleWatchlistToggle}
                  disabled={watchlistLoading}
                  className="inline-flex items-center gap-2 px-5 py-3 rounded-full bg-white/[0.06] hover:bg-white/[0.12] text-white font-medium text-sm transition-all border border-white/[0.1] backdrop-blur-md disabled:opacity-50"
                >
                  <BookmarkSimple
                    weight={inWatchlist ? 'fill' : 'bold'}
                    className={`w-4 h-4 ${inWatchlist ? 'text-rose-500' : ''}`}
                  />
                  {watchlistLoading
                    ? 'Memproses...'
                    : inWatchlist
                    ? 'Hapus dari Daftar'
                    : 'Tambah ke Daftar'}
                </button>

                {/* Share */}
                <button
                  onClick={() => {
                    if (navigator.share) {
                      navigator.share({
                        title: film.title,
                        text: film.synopsis,
                        url: window.location.href,
                      });
                    }
                  }}
                  className="inline-flex items-center gap-2 px-5 py-3 rounded-full bg-white/[0.06] hover:bg-white/[0.12] text-white font-medium text-sm transition-all border border-white/[0.1] backdrop-blur-md"
                >
                  <ShareNetwork weight="bold" className="w-4 h-4" />
                  Bagikan
                </button>
              </div>

              {/* Letterboxd Community Action Bar */}
              <div className="pt-2">
                <MediaActionBar
                  mediaType="film"
                  mediaSlug={film.slug}
                  title={film.title}
                  posterUrl={backdropSrc}
                  releaseYear={film.release_year}
                  myLog={communityStats?.my_log || null}
                  onLogUpdated={refreshCommunity}
                  logModalOpen={logModalOpen}
                  onLogModalOpenChange={setLogModalOpen}
                />
              </div>
            </div>
          </div>
        </div>

        {/* ── Community Reviews Section ─────────────────────────────── */}
        <CommunityReviewsSection
          mediaType="film"
          mediaSlug={film.slug}
          communityStats={communityStats}
          onOpenLogModal={() => setLogModalOpen(true)}
          refreshKey={communityRefreshKey}
        />

        {/* ── Trailer Section ───────────────────────────────────────── */}
        {film.trailer_url && (
          <section className="py-12 bg-[#0d0d0d]">
            <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-8">
              <h2 className="text-lg font-bold text-white mb-4 tracking-tight">Trailer</h2>
              <div className="aspect-video rounded overflow-hidden bg-zinc-900 border border-white/[0.06] shadow-2xl max-w-3xl">
                <iframe
                  src={film.trailer_url}
                  className="w-full h-full"
                  allowFullScreen
                  title={`${film.title} Trailer`}
                />
              </div>
            </div>
          </section>
        )}
      </main>
      <Footer />
    </>
  );
}
