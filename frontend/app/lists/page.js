'use client';

import { Suspense, useCallback, useEffect, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import {
  Clock,
  Compass,
  Fire,
  MagnifyingGlass,
  Plus,
  Stack,
  UserList,
  X,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import ListCollageCard from '@/components/community/ListCollageCard';
import ListFormModal from '@/components/community/ListFormModal';
import { useAuth } from '@/hooks/useAuth';
import { lists } from '@/lib/api';

function ListsGridSkeleton() {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      {Array.from({ length: 6 }).map((_, index) => (
        <div
          key={index}
          className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-3.5 animate-pulse"
        >
          <div className="rounded-lg bg-[#090a0f] p-1.5 border border-white/[0.06]">
            <div className="flex items-center">
              {[0, 1, 2, 3].map((slot) => (
                <div
                  key={slot}
                  className={`flex-1 aspect-[2/3] rounded-md bg-zinc-800/80 ring-1 ring-black/80 ${
                    slot > 0 ? '-ml-3' : ''
                  }`}
                />
              ))}
            </div>
          </div>
          <div className="mt-3 h-4 w-3/4 rounded bg-zinc-800" />
          <div className="mt-3 pt-2.5 border-t border-white/[0.06] flex items-center justify-between">
            <div className="flex items-center gap-2">
              <div className="w-5 h-5 rounded-full bg-zinc-800" />
              <div className="h-3 w-20 rounded bg-zinc-800" />
            </div>
            <div className="h-3 w-16 rounded bg-zinc-800" />
          </div>
        </div>
      ))}
    </div>
  );
}

function ListsPageFallback() {
  return (
    <div className="min-h-screen bg-black text-white flex flex-col">
      <Navbar />
      <main className="flex-1 pt-24 pb-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="mb-8 space-y-2.5 animate-pulse">
            <div className="h-3 w-32 rounded bg-zinc-800" />
            <div className="h-8 w-56 rounded bg-zinc-800" />
            <div className="h-4 w-96 max-w-full rounded bg-zinc-900" />
          </div>
          <ListsGridSkeleton />
        </div>
      </main>
      <Footer />
    </div>
  );
}

function ListsDirectoryContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { isAuthenticated, loading: authLoading } = useAuth();

  const tabParam = searchParams.get('tab');

  const [activeTab, setActiveTab] = useState(tabParam === 'mine' ? 'mine' : 'explore');
  const [sort, setSort] = useState('popular');
  const [searchInput, setSearchInput] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [isCreateOpen, setIsCreateOpen] = useState(false);

  // Sync tab with ?tab=mine query param and auth state
  useEffect(() => {
    if (tabParam === 'mine') {
      if (!authLoading && !isAuthenticated) {
        setActiveTab('explore');
      } else {
        setActiveTab('mine');
      }
    } else if (tabParam === 'explore') {
      setActiveTab('explore');
    }
  }, [tabParam, isAuthenticated, authLoading]);

  // Fall back to explore if user logs out while viewing List Saya
  useEffect(() => {
    if (!authLoading && !isAuthenticated && activeTab === 'mine') {
      setActiveTab('explore');
    }
  }, [authLoading, isAuthenticated, activeTab]);

  // Debounce search query (300ms)
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedQuery(searchInput.trim());
    }, 300);
    return () => clearTimeout(timer);
  }, [searchInput]);

  const fetchLists = useCallback(async () => {
    if (activeTab === 'mine' && authLoading) {
      return;
    }

    try {
      setLoading(true);
      setError('');

      let data;
      if (activeTab === 'mine') {
        if (!isAuthenticated) {
          setItems([]);
          return;
        }
        data = await lists.mine();
      } else {
        data = await lists.browse({
          sort,
          q: debouncedQuery || undefined,
          limit: 30,
          offset: 0,
        });
      }

      setItems(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(err?.message || 'Gagal memuat daftar list. Silakan coba lagi.');
      setItems([]);
    } finally {
      setLoading(false);
    }
  }, [activeTab, authLoading, isAuthenticated, sort, debouncedQuery]);

  useEffect(() => {
    fetchLists();
  }, [fetchLists]);

  const handleTabChange = (nextTab) => {
    setActiveTab(nextTab);
    const nextUrl = nextTab === 'mine' ? '/lists?tab=mine' : '/lists';
    router.replace(nextUrl, { scroll: false });
  };

  const handleCreateClick = () => {
    if (!isAuthenticated) {
      router.push('/login?redirect=/lists');
      return;
    }
    setIsCreateOpen(true);
  };

  const handleCreated = async (created) => {
    if (created?.id) {
      router.push(`/lists/${encodeURIComponent(created.id)}`);
      return;
    }
    await fetchLists();
  };

  return (
    <div className="min-h-screen bg-black text-white flex flex-col">
      <Navbar />

      <main className="flex-1 pt-24 pb-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          {/* Editorial Header */}
          <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4 pb-6 border-b border-white/[0.08]">
            <div>
              <span className="inline-flex items-center gap-1.5 text-[11px] font-bold uppercase tracking-[0.16em] text-[#fb7185] mb-1.5">
                <Stack size={14} weight="bold" aria-hidden="true" />
                Kurasi Komunitas
              </span>
              <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight text-white">
                List Komunitas
              </h1>
              <p className="mt-1.5 text-sm text-zinc-400 max-w-2xl">
                Jelajahi koleksi film dan serial pilihan anggota komunitas, atau susun daftar kurasimu sendiri.
              </p>
            </div>

            <button
              type="button"
              onClick={handleCreateClick}
              className="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors shrink-0"
            >
              <Plus size={16} weight="bold" aria-hidden="true" />
              Buat List Baru
            </button>
          </div>

          {/* Controls Bar: Tabs + Sort + Search */}
          <div className="mt-6 mb-7 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
            {/* Tabs */}
            <div className="inline-flex items-center gap-1.5 p-1 rounded-xl bg-[#14181c] border border-white/[0.08] self-start">
              <button
                type="button"
                onClick={() => handleTabChange('explore')}
                className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs sm:text-sm font-semibold transition-colors ${
                  activeTab === 'explore'
                    ? 'bg-white/[0.1] text-white shadow-sm'
                    : 'text-zinc-400 hover:text-zinc-200'
                }`}
              >
                <Compass size={15} weight={activeTab === 'explore' ? 'fill' : 'regular'} aria-hidden="true" />
                Jelajahi
              </button>

              {isAuthenticated && (
                <button
                  type="button"
                  onClick={() => handleTabChange('mine')}
                  className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs sm:text-sm font-semibold transition-colors ${
                    activeTab === 'mine'
                      ? 'bg-white/[0.1] text-white shadow-sm'
                      : 'text-zinc-400 hover:text-zinc-200'
                  }`}
                >
                  <UserList size={15} weight={activeTab === 'mine' ? 'fill' : 'regular'} aria-hidden="true" />
                  List Saya
                </button>
              )}
            </div>

            {/* Explore-only Sort Pills + Search Input */}
            {activeTab === 'explore' && (
              <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 flex-1 lg:justify-end">
                {/* Sort pills */}
                <div className="inline-flex items-center gap-1.5 self-start sm:self-auto">
                  <button
                    type="button"
                    onClick={() => setSort('popular')}
                    className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-semibold border transition-colors ${
                      sort === 'popular'
                        ? 'bg-[#e11d48]/15 border-[#e11d48]/50 text-[#fb7185]'
                        : 'bg-[#14181c] border-white/[0.08] text-zinc-400 hover:text-white hover:border-white/20'
                    }`}
                  >
                    <Fire size={13} weight={sort === 'popular' ? 'fill' : 'regular'} aria-hidden="true" />
                    Populer
                  </button>

                  <button
                    type="button"
                    onClick={() => setSort('recent')}
                    className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-semibold border transition-colors ${
                      sort === 'recent'
                        ? 'bg-[#00e054]/15 border-[#00e054]/50 text-[#00e054]'
                        : 'bg-[#14181c] border-white/[0.08] text-zinc-400 hover:text-white hover:border-white/20'
                    }`}
                  >
                    <Clock size={13} weight={sort === 'recent' ? 'fill' : 'regular'} aria-hidden="true" />
                    Terbaru
                  </button>
                </div>

                {/* Search input */}
                <div className="relative w-full sm:w-64 lg:w-72">
                  <MagnifyingGlass
                    size={16}
                    className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-zinc-500"
                    aria-hidden="true"
                  />
                  <input
                    type="text"
                    value={searchInput}
                    onChange={(e) => setSearchInput(e.target.value)}
                    placeholder="Cari judul list..."
                    aria-label="Cari judul list"
                    className="w-full rounded-xl bg-[#14181c] border border-white/[0.08] pl-9 pr-8 py-2 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors"
                  />
                  {searchInput && (
                    <button
                      type="button"
                      onClick={() => setSearchInput('')}
                      aria-label="Hapus pencarian"
                      className="absolute right-2.5 top-1/2 -translate-y-1/2 p-0.5 rounded text-zinc-500 hover:text-white transition-colors"
                    >
                      <X size={14} weight="bold" />
                    </button>
                  )}
                </div>
              </div>
            )}
          </div>

          {/* Error Banner */}
          {error && (
            <div
              role="alert"
              className="mb-6 rounded-xl bg-rose-500/10 border border-rose-500/30 px-4 py-3 flex items-center justify-between gap-3 text-sm text-rose-200"
            >
              <span>{error}</span>
              <button
                type="button"
                onClick={fetchLists}
                className="px-3 py-1 rounded-lg bg-rose-500/20 hover:bg-rose-500/30 text-xs font-semibold text-white transition-colors shrink-0"
              >
                Coba Lagi
              </button>
            </div>
          )}

          {/* Content Grid / Skeleton / Empty States */}
          {loading ? (
            <ListsGridSkeleton />
          ) : items.length === 0 ? (
            <div className="rounded-2xl bg-[#14181c]/80 border border-white/[0.08] px-6 py-16 text-center flex flex-col items-center">
              <div className="w-16 h-16 rounded-2xl bg-black/60 border border-white/[0.08] flex items-center justify-center mb-4">
                <Stack size={30} weight="duotone" className="text-zinc-600" aria-hidden="true" />
              </div>

              {activeTab === 'mine' ? (
                <>
                  <h2 className="text-lg font-bold text-white">
                    Kamu belum punya list
                  </h2>
                  <p className="mt-1.5 text-sm text-zinc-400 max-w-md">
                    Kumpulkan film dan serial favoritmu dalam daftar bertema agar mudah dibagikan atau diingat nanti.
                  </p>
                  <button
                    type="button"
                    onClick={handleCreateClick}
                    className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors"
                  >
                    <Plus size={16} weight="bold" aria-hidden="true" />
                    Buat List Baru
                  </button>
                </>
              ) : debouncedQuery ? (
                <>
                  <h2 className="text-lg font-bold text-white">
                    Tidak ada list yang cocok
                  </h2>
                  <p className="mt-1.5 text-sm text-zinc-400 max-w-md">
                    Tidak ditemukan list komunitas untuk kata kunci &ldquo;{debouncedQuery}&rdquo;. Coba kata kunci lain.
                  </p>
                  <button
                    type="button"
                    onClick={() => setSearchInput('')}
                    className="mt-5 px-4 py-2 rounded-xl bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-sm font-semibold text-white transition-colors"
                  >
                    Reset Pencarian
                  </button>
                </>
              ) : (
                <>
                  <h2 className="text-lg font-bold text-white">
                    Belum ada list publik
                  </h2>
                  <p className="mt-1.5 text-sm text-zinc-400 max-w-md">
                    Jadilah yang pertama membuat list kurasi film atau serial untuk komunitas MARU.
                  </p>
                  <button
                    type="button"
                    onClick={handleCreateClick}
                    className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors"
                  >
                    <Plus size={16} weight="bold" aria-hidden="true" />
                    Buat List Baru
                  </button>
                </>
              )}
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
              {items.map((list) => (
                <ListCollageCard key={list.id} list={list} />
              ))}
            </div>
          )}
        </div>
      </main>

      <Footer />

      <ListFormModal
        isOpen={isCreateOpen}
        onClose={() => setIsCreateOpen(false)}
        onSaved={handleCreated}
      />
    </div>
  );
}

export default function ListsPage() {
  return (
    <Suspense fallback={<ListsPageFallback />}>
      <ListsDirectoryContent />
    </Suspense>
  );
}
