'use client';

import { SlidersHorizontal, X } from '@phosphor-icons/react';
import { YEAR_PRESETS } from '@/lib/catalogFilters';

export default function CatalogFilterBar({
  genres = [],
  selectedGenre = '',
  selectedYearPreset = '',
  selectedSort = '',
  sortOptions = [],
  hasActiveFilter,
  onGenreChange,
  onYearChange,
  onSortChange,
  onReset,
}) {
  const showReset =
    hasActiveFilter !== undefined
      ? Boolean(hasActiveFilter)
      : Boolean(selectedGenre || selectedYearPreset || selectedSort);

  return (
    <section
      aria-label="Filter dan pengurutan katalog"
      className="mb-6 bg-[#14181c] border border-white/[0.08] rounded-lg p-4 space-y-3.5"
    >
      {/* Top row: label, year select, sort select, reset button */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="inline-flex items-center gap-2 text-sm font-semibold text-zinc-100">
          <SlidersHorizontal weight="bold" className="w-4 h-4 text-[#e11d48]" aria-hidden="true" />
          <span>Filter &amp; Urutkan</span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <select
            aria-label="Filter tahun rilis"
            value={selectedYearPreset}
            onChange={(e) => onYearChange?.(e.target.value)}
            className="bg-[#0b0c0f] border border-white/[0.08] rounded-md px-3 py-1.5 text-xs sm:text-sm text-zinc-200 focus:outline-none focus:border-[#e11d48] transition-colors cursor-pointer"
          >
            {YEAR_PRESETS.map((preset) => (
              <option key={preset.id || 'all'} value={preset.id} className="bg-[#14181c] text-zinc-100">
                {preset.label}
              </option>
            ))}
          </select>

          <select
            aria-label="Urutkan katalog"
            value={selectedSort}
            onChange={(e) => onSortChange?.(e.target.value)}
            className="bg-[#0b0c0f] border border-white/[0.08] rounded-md px-3 py-1.5 text-xs sm:text-sm text-zinc-200 focus:outline-none focus:border-[#e11d48] transition-colors cursor-pointer"
          >
            {sortOptions.map((option) => (
              <option key={option.value || 'default'} value={option.value} className="bg-[#14181c] text-zinc-100">
                {option.label}
              </option>
            ))}
          </select>

          {showReset && (
            <button
              type="button"
              onClick={() => onReset?.()}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-[#0b0c0f] border border-white/[0.08] text-xs sm:text-sm font-medium text-zinc-300 hover:text-white hover:bg-white/[0.06] transition-colors"
            >
              <X weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Reset Filter</span>
            </button>
          )}
        </div>
      </div>

      {/* Bottom row: horizontally scrollable genre pills */}
      <div
        role="group"
        aria-label="Filter genre"
        className="flex items-center gap-2 overflow-x-auto scrollbar-hide pb-0.5"
      >
        <button
          type="button"
          aria-pressed={!selectedGenre}
          onClick={() => onGenreChange?.('')}
          className={`shrink-0 inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border text-xs font-medium transition-colors ${
            !selectedGenre
              ? 'bg-[#e11d48] text-white border-[#e11d48]'
              : 'bg-[#0b0c0f]/70 border-white/[0.08] text-zinc-300 hover:text-white hover:bg-white/[0.06]'
          }`}
        >
          <span>Semua</span>
        </button>

        {genres.map((genre) => {
          const isActive = selectedGenre === genre.slug;
          return (
            <button
              key={genre.slug}
              type="button"
              aria-pressed={isActive}
              onClick={() => onGenreChange?.(isActive ? '' : genre.slug)}
              className={`shrink-0 inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border text-xs font-medium transition-colors ${
                isActive
                  ? 'bg-[#e11d48] text-white border-[#e11d48]'
                  : 'bg-[#0b0c0f]/70 border-white/[0.08] text-zinc-300 hover:text-white hover:bg-white/[0.06]'
              }`}
            >
              <span>{genre.name}</span>
              {typeof genre.count === 'number' && (
                <span
                  className={`text-[11px] tabular-nums ${
                    isActive ? 'text-white/85' : 'text-zinc-500'
                  }`}
                >
                  {genre.count}
                </span>
              )}
            </button>
          );
        })}
      </div>
    </section>
  );
}
