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
    <div className="min-h-screen flex flex-col bg-[#0b0c0f] text-zinc-100">
      <Navbar />

      <main className="flex-1 flex items-center justify-center px-6 pt-28 pb-16">
        <div className="max-w-lg w-full text-center space-y-6">
          {/* Icon badge */}
          <div className="w-14 h-14 mx-auto rounded-lg bg-[#14181c] border border-white/[0.08] flex items-center justify-center text-zinc-400">
            <FilmSlate weight="regular" className="w-7 h-7" aria-hidden="true" />
          </div>

          {/* 404 code & Indonesian message */}
          <div className="space-y-3">
            <p className="font-cinematic text-6xl sm:text-7xl font-black tracking-[0.14em] text-white select-none">
              404
            </p>
            <h1 className="text-xl sm:text-2xl font-bold tracking-tight text-white">
              Halaman Tidak Ditemukan
            </h1>
            <p className="text-sm text-zinc-400 leading-relaxed max-w-md mx-auto">
              Maaf, halaman atau tayangan yang Anda cari tidak tersedia, telah dipindahkan, atau tautan yang Anda buka tidak valid.
            </p>
          </div>

          {/* Action links */}
          <div className="flex flex-col sm:flex-row items-center justify-center gap-3 pt-2">
            <Link
              href="/"
              className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors"
            >
              <House weight="bold" className="w-4 h-4" aria-hidden="true" />
              Kembali ke Beranda
            </Link>
            <Link
              href="/films"
              className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-200 hover:text-white font-medium text-sm transition-colors"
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
