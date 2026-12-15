'use client';

import { Suspense, useEffect, useMemo, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import Image from 'next/image';
import {
  ArrowLeft,
  FilmStrip,
  Star,
  Television,
  User,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import FilmCard from '@/components/FilmCard';
import SeriesCard from '@/components/SeriesCard';
import { catalog, series } from '@/lib/api';
import { matchExploreItemToCatalog } from '@/lib/exploreHelpers';

const MATCH_BATCH_SIZE = 4;

function getSubtitleLabel(kind, role, apiSubtitle) {
  if (kind === 'collection') return 'Koleksi Franchise';
  if (role === 'cast') return 'Pemeran';
  if (role === 'crew') return 'Sutradara & Kreator';
  return apiSubtitle || 'Filmografi';
}

function ExploreSkeleton() {
  return (
    <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 pt-24 pb-16 space-y-10">
      <div className="h-5 w-28 rounded bg-[#14181c] border border-white/[0.08] animate-pulse" />
      <div className="flex flex-col sm:flex-row gap-6 items-start">
        <div className="w-28 sm:w-36 aspect-[2/3] rounded-md bg-[#14181c] border border-white/[0.08] animate-pulse shrink-0" />
        <div className="flex-1 space-y-3 w-full">
          <div className="h-5 w-32 rounded bg-[#14181c] animate-pulse" />
          <div className="h-8 w-64 max-w-full rounded bg-[#14181c] animate-pulse" />
          <div className="h-4 w-48 rounded bg-[#14181c] animate-pulse" />
          <div className="h-16 w-full max-w-2xl rounded bg-[#14181c] animate-pulse" />
        </div>
      </div>
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
        {Array.from({ length: 6 }).map((_, idx) => (
          <div
            key={idx}
            className="aspect-[2/3] rounded-lg bg-[#14181c] border border-white/[0.08] animate-pulse"
          />
        ))}
      </div>
    </div>
  );
}

function ExploreContent() {
  const router = useRouter();
  const searchParams = useSearchParams();

  const kind = searchParams.get('kind') || '';
  const id = searchParams.get('id') || '';
  const name = searchParams.get('name') || '';
  const rawRole = searchParams.get('role') || 'all';
  const role = rawRole === 'cast' || rawRole === 'crew' || rawRole === 'all' ? rawRole : 'all';

  const hasValidParams =
    (kind === 'person' && (Boolean(id) || Boolean(name.trim()))) ||
    (kind === 'collection' && Boolean(id));

  const [loading, setLoading] = useState(true);
  const [matching, setMatching] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [exploreData, setExploreData] = useState(null);
  const [matchedItems, setMatchedItems] = useState([]);
  const [bioExpanded, setBioExpanded] = useState(false);

  useEffect(() => {
    setBioExpanded(false);

    if (!hasValidParams) {
      setLoading(false);
      setMatching(false);
      setExploreData(null);
      setMatchedItems([]);
      setErrorMsg('Parameter eksplorasi tidak lengkap atau tidak valid.');
      return;
    }

    let active = true;

    async function loadExplore() {
      setLoading(true);
      setMatching(false);
      setErrorMsg('');
      setExploreData(null);
      setMatchedItems([]);

      try {
        const params = new URLSearchParams({ kind });
        if (id) params.set('id', id);
        if (name) params.set('name', name);
        if (kind === 'person' && role) params.set('role', role);

        const res = await fetch(`/api/tmdb-explore?${params.toString()}`);
        if (!res.ok) {
          throw new Error(`HTTP ${res.status}`);
        }
        const data = await res.json();
        if (!active) return;

        setExploreData(data);
        setLoading(false);

        const rawItems = Array.isArray(data?.items) ? data.items : [];
        if (rawItems.length === 0) {
          setMatchedItems([]);
          setMatching(false);
          return;
        }

        setMatching(true);
        const resolved = [];

        for (let i = 0; i < rawItems.length; i += MATCH_BATCH_SIZE) {
          if (!active) return;
          const batch = rawItems.slice(i, i + MATCH_BATCH_SIZE);
          const batchResults = await Promise.all(
            batch.map(async (item) => {
              let candidates = [];
              if (item?.mediaType === 'series' && item?.title) {
                const listRes = await series
                  .list({ q: item.title, limit: 20 })
                  .catch(() => []);
                candidates = Array.isArray(listRes) ? listRes : [];
              } else if (item?.title) {
                const searchRes = await catalog.search(item.title).catch(() => []);
                candidates = Array.isArray(searchRes) ? searchRes : [];
              }
              return matchExploreItemToCatalog(item, candidates);
            })
          );
          if (!active) return;
          resolved.push(...batchResults);
        }

        if (!active) return;
        setMatchedItems(resolved);
        setMatching(false);
      } catch (err) {
        if (!active) return;
        console.error('Explore fetch error:', err);
        setErrorMsg('Gagal memuat data eksplorasi dari TMDB. Silakan coba lagi.');
        setLoading(false);
        setMatching(false);
      }
    }

    loadExplore();

    return () => {
      active = false;
    };
  }, [hasValidParams, kind, id, name, role]);

  const { availableItems, unavailableItems } = useMemo(() => {
    const available = [];
    const unavailable = [];
    for (const entry of matchedItems) {
      if (entry?.availableInCatalog && entry?.localItem) {
        available.push(entry);
      } else {
        unavailable.push(entry);
      }
    }
    return { availableItems: available, unavailableItems: unavailable };
  }, [matchedItems]);

  const subtitleLabel = getSubtitleLabel(kind, role, exploreData?.subtitle);
  const displayTitle = exploreData?.title || name || 'Eksplorasi Katalog';
  const biography = (exploreData?.biography || '').trim();
  const isLongBio = biography.length > 220;
  const totalTmdbCount = Array.isArray(exploreData?.items) ? exploreData.items.length : 0;

  return (
    <main className="min-h-screen bg-[#0b0c0f] text-white">
      {loading ? (
        <ExploreSkeleton />
      ) : errorMsg ? (
        <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 pt-24 pb-16">
          <div className="flex flex-wrap items-center gap-4 mb-8">
            <button
              type="button"
              onClick={() => router.back()}
              className="inline-flex items-center gap-2 text-xs font-medium text-zinc-300 hover:text-white bg-[#14181c] border border-white/[0.08] hover:border-white/20 px-3 py-1.5 rounded-md transition-colors"
            >
              <ArrowLeft weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Kembali</span>
            </button>
            <Link
              href="/films"
              className="text-xs font-medium text-zinc-400 hover:text-white transition-colors"
            >
              Jelajahi Katalog
            </Link>
          </div>

          <div className="rounded-lg bg-[#14181c] border border-white/[0.08] p-8 text-center max-w-lg mx-auto">
            <FilmStrip
              weight="duotone"
              className="w-10 h-10 text-zinc-500 mx-auto mb-3"
              aria-hidden="true"
            />
            <h1 className="text-lg font-bold text-white mb-2">Tidak Dapat Memuat Eksplorasi</h1>
            <p className="text-sm text-zinc-400 mb-5">{errorMsg}</p>
            <Link
              href="/films"
              className="inline-flex items-center justify-center px-4 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-xs font-semibold transition-colors"
            >
              Jelajahi Katalog Film
            </Link>
          </div>
        </div>
      ) : (
        <>
          {/* Compact Hero Header */}
          <section className="relative overflow-hidden border-b border-white/[0.08] pt-24 pb-10">
            {exploreData?.backdropUrl && (
              <div className="absolute inset-0 pointer-events-none" aria-hidden="true">
                <Image
                  src={exploreData.backdropUrl}
                  alt=""
                  fill
                  sizes="100vw"
                  className="object-cover opacity-20 blur-md scale-105"
                />
                <div className="absolute inset-0 bg-gradient-to-b from-[#0b0c0f]/75 via-[#0b0c0f]/85 to-[#0b0c0f]" />
              </div>
            )}

            <div className="relative max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8">
              <div className="flex flex-wrap items-center gap-4 mb-6">
                <button
                  type="button"
                  onClick={() => router.back()}
                  className="inline-flex items-center gap-2 text-xs font-medium text-zinc-300 hover:text-white bg-[#14181c] border border-white/[0.08] hover:border-white/20 px-3 py-1.5 rounded-md transition-colors"
                >
                  <ArrowLeft weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
                  <span>Kembali</span>
                </button>
                <Link
                  href="/films"
                  className="text-xs font-medium text-zinc-400 hover:text-white transition-colors"
                >
                  Jelajahi Katalog
                </Link>
              </div>

              <div className="flex flex-col sm:flex-row gap-6 items-start">
                <div className="relative w-28 sm:w-36 aspect-[2/3] rounded-md overflow-hidden bg-[#14181c] border border-white/[0.08] shrink-0">
                  {exploreData?.imageUrl ? (
                    <Image
                      src={exploreData.imageUrl}
                      alt={displayTitle}
                      fill
                      sizes="144px"
                      className="object-cover object-top"
                    />
                  ) : (
                    <div
                      className="w-full h-full flex items-center justify-center text-zinc-600"
                      aria-hidden="true"
                    >
                      {kind === 'collection' ? (
                        <FilmStrip weight="duotone" className="w-10 h-10" />
                      ) : (
                        <User weight="duotone" className="w-10 h-10" />
                      )}
                    </div>
                  )}
                </div>

                <div className="min-w-0 flex-1 space-y-3">
                  <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded bg-[#14181c] border border-white/[0.08] text-[11px] font-semibold uppercase tracking-wider text-rose-400">
                    {subtitleLabel}
                  </span>

                  <h1 className="text-2xl sm:text-4xl font-bold text-white tracking-tight leading-tight">
                    {displayTitle}
                  </h1>

                  <p className="text-xs sm:text-sm text-zinc-400 tabular-nums">
                    {matching ? (
                      <span>Memeriksa ketersediaan di katalog MARU...</span>
                    ) : (
                      <>
                        <span className="text-white font-semibold">{availableItems.length}</span>{' '}
                        tersedia di MARU ·{' '}
                        <span className="text-zinc-200 font-medium">{totalTmdbCount}</span> total di TMDB
                      </>
                    )}
                  </p>

                  {biography && (
                    <div className="max-w-2xl">
                      <p
                        className={`text-sm text-zinc-300 leading-relaxed ${
                          bioExpanded ? '' : 'line-clamp-3'
                        }`}
                      >
                        {biography}
                      </p>
                      {isLongBio && (
                        <button
                          type="button"
                          onClick={() => setBioExpanded((prev) => !prev)}
                          className="mt-1.5 text-xs font-medium text-rose-400 hover:text-rose-300 transition-colors"
                        >
                          {bioExpanded ? 'Sembunyikan' : 'Baca selengkapnya'}
                        </button>
                      )}
                    </div>
                  )}
                </div>
              </div>
            </div>
          </section>

          {/* Catalog Sections */}
          <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 py-10 space-y-12">
            {/* Section 1: Tersedia di MARU */}
            <section aria-labelledby="available-heading">
              <div className="flex items-center gap-2.5 mb-5">
                <span className="w-1 h-5 bg-[#e11d48] rounded-sm shrink-0" aria-hidden="true" />
                <h2
                  id="available-heading"
                  className="text-lg sm:text-xl font-bold text-white tracking-tight"
                >
                  Tersedia di MARU
                </h2>
              </div>

              {matching ? (
                <div
                  className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4"
                  aria-busy="true"
                  aria-label="Memeriksa katalog MARU"
                >
                  {Array.from({ length: Math.min(6, Math.max(2, totalTmdbCount)) }).map((_, idx) => (
                    <div
                      key={idx}
                      className="aspect-[2/3] rounded-lg bg-[#14181c] border border-white/[0.08] animate-pulse"
                    />
                  ))}
                </div>
              ) : availableItems.length > 0 ? (
                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
                  {availableItems.map((entry, idx) => {
                    const key = `${entry.mediaType}-${entry.tmdbId}-${idx}`;
                    return entry.mediaType === 'series' ? (
                      <SeriesCard key={key} item={entry.localItem} />
                    ) : (
                      <FilmCard key={key} film={entry.localItem} />
                    );
                  })}
                </div>
              ) : (
                <div className="rounded-lg bg-[#14181c] border border-white/[0.08] p-6 text-center">
                  <p className="text-sm text-zinc-300 font-medium">
                    Belum ada judul yang tersedia di katalog MARU saat ini.
                  </p>
                  {unavailableItems.length > 0 && (
                    <p className="text-xs text-zinc-500 mt-1">
                      Daftar filmografi atau koleksi di TMDB dapat dilihat pada bagian di bawah.
                    </p>
                  )}
                </div>
              )}
            </section>

            {/* Section 2: Judul Lainnya di TMDB */}
            {!matching && unavailableItems.length > 0 && (
              <section aria-labelledby="unavailable-heading">
                <div className="flex items-center gap-2.5 mb-5">
                  <span className="w-1 h-5 bg-zinc-600 rounded-sm shrink-0" aria-hidden="true" />
                  <h2
                    id="unavailable-heading"
                    className="text-lg sm:text-xl font-bold text-zinc-200 tracking-tight"
                  >
                    Judul Lainnya di TMDB
                  </h2>
                </div>

                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4 opacity-80">
                  {unavailableItems.map((entry, idx) => {
                    const isSeries = entry.mediaType === 'series';
                    const key = `tmdb-${entry.mediaType}-${entry.tmdbId}-${idx}`;

                    return (
                      <article
                        key={key}
                        className="rounded-lg overflow-hidden bg-[#14181c] border border-white/[0.08] flex flex-col"
                      >
                        <div className="relative aspect-[2/3] bg-zinc-950">
                          {entry.posterUrl ? (
                            <Image
                              src={entry.posterUrl}
                              alt={entry.title}
                              fill
                              sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 16vw"
                              className="object-cover"
                            />
                          ) : (
                            <div
                              className="w-full h-full flex items-center justify-center text-zinc-600"
                              aria-hidden="true"
                            >
                              {isSeries ? (
                                <Television weight="duotone" className="w-9 h-9" />
                              ) : (
                                <FilmStrip weight="duotone" className="w-9 h-9" />
                              )}
                            </div>
                          )}

                          {entry.voteAverage != null && entry.voteAverage > 0 && (
                            <span className="absolute top-2 left-2 flex items-center gap-1 px-1.5 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-amber-400 border border-white/10 tabular-nums">
                              <Star weight="fill" className="w-3 h-3 text-amber-400" aria-hidden="true" />
                              {Number(entry.voteAverage).toFixed(1)}
                            </span>
                          )}

                          {entry.year && (
                            <span className="absolute top-2 right-2 px-1.5 py-0.5 rounded bg-black/85 text-[11px] font-medium text-zinc-200 border border-white/10 tabular-nums">
                              {entry.year}
                            </span>
                          )}
                        </div>

                        <div className="p-3 flex-1 flex flex-col justify-between gap-2">
                          <div>
                            <h3
                              className="text-xs sm:text-sm font-semibold text-zinc-100 line-clamp-1 leading-snug"
                              title={entry.title}
                            >
                              {entry.title}
                            </h3>
                            {entry.roleLabel && (
                              <p
                                className="text-[11px] text-zinc-400 line-clamp-1 mt-0.5"
                                title={entry.roleLabel}
                              >
                                {entry.roleLabel}
                              </p>
                            )}
                          </div>

                          <span className="inline-block self-start px-2 py-0.5 rounded bg-white/[0.04] border border-white/[0.08] text-[10px] font-medium text-zinc-400">
                            Belum di katalog
                          </span>
                        </div>
                      </article>
                    );
                  })}
                </div>
              </section>
            )}
          </div>
        </>
      )}
    </main>
  );
}

export default function ExplorePage() {
  return (
    <div className="min-h-screen bg-[#0b0c0f] flex flex-col">
      <Navbar />
      <div className="flex-1">
        <Suspense fallback={<ExploreSkeleton />}>
          <ExploreContent />
        </Suspense>
      </div>
      <Footer />
    </div>
  );
}
