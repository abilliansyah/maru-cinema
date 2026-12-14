'use client';

import { CheckCircle, Info, WarningCircle, X } from '@phosphor-icons/react';

const VARIANT_STYLES = {
  success: {
    border: 'border-l-[#00e054]',
    iconColor: 'text-[#00e054]',
    Icon: CheckCircle,
  },
  error: {
    border: 'border-l-[#e11d48]',
    iconColor: 'text-[#e11d48]',
    Icon: WarningCircle,
  },
  info: {
    border: 'border-l-[#f59e0b]',
    iconColor: 'text-[#f59e0b]',
    Icon: Info,
  },
};

export default function ToastViewport({
  toasts = [],
  onDismiss,
  onPause,
  onResume,
}) {
  if (!Array.isArray(toasts) || toasts.length === 0) return null;

  return (
    <div
      aria-live="polite"
      aria-atomic="false"
      className="fixed bottom-4 right-4 z-[100] flex flex-col gap-2.5 w-[calc(100vw-2rem)] max-w-sm pointer-events-none"
    >
      {toasts.map((item) => {
        const style = VARIANT_STYLES[item.variant] || VARIANT_STYLES.info;
        const { Icon } = style;

        return (
          <div
            key={item.id}
            role={item.variant === 'error' ? 'alert' : 'status'}
            onMouseEnter={() => onPause?.(item.id)}
            onMouseLeave={() => onResume?.(item.id)}
            className={`pointer-events-auto rounded-lg bg-[#14181c] border border-white/[0.12] border-l-4 ${style.border} shadow-2xl shadow-black/70 px-3.5 py-3 flex items-start gap-2.5`}
          >
            <Icon
              weight="fill"
              className={`w-4 h-4 shrink-0 mt-0.5 ${style.iconColor}`}
              aria-hidden="true"
            />
            <p className="flex-1 text-xs sm:text-sm text-zinc-100 leading-snug">
              {item.message}
            </p>
            <button
              type="button"
              onClick={() => onDismiss?.(item.id)}
              aria-label="Tutup notifikasi"
              className="p-0.5 rounded text-zinc-400 hover:text-white transition-colors shrink-0"
            >
              <X weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>
        );
      })}
    </div>
  );
}
