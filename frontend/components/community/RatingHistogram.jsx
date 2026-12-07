'use client';

import { useState } from 'react';
import { Star } from '@phosphor-icons/react';
import { normalizeHistogram, formatStarLabel } from '@/lib/communityHelpers';

export default function RatingHistogram({
  buckets = [],
  average = 0,
  count = 0,
  compact = false,
}) {
  const [hoveredBucket, setHoveredBucket] = useState(null);

  const normalized = normalizeHistogram(buckets);
  const safeCount = Number.isFinite(Number(count)) && Number(count) > 0 ? Math.floor(Number(count)) : 0;
  const avgNum = Number(average);
  const hasAverage = safeCount > 0 && Number.isFinite(avgNum) && avgNum > 0;
  const avgText = hasAverage ? avgNum.toFixed(1) : '—';

  return (
    <div
      className={`rounded-xl bg-[#14181c]/90 border border-white/[0.08] ${
        compact ? 'p-3' : 'p-4'
      }`}
    >
      {/* Top header row */}
      <div className="flex items-baseline justify-between gap-2 mb-3">
        <span className="text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
          Distribusi Rating
        </span>
        <div className="flex items-center gap-1.5">
          <Star
            size={compact ? 14 : 16}
            weight="fill"
            className={hasAverage ? 'text-[#f59e0b]' : 'text-zinc-600'}
            aria-hidden="true"
          />
          <span
            className={`font-bold tabular-nums text-white ${
              compact ? 'text-sm' : 'text-base'
            }`}
          >
            {avgText}
          </span>
          <span className="text-[11px] text-zinc-400 tabular-nums">
            ({safeCount} penilaian)
          </span>
        </div>
      </div>

      {/* Hover tooltip bar */}
      <div className="h-4 mb-1.5 flex items-center justify-end">
        {hoveredBucket ? (
          <span className="text-[11px] font-medium text-zinc-200 tabular-nums">
            {formatStarLabel(hoveredBucket.rating)}★ · {hoveredBucket.count} penilaian
          </span>
        ) : (
          <span className="text-[11px] text-zinc-500">
            {safeCount > 0 ? 'Arahkan kursor ke batang untuk detail' : 'Belum ada penilaian'}
          </span>
        )}
      </div>

      {/* 10 slim Letterboxd-style vertical bars */}
      <div
        className={`flex items-end gap-1 ${compact ? 'h-11' : 'h-16'}`}
        role="img"
        aria-label={`Histogram rating rata-rata ${avgText} dari ${safeCount} penilaian`}
      >
        {normalized.map((bucket) => {
          const isActive = hoveredBucket?.rating === bucket.rating;
          const barHeight = bucket.count > 0 ? Math.max(10, bucket.heightPct) : 4;
          const tooltipText = `${formatStarLabel(bucket.rating)}★ · ${bucket.count} penilaian`;

          return (
            <div
              key={bucket.rating}
              title={tooltipText}
              onMouseEnter={() => setHoveredBucket(bucket)}
              onMouseLeave={() => setHoveredBucket(null)}
              className="group relative flex-1 h-full flex items-end cursor-default"
            >
              <div
                style={{ height: `${barHeight}%` }}
                className={`w-full rounded-t-sm transition-all duration-200 ${
                  bucket.count === 0
                    ? 'bg-white/[0.07]'
                    : isActive
                    ? 'bg-gradient-to-t from-[#00e054] to-[#f59e0b] shadow-[0_0_10px_rgba(0,224,84,0.35)]'
                    : 'bg-gradient-to-t from-[#00e054]/70 to-[#f59e0b]/85 group-hover:from-[#00e054] group-hover:to-[#f59e0b]'
                }`}
              />
            </div>
          );
        })}
      </div>

      {/* Footer scale markers */}
      <div className="mt-2 pt-1.5 border-t border-white/[0.06] flex items-center justify-between text-[10px] text-zinc-500">
        <span className="inline-flex items-center gap-0.5 text-[#00e054]/80">
          <Star size={10} weight="fill" aria-hidden="true" />
          <span className="text-zinc-500 ml-0.5">0.5</span>
        </span>
        <span className="inline-flex items-center gap-0.5 text-[#f59e0b]/85">
          <span className="text-zinc-500 mr-0.5">5.0</span>
          {[1, 2, 3, 4, 5].map((n) => (
            <Star key={n} size={10} weight="fill" aria-hidden="true" />
          ))}
        </span>
      </div>
    </div>
  );
}
