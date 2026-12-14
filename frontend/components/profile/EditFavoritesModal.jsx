'use client';

import { useEffect, useRef, useState } from 'react';
import Image from 'next/image';
import {
  CaretLeft,
  CaretRight,
  Check,
  FilmSlate,
  MagnifyingGlass,
  Plus,
  Television,
  Trash,
  X,
} from '@phosphor-icons/react';
import {
  catalog,
  mergeSearchResults,
  profile,
  series,
} from '@/lib/api';
import { moveFavoriteItem } from '@/lib/profileHelpers';
import { useToast } from '@/hooks/useToast';

const MAX_FAVORITES = 4;

function normalizeFavoriteItem(item) {
  if (!item || !item.media_slug) return null;
  return {
    media_type: item.media_type === 'series' ? 'series' : 'film',
    media_slug: item.media_slug,
    title: item.title || '',
    poster_url: item.poster_url || '',
    release_year: item.release_year || null,
  };
}

export default function EditFavoritesModal({
  isOpen = false,
  onClose,
  initialFavorites = [],
  onSaved,
}) {
  const [selected, setSelected] = useState([]);
  const [query, setQuery] = useState('');
  const [results, setResults] = useState([]);
  const [searching, setSearching] = useState(false);
  const [searchError, setSearchError] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const toast = useToast();
  const onCloseRef = useRef(onClose);
  const savingRef = useRef(saving);

  onCloseRef.current = onClose;
  savingRef.current = saving;

  useEffect(() => {
    if (!isOpen) return;

    const normalized = Array.isArray(initialFavorites)
      ? initialFavorites
          .map(normalizeFavoriteItem)
          .filter(Boolean)
          .slice(0, MAX_FAVORITES)
      : [];

    setSelected(normalized);
    setQuery('');
    setResults([]);
    setSearching(false);
    setSearchError('');
    setSaving(false);
    setError('');
  }, [isOpen, initialFavorites]);

  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (event) => {
      if (event.key === 'Escape' && !savingRef.current) {
        onCloseRef.current?.();
      }
    };

    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    window.addEventListener('keydown', handleKeyDown);

    return () => {
      document.body.style.overflow = previousOverflow;
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;

    const trimmed = query.trim();
    if (trimmed.length < 2) {
      setResults([]);
      setSearching(false);
      setSearchError('');
      return;
    }

    let active = true;
    const timer = setTimeout(async () => {
      setSearching(true);
      setSearchError('');
      try {
        const [filmRes, seriesRes] = await Promise.all([
          catalog.search(trimmed),
          series.list({ q: trimmed, limit: 8 }),
        ]);
        if (!active) return;
        const merged = mergeSearchResults(filmRes, seriesRes, trimmed);
        setResults(merged);
      } catch (err) {
        if (!active) return;
        setResults([]);
        setSearchError(err?.message || 'Gagal mencari katalog.');
      } finally {
        if (active) {
          setSearching(false);
        }
      }
    }, 250);

    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [isOpen, query]);

  if (!isOpen) return null;

  const handleBackdropClick = (event) => {
    if (event.target === event.currentTarget && !saving) {
      onClose?.();
    }
  };

  const handleMove = (index, direction) => {
    if (saving) return;
    setSelected((prev) => moveFavoriteItem(prev, index, direction));
  };

  const handleRemove = (index) => {
    if (saving) return;
    setSelected((prev) => prev.filter((_, idx) => idx !== index));
  };

  const handleSelectItem = (item) => {
    if (saving || !item?.slug) return;
    const mediaType = item.type === 'series' ? 'series' : 'film';
    setSelected((prev) => {
      if (prev.length >= MAX_FAVORITES) return prev;
      const exists = prev.some(
        (entry) =>
          entry.media_type === mediaType && entry.media_slug === item.slug
      );
      if (exists) return prev;
      return [
        ...prev,
        {
          media_type: mediaType,
          media_slug: item.slug,
          title: item.title || '',
          poster_url: item.poster_url || '',
          release_year: item.release_year || null,
        },
      ];
    });
  };

  const handleSave = async () => {
    if (saving) return;
    try {
      setSaving(true);
      setError('');
      const payload = selected.map((item) => ({
        media_type: item.media_type,
        media_slug: item.media_slug,
      }));
      const saved = await profile.updateFavorites(payload);
      await onSaved?.(saved);
      toast.success('4 Favorit berhasil diperbarui.');
      onClose?.();
    } catch (err) {
      setError(err?.message || 'Gagal menyimpan favorit. Silakan coba lagi.');
    } finally {
      setSaving(false);
    }
  };

  const trimmedQuery = query.trim();

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Atur 4 Favorit"
      onClick={handleBackdropClick}
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4"
    >
      <div className="w-full max-w-2xl max-h-[90vh] flex flex-col rounded-xl bg-[#14181c] border border-white/[0.08] shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="flex items-center justify-between gap-3 px-5 py-4 border-b border-white/[0.08]">
          <div>
            <h2 className="text-base font-semibold text-zinc-100">
              Atur 4 Favorit
            </h2>
            <p className="text-xs text-zinc-400">
              Pilih hingga 4 film atau serial terbaikmu dan atur urutannya.
            </p>
          </div>
          <button
            type="button"
            onClick={() => !saving && onClose?.()}
            disabled={saving}
            aria-label="Tutup modal atur favorit"
            className="p-1.5 rounded-md text-zinc-400 hover:text-zinc-100 hover:bg-white/[0.06] transition-colors disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
          >
            <X className="w-5 h-5" aria-hidden="true" />
          </button>
        </div>

        {/* Body */}
        <div className="flex-1 overflow-y-auto p-5 space-y-6">
          {/* Selected Slots */}
          <div className="space-y-2.5">
            <div className="flex items-center justify-between">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-300">
                Slot Terpilih ({selected.length}/{MAX_FAVORITES})
              </h3>
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
              {[0, 1, 2, 3].map((slotIndex) => {
                const item = selected[slotIndex];

                if (!item) {
                  return (
                    <div
                      key={`modal-empty-${slotIndex}`}
                      className="aspect-[2/3] rounded-lg border border-dashed border-white/[0.12] bg-[#0b0c0f]/50 flex flex-col items-center justify-center gap-1 text-zinc-500 text-xs"
                    >
                      <span>Slot {slotIndex + 1}</span>
                    </div>
                  );
                }

                const isSeries = item.media_type === 'series';

                return (
                  <div
                    key={`${item.media_type}-${item.media_slug}-${slotIndex}`}
                    className="flex flex-col rounded-lg bg-[#0b0c0f] border border-white/[0.08] overflow-hidden"
                  >
                    <div className="relative aspect-[2/3] bg-zinc-950">
                      {item.poster_url ? (
                        <Image
                          src={item.poster_url}
                          alt={item.title || 'Poster terpilih'}
                          fill
                          className="object-cover"
                          sizes="(max-width: 640px) 45vw, 150px"
                        />
                      ) : (
                        <div className="w-full h-full flex items-center justify-center text-zinc-600">
                          {isSeries ? (
                            <Television className="w-7 h-7" aria-hidden="true" />
                          ) : (
                            <FilmSlate className="w-7 h-7" aria-hidden="true" />
                          )}
                        </div>
                      )}

                      {isSeries && (
                        <span className="absolute top-1.5 left-1.5 px-1.5 py-0.5 rounded bg-black/85 border border-white/10 text-[9px] font-semibold uppercase tracking-wide text-zinc-200">
                          Serial TV
                        </span>
                      )}
                    </div>

                    <div className="p-2 space-y-2 flex-1 flex flex-col justify-between">
                      <div>
                        <p className="text-xs font-medium text-zinc-100 line-clamp-1">
                          {item.title}
                        </p>
                        {item.release_year ? (
                          <p className="text-[11px] text-zinc-400 tabular-nums">
                            {item.release_year}
                          </p>
                        ) : null}
                      </div>

                      <div className="flex items-center justify-between gap-1 pt-1 border-t border-white/[0.06]">
                        <div className="flex items-center gap-1">
                          <button
                            type="button"
                            onClick={() => handleMove(slotIndex, -1)}
                            disabled={slotIndex === 0 || saving}
                            aria-label={`Geser ${item.title || 'favorit'} ke kiri`}
                            className="p-1 rounded bg-white/[0.05] hover:bg-white/[0.1] text-zinc-300 disabled:opacity-30 disabled:pointer-events-none transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-[#e11d48]"
                          >
                            <CaretLeft className="w-3.5 h-3.5" aria-hidden="true" />
                          </button>
                          <button
                            type="button"
                            onClick={() => handleMove(slotIndex, 1)}
                            disabled={slotIndex === selected.length - 1 || saving}
                            aria-label={`Geser ${item.title || 'favorit'} ke kanan`}
                            className="p-1 rounded bg-white/[0.05] hover:bg-white/[0.1] text-zinc-300 disabled:opacity-30 disabled:pointer-events-none transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-[#e11d48]"
                          >
                            <CaretRight className="w-3.5 h-3.5" aria-hidden="true" />
                          </button>
                        </div>

                        <button
                          type="button"
                          onClick={() => handleRemove(slotIndex)}
                          disabled={saving}
                          aria-label={`Hapus ${item.title || 'favorit'} dari slot`}
                          className="p-1 rounded bg-white/[0.05] hover:bg-[#e11d48]/20 text-zinc-400 hover:text-[#e11d48] disabled:opacity-40 transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-[#e11d48]"
                        >
                          <Trash className="w-3.5 h-3.5" aria-hidden="true" />
                        </button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          {/* Search Catalog */}
          <div className="space-y-3">
            <label
              htmlFor="favorites-catalog-search"
              className="block text-xs font-semibold uppercase tracking-wider text-zinc-300"
            >
              Cari Katalog
            </label>

            <div className="relative">
              <MagnifyingGlass
                className="w-4 h-4 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
                aria-hidden="true"
              />
              <input
                id="favorites-catalog-search"
                type="text"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Cari judul film atau serial..."
                aria-label="Cari judul film atau serial"
                className="w-full rounded-lg bg-[#0b0c0f] border border-white/[0.08] pl-9 pr-9 py-2.5 text-sm text-zinc-100 placeholder:text-zinc-500 focus:outline-none focus:border-[#e11d48]"
              />
              {query && (
                <button
                  type="button"
                  onClick={() => setQuery('')}
                  aria-label="Bersihkan pencarian"
                  className="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded text-zinc-400 hover:text-zinc-200"
                >
                  <X className="w-4 h-4" aria-hidden="true" />
                </button>
              )}
            </div>

            {trimmedQuery.length < 2 ? (
              <p className="text-xs text-zinc-400 py-3">
                Ketik minimal 2 huruf untuk mencari film atau serial.
              </p>
            ) : searching ? (
              <p className="text-xs text-zinc-400 py-3">Mencari katalog...</p>
            ) : searchError ? (
              <p className="text-xs text-rose-400 py-3">{searchError}</p>
            ) : results.length === 0 ? (
              <p className="text-xs text-zinc-400 py-3">
                Tidak ada hasil yang cocok untuk &ldquo;{trimmedQuery}&rdquo;.
              </p>
            ) : (
              <div className="max-h-60 overflow-y-auto space-y-2 pr-1">
                {results.map((item) => {
                  const mediaType = item.type === 'series' ? 'series' : 'film';
                  const isSeries = mediaType === 'series';
                  const isAlreadySelected = selected.some(
                    (entry) =>
                      entry.media_type === mediaType &&
                      entry.media_slug === item.slug
                  );
                  const isDisabled =
                    isAlreadySelected ||
                    selected.length >= MAX_FAVORITES ||
                    saving;

                  return (
                    <div
                      key={`${mediaType}-${item.slug}`}
                      className="flex items-center justify-between gap-3 p-2 rounded-lg bg-[#0b0c0f]/80 border border-white/[0.06]"
                    >
                      <div className="flex items-center gap-3 min-w-0">
                        <div className="relative w-9 h-[54px] rounded overflow-hidden bg-zinc-950 border border-white/[0.08] shrink-0">
                          {item.poster_url ? (
                            <Image
                              src={item.poster_url}
                              alt={item.title || 'Poster'}
                              fill
                              className="object-cover"
                              sizes="36px"
                            />
                          ) : (
                            <div className="w-full h-full flex items-center justify-center text-zinc-600">
                              {isSeries ? (
                                <Television
                                  className="w-4 h-4"
                                  aria-hidden="true"
                                />
                              ) : (
                                <FilmSlate
                                  className="w-4 h-4"
                                  aria-hidden="true"
                                />
                              )}
                            </div>
                          )}
                        </div>

                        <div className="min-w-0 space-y-0.5">
                          <p className="text-sm font-medium text-zinc-100 truncate">
                            {item.title}
                          </p>
                          <div className="flex items-center gap-2 text-xs text-zinc-400">
                            <span className="px-1.5 py-0.5 rounded bg-white/[0.06] text-[10px] font-medium text-zinc-300">
                              {isSeries ? 'Serial TV' : 'Film'}
                            </span>
                            {item.release_year ? (
                              <span className="tabular-nums">
                                {item.release_year}
                              </span>
                            ) : null}
                          </div>
                        </div>
                      </div>

                      <button
                        type="button"
                        onClick={() => handleSelectItem(item)}
                        disabled={isDisabled}
                        className={`inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-medium shrink-0 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48] ${
                          isAlreadySelected
                            ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 cursor-default'
                            : 'bg-white/[0.08] hover:bg-[#e11d48] text-zinc-100 disabled:opacity-40 disabled:pointer-events-none'
                        }`}
                      >
                        {isAlreadySelected ? (
                          <>
                            <Check className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>Terpilih</span>
                          </>
                        ) : (
                          <>
                            <Plus className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>Pilih</span>
                          </>
                        )}
                      </button>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        {/* Footer */}
        <div className="px-5 py-4 border-t border-white/[0.08] bg-[#0b0c0f]/60 space-y-3">
          {error && (
            <div
              role="alert"
              className="rounded-md bg-rose-950/60 border border-rose-500/40 px-3 py-2 text-xs text-rose-200"
            >
              {error}
            </div>
          )}

          <div className="flex items-center justify-end gap-2.5">
            <button
              type="button"
              onClick={() => !saving && onClose?.()}
              disabled={saving}
              className="px-4 py-2 rounded-md bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] text-xs sm:text-sm font-medium text-zinc-200 transition-colors disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
            >
              Batal
            </button>
            <button
              type="button"
              onClick={handleSave}
              disabled={saving}
              className="px-4 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-xs sm:text-sm font-semibold text-white transition-colors disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
            >
              {saving ? 'Menyimpan...' : 'Simpan Favorit'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
