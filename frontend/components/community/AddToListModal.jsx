'use client';

import { useEffect, useState } from 'react';
import {
  Check,
  Globe,
  ListPlus,
  Lock,
  Plus,
  X,
} from '@phosphor-icons/react';
import { lists } from '@/lib/api';
import { useToast } from '@/hooks/useToast';

export default function AddToListModal({
  isOpen,
  onClose,
  mediaType,
  mediaSlug,
  title,
}) {
  const [userLists, setUserLists] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [note, setNote] = useState('');
  const [addingMap, setAddingMap] = useState({});
  const [addedMap, setAddedMap] = useState({});

  // Quick-create state
  const [newTitle, setNewTitle] = useState('');
  const [newIsPublic, setNewIsPublic] = useState(true);
  const [creating, setCreating] = useState(false);
  const toast = useToast();

  useEffect(() => {
    if (!isOpen) return;

    let active = true;
    setLoading(true);
    setError('');
    setAddedMap({});
    setAddingMap({});

    lists
      .mine()
      .then((res) => {
        if (!active) return;
        setUserLists(Array.isArray(res) ? res : []);
      })
      .catch((err) => {
        if (!active) return;
        setError(err?.message || 'Gagal memuat daftar list kamu.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (event) => {
      if (event.key === 'Escape' && !creating) {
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
  }, [isOpen, creating, onClose]);

  if (!isOpen) return null;

  const handleAddToList = async (listId) => {
    if (addingMap[listId] || addedMap[listId]) return;

    try {
      setError('');
      setAddingMap((prev) => ({ ...prev, [listId]: true }));
      await lists.addItem(listId, {
        media_type: mediaType,
        media_slug: mediaSlug,
        note: note.trim(),
      });
      setAddedMap((prev) => ({ ...prev, [listId]: true }));
      setUserLists((prev) =>
        prev.map((item) =>
          item.id === listId
            ? { ...item, item_count: (item.item_count || 0) + 1 }
            : item
        )
      );
      const targetList = userLists.find((item) => item.id === listId);
      toast.success(
        targetList?.title
          ? `Ditambahkan ke list "${targetList.title}".`
          : 'Ditambahkan ke list.'
      );
    } catch (err) {
      setError(err?.message || 'Gagal menambahkan ke list.');
    } finally {
      setAddingMap((prev) => ({ ...prev, [listId]: false }));
    }
  };

  const handleQuickCreate = async (event) => {
    event.preventDefault();
    const trimmedTitle = newTitle.trim();
    if (!trimmedTitle) {
      setError('Judul list tidak boleh kosong.');
      return;
    }

    try {
      setCreating(true);
      setError('');
      const created = await lists.create({
        title: trimmedTitle,
        description: '',
        is_public: newIsPublic,
        is_ranked: false,
      });

      await lists.addItem(created.id, {
        media_type: mediaType,
        media_slug: mediaSlug,
        note: note.trim(),
      });

      setUserLists((prev) => [
        { ...created, item_count: (created.item_count || 0) + 1 },
        ...prev,
      ]);
      setAddedMap((prev) => ({ ...prev, [created.id]: true }));
      toast.success(`Ditambahkan ke list "${created.title}".`);
      setNewTitle('');
      setNewIsPublic(true);
    } catch (err) {
      setError(err?.message || 'Gagal membuat list baru.');
    } finally {
      setCreating(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/80 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-labelledby="add-to-list-modal-title"
      onClick={(e) => {
        if (e.target === e.currentTarget && !creating) {
          onClose?.();
        }
      }}
    >
      <div className="w-full max-w-lg rounded-2xl bg-[#14181c] border border-white/10 shadow-2xl overflow-hidden flex flex-col max-h-[85vh]">
        {/* Header */}
        <div className="flex items-start justify-between gap-3 px-5 py-4 border-b border-white/[0.08] bg-white/[0.02]">
          <div className="min-w-0">
            <span className="inline-flex items-center gap-1.5 text-[10px] font-bold uppercase tracking-[0.14em] text-[#fb7185] mb-0.5">
              <ListPlus size={13} weight="bold" />
              Tambahkan ke List
            </span>
            <h2
              id="add-to-list-modal-title"
              className="text-base sm:text-lg font-bold text-white truncate"
            >
              {title}
            </h2>
          </div>

          <button
            type="button"
            onClick={() => !creating && onClose?.()}
            disabled={creating}
            aria-label="Tutup modal"
            className="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-white/[0.08] transition-colors disabled:opacity-50"
          >
            <X size={18} weight="bold" />
          </button>
        </div>

        {/* Scrollable body */}
        <div className="p-5 space-y-5 overflow-y-auto">
          {/* Optional Note */}
          <div>
            <div className="flex items-center justify-between mb-1.5">
              <label
                htmlFor="list-item-note"
                className="text-xs font-semibold uppercase tracking-wider text-zinc-400"
              >
                Catatan (Opsional)
              </label>
              <span className="text-[11px] text-zinc-500 tabular-nums">
                {note.length}/500
              </span>
            </div>
            <input
              id="list-item-note"
              type="text"
              maxLength={500}
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Catatan opsional untuk judul ini..."
              className="w-full rounded-xl bg-black/50 border border-white/10 px-3.5 py-2.5 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors"
            />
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

          {/* User's Lists */}
          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-2.5">
              List Kamu
            </h3>

            {loading ? (
              <div className="space-y-2">
                {[1, 2, 3].map((i) => (
                  <div
                    key={i}
                    className="h-12 rounded-xl bg-white/[0.04] animate-pulse"
                  />
                ))}
              </div>
            ) : userLists.length === 0 ? (
              <div className="rounded-xl bg-black/35 border border-white/[0.06] px-4 py-5 text-center">
                <p className="text-sm text-zinc-400">
                  Kamu belum punya list. Buat list pertamamu di bawah!
                </p>
              </div>
            ) : (
              <div className="space-y-2 max-h-56 overflow-y-auto pr-1">
                {userLists.map((list) => {
                  const isAdding = Boolean(addingMap[list.id]);
                  const isAdded = Boolean(addedMap[list.id]);

                  return (
                    <div
                      key={list.id}
                      className="flex items-center justify-between gap-3 rounded-xl bg-black/40 border border-white/[0.07] px-3.5 py-2.5 hover:border-white/15 transition-colors"
                    >
                      <div className="min-w-0">
                        <p className="text-sm font-semibold text-white truncate">
                          {list.title}
                        </p>
                        <div className="flex items-center gap-2 text-[11px] text-zinc-500 mt-0.5">
                          <span className="inline-flex items-center gap-1">
                            {list.is_public ? (
                              <>
                                <Globe size={11} />
                                Publik
                              </>
                            ) : (
                              <>
                                <Lock size={11} />
                                Privat
                              </>
                            )}
                          </span>
                          <span>•</span>
                          <span className="tabular-nums">
                            {list.item_count || 0} judul
                          </span>
                        </div>
                      </div>

                      <button
                        type="button"
                        onClick={() => handleAddToList(list.id)}
                        disabled={isAdding || isAdded}
                        className={`shrink-0 inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all border ${
                          isAdded
                            ? 'bg-[#00e054]/15 border-[#00e054]/35 text-[#00e054]'
                            : 'bg-white/[0.06] hover:bg-[#e11d48] border-white/10 hover:border-[#e11d48] text-white'
                        } disabled:cursor-default`}
                      >
                        {isAdded ? (
                          <>
                            <Check size={13} weight="bold" />
                            Ditambahkan
                          </>
                        ) : isAdding ? (
                          'Menambah...'
                        ) : (
                          <>
                            <Plus size={13} weight="bold" />
                            Tambah
                          </>
                        )}
                      </button>
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Inline Quick-Create Form */}
          <form
            onSubmit={handleQuickCreate}
            className="pt-4 border-t border-white/[0.08] space-y-3"
          >
            <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-400">
              Buat List Baru
            </h3>

            <div className="flex flex-col sm:flex-row gap-2.5">
              <input
                type="text"
                value={newTitle}
                onChange={(e) => setNewTitle(e.target.value)}
                disabled={creating}
                placeholder="Nama list baru (mis. Favorit 2026)..."
                className="flex-1 rounded-xl bg-black/50 border border-white/10 px-3.5 py-2 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-rose-500/60 focus:ring-1 focus:ring-rose-500/40 transition-colors"
              />

              <button
                type="button"
                onClick={() => setNewIsPublic((prev) => !prev)}
                disabled={creating}
                className="inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs font-semibold text-zinc-200 transition-colors shrink-0"
              >
                {newIsPublic ? (
                  <>
                    <Globe size={14} className="text-[#00e054]" />
                    Publik
                  </>
                ) : (
                  <>
                    <Lock size={14} className="text-amber-400" />
                    Privat
                  </>
                )}
              </button>
            </div>

            <button
              type="submit"
              disabled={creating || !newTitle.trim()}
              className="w-full inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#e11d48] hover:bg-rose-500 text-white text-xs sm:text-sm font-bold shadow-lg shadow-rose-950/40 transition-colors disabled:opacity-50"
            >
              <Plus size={15} weight="bold" />
              {creating ? 'Membuat & Menambahkan...' : 'Buat List & Tambahkan'}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
