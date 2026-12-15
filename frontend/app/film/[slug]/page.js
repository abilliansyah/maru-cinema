'use client';

import { useCallback, useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Image from 'next/image';
import Link from 'next/link';
import {
  Play,
  PlayCircle,
  BookmarkSimple,
  ShareNetwork,
  Star,
  ArrowLeft,
  UsersThree,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import { catalog, logs, nobar } from '@/lib/api';
import { genreNameToSlug } from '@/lib/catalogFilters';
import { resolveTrailerEmbed } from '@/lib/youtube';
import { shareOrCopyLink } from '@/lib/shareLink';
import { useAuth } from '@/hooks/useAuth';
import { useToast } from '@/hooks/useToast';
import { useWatchlist } from '@/hooks/useWatchlist';
import MediaActionBar from '@/components/community/MediaActionBar';
import CommunityReviewsSection from '@/components/community/CommunityReviewsSection';
import CastCarousel from '@/components/detail/CastCarousel';
import TrailerModal from '@/components/detail/TrailerModal';
import RelatedMediaRow from '@/components/detail/RelatedMediaRow';

/* ─── Skeleton ─────────────────────────────────────────────────────────── */
function FilmDetailSkeleton() {
  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black">
        {/* Backdrop skeleton */}
        <div className="relative h-[55vh] bg-zinc-900 animate-pulse" />

        <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 -mt-32 relative z-10 pb-16">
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
  const toast = useToast();
  const { isInWatchlist, addToWatchlist, removeFromWatchlist } = useWatchlist();

  const [film, setFilm] = useState(null);
  const [tmdb, setTmdb] = useState(null);
  const [relatedFilms, setRelatedFilms] = useState([]);
  const [relatedLoading, setRelatedLoading] = useState(false);
  const [trailerModalOpen, setTrailerModalOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [watchlistLoading, setWatchlistLoading] = useState(false);
  const [nobarLoading, setNobarLoading] = useState(false);

  const handleStartNobar = async () => {
    if (!isAuthenticated) {
      router.push(`/login?redirect=${encodeURIComponent(`/film/${film.slug}`)}`);
      return;
    }
    if (nobarLoading) return;
    setNobarLoading(true);
    try {
      const snap = await nobar.createRoom({
        media_type: 'film',
        media_slug: film.slug,
      });
      if (snap?.state?.code) {
        router.push(`/nobar/${snap.state.code}`);
      }
    } catch (err) {
      toast.error(err?.message || 'Gagal membuat ruang nobar.');
    } finally {
      setNobarLoading(false);
    }
  };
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
    if (!params.slug) return;
    let active = true;

    setTmdb(null);
    setRelatedFilms([]);
    setTrailerModalOpen(false);
    setRelatedLoading(true);
    setCommunityStats(null);
    setLogModalOpen(false);

    async function fetchFilm() {
      try {
        setLoading(true);
        setError(null);
        const data = await catalog.getBySlug(params.slug);
        if (!active) return;
        setFilm(data);

        // Fetch TMDB rich detail (rating, logo, cast, certification, trailer, collection)
        if (data?.title) {
          fetch(`/api/tmdb?title=${encodeURIComponent(data.title)}&year=${data.release_year || ''}&type=movie`)
            .then((r) => (r.ok ? r.json() : null))
            .then((t) => {
              if (active && t) setTmdb(t);
            })
            .catch(() => {});
        }
      } catch (err) {
        if (active) setError(err.message);
      } finally {
        if (active) setLoading(false);
      }
    }

    fetchFilm();

    catalog
      .related(params.slug, 12)
      .then((items) => {
        if (active) setRelatedFilms(Array.isArray(items) ? items : []);
      })
      .catch(() => {
        if (active) setRelatedFilms([]);
      })
      .finally(() => {
        if (active) setRelatedLoading(false);
      });

    return () => {
      active = false;
    };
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
      if (inWatchlist) {
        await removeFromWatchlist(film.slug);
        toast.info('Dihapus dari Daftar.');
      } else {
        await addToWatchlist(film.slug);
        toast.success('Ditambahkan ke Daftar.');
      }
    } catch (err) {
      console.error('Failed to toggle watchlist:', err);
      toast.error('Gagal memperbarui Daftar.');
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
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors"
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
  const posterSrc = film.poster_url || film.poster_path || null;
  const heroBackdrop = tmdb?.backdropUrl || null;
  const effectiveRuntime = film.runtime_min || tmdb?.runtime || 0;
  const resolvedTrailerEmbed = resolveTrailerEmbed({
    youtubeKey: tmdb?.trailerKey,
    embedUrl: film.trailer_url,
  });
  const hasTrailer = Boolean(resolvedTrailerEmbed);
  const displayRating =
    tmdb?.rating ||
    (film.vote_average > 0
      ? typeof film.vote_average === 'number'
        ? film.vote_average.toFixed(1)
        : film.vote_average
      : null);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f]">
        {/* ── Full-Bleed Cinema Backdrop + 2-Column Editorial Hero ─── */}
        <section className="relative w-full overflow-hidden bg-[#0b0c0f]">
          {/* Backdrop spans full height down to the bottom of the review bar */}
          <div className="absolute inset-0 pointer-events-none select-none">
            {heroBackdrop ? (
              <Image
                src={heroBackdrop}
                alt={film.title}
                fill
                className="object-cover object-[center_20%] opacity-75"
                priority
              />
            ) : posterSrc ? (
              <Image
                src={posterSrc}
                alt={film.title}
                fill
                className="object-cover object-center opacity-25 blur-md scale-110"
                priority
              />
            ) : null}

            {/* Top navbar scrim */}
            <div className="absolute inset-x-0 top-0 h-28 bg-gradient-to-b from-[#0b0c0f]/70 to-transparent" />
            {/* Smooth vertical fade down to the bottom of the review bar */}
            <div
              className="absolute inset-0"
              style={{
                background:
                  'linear-gradient(to bottom, rgba(11,12,15,0.12) 0%, rgba(11,12,15,0.42) 34%, rgba(11,12,15,0.86) 66%, #0b0c0f 100%)',
              }}
            />
            {/* Subtle horizontal vignette */}
            <div className="absolute inset-0 bg-gradient-to-r from-[#0b0c0f]/75 via-transparent to-[#0b0c0f]/45" />
          </div>

          {/* ── Main 2-Column Editorial Layout (IDLIX × Letterboxd) ──── */}
          <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 pt-48 sm:pt-56 lg:pt-64 pb-10 relative z-10">
            <div className="grid grid-cols-1 md:grid-cols-[220px_minmax(0,1fr)] lg:grid-cols-[248px_minmax(0,1fr)] gap-7 lg:gap-10 items-stretch">
            {/* ── Col 1: Poster & Streaming CTAs ── */}
            <div className="flex flex-col gap-3 w-44 sm:w-52 md:w-full">
              <div className="relative aspect-[2/3] w-full rounded-md overflow-hidden bg-zinc-900 ring-1 ring-white/15 shadow-2xl shadow-black/70">
                {posterSrc ? (
                  <Image
                    src={posterSrc}
                    alt={film.title}
                    fill
                    className="object-cover"
                    priority
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center">
                    <Play weight="fill" className="w-10 h-10 text-zinc-600" />
                  </div>
                )}
              </div>

              <Link
                href={`/watch/${film.slug}`}
                className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors"
              >
                <Play weight="fill" className="w-4 h-4" />
                Tonton Sekarang
              </Link>

              <button
                type="button"
                onClick={handleStartNobar}
                disabled={nobarLoading}
                className="w-full inline-flex items-center justify-center gap-2 px-4 py-2 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-200 hover:text-white text-xs font-semibold transition-colors disabled:opacity-50"
              >
                <UsersThree weight="regular" className="w-4 h-4 shrink-0" />
                <span>{nobarLoading ? 'Membuat Ruang...' : 'Nobar'}</span>
              </button>

              {hasTrailer && (
                <button
                  type="button"
                  onClick={() => setTrailerModalOpen(true)}
                  className="w-full inline-flex items-center justify-center gap-2 px-4 py-2 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-200 hover:text-white text-xs font-semibold transition-colors"
                >
                  <PlayCircle weight="regular" className="w-4 h-4 shrink-0" />
                  <span>Tonton Trailer</span>
                </button>
              )}

              <div className="grid grid-cols-2 gap-2">
                <button
                  onClick={handleWatchlistToggle}
                  disabled={watchlistLoading}
                  className={`inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-md text-xs font-medium border transition-colors disabled:opacity-50 ${
                    inWatchlist
                      ? 'bg-[#14181c] border-[#e11d48]/50 text-rose-400'
                      : 'bg-[#14181c] hover:bg-[#1c2228] border-white/[0.08] text-zinc-300 hover:text-white'
                  }`}
                >
                  <BookmarkSimple
                    weight={inWatchlist ? 'fill' : 'regular'}
                    className="w-3.5 h-3.5 shrink-0"
                  />
                  <span className="truncate">
                    {watchlistLoading ? '...' : inWatchlist ? 'Tersimpan' : 'Daftar'}
                  </span>
                </button>

                <button
                  type="button"
                  onClick={async () => {
                    const outcome = await shareOrCopyLink({
                      title: film.title,
                      text: film.synopsis,
                      url: window.location.href,
                    });
                    if (outcome === 'copied') {
                      toast.success('Tautan film berhasil disalin.');
                    } else if (outcome === 'error') {
                      toast.error('Gagal menyalin tautan.');
                    }
                  }}
                  className="inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-300 hover:text-white text-xs font-medium transition-colors"
                >
                  <ShareNetwork weight="regular" className="w-3.5 h-3.5 shrink-0" />
                  <span>Bagikan</span>
                </button>
              </div>
            </div>

            {/* ── Col 2: Editorial Film Info ── */}
            <div className="min-w-0 flex flex-col gap-4">
              <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-zinc-300 font-medium [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                <span className="uppercase tracking-[0.16em] text-zinc-300 font-semibold">
                  Film
                </span>
                {film.release_year > 0 && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span className="text-zinc-200 tabular-nums">{film.release_year}</span>
                  </>
                )}
                {tmdb?.certification && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span className="border border-white/20 px-1.5 py-0.5 rounded text-[11px] text-zinc-200">
                      {tmdb.certification}
                    </span>
                  </>
                )}
                {effectiveRuntime > 0 && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span>{formatDuration(effectiveRuntime) || `${effectiveRuntime} mnt`}</span>
                  </>
                )}
                {displayRating && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span className="inline-flex items-center gap-1 text-amber-400 font-semibold tabular-nums">
                      <Star weight="fill" className="w-3.5 h-3.5" />
                      {displayRating}
                    </span>
                  </>
                )}
              </div>

              {tmdb?.logoUrl ? (
                <div>
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img
                    src={tmdb.logoUrl}
                    alt={film.title}
                    className="max-h-20 sm:max-h-24 max-w-[300px] sm:max-w-[360px] object-contain object-left filter drop-shadow-[0_4px_14px_rgba(0,0,0,0.85)]"
                  />
                </div>
              ) : (
                <h1 className="text-3xl sm:text-4xl font-bold text-white tracking-tight leading-tight">
                  {film.title}
                </h1>
              )}

              {tmdb?.tagline && (
                <p className="italic font-serif text-zinc-300 text-sm sm:text-[15px] tracking-wide [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                  {tmdb.tagline}
                </p>
              )}

              {tmdb?.directors?.length > 0 && (
                <p className="text-xs text-zinc-300 [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                  <span className="text-zinc-400">Disutradarai oleh </span>
                  <span className="font-medium">
                    {tmdb.directors.map((name, idx) => (
                      <span key={`${name}-${idx}`}>
                        {idx > 0 && ', '}
                        <Link
                          href={`/explore?kind=person&name=${encodeURIComponent(name)}&role=crew`}
                          className="text-zinc-200 hover:text-white underline decoration-white/20 hover:decoration-[#e11d48] underline-offset-4 transition-colors"
                        >
                          {name}
                        </Link>
                      </span>
                    ))}
                  </span>
                </p>
              )}

              {film.synopsis && (
                <p className="text-zinc-200 text-[15px] leading-7 max-w-prose [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                  {film.synopsis}
                </p>
              )}

              {film.genres && film.genres.length > 0 && (
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {film.genres.map((genre) => {
                    const genreSlug = genreNameToSlug(genre);
                    if (!genreSlug) return null;
                    return (
                      <Link
                        key={genre}
                        href={`/films?genre=${encodeURIComponent(genreSlug)}`}
                        className="text-xs text-zinc-300 bg-white/[0.04] border border-white/[0.08] px-2.5 py-1 rounded hover:border-[#e11d48]/50 hover:text-white transition-colors"
                      >
                        {genre}
                      </Link>
                    );
                  })}
                </div>
              )}

              {/* ── Landscape Action & Rating Bar ── */}
              <div className="mt-auto pt-4">
                <MediaActionBar
                  layout="bar"
                  mediaType="film"
                  mediaSlug={film.slug}
                  title={film.title}
                  posterUrl={posterSrc}
                  releaseYear={film.release_year}
                  myLog={communityStats?.my_log || null}
                  stats={communityStats}
                  onLogUpdated={refreshCommunity}
                  logModalOpen={logModalOpen}
                  onLogModalOpenChange={setLogModalOpen}
                />
              </div>
            </div>
          </div>
          </div>
        </section>

        {/* ── Cast Carousel Section ─────────────────────────────────── */}
        {tmdb?.cast?.length > 0 && (
          <div className="border-t border-white/[0.07]">
            <CastCarousel
              cast={tmdb.cast}
              directors={tmdb?.directors || []}
              mediaType="film"
            />
          </div>
        )}

        {/* ── Community Reviews Section ─────────────────────────────── */}
        <div className="border-t border-white/[0.07]">
          <CommunityReviewsSection
            mediaType="film"
            mediaSlug={film.slug}
            communityStats={communityStats}
            onOpenLogModal={() => setLogModalOpen(true)}
            refreshKey={communityRefreshKey}
          />
        </div>

        {/* ── Related Films Section ─────────────────────────────────── */}
        {(relatedLoading || relatedFilms.length > 0) && (
          <div className="border-t border-white/[0.07]">
            <RelatedMediaRow
              mediaType="film"
              items={relatedFilms}
              loading={relatedLoading}
              collection={tmdb?.collection || null}
            />
          </div>
        )}

        {/* ── Trailer Section ───────────────────────────────────────── */}
        {resolvedTrailerEmbed && (
          <section className="py-12 border-t border-white/[0.07]">
            <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8">
              <h2 className="text-xs uppercase tracking-[0.16em] text-zinc-400 font-semibold mb-4">
                Trailer Resmi
              </h2>
              <div className="aspect-video rounded-md overflow-hidden bg-zinc-900 border border-white/[0.08] max-w-3xl">
                <iframe
                  src={resolvedTrailerEmbed}
                  className="w-full h-full"
                  allowFullScreen
                  title={`Trailer ${film.title}`}
                />
              </div>
            </div>
          </section>
        )}
      </main>
      <TrailerModal
        isOpen={trailerModalOpen}
        onClose={() => setTrailerModalOpen(false)}
        title={film.title}
        youtubeKey={tmdb?.trailerKey || null}
        embedUrl={film.trailer_url || null}
      />
      <Footer />
    </>
  );
}
