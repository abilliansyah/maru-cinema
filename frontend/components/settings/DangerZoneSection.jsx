'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { Warning, WarningCircle } from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';
import { account } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';

export default function DangerZoneSection({ onAccountDeleted }) {
  const router = useRouter();
  const { user, logout } = useAuth();

  const [password, setPassword] = useState('');
  const [confirmUsername, setConfirmUsername] = useState('');
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState(null);

  const username = user?.username || '';
  const canSubmit = Boolean(password && confirmUsername.trim()) && !deleting;

  const handleDelete = async (e) => {
    e.preventDefault();
    if (!canSubmit) return;

    try {
      setDeleting(true);
      setError(null);
      await account.deleteAccount(password, confirmUsername.trim());
      if (typeof onAccountDeleted === 'function') {
        onAccountDeleted();
      }
      await logout();
      router.push('/');
    } catch (err) {
      setError(translateAuthError(err));
      setDeleting(false);
    }
  };

  return (
    <section
      id="zona-bahaya"
      className="scroll-mt-24 bg-[#14181c] border border-[#e11d48]/40 rounded-lg p-6"
    >
      <div className="flex items-center gap-2.5 mb-2">
        <Warning weight="bold" className="w-5 h-5 text-[#e11d48]" aria-hidden="true" />
        <h2 className="text-lg font-bold text-white">Hapus akun</h2>
      </div>

      <p className="text-sm text-zinc-300 leading-relaxed mb-6">
        Semua review, list, dan riwayat Anda akan dihapus permanen. Tindakan ini tidak bisa dibatalkan.
      </p>

      {error && (
        <div
          role="alert"
          className="mb-4 bg-red-950/40 border border-red-800/40 text-red-400 rounded-md p-3 text-sm flex items-center gap-2"
        >
          <WarningCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
          <span>{error}</span>
        </div>
      )}

      <form onSubmit={handleDelete} className="space-y-4">
        <div>
          <label htmlFor="settings-delete-password" className="block text-xs font-medium text-zinc-400 mb-1.5">
            Password
          </label>
          <input
            id="settings-delete-password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            autoComplete="current-password"
            className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
            placeholder="Masukkan password Anda"
          />
        </div>

        <div>
          <label htmlFor="settings-delete-username" className="block text-xs font-medium text-zinc-400 mb-1.5">
            Ketik username Anda ({username}) untuk konfirmasi
          </label>
          <input
            id="settings-delete-username"
            type="text"
            value={confirmUsername}
            onChange={(e) => setConfirmUsername(e.target.value)}
            required
            autoComplete="off"
            className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
            placeholder={username || 'username'}
          />
        </div>

        <div className="pt-2">
          <button
            type="submit"
            disabled={!canSubmit}
            className="px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {deleting ? 'Menghapus...' : 'Hapus akun permanen'}
          </button>
        </div>
      </form>
    </section>
  );
}
