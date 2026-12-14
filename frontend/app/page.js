'use client';

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import { useRouter } from 'next/navigation';
import {
  ArrowRight,
  CaretLeft,
  CaretRight,
  ChatCircleText,
  Heart,
  ListBullets,
  Play,
  Plus,
  Star,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import HeroSection from '@/components/HeroSection';
import FilmRow from '@/components/FilmRow';
import ContinueWatchingRow from '@/components/ContinueWatchingRow';
import SeriesRow from '@/components/SeriesRow';
import FilmGrid from '@/components/FilmGrid';
import Footer from '@/components/Footer';
import ReviewCard from '@/components/community/ReviewCard';
import ListCollageCard from '@/components/community/ListCollageCard';
import {
  catalog,
  community,
  history,
  logs,
  series as seriesApi,
} from '@/lib/api';
import { getMediaHref } from '@/lib/communityHelpers';
import { useAuth } from '@/hooks/useAuth';
import { useToast } from '@/hooks/useToast';

const SCROLL_PX = 700;

// ── Section 3: Paling Banyak Disukai (Most Liked Rail) ───────────────────────
function MostLikedRow({ items = [], loading = false }) {
  const scrollRef = useRef(null);

  const scroll = (dir) => {
    scrollRef.current?.scrollBy({
      left: dir === 'left' ? -SCROLL_PX : SCROLL_PX,
      behavior: 'smooth',
    });
  };

  if (!loading && items.length === 0) return null;

  return (
    <section className="py-7 bg-[#0b0c0f] border-t border-white/[0.06]">
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center gap-2.5">
            <span className="w-1 h-5 rounded-sm bg-[#e11d48]" />
            <h2 className="text-base sm:text-lg font-bold text-white tracking-tight">
              Paling Banyak Disukai
            </h2>
          </div>
          {!loading && (
            <Link
              href="/films"
              className="flex items-center gap-1.5 text-xs font-medium text-slate-400 hover:text-rose-400 transition-colors duration-150"
            >
              Jelajahi
              <ArrowRight weight="bold" className="w-3 h-3" aria-hidden="true" />
            </Link>
          )}
        </div>

        {loading ? (
          <div className="flex gap-3 overflow-hidden">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="flex-shrink-0 w-32 sm:w-40 md:w-44 animate-pulse">
                <div className="aspect-[2/3] rounded-lg bg-zinc-900" />
                <div className="mt-2 h-3 bg-zinc-900 rounded w-4/5" />
                <div className="mt-1 h-2.5 bg-zinc-900 rounded w-2/5" />
              </div>
            ))}
          </div>
        ) : (
          <div className="relative group/row">
            <button
              type="button"
              onClick={() => scroll('left')}
              aria-label="Geser kiri"
              className="absolute left-0 top-1/2 -translate-y-1/2 -translate-x-3 z-20
                         w-9 h-9 rounded-full bg-[#0c0d12]/90 border border-white/[0.12]
                         text-white flex items-center justify-center
                         opacity-0 group-hover/row:opacity-100 hover:bg-rose-950/80 hover:border-rose-500/50
                         transition-all duration-200 hidden md:flex shadow-xl cursor-pointer"
            >
              <CaretLeft weight="bold" className="w-4 h-4" aria-hidden="true" />
            </button>

            <button
              type="button"
              onClick={() => scroll('right')}
              aria-label="Geser kanan"
              className="absolute right-0 top-1/2 -translate-y-1/2 translate-x-3 z-20
                         w-9 h-9 rounded-full bg-[#0c0d12]/90 border border-white/[0.12]
                         text-white flex items-center justify-center
                         opacity-0 group-hover/row:opacity-100 hover:bg-rose-950/80 hover:border-rose-500/50
                         transition-all duration-200 hidden md:flex shadow-xl cursor-pointer"
            >
              <CaretRight weight="bold" className="w-4 h-4" aria-hidden="true" />
            </button>

            <div
              className="pointer-events-none absolute left-0 inset-y-0 w-8 bg-gradient-to-r from-black to-transparent z-10 hidden md:block"
              aria-hidden="true"
            />
            <div
              className="pointer-events-none absolute right-0 inset-y-0 w-8 bg-gradient-to-l from-black to-transparent z-10 hidden md:block"
              aria-hidden="true"
            />

            <div
              ref={scrollRef}
              className="flex gap-3 overflow-x-auto"
              style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' }}
            >
              {items.map((item) => {
                const href = getMediaHref(item.media_type, item.media_slug);
                const isCommunity = item.source === 'community';
                const isSeries = item.media_type === 'series';
                const avgRating = Number(item.average_rating) || 0;
                const fallbackRating = Number(item.catalog_rating || item.average_rating || 0);
                const likedCount = Number(item.liked_count) || 0;

                return (
                  <div
                    key={`${item.media_type}-${item.media_slug}`}
                    className="flex-shrink-0 w-32 sm:w-40 md:w-44"
                  >
                    <Link
                      href={href}
                      className="group/card relative block overflow-hidden bg-[#14181c] rounded-lg border border-white/[0.08] cursor-pointer
                                 transition-colors duration-200 hover:border-white/25
                                 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
                    >
                      <div className="relative aspect-[2/3] overflow-hidden bg-zinc-950 rounded-t-lg">
                        {item.poster_url ? (
                          <Image
                            src={item.poster_url}
                            alt={item.title || 'Poster'}
                            fill
                            sizes="(max-width: 640px) 40vw, (max-width: 1024px) 22vw, 180px"
                            className="object-cover"
                          />
                        ) : (
                          <div className="w-full h-full flex items-center justify-center">
                            <Play weight="fill" className="w-10 h-10 text-zinc-600" aria-hidden="true" />
                          </div>
                        )}

                        <div className="absolute inset-0 bg-black/50 opacity-0 group-hover/card:opacity-100 transition-opacity duration-200 flex items-center justify-center">
                          <div className="p-3 rounded-full bg-[#e11d48] text-white shadow-lg">
                            <Play weight="fill" className="w-5 h-5" aria-hidden="true" />
                          </div>
                        </div>

                        {/* Top-left community / catalog rating badge */}
                        <div className="absolute top-2.5 left-2.5 flex flex-wrap items-center gap-1.5">
                          {isCommunity ? (
                            <>
                              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-rose-400 border border-rose-500/30 tabular-nums">
                                <Heart weight="fill" className="w-3 h-3 text-[#e11d48]" aria-hidden="true" />
                                {likedCount}
                              </span>
                              {avgRating > 0 && (
                                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-amber-400 border border-white/10 tabular-nums">
                                  <Star weight="fill" className="w-3 h-3 text-amber-400" aria-hidden="true" />
                                  {avgRating.toFixed(1)}
                                </span>
                              )}
                            </>
                          ) : (
                            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-amber-400 border border-white/10 tabular-nums">
                              <Star weight="fill" className="w-3 h-3 text-amber-400" aria-hidden="true" />
                              {fallbackRating.toFixed(1)}
                            </span>
                          )}
                        </div>

                        {/* Serial TV badge */}
                        {isSeries && (
                          <span className="absolute bottom-2.5 left-2.5 px-2 py-0.5 rounded bg-black/85 text-[10px] font-semibold tracking-wider uppercase text-zinc-200 border border-white/15">
                            SERIAL TV
                          </span>
                        )}
                      </div>

                      <div className="p-3">
                        <h3 className="text-white text-sm font-semibold line-clamp-1 leading-tight group-hover/card:text-rose-400 transition-colors">
                          {item.title}
                        </h3>
                        <p className="text-zinc-400 text-xs mt-1 flex items-center gap-1.5 truncate tabular-nums">
                          <span className="text-zinc-300 font-medium">
                            {isSeries ? 'Serial TV' : 'Film'}
                          </span>
                          {item.release_year > 0 && (
                            <>
                              <span className="text-zinc-600">·</span>
                              <span>{item.release_year}</span>
                            </>
                          )}
                        </p>
                      </div>
                    </Link>
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </div>
    </section>
  );
}

// ── Skeleton helpers for Community Bands ─────────────────────────────────────
function CommunityGridSkeleton() {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {Array.from({ length: 3 }).map((_, idx) => (
        <div
          key={idx}
          className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 animate-pulse space-y-3"
        >
          <div className="flex gap-3">
            <div className="w-16 aspect-[2/3] rounded-lg bg-zinc-800/80 shrink-0" />
            <div className="flex-1 space-y-2 py-1">
              <div className="h-4 bg-zinc-800/80 rounded w-3/4" />
              <div className="h-3 bg-zinc-800/70 rounded w-1/2" />
              <div className="h-3 bg-zinc-800/60 rounded w-full mt-3" />
              <div className="h-3 bg-zinc-800/60 rounded w-5/6" />
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}

// ── Homepage ──────────────────────────────────────────────────────────────────
export default function Home() {
  const router = useRouter();
  const { isAuthenticated } = useAuth();
  const toast = useToast();
  const [continueWatching, setContinueWatching] = useState([]);
  const [popularThisYear, setPopularThisYear] = useState([]);
  const [heroSlides, setHeroSlides] = useState([]);
  const [mostLiked, setMostLiked] = useState([]);
  const [recentReviews, setRecentReviews] = useState([]);
  const [popularLists, setPopularLists] = useState([]);
  const [recentFilms, setRecentFilms] = useState([]);
  const [seriesData, setSeriesData] = useState([]);
  const [loading, setLoading] = useState(true);
  const likingIdsRef = useRef(new Set());
  const removingKeysRef = useRef(new Set());

  // Effect 1: Fast Go API (~50-120 ms) — renders homepage rows immediately
  useEffect(() => {
    let active = true;
    setLoading(true);

    Promise.all([
      community.mostLiked(16).catch(() => []),
      community.recentReviews(6).catch(() => []),
      community.popularLists(6).catch(() => []),
      seriesApi.list({ limit: 20 }).catch(() => []),
      catalog.list({ limit: 24, offset: 0, sort: 'recent' }).catch(() => []),
    ])
      .then(([mostLikedRes, reviewsRes, listsRes, seriesRes, catalogRes]) => {
        if (!active) return;

        setMostLiked(Array.isArray(mostLikedRes) ? mostLikedRes : []);
        setRecentReviews(Array.isArray(reviewsRes) ? reviewsRes : []);
        setPopularLists(Array.isArray(listsRes) ? listsRes : []);

        const seriesList = Array.isArray(seriesRes)
          ? seriesRes
          : seriesRes?.series || seriesRes?.value || [];
        setSeriesData(seriesList);

        setRecentFilms(Array.isArray(catalogRes) ? catalogRes : []);
      })
      .catch(() => {
        if (!active) return;
        setMostLiked([]);
        setRecentReviews([]);
        setPopularLists([]);
        setSeriesData([]);
        setRecentFilms([]);
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, []);

  // Effect 2: Independent /api/featured — hydrates heroSlides & popularThisYear without blocking Go API rows
  useEffect(() => {
    let active = true;

    fetch('/api/featured')
      .then((r) => (r.ok ? r.json() : null))
      .catch(() => null)
      .then((featured) => {
        if (!active || !featured) return;
        setPopularThisYear(Array.isArray(featured.popularThisYear) ? featured.popularThisYear : []);
        setHeroSlides(Array.isArray(featured.heroSlides) ? featured.heroSlides : []);
      });

    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!isAuthenticated) {
      setContinueWatching([]);
      return;
    }
    let active = true;
    history
      .list(12)
      .then((items) => {
        if (!active) return;
        const mapped = (Array.isArray(items) ? items : []).map((h) => ({
          ...h,
          slug: h.media_slug,
          type: h.media_type,
        }));
        setContinueWatching(mapped);
      })
      .catch(() => {
        if (active) setContinueWatching([]);
      });
    return () => {
      active = false;
    };
  }, [isAuthenticated]);

  const handleToggleReviewLike = async (review) => {
    if (!review || !review.id) return;
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }
    if (likingIdsRef.current.has(review.id)) return;
    likingIdsRef.current.add(review.id);

    const currentlyLiked = Boolean(review.liked_by_me);
    const prevCount = Number(review.like_count) || 0;
    const nextLiked = !currentlyLiked;
    const nextCount = Math.max(0, prevCount + (nextLiked ? 1 : -1));

    setRecentReviews((prev) =>
      prev.map((item) =>
        item.id === review.id
          ? { ...item, liked_by_me: nextLiked, like_count: nextCount }
          : item
      )
    );

    try {
      if (nextLiked) {
        await logs.likeReview(review.id);
      } else {
        await logs.unlikeReview(review.id);
      }
    } catch {
      setRecentReviews((prev) =>
        prev.map((item) =>
          item.id === review.id
            ? { ...item, liked_by_me: currentlyLiked, like_count: prevCount }
            : item
        )
      );
    } finally {
      likingIdsRef.current.delete(review.id);
    }
  };

  const handleRemoveContinueWatching = async (item) => {
    if (!item?.media_type || !item?.media_slug) return;
    const key = `${item.media_type}:${item.media_slug}`;
    if (removingKeysRef.current.has(key)) return;
    removingKeysRef.current.add(key);

    const originalIndex = continueWatching.findIndex(
      (entry) =>
        entry.media_type === item.media_type && entry.media_slug === item.media_slug
    );
    setContinueWatching((prev) =>
      prev.filter(
        (entry) =>
          !(entry.media_type === item.media_type && entry.media_slug === item.media_slug)
      )
    );

    try {
      await history.remove(item.media_type, item.media_slug);
      toast.info('Dihapus dari Lanjutkan Menonton.');
    } catch {
      setContinueWatching((prev) => {
        const exists = prev.some(
          (entry) =>
            entry.media_type === item.media_type && entry.media_slug === item.media_slug
        );
        if (exists) return prev;
        const next = [...prev];
        const insertAt = originalIndex >= 0 ? Math.min(originalIndex, next.length) : 0;
        next.splice(insertAt, 0, item);
        return next;
      });
      toast.error('Gagal menghapus dari riwayat.');
    } finally {
      removingKeysRef.current.delete(key);
    }
  };

  const popularFilms =
    popularThisYear.length > 0 ? popularThisYear : recentFilms.slice(0, 16);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black">
        {/* Untouched full-bleed IDLIX HD Hero Carousel */}
        <HeroSection initialSlides={heroSlides} />

        {/* 1. Lanjutkan Menonton (authenticated users with watch history only) */}
        {isAuthenticated && continueWatching.length > 0 && (
          <ContinueWatchingRow
            items={continueWatching}
            onRemove={handleRemoveContinueWatching}
          />
        )}

        {/* 2. Sedang Populer */}
        <FilmRow
          title="Sedang Populer"
          films={popularFilms}
          loading={loading}
          viewAllHref="/films"
        />

        {/* 3. Paling Banyak Disukai */}
        <MostLikedRow items={mostLiked} loading={loading} />

        {/* 4. Review Terbaru Komunitas (Letterboxd editorial band) */}
        <section className="py-10 bg-[#090b0f] border-t border-white/[0.06]">
          <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">
            <div className="flex flex-wrap items-end justify-between gap-3 mb-6 pb-3 border-b border-white/[0.06]">
              <div>
                <p className="text-[11px] font-semibold uppercase tracking-[0.2em] text-rose-400/90 mb-1">
                  Komunitas MARU
                </p>
                <h2 className="text-lg sm:text-xl font-bold text-white tracking-tight">
                  Review Terbaru Komunitas
                </h2>
              </div>
              <Link
                href="/films"
                className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-[0.12em] text-zinc-400 hover:text-[#fb7185] transition-colors"
              >
                Jelajahi Film
                <ArrowRight weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
              </Link>
            </div>

            {loading ? (
              <CommunityGridSkeleton />
            ) : recentReviews.length > 0 ? (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                {recentReviews.map((review) => (
                  <ReviewCard
                    key={review.id}
                    review={review}
                    showMedia={true}
                    onToggleLike={handleToggleReviewLike}
                  />
                ))}
              </div>
            ) : (
              <div className="rounded-xl bg-[#14181c] border border-white/[0.08] px-6 py-8 sm:px-8 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-5">
                <div className="flex items-start gap-4">
                  <div className="w-11 h-11 rounded-xl bg-[#e11d48]/15 border border-[#e11d48]/30 flex items-center justify-center shrink-0">
                    <ChatCircleText
                      size={22}
                      weight="duotone"
                      className="text-[#fb7185]"
                      aria-hidden="true"
                    />
                  </div>
                  <div>
                    <p className="text-xs font-semibold uppercase tracking-[0.16em] text-zinc-400 mb-1">
                      Mulai Percakapan
                    </p>
                    <p className="text-sm sm:text-base text-zinc-200 font-medium leading-relaxed">
                      Belum ada review komunitas — jadilah yang pertama memberi rating &amp; ulasan di MARU
                    </p>
                  </div>
                </div>
                <Link
                  href="/films"
                  className="inline-flex items-center gap-2 px-5 py-2.5 rounded-lg bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors shrink-0 shadow-lg shadow-rose-950/40"
                >
                  Mulai Review Film
                  <ArrowRight weight="bold" className="w-4 h-4" aria-hidden="true" />
                </Link>
              </div>
            )}
          </div>
        </section>

        {/* 5. List Populer (Letterboxd editorial band) */}
        <section className="py-10 bg-black border-t border-white/[0.06]">
          <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8">
            <div className="flex flex-wrap items-end justify-between gap-3 mb-6 pb-3 border-b border-white/[0.06]">
              <div>
                <p className="text-[11px] font-semibold uppercase tracking-[0.2em] text-rose-400/90 mb-1">
                  Kurasi Pengguna
                </p>
                <h2 className="text-lg sm:text-xl font-bold text-white tracking-tight">
                  List Populer
                </h2>
              </div>
              <div className="flex items-center gap-3">
                <Link
                  href="/lists"
                  className="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-[#e11d48]/15 hover:bg-[#e11d48] border border-[#e11d48]/40 text-[#fb7185] hover:text-white text-xs font-semibold transition-colors"
                >
                  <Plus weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
                  Buat List
                </Link>
                <Link
                  href="/lists"
                  className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-[0.12em] text-zinc-400 hover:text-[#fb7185] transition-colors"
                >
                  Lihat Semua
                  <ArrowRight weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
                </Link>
              </div>
            </div>

            {loading ? (
              <CommunityGridSkeleton />
            ) : popularLists.length > 0 ? (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                {popularLists.map((list) => (
                  <ListCollageCard key={list.id} list={list} />
                ))}
              </div>
            ) : (
              <div className="rounded-xl bg-[#14181c] border border-white/[0.08] px-6 py-8 sm:px-8 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-5">
                <div className="flex items-start gap-4">
                  <div className="w-11 h-11 rounded-xl bg-[#e11d48]/15 border border-[#e11d48]/30 flex items-center justify-center shrink-0">
                    <ListBullets
                      size={22}
                      weight="duotone"
                      className="text-[#fb7185]"
                      aria-hidden="true"
                    />
                  </div>
                  <div>
                    <p className="text-xs font-semibold uppercase tracking-[0.16em] text-zinc-400 mb-1">
                      Koleksi Pribadi &amp; Publik
                    </p>
                    <p className="text-sm sm:text-base text-zinc-200 font-medium leading-relaxed">
                      Buat List Film Pertamamu — kumpulkan film yang sudah kamu tonton beserta rating versimu
                    </p>
                  </div>
                </div>
                <Link
                  href="/lists"
                  className="inline-flex items-center gap-2 px-5 py-2.5 rounded-lg bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors shrink-0 shadow-lg shadow-rose-950/40"
                >
                  + Buat List Sekarang
                </Link>
              </div>
            )}
          </div>
        </section>

        {/* 6. Serial TV Populer */}
        <SeriesRow
          title="Serial TV Populer"
          items={seriesData}
          loading={loading}
        />

        {/* 7. Jelajahi / Baru Ditambahkan */}
        <FilmGrid
          title="Baru Ditambahkan"
          films={recentFilms}
          loading={loading}
          showAll={false}
          viewAllHref="/films"
        />
      </main>
      <Footer />
    </>
  );
}
