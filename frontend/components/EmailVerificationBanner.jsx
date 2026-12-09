'use client';

import { useEffect, useState } from 'react';
import { EnvelopeSimple, X } from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';
import { auth } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';

const DISMISSED_KEY = 'maru_verify_banner_dismissed';

export default function EmailVerificationBanner({ scrolled = false }) {
  const { user, isAuthenticated, emailVerified } = useAuth();
  const [sending, setSending] = useState(false);
  const [cooldown, setCooldown] = useState(0);
  const [feedback, setFeedback] = useState(null);
  const [dismissed, setDismissed] = useState(false);

  const userId = user?.id ?? null;

  useEffect(() => {
    if (!isAuthenticated || emailVerified) {
      setDismissed(false);
      return;
    }
    try {
      setDismissed(sessionStorage.getItem(DISMISSED_KEY) === '1');
    } catch {
      setDismissed(false);
    }
  }, [isAuthenticated, emailVerified, userId]);

  const isCoolingDown = cooldown > 0;

  useEffect(() => {
    if (!isCoolingDown) return undefined;
    const id = setInterval(() => {
      setCooldown((prev) => (prev <= 1 ? 0 : prev - 1));
    }, 1000);
    return () => clearInterval(id);
  }, [isCoolingDown]);

  if (!isAuthenticated || emailVerified || dismissed) {
    return null;
  }

  const handleDismiss = () => {
    setDismissed(true);
    try {
      sessionStorage.setItem(DISMISSED_KEY, '1');
    } catch {
      // ignore storage errors
    }
  };

  const handleResend = async () => {
    if (sending || cooldown > 0) return;

    try {
      setSending(true);
      setFeedback(null);
      await auth.resendVerification();
      setFeedback({ type: 'success', message: 'Email verifikasi terkirim.' });
      setCooldown(60);
    } catch (err) {
      setFeedback({ type: 'error', message: translateAuthError(err) });
    } finally {
      setSending(false);
    }
  };

  return (
    <div
      role="status"
      className={`bg-[#14181c] border-white/[0.08] transition-all duration-300 ${
        scrolled
          ? 'max-w-[1440px] mx-auto mt-2 rounded-lg border'
          : 'w-full border-y'
      }`}
    >
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8 py-2 flex flex-wrap items-center justify-between gap-2 text-xs">
        <div className="flex items-center gap-2 text-zinc-200 min-w-0">
          <EnvelopeSimple weight="bold" className="w-4 h-4 text-amber-400 shrink-0" aria-hidden="true" />
          <span>Email Anda belum diverifikasi. Periksa inbox untuk link verifikasi.</span>
        </div>

        <div className="flex items-center gap-3 shrink-0">
          {feedback && (
            <span
              className={
                feedback.type === 'success'
                  ? 'text-[#00e054] font-medium'
                  : 'text-red-400 font-medium'
              }
            >
              {feedback.message}
            </span>
          )}
          <button
            type="button"
            onClick={handleResend}
            disabled={sending || cooldown > 0}
            className="px-3 py-1 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-xs font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {cooldown > 0 ? `Kirim ulang (${cooldown})` : 'Kirim ulang'}
          </button>
          <button
            type="button"
            onClick={handleDismiss}
            aria-label="Tutup pemberitahuan verifikasi email"
            className="p-1.5 rounded-md text-zinc-400 hover:text-white hover:bg-white/[0.06] transition-colors"
          >
            <X weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>
  );
}
