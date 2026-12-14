'use client';

import { useState, useEffect, useRef } from 'react';
import {
  MagnifyingGlass, List, ListBullets, X, FilmSlate,
  User, UserCircle, SignOut, BookmarkSimple, Television, CaretDown,
  Star, ArrowRight, GearSix, ClockCounterClockwise,
} from '@phosphor-icons/react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useAuth } from '@/hooks/useAuth';
import { catalog, series as seriesApi, mergeSearchResults } from '@/lib/api';
import {
  addRecentSearch,
  loadRecentSearches,
  removeRecentSearch,
  saveRecentSearches,
  shouldIgnoreGlobalShortcut,
} from '@/lib/searchHistory';
import EmailVerificationBanner from '@/components/EmailVerificationBanner';
import MaruLogo from '@/components/MaruLogo';

// Helper highlight matching text in title
function highlightMatch(text, query) {
  if (!query || !text) return text;
  const lowerText = text.toLowerCase();
  const lowerQuery = query.toLowerCase();
  const idx = lowerText.indexOf(lowerQuery);
  if (idx === -1) return text;
  return (
    <>
      {text.slice(0, idx)}
      <span className="text-rose-400 font-bold bg-rose-500/10 px-0.5 rounded">
        {text.slice(idx, idx + query.length)}
      </span>
      {text.slice(idx + query.length)}
    </>
  );
}

// ── Navigation links ──────────────────────────────────────────────────────────
const NAV_LINKS = [
  { href: '/',       label: 'Beranda',   icon: null           },
  { href: '/films',  label: 'Film',      icon: FilmSlate      },
  { href: '/series', label: 'Serial TV', icon: Television     },
  { href: '/lists',  label: 'List',      icon: ListBullets    },
];

export default function Navbar() {
  const router   = useRouter();
  const pathname = usePathname();
  const { user, isAuthenticated, logout } = useAuth();
  const profileHref = user?.username ? `/u/${user.username}` : '/watchlist';

  const [isSearchOpen,   setIsSearchOpen]   = useState(false);
  const [isMobileOpen,   setIsMobileOpen]   = useState(false);
  const [isUserMenuOpen, setIsUserMenuOpen] = useState(false);
  const [searchQuery,    setSearchQuery]    = useState('');
  const [scrolled,       setScrolled]       = useState(false);
  const searchContainerRef = useRef(null);
  const searchInputRef = useRef(null);

  const [searchResults, setSearchResults] = useState([]);
  const [searchLoading, setSearchLoading] = useState(false);
  const [recentSearches, setRecentSearches] = useState([]);
  const [activeIndex, setActiveIndex] = useState(-1);

  useEffect(() => {
    setRecentSearches(loadRecentSearches());
  }, []);

  useEffect(() => {
    const onGlobalKeyDown = (e) => {
      const isCtrlK = (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k';
      const isSlash = e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey;
      if (!isCtrlK && !isSlash) return;
      if (isSlash && shouldIgnoreGlobalShortcut(e.target)) return;

      e.preventDefault();
      setIsSearchOpen(true);
      if (searchInputRef.current) {
        searchInputRef.current.focus();
        searchInputRef.current.select?.();
      }
    };
    window.addEventListener('keydown', onGlobalKeyDown);
    return () => window.removeEventListener('keydown', onGlobalKeyDown);
  }, []);

  useEffect(() => {
    setActiveIndex(-1);
  }, [searchQuery, isSearchOpen]);

  useEffect(() => {
    if (isSearchOpen) {
      searchInputRef.current?.focus();
    }
  }, [isSearchOpen]);

  useEffect(() => {
    const q = searchQuery.trim();
    if (q.length < 2) {
      setSearchResults([]);
      setSearchLoading(false);
      return;
    }

    let mounted = true;
    const timeoutId = setTimeout(async () => {
      try {
        setSearchLoading(true);
        const [filmRes, seriesRes] = await Promise.all([
          catalog.search(q).catch(() => []),
          seriesApi.list({ q, limit: 5 }).catch(() => []),
        ]);

        if (!mounted) return;
        setSearchResults(mergeSearchResults(filmRes, seriesRes, q));
      } finally {
        if (mounted) {
          setSearchLoading(false);
        }
      }
    }, 180);

    return () => {
      mounted = false;
      clearTimeout(timeoutId);
    };
  }, [searchQuery]);

  // Top predicted title from search results
  const topMatch = searchResults && searchResults.length > 0 ? searchResults[0] : null;
  let predictedTitle = '';
  let ghostText = '';

  if (topMatch && searchQuery.trim().length >= 2) {
    const lowerTitle = topMatch.title.toLowerCase();
    const lowerQuery = searchQuery.toLowerCase();
    if (lowerTitle.startsWith(lowerQuery)) {
      predictedTitle = topMatch.title;
      ghostText = topMatch.title.slice(searchQuery.length);
    } else {
      predictedTitle = topMatch.title;
    }
  }

  // Suggestion chips: distinct predicted titles
  const predictionChips = Array.from(
    new Set(
      (searchResults || [])
        .map((f) => f.title)
        .filter((t) => t && t.toLowerCase() !== searchQuery.trim().toLowerCase())
        .slice(0, 4)
    )
  );

  const recordRecentSearch = (term) => {
    setRecentSearches((prev) => {
      const next = addRecentSearch(prev, term);
      saveRecentSearches(next);
      return next;
    });
  };

  const handleRemoveRecentSearch = (term) => {
    setRecentSearches((prev) => {
      const next = removeRecentSearch(prev, term);
      saveRecentSearches(next);
      return next;
    });
  };

  const handleClearRecentSearches = () => {
    setRecentSearches([]);
    saveRecentSearches([]);
    setActiveIndex(-1);
  };

  const visibleResults = searchResults.slice(0, 6);
  const isShowingLiveResults = searchQuery.trim().length >= 2;
  const isShowingRecent = !isShowingLiveResults && recentSearches.length > 0;

  const handleApplyPrediction = (title) => {
    recordRecentSearch(title);
    setSearchQuery('');
    router.push(`/search?q=${encodeURIComponent(title)}`);
    setIsSearchOpen(false);
  };

  const handleKeyDown = (e) => {
    if ((e.key === 'Tab' || e.key === 'ArrowRight') && predictedTitle) {
      e.preventDefault();
      setSearchQuery(predictedTitle);
      return;
    }
    if (e.key === 'Escape') {
      setIsSearchOpen(false);
      return;
    }

    const activeListLength = isShowingLiveResults
      ? visibleResults.length
      : isShowingRecent
      ? recentSearches.length
      : 0;

    if (e.key === 'ArrowDown' && activeListLength > 0) {
      e.preventDefault();
      setActiveIndex((prev) => (prev + 1) % activeListLength);
      return;
    }
    if (e.key === 'ArrowUp' && activeListLength > 0) {
      e.preventDefault();
      setActiveIndex((prev) => (prev <= 0 ? activeListLength - 1 : prev - 1));
      return;
    }
    if (e.key === 'Enter' && activeIndex >= 0 && activeListLength > 0) {
      e.preventDefault();
      if (isShowingLiveResults) {
        const picked = visibleResults[activeIndex];
        if (picked) {
          recordRecentSearch(picked.title);
          setIsSearchOpen(false);
          setSearchQuery('');
          router.push(picked.type === 'series' ? `/series/${picked.slug}` : `/film/${picked.slug}`);
        }
      } else if (isShowingRecent) {
        const pickedTerm = recentSearches[activeIndex];
        if (pickedTerm) {
          handleApplyPrediction(pickedTerm);
        }
      }
    }
  };

  // Close search dropdown on outside click
  useEffect(() => {
    const handleClickOutside = (e) => {
      if (searchContainerRef.current && !searchContainerRef.current.contains(e.target)) {
        setIsSearchOpen(false);
      }
    };
    if (isSearchOpen) {
      document.addEventListener('mousedown', handleClickOutside);
    }
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, [isSearchOpen]);

  /* scroll-aware: transparan di atas, hitam pekat setelah scroll */
  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 60);
    window.addEventListener('scroll', onScroll, { passive: true });
    onScroll();
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  /* tutup mobile menu saat navigasi */
  useEffect(() => { setIsMobileOpen(false); }, [pathname]);

  const handleLogout = () => { logout(); setIsUserMenuOpen(false); router.push('/'); };

  const handleSearchSubmit = (e) => {
    e.preventDefault();
    const trimmed = searchQuery.trim();
    if (!trimmed) return;
    recordRecentSearch(trimmed);
    router.push(`/search?q=${encodeURIComponent(trimmed)}`);
    setIsSearchOpen(false);
    setSearchQuery('');
  };

  const isActive = (href) =>
    href === '/' ? pathname === '/' : pathname.startsWith(href);

  return (
    <>
      {isSearchOpen && (
        <div
          aria-hidden="true"
          onClick={() => setIsSearchOpen(false)}
          className="fixed inset-0 bg-black/60 backdrop-blur-sm z-40 transition-opacity duration-200"
        />
      )}

      {/* ── Main Navbar ──────────────────────────────────────────────────── */}
      <nav
        className={`fixed top-0 inset-x-0 z-50 transition-all duration-300 ${
          scrolled ? 'px-3 sm:px-6 pt-2.5' : 'px-0 pt-0'
        }`}
      >
        <div
          className={`max-w-[1440px] mx-auto flex items-center justify-between gap-4 transition-all duration-300 ${
            scrolled
              ? 'h-14 px-5 sm:px-7 rounded-full bg-black/75 backdrop-blur-xl border border-white/[0.08] shadow-2xl shadow-black/70'
              : 'h-16 px-4 sm:px-6 lg:px-8 bg-transparent border border-transparent'
          }`}
        >

          {/* MARU Logo - Imperial Cinema Lockup */}
          <Link
            href="/"
            className="group select-none flex-shrink-0 inline-flex items-center transition-opacity hover:opacity-90"
            aria-label="MARU - Beranda"
          >
            <MaruLogo variant="lockup" size="md" />
          </Link>

          {/* Desktop Nav Links */}
          <div className="hidden md:flex items-center gap-1">
            {NAV_LINKS.map(({ href, label, icon: Icon }) => {
              const active = isActive(href);
              return (
                <Link
                  key={href}
                  href={href}
                  className={`flex items-center gap-1.5 px-4 py-1.5 rounded-full text-xs font-semibold tracking-wide transition-colors ${
                    active
                      ? 'bg-[#e11d48]/20 text-rose-400 border border-[#e11d48]/25'
                      : 'text-zinc-200 hover:text-white hover:bg-white/[0.06] border border-transparent'
                  }`}
                >
                  {Icon && <Icon weight={active ? 'fill' : 'regular'} className="w-3.5 h-3.5" aria-hidden="true" />}
                  {label}
                </Link>
              );
            })}
          </div>

          {/* Right side */}
          <div className="ml-auto flex items-center gap-2">

            {/* Search icon / inline input with predictive autocomplete */}
            {isSearchOpen ? (
              <div ref={searchContainerRef} className="relative flex items-center">
                <form onSubmit={handleSearchSubmit} className="flex items-center gap-1.5 sm:gap-2">
                  <div className="relative flex items-center bg-[#14181c] rounded-md border border-white/[0.12] focus-within:border-[#e11d48] transition-colors">
                    <MagnifyingGlass weight="bold" className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-rose-400 pointer-events-none z-10" aria-hidden="true" />
                    
                    {/* Ghost text overlay for real-time predictive word completion */}
                    {ghostText && (
                      <div
                        aria-hidden="true"
                        className="absolute inset-0 pl-9 pr-9 py-2 pointer-events-none flex items-center text-sm font-normal overflow-hidden whitespace-pre select-none z-0"
                      >
                        <span className="opacity-0">{searchQuery}</span>
                        <span className="text-slate-500/70 font-medium">{ghostText}</span>
                      </div>
                    )}

                    <input
                      ref={searchInputRef}
                      autoFocus
                      type="text"
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      onKeyDown={handleKeyDown}
                      placeholder="Cari film, serial (mis: ince)..."
                      aria-label="Cari film dan serial"
                      className="w-56 sm:w-80 md:w-96 pl-9 pr-8 py-2 bg-transparent rounded-md text-sm text-white placeholder-zinc-500 focus:outline-none relative z-10"
                    />

                    {/* Clear button */}
                    {searchQuery && (
                      <button
                        type="button"
                        onClick={() => setSearchQuery('')}
                        className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white p-0.5 z-20"
                        aria-label="Hapus teks"
                      >
                        <X weight="bold" className="w-3.5 h-3.5" />
                      </button>
                    )}
                  </div>

                  <button
                    type="button"
                    onClick={() => { setIsSearchOpen(false); setSearchQuery(''); }}
                    className="p-2 text-slate-400 hover:text-white transition-colors rounded-full hover:bg-white/[0.06]"
                    aria-label="Tutup pencarian"
                  >
                    <X weight="bold" className="w-4 h-4" />
                  </button>
                </form>

                {/* Dropdown: Recent Searches when query < 2 chars */}
                {isShowingRecent && (
                  <div className="absolute top-full mt-2 right-0 w-[calc(100vw-32px)] sm:w-[420px] max-w-[460px] bg-[#14181c] border border-white/[0.12] rounded-xl overflow-hidden shadow-2xl shadow-black/90 z-50">
                    <div className="flex items-center justify-between px-3.5 py-2.5 border-b border-white/[0.08]">
                      <span className="inline-flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
                        <ClockCounterClockwise weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" aria-hidden="true" />
                        Pencarian Terakhir
                      </span>
                      <button
                        type="button"
                        onClick={handleClearRecentSearches}
                        className="text-[11px] font-medium text-zinc-400 hover:text-white transition-colors"
                      >
                        Hapus semua
                      </button>
                    </div>
                    <div className="max-h-64 overflow-y-auto divide-y divide-white/[0.05]">
                      {recentSearches.map((term, idx) => (
                        <div
                          key={term}
                          className={`flex items-center justify-between gap-2 px-3.5 py-2 transition-colors ${
                            idx === activeIndex ? 'bg-white/[0.08]' : 'hover:bg-white/[0.05]'
                          }`}
                        >
                          <button
                            type="button"
                            onClick={() => handleApplyPrediction(term)}
                            className="flex-1 text-left flex items-center gap-2.5 min-w-0 text-sm text-zinc-200 hover:text-white"
                          >
                            <MagnifyingGlass className="w-3.5 h-3.5 text-zinc-500 shrink-0" aria-hidden="true" />
                            <span className="truncate">{term}</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => handleRemoveRecentSearch(term)}
                            aria-label={`Hapus ${term} dari riwayat pencarian`}
                            className="p-1 rounded text-zinc-500 hover:text-white transition-colors shrink-0"
                          >
                            <X weight="bold" className="w-3 h-3" aria-hidden="true" />
                          </button>
                        </div>
                      ))}
                    </div>
                  </div>
                )}

                {/* Dropdown with Predictive Autocomplete & Live Results */}
                {isShowingLiveResults && (
                  <div className="absolute top-full mt-2 right-0 w-[calc(100vw-32px)] sm:w-[420px] max-w-[460px] bg-[#14181c] border border-white/[0.12] rounded-xl overflow-hidden shadow-2xl shadow-black/90 z-50">
                    
                    {/* Header: Prediksi kata pencarian selanjutnya */}
                    {predictedTitle && (
                      <div className="p-2.5 bg-white/[0.03] border-b border-white/[0.08]">
                        <div className="flex items-center justify-between px-2 mb-1">
                          <span className="text-[11px] font-bold text-rose-400 uppercase tracking-wider">
                            Prediksi Selanjutnya
                          </span>
                          <span className="text-[10px] text-slate-300 bg-white/[0.08] px-2 py-0.5 rounded-full border border-white/[0.06]">
                            Tekan Tab ⇥
                          </span>
                        </div>
                        <button
                          type="button"
                          onClick={() => handleApplyPrediction(predictedTitle)}
                          className="w-full text-left px-3 py-2 rounded-xl bg-white/[0.04] hover:bg-rose-600/20 border border-white/[0.06] hover:border-rose-500/40 flex items-center justify-between group transition-all"
                        >
                          <div className="flex items-center gap-2.5 min-w-0">
                            <MagnifyingGlass weight="bold" className="w-4 h-4 text-rose-400 flex-shrink-0" />
                            <span className="text-white text-sm font-semibold truncate">
                              {predictedTitle}
                            </span>
                          </div>
                          <span className="text-[11px] text-rose-400 group-hover:translate-x-0.5 transition-transform flex items-center gap-1 flex-shrink-0 font-medium">
                            Tampilkan <ArrowRight className="w-3 h-3" />
                          </span>
                        </button>
                      </div>
                    )}

                    {/* Saran kata kunci lain */}
                    {predictionChips.length > 1 && (
                      <div className="px-3 py-2 flex flex-wrap items-center gap-1.5 border-b border-white/[0.06] bg-black/40">
                        <span className="text-[10px] uppercase font-bold text-slate-500 mr-1">Saran:</span>
                        {predictionChips.map((chipTitle) => (
                          <button
                            key={chipTitle}
                            type="button"
                            onClick={() => handleApplyPrediction(chipTitle)}
                            className="px-2.5 py-1 rounded bg-white/[0.05] hover:bg-white/[0.1] border border-white/[0.08] text-xs text-zinc-300 hover:text-white transition-colors flex items-center gap-1"
                          >
                            <span>{chipTitle}</span>
                          </button>
                        ))}
                      </div>
                    )}

                    {/* List Hasil Film Prediksi */}
                    <div className="max-h-72 overflow-y-auto divide-y divide-white/[0.04]">
                      {searchLoading ? (
                        <div className="p-6 text-center text-slate-400 text-sm flex items-center justify-center gap-2">
                          <div className="w-4 h-4 border-2 border-rose-500 border-t-transparent rounded-full animate-spin" />
                          Mencari film &amp; serial...
                        </div>
                      ) : visibleResults.length > 0 ? (
                        visibleResults.map((f, idx) => (
                          <Link
                            key={`${f.type || 'film'}-${f.slug}`}
                            href={f.type === 'series' ? `/series/${f.slug}` : `/film/${f.slug}`}
                            onClick={() => {
                              recordRecentSearch(f.title);
                              setIsSearchOpen(false);
                              setSearchQuery('');
                            }}
                            className={`flex items-center gap-3 px-3.5 py-2.5 transition-colors group ${
                              idx === activeIndex ? 'bg-white/[0.08]' : 'hover:bg-white/[0.06]'
                            }`}
                          >
                            <div className="w-9 h-12 rounded-md bg-zinc-800 overflow-hidden flex-shrink-0 border border-white/[0.08] relative aspect-[2/3]">
                              {f.poster_url && (
                                /* eslint-disable-next-line @next/next/no-img-element */
                                <img src={f.poster_url} alt={f.title} className="w-full h-full object-cover" />
                              )}
                            </div>
                            <div className="min-w-0 flex-1">
                              <p className="text-white text-sm font-medium truncate group-hover:text-rose-400 transition-colors">
                                {highlightMatch(f.title, searchQuery)}
                              </p>
                              <div className="flex items-center gap-2 mt-0.5 text-xs text-slate-400">
                                {f.vote_average > 0 && (
                                  <span className="flex items-center gap-0.5 text-amber-400 font-bold">
                                    <Star weight="fill" className="w-3 h-3 text-amber-400" />
                                    {Number(f.vote_average).toFixed(1)}
                                  </span>
                                )}
                                {f.release_year > 0 && <span>{f.release_year}</span>}
                                <span
                                  className="text-[10px] uppercase font-semibold tracking-wider px-1.5 py-0.5 rounded bg-white/[0.08] text-zinc-300 border border-white/[0.08]"
                                >
                                  {f.type === 'series' ? 'SERIAL' : 'FILM'}
                                </span>
                              </div>
                            </div>
                          </Link>
                        ))
                      ) : (
                        <div className="p-6 text-center text-slate-400 text-sm">
                          Tidak ada film atau serial dengan kata kunci &ldquo;{searchQuery}&rdquo;
                        </div>
                      )}
                    </div>

                    {/* Footer: Lihat semua hasil */}
                    {searchResults.length > 0 && (
                      <button
                        type="button"
                        onClick={handleSearchSubmit}
                        className="w-full py-2.5 px-4 bg-zinc-900/90 hover:bg-zinc-800/90 border-t border-white/[0.08] text-center text-xs font-semibold text-rose-400 hover:text-rose-300 transition-colors flex items-center justify-center gap-1.5"
                      >
                        <span>Lihat semua {searchResults.length} hasil untuk &ldquo;{searchQuery}&rdquo;</span>
                        <ArrowRight className="w-3.5 h-3.5" />
                      </button>
                    )}
                  </div>
                )}
              </div>
            ) : (
              <>
                <button
                  type="button"
                  onClick={() => setIsSearchOpen(true)}
                  className="hidden sm:inline-flex items-center gap-2 px-3 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] text-xs text-zinc-300 hover:text-white transition-colors"
                  aria-label="Buka pencarian (tekan / atau Ctrl+K)"
                >
                  <MagnifyingGlass weight="bold" className="w-3.5 h-3.5 text-zinc-400" aria-hidden="true" />
                  <span>Cari...</span>
                  <kbd className="px-1.5 py-0.5 text-[10px] font-mono rounded bg-black/50 border border-white/[0.12] text-zinc-400">
                    /
                  </kbd>
                </button>
                <button
                  type="button"
                  onClick={() => setIsSearchOpen(true)}
                  className="sm:hidden p-2 text-slate-300 hover:text-white transition-colors duration-150"
                  aria-label="Buka pencarian"
                >
                  <MagnifyingGlass weight="bold" className="w-5 h-5" />
                </button>
              </>
            )}

            {/* User menu / Profil */}
            {isAuthenticated ? (
              <div className="relative">
                <button
                  onClick={() => setIsUserMenuOpen(!isUserMenuOpen)}
                  className="flex items-center gap-2 pl-1 pr-2.5 py-1 rounded-full text-sm font-medium text-zinc-100 hover:bg-white/[0.08] transition-colors"
                  aria-label="Menu akun"
                >
                  <span className="w-7 h-7 rounded-full bg-[#e11d48] text-white text-xs font-bold flex items-center justify-center uppercase shrink-0">
                    {(user?.display_name || user?.username || 'A').trim().charAt(0)}
                  </span>
                  <span className="hidden sm:inline max-w-[120px] truncate text-sm font-medium text-white">
                    {user?.display_name || user?.username || 'Akun'}
                  </span>
                  <CaretDown weight="bold" className="w-3 h-3 text-zinc-400" />
                </button>
                {isUserMenuOpen && (
                  <div className="absolute right-0 top-full mt-2 w-52 bg-[#14181c] border border-white/[0.08] rounded-lg overflow-hidden shadow-2xl z-50">
                    <Link
                      href={profileHref}
                      onClick={() => setIsUserMenuOpen(false)}
                      className="flex items-center gap-2.5 px-4 py-3 text-sm text-zinc-200 hover:bg-white/[0.06] hover:text-white transition-colors"
                    >
                      <UserCircle weight="bold" className="w-4 h-4 text-zinc-400" />
                      Profil Saya
                    </Link>
                    <Link
                      href="/lists?tab=mine"
                      onClick={() => setIsUserMenuOpen(false)}
                      className="flex items-center gap-2.5 px-4 py-3 text-sm text-zinc-200 hover:bg-white/[0.06] hover:text-white transition-colors"
                    >
                      <ListBullets weight="bold" className="w-4 h-4 text-zinc-400" />
                      List Saya
                    </Link>
                    <Link
                      href="/watchlist"
                      onClick={() => setIsUserMenuOpen(false)}
                      className="flex items-center gap-2.5 px-4 py-3 text-sm text-zinc-200 hover:bg-white/[0.06] hover:text-white transition-colors"
                    >
                      <BookmarkSimple weight="bold" className="w-4 h-4 text-zinc-400" />
                      Daftar Tonton
                    </Link>
                    <Link
                      href="/pengaturan"
                      onClick={() => setIsUserMenuOpen(false)}
                      className="flex items-center gap-2.5 px-4 py-3 text-sm text-zinc-200 hover:bg-white/[0.06] hover:text-white transition-colors"
                    >
                      <GearSix weight="bold" className="w-4 h-4 text-zinc-400" />
                      Pengaturan
                    </Link>
                    <hr className="border-white/[0.08]" />
                    <button
                      onClick={handleLogout}
                      className="w-full flex items-center gap-2.5 px-4 py-3 text-sm text-zinc-300 hover:bg-white/[0.06] hover:text-white transition-colors text-left"
                    >
                      <SignOut weight="bold" className="w-4 h-4 text-zinc-400" />
                      Keluar
                    </button>
                  </div>
                )}
              </div>
            ) : (
              <Link
                href="/login"
                className="flex items-center gap-1.5 px-3 py-1.5 rounded-full text-sm font-medium text-zinc-200 hover:text-white hover:bg-white/[0.08] transition-colors"
              >
                <User weight="bold" className="w-4 h-4" />
                <span className="hidden sm:inline">Masuk</span>
              </Link>
            )}

            {/* Mobile hamburger */}
            <button
              onClick={() => setIsMobileOpen(!isMobileOpen)}
              className="md:hidden p-2 text-slate-300 hover:text-white transition-colors"
              aria-label={isMobileOpen ? 'Tutup menu' : 'Buka menu'}
            >
              {isMobileOpen ? <X weight="bold" className="w-5 h-5" /> : <List weight="bold" className="w-5 h-5" />}
            </button>
          </div>
        </div>

        {/* Mobile menu */}
        {isMobileOpen && (
          <div className="md:hidden bg-[#0d0d0d] border-t border-white/[0.06] px-4 py-3 space-y-1">
            {NAV_LINKS.map(({ href, label, icon: Icon }) => {
              const active = isActive(href);
              return (
                <Link
                  key={href}
                  href={href}
                  className={`flex items-center gap-2 px-3 py-2.5 rounded text-sm font-medium transition-colors ${
                    active ? 'text-white bg-white/[0.08]' : 'text-slate-300 hover:text-white hover:bg-white/[0.05]'
                  }`}
                >
                  {Icon && <Icon weight={active ? 'fill' : 'regular'} className="w-4 h-4" />}
                  {label}
                </Link>
              );
            })}

            {isAuthenticated && (
              <div className="pt-2 mt-2 border-t border-white/[0.08] space-y-1">
                <Link
                  href={profileHref}
                  onClick={() => setIsMobileOpen(false)}
                  className="flex items-center gap-2 px-3 py-2.5 rounded text-sm font-medium text-slate-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                >
                  <UserCircle weight="bold" className="w-4 h-4" />
                  Profil Saya
                </Link>
                <Link
                  href="/lists?tab=mine"
                  onClick={() => setIsMobileOpen(false)}
                  className="flex items-center gap-2 px-3 py-2.5 rounded text-sm font-medium text-slate-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                >
                  <ListBullets weight="bold" className="w-4 h-4" />
                  List Saya
                </Link>
                <Link
                  href="/watchlist"
                  onClick={() => setIsMobileOpen(false)}
                  className="flex items-center gap-2 px-3 py-2.5 rounded text-sm font-medium text-slate-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                >
                  <BookmarkSimple weight="bold" className="w-4 h-4" />
                  Daftar Tonton
                </Link>
                <Link
                  href="/pengaturan"
                  onClick={() => setIsMobileOpen(false)}
                  className="flex items-center gap-2 px-3 py-2.5 rounded text-sm font-medium text-slate-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                >
                  <GearSix weight="bold" className="w-4 h-4" />
                  Pengaturan
                </Link>
                <button
                  onClick={() => { setIsMobileOpen(false); handleLogout(); }}
                  className="w-full flex items-center gap-2 px-3 py-2.5 rounded text-sm font-medium text-slate-300 hover:text-white hover:bg-white/[0.05] transition-colors text-left"
                >
                  <SignOut weight="bold" className="w-4 h-4" />
                  Keluar
                </button>
              </div>
            )}
          </div>
        )}

        <EmailVerificationBanner scrolled={scrolled} />
      </nav>

      {/* Overlay to close user menu */}
      {isUserMenuOpen && (
        <div className="fixed inset-0 z-40" onClick={() => setIsUserMenuOpen(false)} aria-hidden="true" />
      )}
    </>
  );
}
