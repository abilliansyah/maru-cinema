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
}) {
  const router = useRouter();
  const { isAuthenticated } = useAuth();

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
      } else if (currentRating !== null || hasReview) {
        const confirmed = window.confirm(
          'Menghapus status ditonton juga akan menghapus rating & review-mu. Lanjutkan?'
        );
        if (!confirmed) {
          setBusy(false);
          return;
        }
        await logs.remove(mediaType, mediaSlug);
      } else {
        await logs.upsert(mediaType, mediaSlug, {
          watched: false,
          liked: isLiked,
          rating: null,
          review_text: '',
          contains_spoiler: false,
          watched_at: null,
        });
      }

      await onLogUpdated?.();
    } catch (err) {
      setActionError(err?.message || 'Gagal memperbarui status ditonton.');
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

      await onLogUpdated?.();
    } catch (err) {
      setActionError(err?.message || 'Gagal memperbarui status suka.');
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

      await onLogUpdated?.();
    } catch (err) {
      setActionError(err?.message || 'Gagal menyimpan rating.');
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

  return (
    <div className="space-y-2">
      <div className="bg-[#14181c]/90 backdrop-blur-md border border-white/[0.08] rounded-xl px-4 py-3 flex flex-wrap items-center gap-3 shadow-lg shadow-black/40">
        {/* 1. Ditonton toggle */}
        <button
          type="button"
          onClick={handleToggleWatched}
          disabled={busy}
          aria-pressed={isWatched}
          className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-xs sm:text-sm font-semibold transition-all border ${
            isWatched
              ? 'bg-[#00e054]/15 border-[#00e054]/45 text-[#00e054] shadow-[0_0_12px_rgba(0,224,84,0.18)]'
              : 'bg-white/[0.04] hover:bg-white/[0.09] border-white/[0.08] text-zinc-300 hover:text-white'
          } disabled:opacity-50`}
        >
          <Eye
            size={17}
            weight={isWatched ? 'fill' : 'regular'}
            className={isWatched ? 'text-[#00e054]' : 'text-zinc-400'}
          />
          <span>Ditonton</span>
        </button>

        {/* 2. Suka toggle */}
        <button
          type="button"
          onClick={handleToggleLiked}
          disabled={busy}
          aria-pressed={isLiked}
          className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-xs sm:text-sm font-semibold transition-all border ${
            isLiked
              ? 'bg-[#e11d48]/15 border-[#e11d48]/45 text-[#fb7185] shadow-[0_0_12px_rgba(225,29,72,0.2)]'
              : 'bg-white/[0.04] hover:bg-white/[0.09] border-white/[0.08] text-zinc-300 hover:text-white'
          } disabled:opacity-50`}
        >
          <Heart
            size={17}
            weight={isLiked ? 'fill' : 'regular'}
            className={isLiked ? 'text-[#e11d48]' : 'text-zinc-400'}
          />
          <span>Suka</span>
        </button>

        {/* Divider */}
        <span
          className="hidden sm:inline-block h-6 w-px bg-white/[0.08]"
          aria-hidden="true"
        />

        {/* 3. Inline StarRating */}
        <div
          className={`inline-flex items-center gap-2 px-2.5 py-1.5 rounded-lg bg-black/35 border border-white/[0.06] ${
            busy ? 'opacity-50 pointer-events-none' : ''
          }`}
        >
          <span className="text-[11px] font-medium text-zinc-400 hidden md:inline">
            Nilai:
          </span>
          <StarRating
            value={currentRating}
            onChange={handleRate}
            size={20}
            showValue
          />
        </div>

        {/* Spacer on wider screens */}
        <div className="flex flex-wrap items-center gap-2.5 sm:ml-auto">
          {/* 4. Tulis / Edit Review */}
          <button
            type="button"
            onClick={handleOpenReviewModal}
            disabled={busy}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-[#e11d48]/15 hover:bg-[#e11d48]/25 border border-[#e11d48]/35 text-[#fb7185] hover:text-white text-xs sm:text-sm font-semibold transition-colors disabled:opacity-50"
          >
            <NotePencil size={16} weight="bold" />
            <span>{hasReview ? 'Edit Review' : 'Tulis Review'}</span>
          </button>

          {/* 5. + List */}
          <button
            type="button"
            onClick={handleOpenListModal}
            disabled={busy}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-white/[0.05] hover:bg-white/[0.11] border border-white/[0.1] text-zinc-200 hover:text-white text-xs sm:text-sm font-semibold transition-colors disabled:opacity-50"
          >
            <ListPlus size={16} weight="bold" />
            <span>+ List</span>
          </button>
        </div>
      </div>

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
