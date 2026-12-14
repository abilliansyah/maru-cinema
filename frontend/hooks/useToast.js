'use client';

import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import ToastViewport from '@/components/ToastViewport';

const MAX_TOASTS = 4;
const DEFAULT_DURATION_MS = 3500;
const ERROR_DURATION_MS = 4500;

const NOOP_TOAST = {
  toast: () => null,
  success: () => null,
  error: () => null,
  info: () => null,
  dismiss: () => {},
};

const ToastContext = createContext(NOOP_TOAST);

export function ToastProvider({ children }) {
  const [toasts, setToasts] = useState([]);
  const timersRef = useRef(new Map());
  const nextIdRef = useRef(1);

  const clearTimer = useCallback((id) => {
    const entry = timersRef.current.get(id);
    if (entry?.timerId) {
      clearTimeout(entry.timerId);
    }
    timersRef.current.delete(id);
  }, []);

  const dismiss = useCallback(
    (id) => {
      clearTimer(id);
      setToasts((prev) => prev.filter((item) => item.id !== id));
    },
    [clearTimer]
  );

  const startTimer = useCallback(
    (id, durationMs) => {
      if (!Number.isFinite(durationMs) || durationMs <= 0) return;
      clearTimer(id);
      const startedAt = Date.now();
      const timerId = setTimeout(() => {
        dismiss(id);
      }, durationMs);
      timersRef.current.set(id, {
        timerId,
        startedAt,
        remainingMs: durationMs,
      });
    },
    [clearTimer, dismiss]
  );

  const pause = useCallback((id) => {
    const entry = timersRef.current.get(id);
    if (!entry || !entry.timerId) return;
    clearTimeout(entry.timerId);
    const elapsed = Date.now() - entry.startedAt;
    const remainingMs = Math.max(400, entry.remainingMs - elapsed);
    timersRef.current.set(id, {
      timerId: null,
      startedAt: 0,
      remainingMs,
    });
  }, []);

  const resume = useCallback(
    (id) => {
      const entry = timersRef.current.get(id);
      if (!entry || entry.timerId) return;
      startTimer(id, entry.remainingMs);
    },
    [startTimer]
  );

  const toast = useCallback(
    ({ message, variant = 'info', duration } = {}) => {
      const text = typeof message === 'string' ? message.trim() : '';
      if (!text) return null;

      const id = nextIdRef.current++;
      const resolvedDuration =
        typeof duration === 'number' && duration > 0
          ? duration
          : variant === 'error'
          ? ERROR_DURATION_MS
          : DEFAULT_DURATION_MS;

      setToasts((prev) => {
        const next = [...prev, { id, message: text, variant }];
        if (next.length > MAX_TOASTS) {
          const evicted = next.slice(0, next.length - MAX_TOASTS);
          for (const item of evicted) {
            clearTimer(item.id);
          }
          return next.slice(next.length - MAX_TOASTS);
        }
        return next;
      });

      startTimer(id, resolvedDuration);
      return id;
    },
    [clearTimer, startTimer]
  );

  const success = useCallback(
    (message, duration) => toast({ message, variant: 'success', duration }),
    [toast]
  );

  const error = useCallback(
    (message, duration) => toast({ message, variant: 'error', duration }),
    [toast]
  );

  const info = useCallback(
    (message, duration) => toast({ message, variant: 'info', duration }),
    [toast]
  );

  useEffect(() => {
    const timers = timersRef.current;
    return () => {
      for (const entry of timers.values()) {
        if (entry?.timerId) clearTimeout(entry.timerId);
      }
      timers.clear();
    };
  }, []);

  const value = useMemo(
    () => ({ toast, success, error, info, dismiss }),
    [toast, success, error, info, dismiss]
  );

  return (
    <ToastContext.Provider value={value}>
      {children}
      <ToastViewport
        toasts={toasts}
        onDismiss={dismiss}
        onPause={pause}
        onResume={resume}
      />
    </ToastContext.Provider>
  );
}

export function useToast() {
  return useContext(ToastContext);
}
