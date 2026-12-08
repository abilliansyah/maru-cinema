'use client';

import { useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import { User, ShieldCheck, Devices, Warning } from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import ProfileSection from '@/components/settings/ProfileSection';
import AccountSection from '@/components/settings/AccountSection';
import SessionsSection from '@/components/settings/SessionsSection';
import DangerZoneSection from '@/components/settings/DangerZoneSection';
import { useAuth } from '@/hooks/useAuth';

const SECTION_LINKS = [
  { href: '#profil', label: 'Profil', icon: User },
  { href: '#akun', label: 'Akun & Keamanan', icon: ShieldCheck },
  { href: '#perangkat', label: 'Perangkat Aktif', icon: Devices },
  { href: '#zona-bahaya', label: 'Zona Bahaya', icon: Warning, danger: true },
];

function SettingsSkeleton() {
  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f] pt-24 pb-16">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="h-8 w-44 bg-zinc-800 rounded animate-pulse mb-8" />
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-8">
            <div className="hidden lg:block lg:col-span-3 space-y-2">
              {[1, 2, 3, 4].map((i) => (
                <div key={i} className="h-10 bg-zinc-900 rounded-md animate-pulse" />
              ))}
            </div>
            <div className="lg:col-span-9 space-y-6">
              {[1, 2, 3].map((i) => (
                <div
                  key={i}
                  className="h-56 bg-[#14181c] border border-white/[0.08] rounded-lg animate-pulse"
                />
              ))}
            </div>
          </div>
        </div>
      </main>
    </>
  );
}

export default function PengaturanPage() {
  const router = useRouter();
  const { isAuthenticated, loading } = useAuth();
  const [sessionsRefreshTrigger, setSessionsRefreshTrigger] = useState(0);
  const skipRedirectRef = useRef(false);

  useEffect(() => {
    if (!loading && !isAuthenticated && !skipRedirectRef.current) {
      router.replace('/login?redirect=/pengaturan');
    }
  }, [loading, isAuthenticated, router]);

  if (loading || !isAuthenticated) {
    return <SettingsSkeleton />;
  }

  return (
    <div className="min-h-screen bg-[#0b0c0f] flex flex-col">
      <Navbar />

      <main className="flex-1 pt-24 pb-16">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
          <header className="mb-8">
            <h1 className="text-2xl sm:text-3xl font-bold text-white tracking-tight">
              Pengaturan
            </h1>
            <p className="text-sm text-zinc-400 mt-1">
              Kelola profil, keamanan akun, dan perangkat yang terhubung.
            </p>
          </header>

          <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
            {/* Left anchor navigation on desktop */}
            <aside className="hidden lg:block lg:col-span-3 sticky top-24">
              <nav aria-label="Navigasi pengaturan" className="space-y-1">
                {SECTION_LINKS.map(({ href, label, icon: Icon, danger }) => (
                  <a
                    key={href}
                    href={href}
                    className={`flex items-center gap-2.5 px-3.5 py-2.5 rounded-md text-sm font-medium transition-colors border border-transparent ${
                      danger
                        ? 'text-rose-400 hover:bg-[#e11d48]/10 hover:border-[#e11d48]/30'
                        : 'text-zinc-300 hover:text-white hover:bg-[#14181c] hover:border-white/[0.08]'
                    }`}
                  >
                    <Icon weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
                    <span>{label}</span>
                  </a>
                ))}
              </nav>
            </aside>

            {/* Stacked settings panels */}
            <div className="lg:col-span-9 space-y-6">
              <ProfileSection />
              <AccountSection
                onPasswordChanged={() => setSessionsRefreshTrigger((n) => n + 1)}
              />
              <SessionsSection refreshTrigger={sessionsRefreshTrigger} />
              <DangerZoneSection
                onAccountDeleted={() => {
                  skipRedirectRef.current = true;
                }}
              />
            </div>
          </div>
        </div>
      </main>

      <Footer />
    </div>
  );
}
