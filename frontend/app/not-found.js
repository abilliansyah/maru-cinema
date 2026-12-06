import Link from 'next/link';
import {
  Compass,
  FilmSlate,
  House,
} from '@phosphor-icons/react/dist/ssr';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';

export const metadata = {
  title: '404 - Halaman Tidak Ditemukan | MARU',
  description: 'Halaman yang Anda cari tidak ditemukan di MARU Cinema.',
};

export default function NotFound() {
  return (
    <div className="min-h-screen flex flex-col bg-[#07080b] text-slate-100">
      <Navbar />

      <main className="relative flex-1 flex items-center justify-center px-6 pt-28 pb-16 overflow-hidden">
        {/* Subtle cinematic ambient glow */}
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 overflow-hidden"
        >
          <div className="absolute -top-24 left-1/2 -translate-x-1/2 w-[520px] h-[260px] rounded-full bg-rose-500/10 blur-3xl" />
          <div className="absolute bottom-0 left-1/2 -translate-x-1/2 w-[420px] h-[200px] rounded-full bg-amber-400/5 blur-3xl" />
        </div>

        <div className="relative max-w-lg w-full text-center space-y-6">
          {/* Icon badge */}
          <div className="w-16 h-16 mx-auto rounded-2xl bg-rose-500/10 border border-rose-500/20 flex items-center justify-center text-rose-400 shadow-lg shadow-rose-950/30">
            <FilmSlate weight="duotone" className="w-8 h-8" aria-hidden="true" />
          </div>

          {/* 404 code & Indonesian message */}
          <div className="space-y-3">
            <p className="font-cinematic text-6xl sm:text-7xl font-black tracking-[0.14em] text-transparent bg-clip-text bg-gradient-to-r from-rose-500 via-rose-400 to-amber-400 select-none">
              404
            </p>
            <h1 className="font-cinematic text-2xl sm:text-3xl font-bold tracking-wide text-white">
              Halaman Tidak Ditemukan
            </h1>
            <p className="text-sm sm:text-base text-slate-400 leading-relaxed max-w-md mx-auto">
              Maaf, halaman atau tayangan yang Anda cari tidak tersedia, telah dipindahkan, atau tautan yang Anda buka tidak valid.
            </p>
          </div>

          {/* Action links */}
          <div className="flex flex-col sm:flex-row items-center justify-center gap-3 pt-2">
            <Link
              href="/"
              className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-lg bg-gradient-to-r from-rose-600 to-rose-500 hover:from-rose-500 hover:to-amber-500 text-white font-semibold text-sm transition-all duration-200 shadow-lg shadow-rose-950/50"
            >
              <House weight="bold" className="w-4 h-4" aria-hidden="true" />
              Kembali ke Beranda
            </Link>
            <Link
              href="/films"
              className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 hover:border-amber-400/40 text-slate-200 hover:text-amber-300 font-semibold text-sm transition-all duration-200"
            >
              <Compass weight="bold" className="w-4 h-4" aria-hidden="true" />
              Jelajahi Film
            </Link>
          </div>
        </div>
      </main>

      <Footer />
    </div>
  );
}
