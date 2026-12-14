'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import {
  Eye,
  Heart,
  ListPlus,
  NotePencil,
} from '@phosphor-icons/react';
import { logs } from '@/lib/api';
import { useAuth } from '@/hooks/useAuth';
import { useToast } from '@/hooks/useToast';
import StarRating from './StarRating';
import LogReviewModal from './LogReviewModal';
import AddToListModal from './AddToListModal';

function getTodayDateString() {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

export default function MediaActionBar({
  mediaType,
  mediaSlug,
  title,
  posterUrl,
  releaseYear,
  myLog,
  onLogUpdated,
  logModalOpen,
  onLogModalOpenChange,
  layout = 'bar',
  stats = null,
}) {
  const router = useRouter();
  const { isAuthenticated } = useAuth();
  const toast = useToast();

  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState('');
  const [internalLogModalOpen, setInternalLogModalOpen] = useState(false);
  const [listModalOpen, setListModalOpen] = useState(false);

  const isLogModalOpen =
    typeof logModalOpen === 'boolean' ? logModalOpen : internalLogModalOpen;

  const setLogModalOpen = (next) => {
    if (typeof onLogModalOpenChange === 'function') {
      onLogModalOpenChange(next);
    } else {
      setInternalLogModalOpen(next);
    }
  };

  const isWatched = Boolean(myLog?.watched);
  const isLiked = Boolean(myLog?.liked);
  const currentRating =
    myLog?.rating !== null && myLog?.rating !== undefined
      ? Number(myLog.rating)
      : null;
  const hasReview = Boolean(myLog?.review_text && myLog.review_text.trim());

  const requireAuth = () => {
    if (!isAuthenticated) {
      router.push('/login');
      return false;
    }
    return true;
  };

  const handleToggleWatched = async () => {
    if (!requireAuth() || busy) return;

    try {
      setBusy(true);
      setActionError('');

      if (!isWatched) {
        await logs.upsert(mediaType, mediaSlug, {
          watched: true,
          liked: isLiked,
          rating: currentRating,
          review_text: myLog?.review_text || '',
          contains_spoiler: Boolean(myLog?.contains_spoiler),
          watched_at: myLog?.watched_at || getTodayDateString(),
        });
        toast.success('Ditandai sudah ditonton.');
      } else if (currentRating !== null || hasReview) {
        const confirmed = window.confirm(
          'Menghapus status ditonton juga akan menghapus rating & review-mu. Lanjutkan?'
        );
        if (!confirmed) {
          setBusy(false);
          return;
        }
        await logs.remove(mediaType, mediaSlug);
        toast.info('Status ditonton dihapus.');
      } else {
        await logs.upsert(mediaType, mediaSlug, {
          watched: false,
          liked: isLiked,
          rating: null,
          review_text: '',
          contains_spoiler: false,
          watched_at: null,
        });
        toast.info('Status ditonton dihapus.');
      }

      await onLogUpdated?.();
    } catch (err) {
      const msg = err?.message || 'Gagal memperbarui status ditonton.';
      setActionError(msg);
      toast.error(msg);
    } finally {
      setBusy(false);
    }
  };

  const handleToggleLiked = async () => {
    if (!requireAuth() || busy) return;

    try {
      setBusy(true);
      setActionError('');

      await logs.upsert(mediaType, mediaSlug, {
        watched: isWatched,
        liked: !isLiked,
        rating: currentRating,
        review_text: myLog?.review_text || '',
        contains_spoiler: Boolean(myLog?.contains_spoiler),
        watched_at: myLog?.watched_at || null,
      });

      if (!isLiked) {
        toast.success('Ditambahkan ke disukai.');
      } else {
        toast.info('Dihapus dari disukai.');
      }

      await onLogUpdated?.();
    } catch (err) {
      const msg = err?.message || 'Gagal memperbarui status suka.';
      setActionError(msg);
      toast.error(msg);
    } finally {
      setBusy(false);
    }
  };

  const handleRate = async (nextRating) => {
    if (!requireAuth() || busy) return;

    try {
      setBusy(true);
      setActionError('');

      const nextWatched = nextRating !== null ? true : isWatched;
      await logs.upsert(mediaType, mediaSlug, {
        watched: nextWatched,
        liked: isLiked,
        rating: nextRating,
        review_text: myLog?.review_text || '',
        contains_spoiler: Boolean(myLog?.contains_spoiler),
        watched_at:
          nextWatched
            ? myLog?.watched_at || getTodayDateString()
            : myLog?.watched_at || null,
      });

      if (nextRating !== null) {
        toast.success(`Rating ${nextRating}★ disimpan.`);
      } else {
        toast.info('Rating dihapus.');
      }

      await onLogUpdated?.();
    } catch (err) {
      const msg = err?.message || 'Gagal menyimpan rating.';
      setActionError(msg);
      toast.error(msg);
    } finally {
      setBusy(false);
    }
  };

  const handleOpenReviewModal = () => {
    if (!requireAuth()) return;
    setLogModalOpen(true);
  };

  const handleOpenListModal = () => {
    if (!requireAuth()) return;
    setListModalOpen(true);
  };

  const isSidebar = layout === 'sidebar';

  return (
    <div className="space-y-2">
      {isSidebar ? (
        <div className="bg-[#14181c] border border-white/[0.08] rounded-lg p-4 space-y-4">
          {/* Header: Title & Rating Summary */}
          <div className="flex items-center justify-between gap-2 pb-3 border-b border-white/[0.07]">
            <span className="text-[11px] uppercase tracking-[0.14em] text-zinc-400 font-semibold">
              Aktivitas &amp; Penilaian
            </span>
            {stats && (
              <span
                className={`text-[11px] font-semibold tabular-nums ${
                  stats.rating_count > 0 ? 'text-[#f59e0b]' : 'text-zinc-500 font-normal'
                }`}
              >
                {stats.rating_count > 0
                  ? `★ ${Number(stats.average_rating || 0).toFixed(1)} (${stats.rating_count})`
                  : 'Belum ada rating'}
              </span>
            )}
          </div>

          {/* Row 1: Ditonton & Suka Tiles */}
          <div className="grid grid-cols-2 gap-2.5">
            <button
              type="button"
              onClick={handleToggleWatched}
              disabled={busy}
              aria-pressed={isWatched}
              className={`flex flex-col items-center justify-center gap-1.5 py-3 px-2.5 rounded-md border text-xs font-medium transition-colors disabled:opacity-50 ${
                isWatched
                  ? 'bg-[#00e054]/10 border-[#00e054]/40 text-[#00e054]'
                  : 'bg-[#0b0c0f]/60 hover:bg-white/[0.05] border-white/[0.08] text-zinc-300 hover:text-white'
              }`}
            >
              <Eye size={20} weight={isWatched ? 'fill' : 'regular'} aria-hidden="true" />
              <span>{isWatched ? 'Ditonton' : 'Tandai Tonton'}</span>
            </button>

            <button
              type="button"
              onClick={handleToggleLiked}
              disabled={busy}
              aria-pressed={isLiked}
              className={`flex flex-col items-center justify-center gap-1.5 py-3 px-2.5 rounded-md border text-xs font-medium transition-colors disabled:opacity-50 ${
                isLiked
                  ? 'bg-[#e11d48]/10 border-[#e11d48]/40 text-[#e11d48]'
                  : 'bg-[#0b0c0f]/60 hover:bg-white/[0.05] border-white/[0.08] text-zinc-300 hover:text-white'
              }`}
            >
              <Heart size={20} weight={isLiked ? 'fill' : 'regular'} aria-hidden="true" />
              <span>{isLiked ? 'Disukai' : 'Suka'}</span>
            </button>
          </div>

          {/* Row 2: Rating Well */}
          <div
            className={`bg-[#0b0c0f]/60 border border-white/[0.06] rounded-md px-3 py-3 flex flex-col items-center gap-2 ${
              busy ? 'opacity-50 pointer-events-none' : ''
            }`}
          >
            <span
              className={`text-[11px] uppercase tracking-[0.14em] font-medium ${
                currentRating !== null ? 'text-[#f59e0b]' : 'text-zinc-400'
              }`}
            >
              {currentRating !== null ? `Rating-mu · ${currentRating.toFixed(1)}` : 'Beri Rating'}
            </span>
            <StarRating value={currentRating} onChange={handleRate} size={24} />
          </div>

          {/* Row 3: Review & List Actions */}
          <div className="space-y-2">
            <button
              type="button"
              onClick={handleOpenReviewModal}
              disabled={busy}
              className="w-full inline-flex items-center justify-center gap-2 px-3.5 py-2.5 rounded-md bg-white/[0.06] hover:bg-white/[0.11] border border-white/[0.1] text-white text-xs font-semibold transition-colors disabled:opacity-50"
            >
              <NotePencil size={15} weight="bold" aria-hidden="true" />
              <span>{hasReview ? 'Edit Review & Log' : 'Tulis Review atau Log'}</span>
            </button>

            <button
              type="button"
              onClick={handleOpenListModal}
              disabled={busy}
              className="w-full inline-flex items-center justify-center gap-2 px-3.5 py-2.5 rounded-md bg-transparent hover:bg-white/[0.05] border border-white/[0.08] text-zinc-300 hover:text-white text-xs font-medium transition-colors disabled:opacity-50"
            >
              <ListPlus size={15} weight="regular" aria-hidden="true" />
              <span>Tambahkan ke List</span>
            </button>
          </div>

          {/* Row 4: Community Stats Footer */}
          {stats && (
            <div className="pt-3 border-t border-white/[0.07] flex items-center justify-between text-xs tabular-nums">
              <span className="inline-flex items-center gap-1.5 text-zinc-400">
                <Eye size={14} weight="fill" className="text-[#00e054]" aria-hidden="true" />
                <span className="text-zinc-200 font-semibold">{stats.watched_count || 0}</span>
                <span>ditonton</span>
              </span>
              <span className="inline-flex items-center gap-1.5 text-zinc-400">
                <Heart size={14} weight="fill" className="text-[#e11d48]" aria-hidden="true" />
                <span className="text-zinc-200 font-semibold">{stats.liked_count || 0}</span>
                <span>suka</span>
              </span>
            </div>
          )}
        </div>
      ) : (
        <div className="bg-[#14181c]/90 backdrop-blur-sm border border-white/[0.09] rounded-lg overflow-hidden">
          <div className="px-4 py-3 flex flex-wrap items-center gap-2.5">
            {/* 1. Ditonton toggle */}
            <button
              type="button"
              onClick={handleToggleWatched}
              disabled={busy}
              aria-pressed={isWatched}
              className={`inline-flex items-center gap-1.5 px-3 py-2 rounded-md text-xs font-medium transition-colors border ${
                isWatched
                  ? 'bg-[#00e054]/10 border-[#00e054]/40 text-[#00e054]'
                  : 'bg-[#0b0c0f]/60 hover:bg-white/[0.06] border-white/[0.08] text-zinc-300 hover:text-white'
              } disabled:opacity-50`}
            >
              <Eye
                size={16}
                weight={isWatched ? 'fill' : 'regular'}
                aria-hidden="true"
              />
              <span>{isWatched ? 'Ditonton' : 'Tandai Tonton'}</span>
            </button>

            {/* 2. Suka toggle */}
            <button
              type="button"
              onClick={handleToggleLiked}
              disabled={busy}
              aria-pressed={isLiked}
              className={`inline-flex items-center gap-1.5 px-3 py-2 rounded-md text-xs font-medium transition-colors border ${
                isLiked
                  ? 'bg-[#e11d48]/10 border-[#e11d48]/40 text-[#e11d48]'
                  : 'bg-[#0b0c0f]/60 hover:bg-white/[0.06] border-white/[0.08] text-zinc-300 hover:text-white'
              } disabled:opacity-50`}
            >
              <Heart
                size={16}
                weight={isLiked ? 'fill' : 'regular'}
                aria-hidden="true"
              />
              <span>{isLiked ? 'Disukai' : 'Suka'}</span>
            </button>

            {/* Divider */}
            <span
              className="hidden sm:inline-block h-5 w-px bg-white/[0.08]"
              aria-hidden="true"
            />

            {/* 3. Inline StarRating */}
            <div
              className={`inline-flex items-center gap-2 px-3 py-1.5 rounded-md bg-[#0b0c0f]/60 border border-white/[0.06] ${
                busy ? 'opacity-50 pointer-events-none' : ''
              }`}
            >
              <span className="text-[11px] font-medium text-zinc-400 hidden sm:inline">
                Rating:
              </span>
              <StarRating
                value={currentRating}
                onChange={handleRate}
                size={20}
                showValue
              />
            </div>

            {/* Right-aligned Review & List CTAs */}
            <div className="flex flex-wrap items-center gap-2 lg:ml-auto">
              <button
                type="button"
                onClick={handleOpenReviewModal}
                disabled={busy}
                className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-white/[0.07] hover:bg-white/[0.12] border border-white/[0.1] text-white text-xs font-semibold transition-colors disabled:opacity-50"
              >
                <NotePencil size={15} weight="bold" aria-hidden="true" />
                <span>{hasReview ? 'Edit Review' : 'Tulis Review'}</span>
              </button>

              <button
                type="button"
                onClick={handleOpenListModal}
                disabled={busy}
                className="inline-flex items-center gap-1.5 px-3 py-2 rounded-md bg-transparent hover:bg-white/[0.06] border border-white/[0.08] text-zinc-300 hover:text-white text-xs font-medium transition-colors disabled:opacity-50"
              >
                <ListPlus size={15} weight="regular" aria-hidden="true" />
                <span>+ List</span>
              </button>
            </div>
          </div>

          {stats && (
            <div className="px-4 py-2 bg-[#0b0c0f]/45 border-t border-white/[0.06] flex flex-wrap items-center justify-between gap-2 text-[11px] text-zinc-400 tabular-nums">
              <div className="flex items-center gap-4">
                <span className="inline-flex items-center gap-1.5">
                  <Eye size={13} weight="fill" className="text-[#00e054]" aria-hidden="true" />
                  <span className="text-zinc-200 font-semibold">{stats.watched_count || 0}</span>
                  <span>ditonton</span>
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <Heart size={13} weight="fill" className="text-[#e11d48]" aria-hidden="true" />
                  <span className="text-zinc-200 font-semibold">{stats.liked_count || 0}</span>
                  <span>suka</span>
                </span>
              </div>
              <span
                className={
                  stats.rating_count > 0
                    ? 'text-[#f59e0b] font-semibold'
                    : 'text-zinc-500'
                }
              >
                {stats.rating_count > 0
                  ? `★ ${Number(stats.average_rating || 0).toFixed(1)} (${stats.rating_count} penilaian)`
                  : 'Belum ada rating'}
              </span>
            </div>
          )}
        </div>
      )}

      {actionError && (
        <p role="alert" className="text-xs text-rose-400 px-1">
          {actionError}
        </p>
      )}

      {/* Modals */}
      <LogReviewModal
        isOpen={isLogModalOpen}
        onClose={() => setLogModalOpen(false)}
        mediaType={mediaType}
        mediaSlug={mediaSlug}
        title={title}
        posterUrl={posterUrl}
        releaseYear={releaseYear}
        initialLog={myLog}
        onSaved={onLogUpdated}
      />

      <AddToListModal
        isOpen={listModalOpen}
        onClose={() => setListModalOpen(false)}
        mediaType={mediaType}
        mediaSlug={mediaSlug}
        title={title}
      />
    </div>
  );
}
