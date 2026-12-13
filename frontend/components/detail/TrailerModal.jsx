'use client';

import { useEffect } from 'react';
import { X } from '@phosphor-icons/react';

const YOUTUBE_KEY_PATTERN = /^[a-zA-Z0-9_-]{6,20}$/;

function resolveEmbedSrc(youtubeKey, embedUrl) {
  if (typeof youtubeKey === 'string') {
    const trimmedKey = youtubeKey.trim();
    if (YOUTUBE_KEY_PATTERN.test(trimmedKey)) {
      return `https://www.youtube-nocookie.com/embed/${trimmedKey}?autoplay=1&rel=0`;
    }
  }

  if (typeof embedUrl === 'string') {
    const trimmedUrl = embedUrl.trim();
    if (trimmedUrl) {
      try {
        const parsed = new URL(trimmedUrl);
        if (parsed.protocol === 'https:') {
          return parsed.toString();
        }
      } catch {
        return null;
      }
    }
  }

  return null;
}

export default function TrailerModal({
  isOpen,
  onClose,
  title = '',
  youtubeKey = null,
  embedUrl = null,
}) {
  const embedSrc = resolveEmbedSrc(youtubeKey, embedUrl);
  const shouldShow = Boolean(isOpen && embedSrc);

  useEffect(() => {
    if (!shouldShow) return;

    const handleKeyDown = (event) => {
      if (event.key === 'Escape') {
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
  }, [shouldShow, onClose]);

  if (!shouldShow) return null;

  const dialogLabel = title ? `Trailer ${title}` : 'Trailer Resmi';

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4"
      onClick={() => onClose?.()}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={dialogLabel}
        onClick={(event) => event.stopPropagation()}
        className="bg-[#14181c] border border-white/[0.08] rounded-lg max-w-4xl w-full overflow-hidden"
      >
        <div className="flex items-center justify-between gap-4 px-4 py-3 border-b border-white/[0.08]">
          <div className="min-w-0 flex items-center gap-2">
            <span className="text-xs font-semibold uppercase tracking-wider text-[#e11d48] shrink-0">
              Trailer Resmi
            </span>
            {title && (
              <>
                <span className="text-zinc-600 shrink-0" aria-hidden="true">
                  ·
                </span>
                <h2 className="text-sm font-semibold text-white truncate">
                  {title}
                </h2>
              </>
            )}
          </div>

          <button
            type="button"
            onClick={() => onClose?.()}
            aria-label="Tutup trailer"
            className="p-1.5 rounded-md text-zinc-400 hover:text-white hover:bg-white/[0.08] transition-colors shrink-0
                       focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e11d48]"
          >
            <X weight="bold" className="w-5 h-5" aria-hidden="true" />
          </button>
        </div>

        <div className="relative aspect-video w-full bg-black">
          <iframe
            src={embedSrc}
            title={dialogLabel}
            className="w-full h-full border-0"
            allow="autoplay; encrypted-media; picture-in-picture"
            allowFullScreen
          />
        </div>
      </div>
    </div>
  );
}
