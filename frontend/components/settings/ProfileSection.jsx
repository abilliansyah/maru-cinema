'use client';

import { useEffect, useState } from 'react';
import { User, CheckCircle, WarningCircle } from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';
import { profile } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';

const BIO_MAX_LENGTH = 300;

export default function ProfileSection() {
  const { user, refreshUser } = useAuth();

  const [displayName, setDisplayName] = useState('');
  const [username, setUsername] = useState('');
  const [bio, setBio] = useState('');
  const [saving, setSaving] = useState(false);
  const [feedback, setFeedback] = useState(null);

  useEffect(() => {
    if (!user) return;
    setDisplayName(user.display_name || '');
    setUsername(user.username || '');
    setBio(user.bio || '');
  }, [user]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (saving) return;

    try {
      setSaving(true);
      setFeedback(null);

      await profile.updateMe({
        display_name: displayName.trim(),
        username: username.trim(),
        bio,
      });
      await refreshUser();

      setFeedback({ type: 'success', message: 'Profil berhasil diperbarui.' });
    } catch (err) {
      let message;
      if (err?.status === 409) {
        message = 'Username sudah dipakai.';
      } else if (err?.status === 400) {
        const raw = String(err?.message || '').toLowerCase();
        if (raw.includes('username')) {
          message = 'Username tidak valid. Gunakan 3–30 karakter huruf kecil, angka, atau garis bawah.';
        } else if (raw.includes('bio')) {
          message = 'Bio maksimal 300 karakter.';
        } else if (raw.includes('display')) {
          message = 'Nama tampilan tidak valid.';
        } else {
          message = translateAuthError(err);
        }
      } else {
        message = translateAuthError(err);
      }
      setFeedback({ type: 'error', message });
    } finally {
      setSaving(false);
    }
  };

  return (
    <section
      id="profil"
      className="scroll-mt-24 bg-[#14181c] border border-white/[0.08] rounded-lg p-6"
    >
      <div className="flex items-center gap-2.5 mb-1">
        <User weight="bold" className="w-5 h-5 text-zinc-300" aria-hidden="true" />
        <h2 className="text-lg font-bold text-white">Profil</h2>
      </div>
      <p className="text-sm text-zinc-400 mb-6">
        Informasi ini ditampilkan di halaman profil publik, ulasan, dan list Anda.
      </p>

      {feedback && (
        <div
          role={feedback.type === 'error' ? 'alert' : 'status'}
          className={`mb-5 rounded-md p-3 text-sm flex items-center gap-2 border ${
            feedback.type === 'success'
              ? 'bg-[#00e054]/10 border-[#00e054]/30 text-[#00e054]'
              : 'bg-red-950/40 border-red-800/40 text-red-400'
          }`}
        >
          {feedback.type === 'success' ? (
            <CheckCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
          ) : (
            <WarningCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
          )}
          <span>{feedback.message}</span>
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="settings-display-name" className="block text-xs font-medium text-zinc-400 mb-1.5">
            Nama tampilan
          </label>
          <input
            id="settings-display-name"
            type="text"
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
            maxLength={80}
            className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
            placeholder="Nama tampilan Anda"
          />
        </div>

        <div>
          <label htmlFor="settings-username" className="block text-xs font-medium text-zinc-400 mb-1.5">
            Username
          </label>
          <input
            id="settings-username"
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            maxLength={30}
            className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
            placeholder="username"
          />
        </div>

        <div>
          <div className="flex items-center justify-between mb-1.5">
            <label htmlFor="settings-bio" className="block text-xs font-medium text-zinc-400">
              Bio
            </label>
            <span
              className={`text-xs tabular-nums ${
                bio.length >= BIO_MAX_LENGTH ? 'text-[#f59e0b]' : 'text-zinc-500'
              }`}
            >
              {bio.length}/{BIO_MAX_LENGTH}
            </span>
          </div>
          <textarea
            id="settings-bio"
            rows={4}
            value={bio}
            onChange={(e) => setBio(e.target.value.slice(0, BIO_MAX_LENGTH))}
            maxLength={BIO_MAX_LENGTH}
            className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors resize-none"
            placeholder="Ceritakan sedikit tentang selera film Anda..."
          />
        </div>

        <div className="pt-2">
          <button
            type="submit"
            disabled={saving}
            className="px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {saving ? 'Menyimpan...' : 'Simpan profil'}
          </button>
        </div>
      </form>
    </section>
  );
}
