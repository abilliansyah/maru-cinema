'use client';

import { useEffect, useState } from 'react';
import Navbar from '@/components/Navbar';
import HeroSection from '@/components/HeroSection';
import FilmRow from '@/components/FilmRow';
import SeriesRow from '@/components/SeriesRow';
import FilmGrid from '@/components/FilmGrid';
import Footer from '@/components/Footer';
import { catalog, series as seriesApi, history } from '@/lib/api';
import { useAuth } from '@/hooks/useAuth';

// ── Homepage ──────────────────────────────────────────────────────────────────
export default function Home() {
  const { isAuthenticated } = useAuth();
  const [continueWatching, setContinueWatching] = useState([]);
  const [popularThisYear,  setPopularThisYear]  = useState([]);
  const [heroSlides,      setHeroSlides]      = useState([]);
  const [trendingFilms,   setTrendingFilms]   = useState([]);
  const [recentFilms,     setRecentFilms]     = useState([]);
  const [seriesData,      setSeriesData]      = useState([]);
  const [loading,         setLoading]         = useState(true);

  useEffect(() => {
    let active = true;
    setLoading(true);

    Promise.all([
      fetch('/api/featured').then((r) => (r.ok ? r.json() : null)).catch(() => null),
      catalog.list({ limit: 20, offset: 0 }).catch(() => []),
      catalog.list({ limit: 24, offset: 20 }).catch(() => []),
      seriesApi.list({ limit: 20 }).catch(() => []),
    ])
      .then(([featured, trending, recent, seriesRes]) => {
        if (!active) return;
        if (featured) {
          setPopularThisYear(featured.popularThisYear || []);
          setHeroSlides(featured.heroSlides || []);
        }
        setTrendingFilms(trending || []);
        setRecentFilms(recent || []);

        const seriesList = Array.isArray(seriesRes)
          ? seriesRes
          : seriesRes?.series || seriesRes?.value || [];
        setSeriesData(seriesList);
      })
      .catch(() => {
        if (!active) return;
        setTrendingFilms([]);
        setRecentFilms([]);
        setSeriesData([]);
      })
      .finally(() => { if (active) setLoading(false); });

    return () => { active = false; };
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
    return () => { active = false; };
  }, [isAuthenticated]);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black">

        {/* Full-bleed hero carousel — IDLIX style dengan film populer teratas */}
        <HeroSection initialSlides={heroSlides} />

        {/* Continue Watching row (authenticated users only) */}
        {continueWatching.length > 0 && (
          <FilmRow
            title="Lanjutkan Menonton"
            films={continueWatching}
          />
        )}

        {/* Baris Film Populer Tahun Ini (Berdasarkan 3 Variabel TMDB: Tahun + Reviewer + Rating) */}
        {popularThisYear.length > 0 && (
          <FilmRow
            title="Sedang Populer Tahun Ini"
            films={popularThisYear}
            loading={loading}
            viewAllHref="/films"
          />
        )}

        {/* Trending Films row */}
        <FilmRow
          title="Trending Hari Ini"
          films={trendingFilms}
          loading={loading}
          viewAllHref="/films"
        />

        {/* Serial TV Populer row */}
        <SeriesRow
          title="Serial TV Populer"
          items={seriesData}
          loading={loading}
        />

        {/* Recent films grid */}
        <FilmGrid
          title="Film Terbaru"
          films={recentFilms}
          loading={loading}
          showAll={false}
          viewAllHref="/films"
        />

        {/* Popular this week */}
        {!loading && trendingFilms.length > 5 && (
          <FilmRow
            title="Populer Minggu Ini"
            films={trendingFilms.slice(0, 12)}
            viewAllHref="/films"
          />
        )}

      </main>
      <Footer />
    </>
  );
}
