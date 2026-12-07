'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import {
  ChatText,
  Eye,
  Heart,
  NotePencil,
} from '@phosphor-icons/react';
import { logs } from '@/lib/api';
import { useAuth } from '@/hooks/useAuth';
import RatingHistogram from './RatingHistogram';
import ReviewCard from './ReviewCard';

const SORT_OPTIONS = [
  { key: 'popular', label: 'Populer' },
  { key: 'recent', label: 'Terbaru' },
];

export default function CommunityReviewsSection({
  mediaType,
  mediaSlug,
  communityStats,
  onOpenLogModal,
  refreshKey = 0,
}) {
  const router = useRouter();
  const { isAuthenticated } = useAuth();

  const [sort, setSort] = useState('popular');
  const [retryCount, setRetryCount] = useState(0);
  const [reviews, setReviews] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [likingIds, setLikingIds] = useState({});

  useEffect(() => {
    if (!mediaType || !mediaSlug) return;

    let active = true;
    setLoading(true);
    setError('');

    logs
      .getReviews(mediaType, mediaSlug, { sort, limit: 10 })
      .then((data) => {
        if (!active) return;
        setReviews(Array.isArray(data) ? data : []);
      })
      .catch((err) => {
        if (!active) return;
        setError(err?.message || 'Gagal memuat review komunitas.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [mediaType, mediaSlug, sort, refreshKey, retryCount]);

  const handleOpenWriteReview = () => {
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }
    onOpenLogModal?.();
  };

  const handleToggleLike = async (review) => {
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }
    if (!review?.id || likingIds[review.id]) return;

    const wasLiked = Boolean(review.liked_by_me);
    const prevCount = Number(review.like_count) || 0;
    const optimisticCount = Math.max(0, prevCount + (wasLiked ? -1 : 1));

    setLikingIds((prev) => ({ ...prev, [review.id]: true }));
    setReviews((prev) =>
      prev.map((item) =>
        item.id === review.id
          ? { ...item, liked_by_me: !wasLiked, like_count: optimisticCount }
          : item
      )
    );

    try {
      const res = wasLiked
        ? await logs.unlikeReview(review.id)
        : await logs.likeReview(review.id);

      if (res && typeof res.like_count === 'number') {
        setReviews((prev) =>
          prev.map((item) =>
            item.id === review.id
              ? {
                  ...item,
                  liked_by_me: Boolean(res.liked),
                  like_count: res.like_count,
                }
              : item
          )
        );
      }
    } catch {
      // Revert optimistic update on failure
      setReviews((prev) =>
        prev.map((item) =>
          item.id === review.id
            ? { ...item, liked_by_me: wasLiked, like_count: prevCount }
            : item
        )
      );
    } finally {
      setLikingIds((prev) => ({ ...prev, [review.id]: false }));
    }
  };

  const watchedCount = Number(communityStats?.watched_count) || 0;
  const likedCount = Number(communityStats?.liked_count) || 0;
  const ratingCount = Number(communityStats?.rating_count) || 0;
  const averageRating = Number(communityStats?.average_rating) || 0;
  const buckets = communityStats?.rating_histogram || [];

  return (
    <section
      aria-labelledby="community-maru-heading"
      className="py-10 border-t border-white/[0.06]"
    >
      <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
          <div className="flex items-center gap-2.5">
            <span
              className="w-1 h-6 rounded-full bg-gradient-to-b from-[#e11d48] to-[#f59e0b]"
              aria-hidden="true"
            />
            <h2
              id="community-maru-heading"
              className="text-lg sm:text-xl font-bold text-white tracking-tight"
            >
              Komunitas MARU
            </h2>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            {/* Sort pills */}
            <div
              className="inline-flex items-center rounded-lg bg-[#14181c] border border-white/[0.08] p-1"
              role="group"
              aria-label="Urutkan review"
            >
              {SORT_OPTIONS.map((opt) => {
                const active = sort === opt.key;
                return (
                  <button
                    key={opt.key}
                    type="button"
                    onClick={() => setSort(opt.key)}
                    aria-pressed={active}
                    className={`px-3 py-1 rounded-md text-xs font-semibold transition-colors ${
                      active
                        ? 'bg-[#e11d48] text-white shadow-sm'
                        : 'text-zinc-400 hover:text-white'
                    }`}
                  >
                    {opt.label}
                  </button>
                );
              })}
            </div>

            {/* Write review CTA */}
            <button
              type="button"
              onClick={handleOpenWriteReview}
              className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-white/[0.06] hover:bg-[#e11d48] border border-white/10 hover:border-[#e11d48] text-white text-xs font-semibold transition-colors"
            >
              <NotePencil size={15} weight="bold" />
              Tulis Review
            </button>
          </div>
        </div>

        {/* Two-column Letterboxd layout */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
          {/* Left: Rating Histogram + Community Stats */}
          <div className="lg:col-span-4 space-y-3">
            <RatingHistogram
              buckets={buckets}
              average={averageRating}
              count={ratingCount}
            />

            <div className="grid grid-cols-2 gap-3">
              <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] px-4 py-3 flex items-center gap-3">
                <div className="w-9 h-9 rounded-lg bg-[#00e054]/10 border border-[#00e054]/25 flex items-center justify-center shrink-0">
                  <Eye size={18} weight="fill" className="text-[#00e054]" />
                </div>
                <div className="min-w-0">
                  <p className="text-base font-bold text-white tabular-nums leading-tight">
                    {watchedCount}
                  </p>
                  <p className="text-[11px] text-zinc-400 truncate">Ditonton</p>
                </div>
              </div>

              <div className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] px-4 py-3 flex items-center gap-3">
                <div className="w-9 h-9 rounded-lg bg-[#e11d48]/10 border border-[#e11d48]/25 flex items-center justify-center shrink-0">
                  <Heart size={18} weight="fill" className="text-[#e11d48]" />
                </div>
                <div className="min-w-0">
                  <p className="text-base font-bold text-white tabular-nums leading-tight">
                    {likedCount}
                  </p>
                  <p className="text-[11px] text-zinc-400 truncate">Disukai</p>
                </div>
              </div>
            </div>
          </div>

          {/* Right: Reviews List */}
          <div className="lg:col-span-8">
            {loading ? (
              <div className="space-y-3">
                {[1, 2, 3].map((i) => (
                  <div
                    key={i}
                    className="h-32 rounded-xl bg-[#14181c]/80 border border-white/[0.06] animate-pulse"
                  />
                ))}
              </div>
            ) : error ? (
              <div className="rounded-xl bg-[#14181c]/90 border border-rose-500/25 p-6 text-center">
                <p className="text-sm text-rose-300 mb-3">{error}</p>
                <button
                  type="button"
                  onClick={() => setRetryCount((c) => c + 1)}
                  className="px-4 py-2 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-xs font-semibold text-white transition-colors"
                >
                  Coba Lagi
                </button>
              </div>
            ) : reviews.length === 0 ? (
              <div className="rounded-xl bg-[#14181c]/85 border border-white/[0.08] px-6 py-12 text-center">
                <div className="w-12 h-12 rounded-full bg-white/[0.04] border border-white/[0.08] flex items-center justify-center mx-auto mb-3.5">
                  <ChatText size={22} weight="duotone" className="text-zinc-500" />
                </div>
                <p className="text-sm text-zinc-300 max-w-md mx-auto mb-5">
                  Belum ada review untuk judul ini. Jadilah yang pertama berbagi pendapat!
                </p>
                <button
                  type="button"
                  onClick={handleOpenWriteReview}
                  className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-xs sm:text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors"
                >
                  <NotePencil size={16} weight="bold" />
                  Tulis Review Pertama
                </button>
              </div>
            ) : (
              <div className="space-y-3">
                {reviews.map((review) => (
                  <ReviewCard
                    key={review.id}
                    review={review}
                    showMedia={false}
                    onToggleLike={handleToggleLike}
                  />
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
