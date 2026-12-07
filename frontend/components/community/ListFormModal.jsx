'use client';

import { useEffect, useState } from 'react';
import {
  Globe,
  ListNumbers,
  LockSimple,
  NotePencil,
  Plus,
  X,
} from '@phosphor-icons/react';
import { lists } from '@/lib/api';

const MAX_TITLE_LENGTH = 120;
const MAX_DESCRIPTION_LENGTH = 2000;

export default function ListFormModal({
  isOpen,
  onClose,
  initialList = null,
  onSaved,
}) {
  const isEditing = Boolean(initialList?.id);

  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [isPublic, setIsPublic] = useState(true);
  const [isRanked, setIsRanked] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!isOpen) return;
    setTitle(initialList?.title || '');
    setDescription(initialList?.description || '');
    setIsPublic(initialList ? initialList.is_public !== false : true);
    setIsRanked(Boolean(initialList?.is_ranked));
    setError('');
  }, [isOpen, initialList]);

  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (event) => {
      if (event.key === 'Escape' && !saving) {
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
  }, [isOpen, saving, onClose]);

  if (!isOpen) return null;

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (saving) return;

    const trimmedTitle = title.trim();
    const trimmedDescription = description.trim();

    if (!trimmedTitle) {
      setError('Judul list wajib diisi.');
      return;
    }
    if (trimmedTitle.length > MAX_TITLE_LENGTH) {
      setError(`Judul list maksimal ${MAX_TITLE_LENGTH} karakter.`);
      return;
    }
    if (trimmedDescription.length > MAX_DESCRIPTION_LENGTH) {
      setError(`Deskripsi maksimal ${MAX_DESCRIPTION_LENGTH} karakter.`);
      return;
    }

    const payload = {
      title: trimmedTitle,
      description: trimmedDescription,
      is_public: isPublic,
      is_ranked: isRanked,
    };

    try {
      setSaving(true);
      setError('');
      const saved = isEditing
        ? await lists.update(initialList.id, payload)
        : await lists.create(payload);
      await onSaved?.(saved);
      onClose?.();
    } catch (err) {
      setError(err?.message || 'Gagal menyimpan list. Silakan coba lagi.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/80 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-labelledby="list-form-modal-title"
      onClick={(e) => {
        if (e.target === e.currentTarget && !saving) {
          onClose?.();
        }
      }}
    >
      <div className="w-full max-w-lg rounded-2xl bg-[#14181c] border border-white/[0.08] shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="flex items-start justify-between gap-3 px-5 py-4 border-b border-white/[0.08] bg-white/[0.02]">
          <div className="min-w-0">
            <span className="inline-flex items-center gap-1.5 text-[10px] font-bold uppercase tracking-[0.14em] text-[#fb7185] mb-0.5">
              {isEditing ? (
                <>
                  <NotePencil size={13} weight="bold" aria-hidden="true" />
                  Edit List
                </>
              ) : (
                <>
                  <Plus size={13} weight="bold" aria-hidden="true" />
                  List Baru
                </>
              )}
            </span>
            <h2
              id="list-form-modal-title"
              className="text-base sm:text-lg font-bold text-white leading-snug"
            >
              {isEditing ? 'Perbarui Detail List' : 'Buat List Baru'}
            </h2>
          </div>

          <button
            type="button"
            onClick={() => !saving && onClose?.()}
            disabled={saving}
            aria-label="Tutup modal"
            className="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-white/[0.08] transition-colors disabled:opacity-50"
          >
            <X size={18} weight="bold" />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="p-5 space-y-5">
          {/* Title */}
          <div>
            <div className="flex items-center justify-between mb-1.5">
              <label
                htmlFor="list-form-title"
                className="text-xs font-semibold uppercase tracking-wider text-zinc-400"
              >
                Judul List <span className="text-[#e11d48]">*</span>
              </label>
              <span className="text-[11px] text-zinc-500 tabular-nums">
                {title.length}/{MAX_TITLE_LENGTH}
              </span>
            </div>
            <input
              id="list-form-title"
              type="text"
              maxLength={MAX_TITLE_LENGTH}
              value={title}
              onChange={(e) => {
                setTitle(e.target.value);
                if (error) setError('');
              }}
              disabled={saving}
              placeholder="mis. Film Plot Twist Terbaik"
              className="w-full rounded-xl bg-black/55 border border-white/10 px-3.5 py-2.5 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors"
              autoFocus
            />
          </div>

          {/* Description */}
          <div>
            <div className="flex items-center justify-between mb-1.5">
              <label
                htmlFor="list-form-description"
                className="text-xs font-semibold uppercase tracking-wider text-zinc-400"
              >
                Deskripsi (Opsional)
              </label>
              <span className="text-[11px] text-zinc-500 tabular-nums">
                {description.length}/{MAX_DESCRIPTION_LENGTH}
              </span>
            </div>
            <textarea
              id="list-form-description"
              rows={4}
              maxLength={MAX_DESCRIPTION_LENGTH}
              value={description}
              onChange={(e) => {
                setDescription(e.target.value);
                if (error) setError('');
              }}
              disabled={saving}
              placeholder="Ceritakan tema atau alasan kurasi list ini..."
              className="w-full rounded-xl bg-black/55 border border-white/10 px-3.5 py-2.5 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors resize-y"
            />
          </div>

          {/* Visibility & Ranked toggles */}
          <div className="space-y-3">
            {/* Visibility toggle */}
            <div className="flex items-center justify-between gap-3 rounded-xl bg-black/40 border border-white/[0.08] px-3.5 py-3">
              <div className="flex items-start gap-2.5 min-w-0">
                <span className="mt-0.5 shrink-0">
                  {isPublic ? (
                    <Globe size={18} weight="duotone" className="text-[#00e054]" aria-hidden="true" />
                  ) : (
                    <LockSimple size={18} weight="duotone" className="text-amber-400" aria-hidden="true" />
                  )}
                </span>
                <div className="min-w-0">
                  <p className="text-sm font-semibold text-white">
                    {isPublic ? 'Publik — dapat dilihat komunitas' : 'Privat — hanya kamu'}
                  </p>
                  <p className="text-xs text-zinc-500 mt-0.5">
                    {isPublic
                      ? 'List muncul di direktori komunitas dan dapat disukai pengguna lain.'
                      : 'Hanya kamu yang dapat melihat dan mengelola list ini.'}
                  </p>
                </div>
              </div>

              <button
                type="button"
                role="switch"
                aria-checked={isPublic}
                aria-label="Ubah visibilitas list"
                disabled={saving}
                onClick={() => setIsPublic((prev) => !prev)}
                className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border transition-colors ${
                  isPublic
                    ? 'bg-[#00e054]/25 border-[#00e054]/60'
                    : 'bg-zinc-800 border-white/15'
                }`}
              >
                <span
                  className={`inline-block h-4 w-4 transform rounded-full transition-transform ${
                    isPublic ? 'translate-x-5 bg-[#00e054]' : 'translate-x-1 bg-zinc-400'
                  }`}
                />
              </button>
            </div>

            {/* Ranked toggle */}
            <div className="flex items-center justify-between gap-3 rounded-xl bg-black/40 border border-white/[0.08] px-3.5 py-3">
              <div className="flex items-start gap-2.5 min-w-0">
                <span className="mt-0.5 shrink-0">
                  <ListNumbers
                    size={18}
                    weight="duotone"
                    className={isRanked ? 'text-[#00e054]' : 'text-zinc-500'}
                    aria-hidden="true"
                  />
                </span>
                <div className="min-w-0">
                  <p className="text-sm font-semibold text-white">
                    Bernomor — tampilkan peringkat 1, 2, 3...
                  </p>
                  <p className="text-xs text-zinc-500 mt-0.5">
                    Cocok untuk daftar ranking terbaik atau urutan tontonan.
                  </p>
                </div>
              </div>

              <button
                type="button"
                role="switch"
                aria-checked={isRanked}
                aria-label="Aktifkan daftar bernomor"
                disabled={saving}
                onClick={() => setIsRanked((prev) => !prev)}
                className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border transition-colors ${
                  isRanked
                    ? 'bg-[#00e054]/25 border-[#00e054]/60'
                    : 'bg-zinc-800 border-white/15'
                }`}
              >
                <span
                  className={`inline-block h-4 w-4 transform rounded-full transition-transform ${
                    isRanked ? 'translate-x-5 bg-[#00e054]' : 'translate-x-1 bg-zinc-400'
                  }`}
                />
              </button>
            </div>
          </div>

          {/* Error banner */}
          {error && (
            <div
              role="alert"
              className="rounded-xl bg-rose-500/10 border border-rose-500/30 px-3.5 py-2.5 text-xs text-rose-300"
            >
              {error}
            </div>
          )}

          {/* Footer actions */}
          <div className="flex items-center justify-end gap-2.5 pt-2 border-t border-white/[0.08]">
            <button
              type="button"
              onClick={() => !saving && onClose?.()}
              disabled={saving}
              className="px-4 py-2 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/[0.08] text-zinc-300 text-sm font-medium transition-colors disabled:opacity-50"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saving}
              className="px-5 py-2 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors disabled:opacity-50"
            >
              {saving ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
