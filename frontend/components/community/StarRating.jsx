'use client';

import { useState } from 'react';
import { Star, StarHalf } from '@phosphor-icons/react';
import { formatStarLabel } from '@/lib/communityHelpers';

const STAR_SLOTS = [1, 2, 3, 4, 5];

export default function StarRating({
  value = null,
  onChange,
  size = 20,
  readOnly = false,
  showValue = false,
}) {
  const [hoverValue, setHoverValue] = useState(null);

  const numericValue =
    value !== null && value !== undefined && Number.isFinite(Number(value))
      ? Number(value)
      : null;

  const activeValue = !readOnly && hoverValue !== null ? hoverValue : numericValue;
  const formattedLabel = formatStarLabel(activeValue);

  const computeSlotRating = (event, slot) => {
    const rect = event.currentTarget.getBoundingClientRect();
    const isLeftHalf = event.clientX - rect.left < rect.width / 2;
    return isLeftHalf ? slot - 0.5 : slot;
  };

  const handleSelect = (nextValue) => {
    if (readOnly || typeof onChange !== 'function') return;
    if (numericValue !== null && Math.abs(numericValue - nextValue) < 1e-6) {
      onChange(null);
    } else {
      onChange(nextValue);
    }
  };

  const handleKeyDown = (event) => {
    if (readOnly || typeof onChange !== 'function') return;
    const current = numericValue || 0;
    if (event.key === 'ArrowRight' || event.key === 'ArrowUp') {
      event.preventDefault();
      const next = Math.min(5, Math.round((current + 0.5) * 2) / 2);
      onChange(next);
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') {
      event.preventDefault();
      const next = Math.round((current - 0.5) * 2) / 2;
      onChange(next <= 0 ? null : next);
    } else if (event.key === 'Backspace' || event.key === 'Delete') {
      event.preventDefault();
      onChange(null);
    }
  };

  const groupLabel = formattedLabel
    ? `Rating ${formattedLabel} dari 5 bintang`
    : 'Belum ada rating';

  return (
    <div
      className="inline-flex items-center gap-1.5 select-none"
      role={readOnly ? 'img' : 'slider'}
      aria-label={groupLabel}
      aria-valuemin={readOnly ? undefined : 0}
      aria-valuemax={readOnly ? undefined : 5}
      aria-valuenow={readOnly ? undefined : numericValue || 0}
      aria-valuetext={readOnly ? undefined : groupLabel}
      tabIndex={readOnly ? undefined : 0}
      onKeyDown={readOnly ? undefined : handleKeyDown}
      onMouseLeave={readOnly ? undefined : () => setHoverValue(null)}
    >
      <div className="inline-flex items-center gap-0.5">
        {STAR_SLOTS.map((slot) => {
          const fillState =
            activeValue !== null && activeValue >= slot
              ? 'full'
              : activeValue !== null && activeValue >= slot - 0.5
              ? 'half'
              : 'empty';

          const starContent = (
            <span
              className="relative inline-flex items-center justify-center"
              style={{ width: size, height: size }}
            >
              {/* Base empty star */}
              <Star
                size={size}
                weight="fill"
                className="text-zinc-700/80 transition-colors duration-150"
                aria-hidden="true"
              />
              {/* Filled or half-filled amber star overlay */}
              {fillState === 'full' && (
                <Star
                  size={size}
                  weight="fill"
                  className="absolute inset-0 text-[#f59e0b] drop-shadow-[0_0_6px_rgba(245,158,11,0.35)] transition-transform duration-150"
                  aria-hidden="true"
                />
              )}
              {fillState === 'half' && (
                <StarHalf
                  size={size}
                  weight="fill"
                  className="absolute inset-0 text-[#f59e0b] drop-shadow-[0_0_6px_rgba(245,158,11,0.35)] transition-transform duration-150"
                  aria-hidden="true"
                />
              )}
            </span>
          );

          if (readOnly) {
            return (
              <span key={slot} className="inline-flex items-center">
                {starContent}
              </span>
            );
          }

          return (
            <button
              key={slot}
              type="button"
              tabIndex={-1}
              onMouseMove={(e) => setHoverValue(computeSlotRating(e, slot))}
              onClick={(e) => handleSelect(computeSlotRating(e, slot))}
              aria-label={`Beri rating ${slot} bintang`}
              className="inline-flex items-center p-0.5 rounded cursor-pointer transition-transform duration-150 hover:scale-110 focus:outline-none"
            >
              {starContent}
            </button>
          );
        })}
      </div>

      {showValue && formattedLabel && (
        <span className="text-xs font-semibold tabular-nums text-[#f59e0b]">
          {formattedLabel}
        </span>
      )}
    </div>
  );
}
