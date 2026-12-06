'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Play, Star, SpeakerHigh, SpeakerSlash } from '@phosphor-icons/react';

// Upgrade TMDB image URL to target resolution without importing server-only TMDBKeyManager
function upgradeTmdbBackdrop(url, size = 'original') {
  if (!url || typeof url !== 'string') return '';
  const match = url.match(/^https?:\/\/image\.tmdb\.org\/t\/p\/[^/]+\/(.+)$/);
  return match ? `https://image.tmdb.org/t/p/${size}/${match[1]}` : url;
}

// Ekstrak ID Video dari URL YouTube trailer
function extractYouTubeId(url) {
  if (!url) return null;
  const regExp = /^.*(youtu.be\/|v\/|u\/\w\/|embed\/|watch\?v=|\&v=)([^#\&\?]*).*/;
  const match = url.match(regExp);
  return (match && match[2].length === 11) ? match[2] : null;
}

// Format menit ke format durasi ramah (mis. 173 mnt -> "2 jam 53 mnt")
function formatDuration(runtimeMin) {
  if (!runtimeMin || runtimeMin <= 0) return '';
  const hours = Math.floor(runtimeMin / 60);
  const minutes = runtimeMin % 60;
  if (hours > 0 && minutes > 0) return `${hours} jam ${minutes} mnt`;
  if (hours > 0) return `${hours} jam`;
  return `${minutes} mnt`;
}

// ── HeroSlide: satu item carousel dengan HD TMDB backdrop & auto trailer ──────
function HeroSlide({ item, isActive, isMuted, onToggleMute }) {
  // Initialize hooks FIRST before any conditional logic
  const [posterSrc, setPosterSrc] = useState('');
  const [logoError, setLogoError] = useState(false);
  const [showVideo, setShowVideo] = useState(false);
  const [videoLoaded, setVideoLoaded] = useState(false);

  // Extract values with safe defaults
  const {
    title = '', overview = '', backdropUrl, backdrop_url, backdrop_path, poster_url, poster_path,
    release_year, first_air_year, rating, vote_average, genres = [], slug = '',
    type, number_of_seasons, runtime_min, tagline, logoUrl, trailer_url,
  } = item || {};

  const ytId = extractYouTubeId(trailer_url);
  const tmdbBackdrop = backdropUrl || backdrop_url || backdrop_path || poster_url || poster_path;

  // Sync poster saat item berubah — selalu utamakan HD TMDB backdrop (/original)
  useEffect(() => {
    if (!item) {
      setPosterSrc('');
      return;
    }
    if (tmdbBackdrop) {
      setPosterSrc(upgradeTmdbBackdrop(tmdbBackdrop, 'original'));
    } else if (ytId) {
      setPosterSrc(`https://img.youtube.com/vi/${ytId}/maxresdefault.jpg`);
    } else {
      setPosterSrc('');
    }
  }, [item, ytId, tmdbBackdrop]);

  // Reset logo fallback state saat logoUrl berubah
  useEffect(() => {
    setLogoError(false);
  }, [logoUrl]);

  const handlePosterError = () => {
    if (!posterSrc) return;
    if (posterSrc.includes('image.tmdb.org/t/p/original/')) {
      setPosterSrc(upgradeTmdbBackdrop(posterSrc, 'w1280'));
    } else if (ytId && !posterSrc.includes('img.youtube.com')) {
      setPosterSrc(`https://img.youtube.com/vi/${ytId}/maxresdefault.jpg`);
    } else if (ytId && posterSrc.includes('maxresdefault')) {
      setPosterSrc(`https://img.youtube.com/vi/${ytId}/hqdefault.jpg`);
    } else {
      setPosterSrc('');
    }
  };

  // Logic auto-run video trailer setelah 2 detik berada di slide yang aktif
  useEffect(() => {
    let timer = null;
    if (isActive && ytId) {
      timer = setTimeout(() => {
        setShowVideo(true);
      }, 2000);
    } else {
      setShowVideo(false);
      setVideoLoaded(false);
    }
    return () => {
      if (timer) clearTimeout(timer);
    };
  }, [isActive, ytId]);

  // Early return AFTER all hooks have been called
  if (!item) return null;

  const year = release_year || first_air_year;
  const isTV = type === 'series';
  const href = isTV ? `/series/${slug}` : `/watch/${slug}`;
  const genreList = Array.isArray(genres) ? genres : (genres ? [genres] : []);
  const displayRating = rating || parseFloat(vote_average) || 0;
  const durationText = formatDuration(runtime_min);

  return (
    <div
      className={`absolute inset-0 transition-opacity duration-700 ease-in-out ${
        isActive ? 'opacity-100 z-10' : 'opacity-0 z-0 pointer-events-none'
      }`}
      aria-hidden={!isActive}
    >
      {/* ── Background Layer 1: Full-HD TMDB Backdrop (fallback YouTube) ── */}
      <div className={`absolute inset-0 transition-opacity duration-1000 ${showVideo && videoLoaded ? 'opacity-0' : 'opacity-100'}`}>
        {posterSrc && (
          /* eslint-disable-next-line @next/next/no-img-element */
          <img
            src={posterSrc}
            alt={title}
            onError={handlePosterError}
            className="w-full h-full object-cover object-center opacity-100"
          />
        )}
      </div>

      {/* ── Background Layer 2: Auto-run Video Trailer dari YouTube ── */}
      {showVideo && ytId && (
        <div className={`absolute inset-0 overflow-hidden transition-opacity duration-1000 pointer-events-none ${videoLoaded ? 'opacity-100' : 'opacity-0'}`}>
          <iframe
            src={`https://www.youtube.com/embed/${ytId}?autoplay=1&mute=${isMuted ? 1 : 0}&controls=0&showinfo=0&rel=0&iv_load_policy=3&modestbranding=1&loop=1&playlist=${ytId}&playsinline=1&enablejsapi=1`}
            title={`${title} Trailer`}
            allow="autoplay; encrypted-media"
            onLoad={() => setVideoLoaded(true)}
            className="w-full h-full scale-[1.35] origin-center object-cover pointer-events-none"
          />
        </div>
      )}

      {/* Cinematic IDLIX-Style Vignettes: tajam di kanan, kontras tinggi di kiri & bawah */}
      <div className="absolute inset-0 bg-gradient-to-r from-[#07080b]/90 via-[#07080b]/45 to-transparent" />
      <div className="absolute inset-0 bg-gradient-to-t from-[#07080b] via-[#07080b]/35 to-transparent" />

      {/* Konten Hero Slide */}
      <div className="absolute bottom-0 left-0 right-0 pb-16 sm:pb-20 pt-20">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-10">
          <div className="max-w-2xl space-y-3">

            {/* Category badge — Solid Crimson / Indigo */}
            <div className="flex items-center gap-2.5">
              <span className={`inline-flex items-center px-2.5 py-0.5 rounded text-[11px] font-bold tracking-wider uppercase shadow-sm ${
                isTV
                  ? 'bg-indigo-600 text-white'
                  : 'bg-rose-600 text-white'
              }`}>
                {isTV ? 'SERIAL TV' : 'FILM'}
              </span>

              {/* Status Trailer Aktif */}
              {showVideo && videoLoaded && (
                <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded bg-black/60 backdrop-blur-md border border-white/10 text-[11px] font-medium text-slate-200">
                  <span className="w-1.5 h-1.5 rounded-full bg-rose-500 animate-pulse" />
                  Trailer Sedang Berputar
                </span>
              )}
            </div>

            {/* Tagline */}
            {tagline && (
              <p className="italic text-slate-200/90 text-xs sm:text-sm tracking-wide drop-shadow-md">
                {tagline}
              </p>
            )}

            {/* Title: Official TMDB PNG Logo atau Fallback Typography */}
            <div className="min-h-[64px] sm:min-h-[88px] flex items-center">
              {logoUrl && !logoError ? (
                /* eslint-disable-next-line @next/next/no-img-element */
                <img
                  src={logoUrl}
                  alt={title}
                  onError={() => setLogoError(true)}
                  className="max-h-24 sm:max-h-32 max-w-[300px] sm:max-w-[460px] object-contain object-left drop-shadow-[0_6px_24px_rgba(0,0,0,0.85)]"
                  loading="eager"
                />
              ) : (
                <h1 className="font-cinematic text-4xl sm:text-5xl lg:text-6xl font-black text-white leading-tight tracking-[0.06em] uppercase drop-shadow-[0_6px_24px_rgba(0,0,0,0.85)]">
                  {title}
                </h1>
              )}
            </div>

            {/* Meta info row: Rating + Tahun + Durasi + Genre */}
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs sm:text-sm font-medium">
              {displayRating > 0 && (
                <span className="flex items-center gap-1 text-amber-400 font-bold px-2 py-0.5 rounded bg-amber-400/10 border border-amber-400/20">
                  <Star weight="fill" className="w-3.5 h-3.5 text-amber-400" />
                  {displayRating.toFixed(1)}
                </span>
              )}
              {year > 0 && <span className="text-slate-200 font-semibold">{year}</span>}
              {number_of_seasons > 0 && (
                <span className="text-slate-200">• {number_of_seasons} Season{number_of_seasons > 1 ? 's' : ''}</span>
              )}
              {durationText && <span className="text-slate-200">• {durationText}</span>}
              {genreList.length > 0 && (
                <span className="text-slate-300">
                  • {genreList.slice(0, 3).map((g) => (typeof g === 'string' ? g : g.Name || g.name)).filter(Boolean).join(', ')}
                </span>
              )}
            </div>

            {/* Overview / Sinopsis dari TMDB */}
            {overview && (
              <p className="text-slate-200/95 text-sm sm:text-base leading-relaxed line-clamp-3 max-w-2xl drop-shadow-md">
                {overview}
              </p>
            )}

            {/* Action Buttons: Tonton & Kontrol Suara Trailer */}
            <div className="flex items-center gap-3 pt-2">
              <Link
                href={href}
                className="inline-flex items-center gap-2 rounded-lg bg-rose-600 hover:bg-rose-500 text-white font-semibold text-sm px-6 py-3 shadow-lg shadow-rose-900/40 transition-all duration-200 hover:scale-[1.02] active:scale-[0.98] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-400 focus-visible:ring-offset-2 focus-visible:ring-offset-[#07080b]"
              >
                <Play weight="fill" className="w-4 h-4" />
                Tonton
              </Link>

              {/* Tombol Mute / Unmute untuk video trailer */}
              {showVideo && videoLoaded && (
                <button
                  type="button"
                  onClick={onToggleMute}
                  aria-label={isMuted ? 'Nyalakan suara trailer' : 'Matikan suara trailer'}
                  className="p-3 rounded-lg bg-black/60 hover:bg-black/80 backdrop-blur-md text-white border border-white/15 transition-all duration-200 hover:scale-105 active:scale-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white/60"
                >
                  {isMuted ? (
                    <SpeakerSlash weight="bold" className="w-4 h-4 text-slate-300" />
                  ) : (
                    <SpeakerHigh weight="fill" className="w-4 h-4 text-rose-400" />
                  )}
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

// ── Main HeroSection ───────────────────────────────────────────────────────────
export default function HeroSection({ initialSlides = [] }) {
  const [slides, setSlides]   = useState(initialSlides);
  const [current, setCurrent] = useState(0);
  const [loaded, setLoaded]   = useState(initialSlides.length > 0);
  const [isMuted, setIsMuted] = useState(true);

  const toggleMute = () => setIsMuted((prev) => !prev);

  // Sinkronisasi jika initialSlides dari parent (page.js) masuk
  useEffect(() => {
    if (initialSlides && initialSlides.length > 0) {
      setSlides(initialSlides);
      setLoaded(true);
    }
  }, [initialSlides]);

  /* Fetch featured films & series jika initialSlides belum ada */
  useEffect(() => {
    if (slides.length > 0) return;
    let active = true;

    fetch('/api/featured')
      .then((res) => (res.ok ? res.json() : null))
      .then((data) => {
        if (!active || !data) return;
        const heroItems = data.heroSlides || [];
        if (heroItems.length > 0) {
          setSlides(heroItems);
        }
        setLoaded(true);
      })
      .catch(() => {
        if (active) setLoaded(true);
      });

    return () => { active = false; };
  }, [slides.length]);

  const hasTrailer = Boolean(extractYouTubeId(slides[current]?.trailer_url));

  /* Auto-advance carousel: 2s poster + 30s trailer (32s) if trailer exists, else 10s */
  useEffect(() => {
    if (slides.length <= 1) return;
    const duration = hasTrailer ? 32000 : 10000;
    const timer = setTimeout(() => {
      setCurrent((prev) => (prev + 1) % slides.length);
    }, duration);
    return () => clearTimeout(timer);
  }, [current, slides.length, hasTrailer]);

  const goTo = (idx) => {
    setCurrent(idx);
  };

  /* Skeleton saat data hero belum siap */
  if (!loaded) {
    return (
      <div className="relative w-full h-[95vh] min-h-[680px] max-h-[1000px] bg-[#07080b] animate-pulse flex items-end pb-24">
        <div className="max-w-[1440px] mx-auto px-6 w-full space-y-3">
          <div className="h-6 w-24 bg-zinc-800/80 rounded-full" />
          <div className="h-14 w-80 bg-zinc-800/80 rounded-lg" />
          <div className="h-4 w-56 bg-zinc-800/80 rounded" />
          <div className="h-4 w-96 bg-zinc-800/80 rounded" />
          <div className="h-11 w-40 bg-zinc-800/80 rounded-full mt-2" />
        </div>
      </div>
    );
  }

  if (slides.length === 0) {
    return (
      <div className="relative w-full h-[95vh] min-h-[680px] max-h-[1000px] bg-gradient-to-br from-black via-zinc-900 to-black flex items-end pb-20">
        <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-10">
          <div className="space-y-4">
            <span className="inline-flex items-center px-2.5 py-0.5 rounded bg-rose-600 text-white text-[11px] font-bold uppercase tracking-wider">
              FILM
            </span>
            <h1 className="font-cinematic text-5xl sm:text-6xl font-black text-white tracking-[0.06em] uppercase">
              SELAMAT DATANG DI MARU
            </h1>
            <p className="text-slate-300 text-base max-w-xl">
              Ribuan film dan serial pilihan kualitas sinematik hadir untuk Anda.
            </p>
            <Link href="/films" className="inline-flex items-center gap-2 rounded-lg bg-rose-600 hover:bg-rose-500 text-white font-semibold text-sm px-6 py-3 shadow-lg shadow-rose-900/40 transition-all duration-200 hover:scale-[1.02] active:scale-[0.98]">
              <Play weight="fill" className="w-4 h-4" />
              Jelajahi Film
            </Link>
          </div>
        </div>
      </div>
    );
  }

  return (
    <section className="relative w-full h-[95vh] min-h-[680px] max-h-[1000px] overflow-hidden bg-[#07080b]">
      {/* Slides */}
      {slides.map((item, idx) => (
        <HeroSlide
          key={item.slug || idx}
          item={item}
          isActive={idx === current}
          isMuted={isMuted}
          onToggleMute={toggleMute}
        />
      ))}

      {/* Capsule Pill Indicators — Modern MARU Style */}
      {slides.length > 1 && (
        <div className="absolute bottom-6 left-6 sm:left-10 max-w-[1440px] flex items-center gap-2 z-20">
          {slides.map((_, idx) => (
            <button
              key={idx}
              type="button"
              onClick={() => goTo(idx)}
              aria-label={`Slide ${idx + 1}`}
              className={`transition-all duration-300 rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-400 ${
                idx === current
                  ? 'w-8 h-2 bg-rose-600 shadow-md shadow-rose-600/40'
                  : 'w-2 h-2 bg-white/30 hover:bg-white/60'
              }`}
            />
          ))}
        </div>
      )}
    </section>
  );
}
