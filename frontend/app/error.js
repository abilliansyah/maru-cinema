'use client';

import { useEffect } from 'react';
import Link from 'next/link';

export default function ErrorBoundary({ error, reset }) {
  useEffect(() => {
    console.error('[MARU Global Error Boundary]:', error);
  }, [error]);

  return (
    <div className="min-h-screen bg-[#07080b] text-slate-100 flex items-center justify-center p-6">
      <div className="max-w-md w-full text-center space-y-6">
        <div className="w-16 h-16 mx-auto rounded-full bg-rose-500/10 border border-rose-500/20 flex items-center justify-center text-rose-500">
          <svg
            className="w-8 h-8"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            strokeWidth={2}
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
            />
          </svg>
        </div>

        <div className="space-y-2">
          <h1 className="text-2xl font-bold font-cinematic tracking-wide text-white">
            Terjadi Kesalahan
          </h1>
          <p className="text-sm text-slate-400">
            Halaman mengalami kendala saat memuat konten. Silakan coba lagi atau kembali ke beranda.
          </p>
          {error?.message && (
            <p className="text-xs font-mono text-rose-400/80 bg-rose-950/20 border border-rose-900/30 rounded p-2 overflow-x-auto text-left">
              {error.message}
            </p>
          )}
        </div>

        <div className="flex flex-col sm:flex-row gap-3 justify-center">
          <button
            onClick={() => reset()}
            className="px-6 py-2.5 rounded-lg bg-gradient-to-r from-rose-600 to-red-600 hover:from-rose-500 hover:to-red-500 text-white font-medium text-sm transition-all shadow-lg shadow-rose-950/50"
          >
            Coba Lagi
          </button>
          <Link
            href="/"
            className="px-6 py-2.5 rounded-lg bg-slate-800/80 hover:bg-slate-700/80 border border-white/10 text-slate-200 font-medium text-sm transition-all"
          >
            Kembali ke Beranda
          </Link>
        </div>
      </div>
    </div>
  );
}
