'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import { useParams, useRouter } from 'next/navigation';
import {
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  CalendarBlank,
  Check,
  FilmSlate,
  Heart,
  ListNumbers,
  LockSimple,
  MagnifyingGlass,
  NotePencil,
  Plus,
  Stack,
  Trash,
  X,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import StarRating from '@/components/community/StarRating';
import ListFormModal from '@/components/community/ListFormModal';
import { useAuth } from '@/hooks/useAuth';
import { catalog, lists, mergeSearchResults, series } from '@/lib/api';
import {
  formatRelativeDate,
  getMediaHref,
  getUserInitials,
} from '@/lib/communityHelpers';

function ListDetailSkeleton() {
  return (
    <div className="space-y-8 animate-pulse">
      <div className="h-4 w-28 rounded bg-zinc-800" />
      <div className="rounded-2xl bg-[#14181c]/90 border border-white/[0.08] p-6 space-y-4">
        <div className="h-7 w-2/3 max-w-md rounded bg-zinc-800" />
        <div className="h-4 w-full max-w-2xl rounded bg-zinc-900" />
        <div className="flex items-center gap-3 pt-2">
          <div className="w-7 h-7 rounded-full bg-zinc-800" />
          <div className="h-3.5 w-32 rounded bg-zinc-800" />
          <div className="h-3.5 w-20 rounded bg-zinc-800" />
        </div>
      </div>
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-4 sm:gap-5">
        {Array.from({ length: 10 }).map((_, index) => (
          <div key={index} className="space-y-2">
            <div className="aspect-[2/3] rounded-xl bg-zinc-900 border border-white/[0.06]" />
            <div className="h-3.5 w-4/5 rounded bg-zinc-800" />
            <div className="h-3 w-1/2 rounded bg-zinc-900" />
          </div>
        ))}
      </div>
    </div>
  );
}

export default function ListDetailPage() {
  const params = useParams();
  const router = useRouter();
  const { user, isAuthenticated } = useAuth();

  const listId = params?.id ? String(params.id) : '';

  const [detail, setDetail] = useState(null);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [error, setError] = useState('');

  // Header actions state
  const [likeBusy, setLikeBusy] = useState(false);
  const [deleteBusy, setDeleteBusy] = useState(false);
  const [isEditOpen, setIsEditOpen] = useState(false);

  // Item reorder & remove state
  const [mutatingKey, setMutatingKey] = useState('');
  const [actionError, setActionError] = useState('');

  // Owner inline add-media search state
  const [searchQuery, setSearchQuery] = useState('');
  const [itemNote, setItemNote] = useState('');
  const [searchResults, setSearchResults] = useState([]);
  const [searching, setSearching] = useState(false);
  const [addingMediaKey, setAddingMediaKey] = useState('');
  const [addFeedback, setAddFeedback] = useState('');

  const fetchDetail = useCallback(async ({ silent = false } = {}) => {
    if (!listId) return;
    try {
      if (!silent) {
        setLoading(true);
      }
      setError('');
      setNotFound(false);
      const data = await lists.get(listId);
      setDetail(data);
    } catch (err) {
      if (err?.status === 404 || err?.status === 400) {
        setNotFound(true);
        setDetail(null);
      } else {
        setError(err?.message || 'Gagal memuat detail list.');
      }
    } finally {
      if (!silent) {
        setLoading(false);
      }
    }
  }, [listId]);

  useEffect(() => {
    fetchDetail();
  }, [fetchDetail]);

  const isOwner = Boolean(
    isAuthenticated &&
      user?.id &&
      detail?.user_id &&
      Number(user.id) === Number(detail.user_id)
  );

  const existingMediaKeys = useMemo(() => {
    const keys = new Set();
    if (Array.isArray(detail?.items)) {
      for (const item of detail.items) {
        keys.add(`${item.media_type}:${item.media_slug}`);
      }
    }
    return keys;
  }, [detail]);

  // Debounced media search for owner add panel
  useEffect(() => {
    if (!isOwner) return;
    const trimmed = searchQuery.trim();
    if (!trimmed) {
      setSearchResults([]);
      setSearching(false);
      return;
    }

    let cancelled = false;
    const timer = setTimeout(async () => {
      try {
        setSearching(true);
        const [filmResult, seriesResult] = await Promise.allSettled([
          catalog.search(trimmed),
          series.list({ q: trimmed, limit: 6 }),
        ]);

        if (cancelled) return;

        const filmData = filmResult.status === 'fulfilled' ? filmResult.value : [];
        const seriesData = seriesResult.status === 'fulfilled' ? seriesResult.value : [];
        const merged = mergeSearchResults(filmData, seriesData, trimmed).slice(0, 8);
        setSearchResults(merged);
      } catch {
        if (!cancelled) {
          setSearchResults([]);
        }
      } finally {
        if (!cancelled) {
          setSearching(false);
        }
      }
    }, 300);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [searchQuery, isOwner]);

  const handleToggleLike = async () => {
    if (!detail || !detail.is_public || likeBusy) return;
    if (!isAuthenticated) {
      router.push(`/login?redirect=${encodeURIComponent(`/lists/${detail.id}`)}`);
      return;
    }

    const nextLiked = !detail.liked_by_me;
    try {
      setLikeBusy(true);
      setActionError('');
      const res = nextLiked
        ? await lists.like(detail.id)
        : await lists.unlike(detail.id);
      setDetail((prev) =>
        prev
          ? {
              ...prev,
              liked_by_me: typeof res?.liked === 'boolean' ? res.liked : nextLiked,
              like_count:
                typeof res?.like_count === 'number'
                  ? res.like_count
                  : Math.max(0, (prev.like_count || 0) + (nextLiked ? 1 : -1)),
            }
          : prev
      );
    } catch (err) {
      setActionError(err?.message || 'Gagal memperbarui status suka.');
    } finally {
      setLikeBusy(false);
    }
  };

  const handleDeleteList = async () => {
    if (!detail || !isOwner || deleteBusy) return;
    const confirmed = window.confirm(
      `Hapus list "${detail.title}" secara permanen? Tindakan ini tidak dapat dibatalkan.`
    );
    if (!confirmed) return;

    try {
      setDeleteBusy(true);
      setActionError('');
      await lists.remove(detail.id);
      router.push('/lists');
    } catch (err) {
      setActionError(err?.message || 'Gagal menghapus list.');
      setDeleteBusy(false);
    }
  };

  const handleEditSaved = async (updated) => {
    if (updated) {
      setDetail((prev) =>
        prev
          ? {
              ...prev,
              title: updated.title ?? prev.title,
              description: updated.description ?? prev.description,
              is_public: updated.is_public ?? prev.is_public,
              is_ranked: updated.is_ranked ?? prev.is_ranked,
              updated_at: updated.updated_at ?? prev.updated_at,
            }
          : prev
      );
    }
    await fetchDetail({ silent: true });
  };

  const handleAddMedia = async (result) => {
    if (!detail || !isOwner || !result?.slug) return;
    const mediaType = result.type === 'series' ? 'series' : 'film';
    const mediaSlug = result.slug;
    const key = `${mediaType}:${mediaSlug}`;

    if (addingMediaKey || existingMediaKeys.has(key)) return;

    try {
      setAddingMediaKey(key);
      setActionError('');
      setAddFeedback('');
      await lists.addItem(detail.id, {
        media_type: mediaType,
        media_slug: mediaSlug,
        note: itemNote.trim(),
      });
      setItemNote('');
      setAddFeedback(`"${result.title}" ditambahkan ke list.`);
      await fetchDetail({ silent: true });
    } catch (err) {
      setActionError(err?.message || 'Gagal menambahkan judul ke list.');
    } finally {
      setAddingMediaKey('');
    }
  };

  const handleReorder = async (index, direction) => {
    if (!detail || !isOwner || mutatingKey) return;
    const currentItems = Array.isArray(detail.items) ? detail.items : [];
    const targetIndex = index + direction;
    if (targetIndex < 0 || targetIndex >= currentItems.length) return;

    const nextItems = [...currentItems];
    const [moved] = nextItems.splice(index, 1);
    nextItems.splice(targetIndex, 0, moved);

    const key = `${moved.media_type}:${moved.media_slug}`;
    const previousItems = currentItems;

    setDetail((prev) => (prev ? { ...prev, items: nextItems } : prev));
    setMutatingKey(key);
    setActionError('');

    try {
      await lists.reorder(
        detail.id,
        nextItems.map((item) => ({
          media_type: item.media_type,
          media_slug: item.media_slug,
        }))
      );
    } catch (err) {
      setDetail((prev) => (prev ? { ...prev, items: previousItems } : prev));
      setActionError(err?.message || 'Gagal mengubah urutan item.');
    } finally {
      setMutatingKey('');
    }
  };

  const handleRemoveItem = async (item) => {
    if (!detail || !isOwner || mutatingKey) return;
    const key = `${item.media_type}:${item.media_slug}`;

    try {
      setMutatingKey(key);
      setActionError('');
      await lists.removeItem(detail.id, item.media_type, item.media_slug);
      setDetail((prev) => {
        if (!prev) return prev;
        const remaining = (prev.items || []).filter(
          (entry) =>
            !(
              entry.media_type === item.media_type &&
              entry.media_slug === item.media_slug
            )
        );
        return {
          ...prev,
          items: remaining,
          item_count: remaining.length,
        };
      });
    } catch (err) {
      setActionError(err?.message || 'Gagal menghapus judul dari list.');
    } finally {
      setMutatingKey('');
    }
  };

  const authorUsername = detail?.author?.username || '';
  const authorDisplay = detail?.author?.display_name || authorUsername || 'Pengguna';
  const authorInitials = getUserInitials(authorDisplay);
  const detailItems = Array.isArray(detail?.items) ? detail.items : [];
  const itemCount = detail ? detail.item_count ?? detailItems.length : 0;
  const updatedLabel = formatRelativeDate(detail?.updated_at || detail?.created_at);

  return (
    <div className="min-h-screen bg-black text-white flex flex-col">
      <Navbar />

      <main className="flex-1 pt-24 pb-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          {/* Back navigation */}
          <div className="mb-5">
            <Link
              href="/lists"
              className="inline-flex items-center gap-1.5 text-xs sm:text-sm font-medium text-zinc-400 hover:text-white transition-colors"
            >
              <ArrowLeft size={15} weight="bold" aria-hidden="true" />
              Kembali ke Daftar List
            </Link>
          </div>

          {loading ? (
            <ListDetailSkeleton />
          ) : notFound ? (
            <div className="rounded-2xl bg-[#14181c]/90 border border-white/[0.08] px-6 py-20 text-center flex flex-col items-center">
              <div className="w-16 h-16 rounded-2xl bg-black/60 border border-white/[0.08] flex items-center justify-center mb-4">
                <Stack size={30} weight="duotone" className="text-zinc-600" aria-hidden="true" />
              </div>
              <h1 className="text-xl sm:text-2xl font-bold text-white">
                List tidak ditemukan
              </h1>
              <p className="mt-2 text-sm text-zinc-400 max-w-md">
                List yang kamu cari mungkin sudah dihapus atau bersifat privat.
              </p>
              <Link
                href="/lists"
                className="mt-6 inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors"
              >
                <ArrowLeft size={15} weight="bold" aria-hidden="true" />
                Jelajahi List Komunitas
              </Link>
            </div>
          ) : error && !detail ? (
            <div className="rounded-2xl bg-[#14181c]/90 border border-rose-500/30 px-6 py-14 text-center flex flex-col items-center">
              <p className="text-sm text-rose-200">{error}</p>
              <button
                type="button"
                onClick={() => fetchDetail()}
                className="mt-4 px-4 py-2 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold transition-colors"
              >
                Coba Lagi
              </button>
            </div>
          ) : detail ? (
            <div className="space-y-8">
              {/* List Header Card */}
              <section className="rounded-2xl bg-[#14181c]/90 border border-white/[0.08] p-6">
                <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-5">
                  <div className="min-w-0 flex-1">
                    {/* Status Pills */}
                    <div className="flex flex-wrap items-center gap-2 mb-2.5">
                      {!detail.is_public && (
                        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-zinc-800/90 border border-white/10 text-[11px] font-semibold uppercase tracking-[0.1em] text-amber-300">
                          <LockSimple size={11} weight="fill" aria-hidden="true" />
                          Privat
                        </span>
                      )}
                      {detail.is_ranked && (
                        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#00e054]/10 border border-[#00e054]/30 text-[11px] font-semibold uppercase tracking-[0.1em] text-[#00e054]">
                          <ListNumbers size={12} weight="bold" aria-hidden="true" />
                          Bernomor
                        </span>
                      )}
                    </div>

                    {/* Title */}
                    <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight text-white break-words">
                      {detail.title}
                    </h1>

                    {/* Description */}
                    {detail.description && (
                      <p className="mt-3 text-sm sm:text-[15px] text-zinc-300 leading-relaxed whitespace-pre-line max-w-3xl">
                        {detail.description}
                      </p>
                    )}

                    {/* Editorial Metadata Strip */}
                    <div className="mt-5 pt-4 border-t border-white/[0.06] flex flex-wrap items-center gap-x-4 gap-y-2 text-xs sm:text-sm text-zinc-400">
                      {authorUsername ? (
                        <Link
                          href={`/u/${encodeURIComponent(authorUsername)}`}
                          className="inline-flex items-center gap-2 text-zinc-200 hover:text-white transition-colors"
                        >
                          <span className="w-6 h-6 rounded-full bg-gradient-to-br from-[#e11d48]/80 to-zinc-800 border border-white/15 flex items-center justify-center text-[10px] font-bold text-white shrink-0">
                            {authorInitials}
                          </span>
                          <span className="font-semibold">@{authorUsername}</span>
                        </Link>
                      ) : (
                        <span className="inline-flex items-center gap-2 text-zinc-300">
                          <span className="w-6 h-6 rounded-full bg-zinc-800 border border-white/15 flex items-center justify-center text-[10px] font-bold text-white shrink-0">
                            {authorInitials}
                          </span>
                          <span>{authorDisplay}</span>
                        </span>
                      )}

                      <span className="text-zinc-600" aria-hidden="true">
                        •
                      </span>

                      <span className="inline-flex items-center gap-1.5 tabular-nums">
                        <Stack size={14} className="text-zinc-500" aria-hidden="true" />
                        {itemCount} judul
                      </span>

                      {updatedLabel && (
                        <>
                          <span className="text-zinc-600" aria-hidden="true">
                            •
                          </span>
                          <span className="inline-flex items-center gap-1.5">
                            <CalendarBlank size={14} className="text-zinc-500" aria-hidden="true" />
                            Diperbarui {updatedLabel}
                          </span>
                        </>
                      )}
                    </div>
                  </div>

                  {/* Action Buttons */}
                  <div className="flex flex-wrap items-center gap-2.5 shrink-0">
                    {detail.is_public && (
                      <button
                        type="button"
                        onClick={handleToggleLike}
                        disabled={likeBusy}
                        aria-pressed={Boolean(detail.liked_by_me)}
                        className={`inline-flex items-center gap-2 px-4 py-2 rounded-xl text-sm font-semibold border transition-all disabled:opacity-60 ${
                          detail.liked_by_me
                            ? 'bg-[#e11d48]/15 border-[#e11d48]/50 text-[#fb7185]'
                            : 'bg-white/[0.05] hover:bg-white/[0.1] border-white/10 text-zinc-200'
                        }`}
                      >
                        <Heart
                          size={16}
                          weight={detail.liked_by_me ? 'fill' : 'regular'}
                          className={detail.liked_by_me ? 'text-[#e11d48]' : ''}
                          aria-hidden="true"
                        />
                        <span className="tabular-nums">{detail.like_count || 0}</span>
                        <span>{detail.liked_by_me ? 'Disukai' : 'Suka'}</span>
                      </button>
                    )}

                    {isOwner && (
                      <>
                        <button
                          type="button"
                          onClick={() => setIsEditOpen(true)}
                          className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-sm font-semibold text-white transition-colors"
                        >
                          <NotePencil size={15} weight="bold" aria-hidden="true" />
                          Edit List
                        </button>

                        <button
                          type="button"
                          onClick={handleDeleteList}
                          disabled={deleteBusy}
                          className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-rose-500/10 hover:bg-rose-500/20 border border-rose-500/30 text-sm font-semibold text-rose-300 transition-colors disabled:opacity-50"
                        >
                          <Trash size={15} weight="bold" aria-hidden="true" />
                          {deleteBusy ? 'Menghapus...' : 'Hapus List'}
                        </button>
                      </>
                    )}
                  </div>
                </div>
              </section>

              {/* Inline Action Error Banner */}
              {actionError && (
                <div
                  role="alert"
                  className="rounded-xl bg-rose-500/10 border border-rose-500/30 px-4 py-3 flex items-center justify-between gap-3 text-xs sm:text-sm text-rose-200"
                >
                  <span>{actionError}</span>
                  <button
                    type="button"
                    onClick={() => setActionError('')}
                    aria-label="Tutup pesan error"
                    className="p-1 rounded text-rose-300 hover:text-white transition-colors"
                  >
                    <X size={14} weight="bold" />
                  </button>
                </div>
              )}

              {/* Owner-only Add Media Panel */}
              {isOwner && (
                <section className="rounded-2xl bg-[#14181c]/80 border border-white/[0.08] p-5 space-y-4">
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                    <div>
                      <h2 className="text-sm sm:text-base font-bold text-white flex items-center gap-2">
                        <Plus size={16} weight="bold" className="text-[#e11d48]" aria-hidden="true" />
                        Tambah Film / Serial ke List
                      </h2>
                      <p className="text-xs text-zinc-400 mt-0.5">
                        Cari judul film atau serial lalu klik untuk langsung menambahkannya ke daftar ini.
                      </p>
                    </div>
                    {addFeedback && (
                      <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#00e054]">
                        <Check size={14} weight="bold" aria-hidden="true" />
                        {addFeedback}
                      </span>
                    )}
                  </div>

                  <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                    {/* Media Search Input */}
                    <div className="relative">
                      <MagnifyingGlass
                        size={16}
                        className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500"
                        aria-hidden="true"
                      />
                      <input
                        type="text"
                        value={searchQuery}
                        onChange={(e) => {
                          setSearchQuery(e.target.value);
                          if (addFeedback) setAddFeedback('');
                        }}
                        placeholder="Cari judul film atau serial..."
                        aria-label="Cari film atau serial untuk ditambahkan"
                        className="w-full rounded-xl bg-black/55 border border-white/10 pl-10 pr-9 py-2.5 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors"
                      />
                      {searchQuery && (
                        <button
                          type="button"
                          onClick={() => {
                            setSearchQuery('');
                            setSearchResults([]);
                          }}
                          aria-label="Hapus pencarian"
                          className="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded text-zinc-500 hover:text-white transition-colors"
                        >
                          <X size={14} weight="bold" />
                        </button>
                      )}
                    </div>

                    {/* Optional Note Input */}
                    <div className="relative">
                      <input
                        type="text"
                        maxLength={500}
                        value={itemNote}
                        onChange={(e) => setItemNote(e.target.value)}
                        placeholder="Catatan opsional..."
                        aria-label="Catatan opsional untuk item"
                        className="w-full rounded-xl bg-black/55 border border-white/10 px-3.5 pr-14 py-2.5 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors"
                      />
                      <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-[11px] text-zinc-500 tabular-nums">
                        {itemNote.length}/500
                      </span>
                    </div>
                  </div>

                  {/* Search Results List */}
                  {searchQuery.trim() && (
                    <div className="rounded-xl bg-black/50 border border-white/[0.07] overflow-hidden">
                      {searching ? (
                        <div className="px-4 py-5 text-xs text-zinc-400 text-center">
                          Mencari film &amp; serial...
                        </div>
                      ) : searchResults.length === 0 ? (
                        <div className="px-4 py-5 text-xs text-zinc-500 text-center">
                          Tidak ada hasil untuk &ldquo;{searchQuery.trim()}&rdquo;.
                        </div>
                      ) : (
                        <ul className="divide-y divide-white/[0.06] max-h-72 overflow-y-auto">
                          {searchResults.map((result) => {
                            const mediaType = result.type === 'series' ? 'series' : 'film';
                            const key = `${mediaType}:${result.slug}`;
                            const alreadyInList = existingMediaKeys.has(key);
                            const isAdding = addingMediaKey === key;

                            return (
                              <li key={key}>
                                <button
                                  type="button"
                                  disabled={alreadyInList || Boolean(addingMediaKey)}
                                  onClick={() => handleAddMedia(result)}
                                  className="w-full flex items-center justify-between gap-3 px-3.5 py-2.5 text-left hover:bg-white/[0.05] transition-colors disabled:opacity-65 disabled:hover:bg-transparent"
                                >
                                  <div className="flex items-center gap-3 min-w-0">
                                    <div className="relative w-9 h-[54px] rounded-md overflow-hidden bg-zinc-900 border border-white/10 shrink-0">
                                      {result.poster_url ? (
                                        <Image
                                          src={result.poster_url}
                                          alt={result.title || 'Poster'}
                                          fill
                                          sizes="36px"
                                          className="object-cover"
                                        />
                                      ) : (
                                        <div className="w-full h-full flex items-center justify-center">
                                          <FilmSlate size={16} className="text-zinc-600" aria-hidden="true" />
                                        </div>
                                      )}
                                    </div>

                                    <div className="min-w-0">
                                      <p className="text-sm font-semibold text-white truncate">
                                        {result.title}
                                      </p>
                                      <div className="flex items-center gap-2 mt-0.5 text-[11px] text-zinc-400">
                                        <span
                                          className={`px-1.5 py-0.5 rounded font-semibold uppercase tracking-wider text-[10px] ${
                                            mediaType === 'series'
                                              ? 'bg-sky-500/15 text-sky-300 border border-sky-500/30'
                                              : 'bg-white/[0.06] text-zinc-300 border border-white/10'
                                          }`}
                                        >
                                          {mediaType === 'series' ? 'Serial TV' : 'Film'}
                                        </span>
                                        {result.release_year > 0 && (
                                          <span className="tabular-nums">{result.release_year}</span>
                                        )}
                                      </div>
                                    </div>
                                  </div>

                                  <span
                                    className={`shrink-0 inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-semibold border ${
                                      alreadyInList
                                        ? 'bg-[#00e054]/10 border-[#00e054]/30 text-[#00e054]'
                                        : 'bg-[#e11d48]/15 border-[#e11d48]/40 text-[#fb7185]'
                                    }`}
                                  >
                                    {alreadyInList ? (
                                      <>
                                        <Check size={12} weight="bold" aria-hidden="true" />
                                        Di List
                                      </>
                                    ) : isAdding ? (
                                      'Menambah...'
                                    ) : (
                                      <>
                                        <Plus size={12} weight="bold" aria-hidden="true" />
                                        Tambah
                                      </>
                                    )}
                                  </span>
                                </button>
                              </li>
                            );
                          })}
                        </ul>
                      )}
                    </div>
                  )}
                </section>
              )}

              {/* Poster Grid */}
              <section>
                {detailItems.length === 0 ? (
                  <div className="rounded-2xl bg-[#14181c]/70 border border-white/[0.08] px-6 py-16 text-center flex flex-col items-center">
                    <div className="w-14 h-14 rounded-2xl bg-black/60 border border-white/[0.08] flex items-center justify-center mb-3.5">
                      <FilmSlate size={26} weight="duotone" className="text-zinc-600" aria-hidden="true" />
                    </div>
                    <h2 className="text-base sm:text-lg font-bold text-white">
                      Belum ada judul di list ini
                    </h2>
                    <p className="mt-1 text-sm text-zinc-400 max-w-md">
                      {isOwner
                        ? 'Gunakan kolom pencarian di atas untuk menambahkan film atau serial pertamamu ke list ini.'
                        : 'Pemilik list ini belum menambahkan film atau serial apa pun.'}
                    </p>
                  </div>
                ) : (
                  <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-4 sm:gap-5">
                    {detailItems.map((item, index) => {
                      const itemKey = `${item.media_type}:${item.media_slug}`;
                      const href = getMediaHref(item.media_type, item.media_slug);
                      const isMutating = mutatingKey === itemKey;
                      const hasOwnerRating =
                        item.owner_rating !== null &&
                        item.owner_rating !== undefined &&
                        Number(item.owner_rating) > 0;

                      return (
                        <article
                          key={itemKey}
                          className="group flex flex-col"
                        >
                          {/* 2:3 Poster Card */}
                          <Link
                            href={href}
                            className="relative block aspect-[2/3] rounded-xl overflow-hidden bg-[#101419] border border-white/[0.08] group-hover:border-white/25 transition-all duration-200 shadow-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
                          >
                            {item.poster_url ? (
                              <Image
                                src={item.poster_url}
                                alt={item.title || 'Poster'}
                                fill
                                sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 20vw"
                                className="object-cover transition-transform duration-300 group-hover:scale-105"
                              />
                            ) : (
                              <div className="w-full h-full flex items-center justify-center bg-gradient-to-b from-[#161b22] to-[#0c0f14]">
                                <FilmSlate
                                  size={28}
                                  weight="duotone"
                                  className="text-zinc-700"
                                  aria-hidden="true"
                                />
                              </div>
                            )}

                            {/* Subtle bottom gradient for polish */}
                            <div className="pointer-events-none absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-black/75 via-black/20 to-transparent" />

                            {/* Rank Badge (top-left) */}
                            {detail.is_ranked && (
                              <span className="absolute top-2 left-2 px-2 py-0.5 rounded-md backdrop-blur-md bg-black/75 border border-white/15 text-xs font-extrabold tabular-nums text-[#00e054] shadow">
                                #{index + 1}
                              </span>
                            )}

                            {/* Series Badge (top-right) */}
                            {item.media_type === 'series' && (
                              <span className="absolute top-2 right-2 px-1.5 py-0.5 rounded-md backdrop-blur-md bg-black/75 border border-white/15 text-[10px] font-bold uppercase tracking-wider text-sky-300">
                                SERIAL TV
                              </span>
                            )}
                          </Link>

                          {/* Title & Year */}
                          <div className="mt-2.5 min-w-0">
                            <Link
                              href={href}
                              className="block text-sm font-bold text-white group-hover:text-[#fb7185] transition-colors line-clamp-1"
                              title={item.title}
                            >
                              {item.title}
                            </Link>

                            <div className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-zinc-400">
                              {item.release_year > 0 && (
                                <span className="tabular-nums text-zinc-500">
                                  {item.release_year}
                                </span>
                              )}

                              {(hasOwnerRating || item.owner_liked) && (
                                <span className="inline-flex items-center gap-1.5">
                                  {hasOwnerRating && (
                                    <StarRating
                                      value={item.owner_rating}
                                      readOnly
                                      size={12}
                                    />
                                  )}
                                  {item.owner_liked && (
                                    <Heart
                                      size={12}
                                      weight="fill"
                                      className="text-[#e11d48]"
                                      aria-label="Disukai pembuat list"
                                    />
                                  )}
                                </span>
                              )}
                            </div>

                            {/* Optional Note Callout */}
                            {item.note && (
                              <p className="mt-2 text-xs italic text-zinc-400 leading-relaxed bg-[#14181c]/80 border-l-2 border-white/15 pl-2.5 py-1 rounded-r line-clamp-3">
                                {item.note}
                              </p>
                            )}
                          </div>

                          {/* Owner-only Reorder & Remove Controls */}
                          {isOwner && (
                            <div className="mt-2.5 pt-2 border-t border-white/[0.06] flex items-center justify-between gap-1.5">
                              <div className="inline-flex items-center gap-1">
                                <button
                                  type="button"
                                  onClick={() => handleReorder(index, -1)}
                                  disabled={index === 0 || Boolean(mutatingKey)}
                                  aria-label={`Pindahkan ${item.title} ke atas`}
                                  title="Pindah ke atas"
                                  className="p-1.5 rounded-lg bg-white/[0.05] hover:bg-white/[0.12] border border-white/[0.08] text-zinc-300 hover:text-white transition-colors disabled:opacity-35 disabled:cursor-not-allowed"
                                >
                                  <ArrowUp size={13} weight="bold" />
                                </button>
                                <button
                                  type="button"
                                  onClick={() => handleReorder(index, 1)}
                                  disabled={
                                    index === detailItems.length - 1 ||
                                    Boolean(mutatingKey)
                                  }
                                  aria-label={`Pindahkan ${item.title} ke bawah`}
                                  title="Pindah ke bawah"
                                  className="p-1.5 rounded-lg bg-white/[0.05] hover:bg-white/[0.12] border border-white/[0.08] text-zinc-300 hover:text-white transition-colors disabled:opacity-35 disabled:cursor-not-allowed"
                                >
                                  <ArrowDown size={13} weight="bold" />
                                </button>
                              </div>

                              <button
                                type="button"
                                onClick={() => handleRemoveItem(item)}
                                disabled={Boolean(mutatingKey)}
                                aria-label={`Hapus ${item.title} dari list`}
                                title="Hapus dari list"
                                className="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-rose-500/10 hover:bg-rose-500/20 border border-rose-500/25 text-[11px] font-semibold text-rose-300 transition-colors disabled:opacity-40"
                              >
                                <Trash size={12} weight="bold" aria-hidden="true" />
                                {isMutating ? '...' : 'Hapus'}
                              </button>
                            </div>
                          )}
                        </article>
                      );
                    })}
                  </div>
                )}
              </section>
            </div>
          ) : null}
        </div>
      </main>

      <Footer />

      {isOwner && detail && (
        <ListFormModal
          isOpen={isEditOpen}
          onClose={() => setIsEditOpen(false)}
          initialList={detail}
          onSaved={handleEditSaved}
        />
      )}
    </div>
  );
}
