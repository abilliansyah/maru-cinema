'use client';

import { Suspense, useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import MaruLogo from '@/components/MaruLogo';
import { ArrowLeft, CheckCircle, CircleNotch, WarningCircle } from '@phosphor-icons/react';
import { account } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';
import { useAuth } from '@/hooks/useAuth';

function KonfirmasiEmailContent() {
  const searchParams = useSearchParams();
  const token = searchParams.get('token')?.trim() || '';
  const { refreshUser } = useAuth();

  const sent = useRef(false);
  const [status, setStatus] = useState('loading');
  const [error, setError] = useState(null);

  useEffect(() => {
    if (sent.current) return;
    sent.current = true;

    if (!token) {
      setStatus('error');
      setError('Link tidak valid atau sudah kedaluwarsa.');
      return;
    }

    (async () => {
      try {
        await account.confirmEmailChange(token);
      } catch (err) {
        setStatus('error');
        setError(translateAuthError(err));
        return;
      }

      setStatus('success');
      try {
        await refreshUser();
      } catch {
        // Non-fatal: email change confirmation already succeeded on the server.
      }
    })();
  }, [token, refreshUser]);

  return (
    <div className="min-h-screen bg-[#0b0c0f] flex items-center justify-center p-4">
      <div className="w-full max-w-sm">
        {/* Card */}
        <div className="bg-[#14181c] border border-white/[0.08] rounded-lg p-8">
          {/* MARU Logo */}
          <div className="flex justify-center mb-6">
            <Link href="/" className="select-none inline-flex items-center transition-opacity hover:opacity-90" aria-label="MARU - Beranda">
              <MaruLogo variant="lockup" size="lg" />
            </Link>
          </div>

          <h1 className="text-xl font-bold text-white mb-6 text-center">Konfirmasi Email Baru</h1>

          {status === 'loading' && (
            <div className="flex flex-col items-center gap-3 py-4 text-center">
              <CircleNotch weight="bold" className="w-7 h-7 text-rose-400 animate-spin" />
              <p className="text-sm text-zinc-300">Mengonfirmasi email baru…</p>
            </div>
          )}

          {status === 'success' && (
            <div className="space-y-5">
              <div className="bg-emerald-950/30 border border-emerald-800/40 text-emerald-300 rounded-md p-4 text-sm flex items-start gap-2.5">
                <CheckCircle weight="bold" className="w-5 h-5 shrink-0 mt-0.5 text-[#00e054]" />
                <p>Email baru berhasil dikonfirmasi.</p>
              </div>
              <Link
                href="/"
                className="inline-flex items-center justify-center w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors"
              >
                Ke Beranda
              </Link>
            </div>
          )}

          {status === 'error' && (
            <div className="space-y-5">
              <div className="bg-red-950/40 border border-red-800/40 text-red-400 rounded-md p-4 text-sm flex items-start gap-2.5">
                <WarningCircle weight="bold" className="w-5 h-5 shrink-0 mt-0.5" />
                <p>{error}</p>
              </div>
              <Link
                href="/"
                className="inline-flex items-center justify-center w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors"
              >
                Ke Beranda
              </Link>
            </div>
          )}
        </div>

        {/* Back to home */}
        <div className="mt-5 text-center">
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 text-slate-500 hover:text-white text-sm transition-colors duration-200"
          >
            <ArrowLeft weight="bold" className="w-4 h-4" />
            Kembali ke Beranda
          </Link>
        </div>
      </div>
    </div>
  );
}

export default function KonfirmasiEmailPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-[#0b0c0f] flex items-center justify-center p-4">
          <div className="w-full max-w-sm h-64 bg-[#14181c] border border-white/[0.08] rounded-lg animate-pulse" />
        </div>
      }
    >
      <KonfirmasiEmailContent />
    </Suspense>
  );
}
