'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import MaruLogo from '@/components/MaruLogo';
import { EnvelopeSimple, Lock, User, Eye, EyeSlash, ArrowLeft } from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';
import { translateAuthError } from '@/lib/authMessages';

export default function RegisterPage() {
  const router = useRouter();
  const { register } = useAuth();

  const [formData, setFormData] = useState({
    displayName: '',
    email: '',
    password: '',
    confirmPassword: '',
  });
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    // Validation
    if (formData.password !== formData.confirmPassword) {
      setError('Password tidak cocok');
      return;
    }

    if (formData.password.length < 8) {
      setError('Password minimal 8 karakter');
      return;
    }

    try {
      setLoading(true);
      setError(null);

      await register(formData.email, formData.password, formData.displayName);

      // Redirect to home after successful registration
      router.push('/');
    } catch (err) {
      setError(translateAuthError(err));
    } finally {
      setLoading(false);
    }
  };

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

          {/* Title */}
          <h1 className="text-xl font-bold text-white mb-6 text-center">Buat Akun Baru</h1>

          {/* Error */}
          {error && (
            <div className="mb-5 bg-red-950/40 border border-red-800/40 text-red-400 rounded p-3 text-sm">
              {error}
            </div>
          )}

          {/* Form */}
          <form onSubmit={handleSubmit} className="space-y-4">
            {/* Nama */}
            <div>
              <label htmlFor="displayName" className="block text-xs text-slate-400 mb-1">
                Nama Lengkap
              </label>
              <div className="relative">
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <User weight="bold" className="w-4 h-4 text-slate-500" />
                </div>
                <input
                  type="text"
                  id="displayName"
                  name="displayName"
                  value={formData.displayName}
                  onChange={handleChange}
                  required
                  className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                  placeholder="Nama kamu"
                />
              </div>
            </div>

            {/* Email */}
            <div>
              <label htmlFor="email" className="block text-xs text-slate-400 mb-1">
                Email
              </label>
              <div className="relative">
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <EnvelopeSimple weight="bold" className="w-4 h-4 text-slate-500" />
                </div>
                <input
                  type="email"
                  id="email"
                  name="email"
                  value={formData.email}
                  onChange={handleChange}
                  required
                  className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                  placeholder="nama@email.com"
                />
              </div>
            </div>

            {/* Password */}
            <div>
              <label htmlFor="password" className="block text-xs text-slate-400 mb-1">
                Password
              </label>
              <div className="relative">
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Lock weight="bold" className="w-4 h-4 text-slate-500" />
                </div>
                <input
                  type={showPassword ? 'text' : 'password'}
                  id="password"
                  name="password"
                  value={formData.password}
                  onChange={handleChange}
                  required
                  minLength={8}
                  className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 pr-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                  placeholder="Minimal 8 karakter"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute inset-y-0 right-0 pr-3 flex items-center text-slate-500 hover:text-slate-300 transition-colors duration-200"
                  aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                >
                  {showPassword ? (
                    <EyeSlash weight="bold" className="w-4 h-4" />
                  ) : (
                    <Eye weight="bold" className="w-4 h-4" />
                  )}
                </button>
              </div>
            </div>

            {/* Konfirmasi Password */}
            <div>
              <label htmlFor="confirmPassword" className="block text-xs text-slate-400 mb-1">
                Konfirmasi Password
              </label>
              <div className="relative">
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Lock weight="bold" className="w-4 h-4 text-slate-500" />
                </div>
                <input
                  type={showConfirmPassword ? 'text' : 'password'}
                  id="confirmPassword"
                  name="confirmPassword"
                  value={formData.confirmPassword}
                  onChange={handleChange}
                  required
                  className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 pr-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                  placeholder="Ulangi password"
                />
                <button
                  type="button"
                  onClick={() => setShowConfirmPassword(!showConfirmPassword)}
                  className="absolute inset-y-0 right-0 pr-3 flex items-center text-slate-500 hover:text-slate-300 transition-colors duration-200"
                  aria-label={showConfirmPassword ? 'Sembunyikan konfirmasi password' : 'Tampilkan konfirmasi password'}
                >
                  {showConfirmPassword ? (
                    <EyeSlash weight="bold" className="w-4 h-4" />
                  ) : (
                    <Eye weight="bold" className="w-4 h-4" />
                  )}
                </button>
              </div>
            </div>

            {/* Submit */}
            <button
              type="submit"
              disabled={loading}
              className="w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors disabled:opacity-50 disabled:cursor-not-allowed mt-2"
            >
              {loading ? 'Memproses...' : 'Daftar Sekarang'}
            </button>
          </form>

          {/* Login link */}
          <div className="mt-5 text-center">
            <p className="text-zinc-400 text-sm">
              Sudah punya akun?{' '}
              <Link
                href="/login"
                className="text-rose-400 hover:text-rose-300 font-medium transition-colors"
              >
                Masuk sekarang
              </Link>
            </p>
          </div>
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
