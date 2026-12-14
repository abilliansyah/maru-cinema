'use client';

import { useEffect, useState } from 'react';
import Image from 'next/image';
import {
  Calendar,
  FilmSlate,
  Heart,
  Trash,
  WarningCircle,
  X,
} from '@phosphor-icons/react';
import { logs } from '@/lib/api';
import { useToast } from '@/hooks/useToast';
import StarRating from './StarRating';

function getTodayDateString() {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function toDateInputValue(isoOrDate) {
  if (!isoOrDate) return getTodayDateString();
  if (typeof isoOrDate === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(isoOrDate)) {
    return isoOrDate;
  }
  const parsed = new Date(isoOrDate);
  if (Number.isNaN(parsed.getTime())) return getTodayDateString();
  const year = parsed.getFullYear();
  const month = String(parsed.getMonth() + 1).padStart(2, '0');
  const day = String(parsed.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

export default function LogReviewModal({
  isOpen,
  onClose,
  mediaType,
  mediaSlug,
  title,
  posterUrl,
  releaseYear,
  initialLog,
  onSaved,
}) {
  const [watchedAt, setWatchedAt] = useState(getTodayDateString());
  const [rating, setRating] = useState(null);
  const [liked, setLiked] = useState(false);
  const [reviewText, setReviewText] = useState('');
  const [containsSpoiler, setContainsSpoiler] = useState(false);
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState('');
  const toast = useToast();

  useEffect(() => {
    if (!isOpen) return;
    setWatchedAt(toDateInputValue(initialLog?.watched_at));
    setRating(
      initialLog?.rating !== null && initialLog?.rating !== undefined
        ? Number(initialLog.rating)
        : null
    );
    setLiked(Boolean(initialLog?.liked));
    setReviewText(initialLog?.review_text || '');
    setContainsSpoiler(Boolean(initialLog?.contains_spoiler));
    setError('');
  }, [isOpen, initialLog]);

  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (event) => {
      if (event.key === 'Escape' && !saving && !deleting) {
        onClose?.();
      }
    };

    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    window.addEventListener('keydown', handleKeyDown);

    return () => {
      document.body.style.overflow = previousOverflow;
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [isOpen, saving, deleting, onClose]);

  if (!isOpen) return null;

  const isBusy = saving || deleting;

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (isBusy) return;

    try {
      setSaving(true);
      setError('');
      await logs.upsert(mediaType, mediaSlug, {
        watched: true,
        liked,
        rating,
        review_text: reviewText.trim(),
        contains_spoiler: containsSpoiler,
        watched_at: watchedAt || null,
      });
      await onSaved?.();
      toast.success('Log & review berhasil disimpan.');
      onClose?.();
    } catch (err) {
      setError(err?.message || 'Gagal menyimpan log. Silakan coba lagi.');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    if (isBusy) return;
    const confirmed = window.confirm(
      'Hapus log, rating, dan review kamu untuk judul ini?'
    );
    if (!confirmed) return;

    try {
      setDeleting(true);
      setError('');
      await logs.remove(mediaType, mediaSlug);
      await onSaved?.();
      toast.info('Log berhasil dihapus.');
      onClose?.();
    } catch (err) {
      setError(err?.message || 'Gagal menghapus log. Silakan coba lagi.');
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/80 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-labelledby="log-review-modal-title"
      onClick={(e) => {
        if (e.target === e.currentTarget && !isBusy) {
          onClose?.();
        }
      }}
    >
      <div className="w-full max-w-xl rounded-2xl bg-[#14181c] border border-white/10 shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="flex items-start justify-between gap-4 px-5 py-4 border-b border-white/[0.08] bg-white/[0.02]">
          <div className="flex items-center gap-3.5 min-w-0">
            <div className="relative w-12 shrink-0 aspect-[2/3] rounded-lg overflow-hidden bg-zinc-900 border border-white/10">
              {posterUrl ? (
                <Image
                  src={posterUrl}
                  alt={title || 'Poster'}
                  fill
                  sizes="48px"
                  className="object-cover"
                />
              ) : (
                <div className="w-full h-full flex items-center justify-center">
                  <FilmSlate size={20} weight="duotone" className="text-zinc-600" />
                </div>
              )}
            </div>
            <div className="min-w-0">
              <span className="inline-block text-[10px] font-bold uppercase tracking-[0.14em] text-[#00e054] mb-0.5">
                {initialLog ? 'Edit Catatan Tontonan' : 'Catat Tontonan'}
              </span>
              <h2
                id="log-review-modal-title"
                className="text-base sm:text-lg font-bold text-white leading-snug truncate"
              >
                {title}
              </h2>
              {releaseYear > 0 && (
                <p className="text-xs text-zinc-400 tabular-nums">{releaseYear}</p>
              )}
            </div>
          </div>

          <button
            type="button"
            onClick={() => !isBusy && onClose?.()}
            disabled={isBusy}
            aria-label="Tutup modal"
            className="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-white/[0.08] transition-colors disabled:opacity-50"
          >
            <X size={18} weight="bold" />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="p-5 space-y-5">
          {/* Date + Rating + Like row */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            {/* Watched Date */}
            <div>
              <label
                htmlFor="log-watched-at"
                className="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-2"
              >
                <Calendar size={14} weight="bold" className="text-zinc-500" />
                Tanggal Ditonton
              </label>
              <input
                id="log-watched-at"
                type="date"
                value={watchedAt}
                onChange={(e) => setWatchedAt(e.target.value)}
                disabled={isBusy}
                className="w-full rounded-xl bg-black/50 border border-white/10 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#00e054]/60 focus:ring-1 focus:ring-[#00e054]/40 transition-colors [color-scheme:dark]"
              />
            </div>

            {/* Rating + Like */}
            <div className="flex flex-col justify-between">
              <span className="text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-2">
                Rating &amp; Suka
              </span>
              <div className="flex items-center justify-between gap-3 rounded-xl bg-black/40 border border-white/[0.08] px-3.5 py-2">
                <StarRating
                  value={rating}
                  onChange={setRating}
                  size={22}
                  showValue
                />
                <button
                  type="button"
                  onClick={() => setLiked((prev) => !prev)}
                  disabled={isBusy}
                  aria-pressed={liked}
                  className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-semibold transition-all border ${
                    liked
                      ? 'bg-[#e11d48]/15 border-[#e11d48]/40 text-[#fb7185]'
                      : 'bg-white/[0.04] border-white/[0.08] text-zinc-400 hover:text-white hover:bg-white/[0.08]'
                  }`}
                >
                  <Heart
                    size={15}
                    weight={liked ? 'fill' : 'regular'}
                    className={liked ? 'text-[#e11d48]' : ''}
                  />
                  Suka
                </button>
              </div>
            </div>
          </div>

          {/* Review textarea */}
          <div>
            <label
              htmlFor="log-review-text"
              className="block text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-2"
            >
              Review
            </label>
            <textarea
              id="log-review-text"
              rows={5}
              value={reviewText}
              onChange={(e) => setReviewText(e.target.value)}
              disabled={isBusy}
              placeholder="Tulis pendapatmu tentang judul ini..."
              className="w-full rounded-xl bg-black/50 border border-white/10 px-3.5 py-3 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors resize-y"
            />
          </div>

          {/* Spoiler checkbox */}
          <label className="inline-flex items-center gap-2.5 cursor-pointer select-none">
            <input
              type="checkbox"
              checked={containsSpoiler}
              onChange={(e) => setContainsSpoiler(e.target.checked)}
              disabled={isBusy}
              className="w-4 h-4 rounded border-white/20 bg-black/60 accent-amber-500 cursor-pointer"
            />
            <span className="text-sm text-zinc-300 flex items-center gap-1.5">
              <WarningCircle size={15} weight="fill" className="text-amber-400" />
              Mengandung Spoiler
            </span>
          </label>

          {/* Error banner */}
          {error && (
            <div
              role="alert"
              className="rounded-xl bg-rose-500/10 border border-rose-500/30 px-3.5 py-2.5 text-xs text-rose-300"
            >
              {error}
            </div>
          )}

          {/* Footer buttons */}
          <div className="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-white/[0.08]">
            <div>
              {initialLog && (
                <button
                  type="button"
                  onClick={handleDelete}
                  disabled={isBusy}
                  className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl border border-rose-500/30 bg-rose-500/10 hover:bg-rose-500/20 text-rose-300 text-xs font-semibold transition-colors disabled:opacity-50"
                >
                  <Trash size={14} weight="bold" />
                  {deleting ? 'Menghapus...' : 'Hapus Log'}
                </button>
              )}
            </div>

            <div className="flex items-center gap-2.5 ml-auto">
              <button
                type="button"
                onClick={() => !isBusy && onClose?.()}
                disabled={isBusy}
                className="px-4 py-2 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/[0.08] text-zinc-300 text-sm font-medium transition-colors disabled:opacity-50"
              >
                Batal
              </button>
              <button
                type="submit"
                disabled={isBusy}
                className="px-5 py-2 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors disabled:opacity-50"
              >
                {saving ? 'Menyimpan...' : 'Simpan Log'}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  );
}
