'use client';

import { useEffect, useState } from 'react';
import {
  ShieldCheck,
  EnvelopeSimple,
  Lock,
  CheckCircle,
  WarningCircle,
} from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';
import { account, auth } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';

export default function AccountSection({ onPasswordChanged }) {
  const { user, emailVerified } = useAuth();

  // Resend verification state
  const [resending, setResending] = useState(false);
  const [resendCooldown, setResendCooldown] = useState(0);
  const [resendFeedback, setResendFeedback] = useState(null);

  // Change email state
  const [newEmail, setNewEmail] = useState('');
  const [emailPassword, setEmailPassword] = useState('');
  const [changingEmail, setChangingEmail] = useState(false);
  const [emailFeedback, setEmailFeedback] = useState(null);

  // Change password state
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmNewPassword, setConfirmNewPassword] = useState('');
  const [changingPassword, setChangingPassword] = useState(false);
  const [passwordFeedback, setPasswordFeedback] = useState(null);

  const isCoolingDown = resendCooldown > 0;

  useEffect(() => {
    if (!isCoolingDown) return undefined;
    const id = setInterval(() => {
      setResendCooldown((prev) => (prev <= 1 ? 0 : prev - 1));
    }, 1000);
    return () => clearInterval(id);
  }, [isCoolingDown]);

  const handleResendVerification = async () => {
    if (resending || resendCooldown > 0) return;

    try {
      setResending(true);
      setResendFeedback(null);
      await auth.resendVerification();
      setResendFeedback({ type: 'success', message: 'Email verifikasi terkirim.' });
      setResendCooldown(60);
    } catch (err) {
      setResendFeedback({ type: 'error', message: translateAuthError(err) });
    } finally {
      setResending(false);
    }
  };

  const handleChangeEmail = async (e) => {
    e.preventDefault();
    if (changingEmail) return;

    try {
      setChangingEmail(true);
      setEmailFeedback(null);
      await account.requestEmailChange(emailPassword, newEmail.trim());
      setEmailFeedback({
        type: 'success',
        message: 'Link konfirmasi dikirim ke email baru Anda.',
      });
      setNewEmail('');
      setEmailPassword('');
    } catch (err) {
      const raw = String(err?.message || '').toLowerCase();
      const message =
        err?.status === 400 && raw.includes('email')
          ? 'Format email tidak valid.'
          : translateAuthError(err);
      setEmailFeedback({ type: 'error', message });
    } finally {
      setChangingEmail(false);
    }
  };

  const handleChangePassword = async (e) => {
    e.preventDefault();
    if (changingPassword) return;

    if (newPassword.length < 8) {
      setPasswordFeedback({ type: 'error', message: 'Password minimal 8 karakter.' });
      return;
    }

    if (newPassword !== confirmNewPassword) {
      setPasswordFeedback({
        type: 'error',
        message: 'Konfirmasi password baru tidak cocok.',
      });
      return;
    }

    try {
      setChangingPassword(true);
      setPasswordFeedback(null);
      await account.changePassword(currentPassword, newPassword);
      setPasswordFeedback({
        type: 'success',
        message: 'Password berhasil diubah. Perangkat lain telah dikeluarkan.',
      });
      setCurrentPassword('');
      setNewPassword('');
      setConfirmNewPassword('');
      if (typeof onPasswordChanged === 'function') {
        onPasswordChanged();
      }
    } catch (err) {
      setPasswordFeedback({ type: 'error', message: translateAuthError(err) });
    } finally {
      setChangingPassword(false);
    }
  };

  return (
    <section
      id="akun"
      className="scroll-mt-24 bg-[#14181c] border border-white/[0.08] rounded-lg p-6 space-y-8"
    >
      <div>
        <div className="flex items-center gap-2.5 mb-1">
          <ShieldCheck weight="bold" className="w-5 h-5 text-zinc-300" aria-hidden="true" />
          <h2 className="text-lg font-bold text-white">Akun & Keamanan</h2>
        </div>
        <p className="text-sm text-zinc-400">
          Kelola alamat email, status verifikasi, dan kata sandi akun Anda.
        </p>
      </div>

      {/* Email status */}
      <div className="bg-[#0b0c0f] border border-white/[0.08] rounded-md p-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="min-w-0">
            <p className="text-xs text-zinc-400 mb-1">Alamat email saat ini</p>
            <div className="flex flex-wrap items-center gap-2.5">
              <span className="text-sm font-medium text-white break-all">
                {user?.email || '-'}
              </span>
              {emailVerified ? (
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-xs font-semibold bg-[#00e054]/10 text-[#00e054] border border-[#00e054]/30">
                  <CheckCircle weight="fill" className="w-3.5 h-3.5" aria-hidden="true" />
                  Terverifikasi
                </span>
              ) : (
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-xs font-semibold bg-[#f59e0b]/10 text-[#f59e0b] border border-[#f59e0b]/30">
                  <WarningCircle weight="fill" className="w-3.5 h-3.5" aria-hidden="true" />
                  Belum diverifikasi
                </span>
              )}
            </div>
          </div>

          {!emailVerified && (
            <button
              type="button"
              onClick={handleResendVerification}
              disabled={resending || resendCooldown > 0}
              className="text-xs font-semibold text-[#e11d48] hover:text-rose-400 underline underline-offset-4 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {resendCooldown > 0 ? `Kirim ulang (${resendCooldown})` : 'Kirim ulang'}
            </button>
          )}
        </div>

        {resendFeedback && (
          <p
            role={resendFeedback.type === 'error' ? 'alert' : 'status'}
            className={`mt-2.5 text-xs font-medium ${
              resendFeedback.type === 'success' ? 'text-[#00e054]' : 'text-red-400'
            }`}
          >
            {resendFeedback.message}
          </p>
        )}
      </div>

      {/* Change Email Form */}
      <div className="border-t border-white/[0.08] pt-6">
        <div className="flex items-center gap-2 mb-4">
          <EnvelopeSimple weight="bold" className="w-4 h-4 text-zinc-400" aria-hidden="true" />
          <h3 className="text-base font-semibold text-white">Ganti email</h3>
        </div>

        {emailFeedback && (
          <div
            role={emailFeedback.type === 'error' ? 'alert' : 'status'}
            className={`mb-4 rounded-md p-3 text-sm flex items-center gap-2 border ${
              emailFeedback.type === 'success'
                ? 'bg-[#00e054]/10 border-[#00e054]/30 text-[#00e054]'
                : 'bg-red-950/40 border-red-800/40 text-red-400'
            }`}
          >
            {emailFeedback.type === 'success' ? (
              <CheckCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
            ) : (
              <WarningCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
            )}
            <span>{emailFeedback.message}</span>
          </div>
        )}

        <form onSubmit={handleChangeEmail} className="space-y-4">
          <div>
            <label htmlFor="settings-new-email" className="block text-xs font-medium text-zinc-400 mb-1.5">
              Email baru
            </label>
            <input
              id="settings-new-email"
              type="email"
              value={newEmail}
              onChange={(e) => setNewEmail(e.target.value)}
              required
              autoComplete="email"
              className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
              placeholder="nama-baru@email.com"
            />
          </div>

          <div>
            <label htmlFor="settings-email-password" className="block text-xs font-medium text-zinc-400 mb-1.5">
              Password
            </label>
            <input
              id="settings-email-password"
              type="password"
              value={emailPassword}
              onChange={(e) => setEmailPassword(e.target.value)}
              required
              autoComplete="current-password"
              className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
              placeholder="Masukkan password Anda"
            />
          </div>

          <div className="pt-1">
            <button
              type="submit"
              disabled={changingEmail}
              className="px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {changingEmail ? 'Mengirim...' : 'Ganti email'}
            </button>
          </div>
        </form>
      </div>

      {/* Change Password Form */}
      <div className="border-t border-white/[0.08] pt-6">
        <div className="flex items-center gap-2 mb-4">
          <Lock weight="bold" className="w-4 h-4 text-zinc-400" aria-hidden="true" />
          <h3 className="text-base font-semibold text-white">Ganti password</h3>
        </div>

        {passwordFeedback && (
          <div
            role={passwordFeedback.type === 'error' ? 'alert' : 'status'}
            className={`mb-4 rounded-md p-3 text-sm flex items-center gap-2 border ${
              passwordFeedback.type === 'success'
                ? 'bg-[#00e054]/10 border-[#00e054]/30 text-[#00e054]'
                : 'bg-red-950/40 border-red-800/40 text-red-400'
            }`}
          >
            {passwordFeedback.type === 'success' ? (
              <CheckCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
            ) : (
              <WarningCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
            )}
            <span>{passwordFeedback.message}</span>
          </div>
        )}

        <form onSubmit={handleChangePassword} className="space-y-4">
          <div>
            <label htmlFor="settings-current-password" className="block text-xs font-medium text-zinc-400 mb-1.5">
              Password saat ini
            </label>
            <input
              id="settings-current-password"
              type="password"
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
              required
              autoComplete="current-password"
              className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
              placeholder="Masukkan password saat ini"
            />
          </div>

          <div>
            <label htmlFor="settings-new-password" className="block text-xs font-medium text-zinc-400 mb-1.5">
              Password baru
            </label>
            <input
              id="settings-new-password"
              type="password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              required
              minLength={8}
              autoComplete="new-password"
              className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
              placeholder="Minimal 8 karakter"
            />
          </div>

          <div>
            <label htmlFor="settings-confirm-password" className="block text-xs font-medium text-zinc-400 mb-1.5">
              Ulangi password baru
            </label>
            <input
              id="settings-confirm-password"
              type="password"
              value={confirmNewPassword}
              onChange={(e) => setConfirmNewPassword(e.target.value)}
              required
              minLength={8}
              autoComplete="new-password"
              className="w-full bg-[#0b0c0f] border border-white/[0.1] rounded-md px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 focus:border-[#e11d48] focus:outline-none transition-colors"
              placeholder="Ketik ulang password baru"
            />
          </div>

          <div className="pt-1">
            <button
              type="submit"
              disabled={changingPassword}
              className="px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {changingPassword ? 'Menyimpan...' : 'Ganti password'}
            </button>
          </div>
        </form>
      </div>
    </section>
  );
}
