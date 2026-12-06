'use client';

import { useEffect, useState, useCallback } from 'react';
import Link from 'next/link';
import {
  Key,
  Eye,
  EyeSlash,
  SignOut,
  Globe,
  ArrowsClockwise,
  Plus,
  Trash,
  CheckCircle,
  Warning,
  XCircle,
  ArrowLeft,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import { admin, APIError } from '@/lib/api';

const ADMIN_KEY_STORAGE = 'maru_admin_key';

const STATUS_STYLES = {
  online: {
    badge: 'bg-emerald-950/60 border-emerald-700/50 text-emerald-400',
    dot: 'bg-emerald-400',
    label: 'online',
  },
  degraded: {
    badge: 'bg-amber-950/60 border-amber-700/50 text-amber-400',
    dot: 'bg-amber-400',
    label: 'degraded',
  },
  offline: {
    badge: 'bg-red-950/60 border-red-700/50 text-red-400',
    dot: 'bg-red-400',
    label: 'offline',
  },
  untested: {
    badge: 'bg-zinc-800 border-white/[0.08] text-slate-400',
    dot: 'bg-slate-400',
    label: 'untested',
  },
};

function StatusBadge({ status }) {
  const style = STATUS_STYLES[status] || STATUS_STYLES.untested;
  return (
    <span
      className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full border text-xs font-semibold ${style.badge}`}
    >
      <span className={`w-1.5 h-1.5 rounded-full ${style.dot}`} />
      {style.label}
    </span>
  );
}

function AdminKeyGate({ onAuthenticated, initialError = null }) {
  const [keyInput, setKeyInput] = useState('');
  const [showKey, setShowKey] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(initialError);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const trimmed = keyInput.trim();
    if (!trimmed) {
      setError('Admin Key tidak boleh kosong.');
      return;
    }

    try {
      setLoading(true);
      setError(null);
      const data = await admin.getMirrors(trimmed);
      sessionStorage.setItem(ADMIN_KEY_STORAGE, trimmed);
      onAuthenticated(trimmed, data);
    } catch (err) {
      if (err instanceof APIError && (err.status === 401 || err.status === 403)) {
        setError('Admin Key tidak valid atau ditolak server.');
      } else {
        setError(err.message || 'Gagal memverifikasi Admin Key.');
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#07080b] flex items-center justify-center p-4">
      <div className="w-full max-w-sm">
        <div className="bg-[#0c0d12] border border-white/[0.08] rounded-2xl p-8 shadow-2xl">
          <div className="flex justify-center mb-6">
            <Link href="/" className="flex items-center gap-2.5 group select-none">
              <div className="w-9 h-9 rounded-full bg-gradient-to-tr from-rose-600 via-rose-500 to-amber-400 p-[2px] shadow-lg shadow-rose-600/30">
                <div className="w-full h-full bg-[#0a0a0f] rounded-full flex items-center justify-center">
                  <span className="w-3 h-3 rounded-full bg-rose-500" />
                </div>
              </div>
              <span className="text-2xl font-black text-white tracking-wider">MARU</span>
            </Link>
          </div>

          <h1 className="text-xl font-bold text-white mb-1 text-center">Admin Panel</h1>
          <p className="text-xs text-slate-400 mb-6 text-center">
            Masukkan Admin Key untuk mengelola mirror IDLIX.
          </p>

          {error && (
            <div className="mb-5 bg-red-950/40 border border-red-800/40 text-red-400 rounded p-3 text-sm flex items-start gap-2">
              <XCircle weight="bold" className="w-4 h-4 mt-0.5 shrink-0" />
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label htmlFor="admin-key" className="block text-xs text-slate-400 mb-1">
                Admin Key
              </label>
              <div className="relative">
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Key weight="bold" className="w-4 h-4 text-slate-500" />
                </div>
                <input
                  type={showKey ? 'text' : 'password'}
                  id="admin-key"
                  value={keyInput}
                  onChange={(e) => setKeyInput(e.target.value)}
                  required
                  autoComplete="off"
                  className="bg-zinc-800 border border-white/[0.1] rounded px-4 py-3 pl-10 pr-10 text-white text-sm w-full focus:border-[#E50914] focus:outline-none placeholder-slate-600 transition-colors duration-200"
                  placeholder="Masukkan X-Admin-Key"
                />
                <button
                  type="button"
                  onClick={() => setShowKey(!showKey)}
                  className="absolute inset-y-0 right-0 pr-3 flex items-center text-slate-500 hover:text-slate-300 transition-colors duration-200"
                  aria-label={showKey ? 'Sembunyikan Admin Key' : 'Tampilkan Admin Key'}
                >
                  {showKey ? <EyeSlash weight="bold" className="w-4 h-4" /> : <Eye weight="bold" className="w-4 h-4" />}
                </button>
              </div>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full py-3 rounded-full bg-gradient-to-r from-rose-600 via-rose-500 to-amber-500 hover:from-rose-500 hover:to-amber-400 font-bold text-white text-sm transition-all duration-200 hover:scale-[1.02] active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed mt-2 shadow-lg shadow-rose-900/30"
            >
              {loading ? 'Memverifikasi...' : 'Masuk Admin'}
            </button>
          </form>
        </div>

        <div className="mt-5 text-center">
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 text-slate-500 hover:text-slate-300 text-xs transition-colors duration-200"
          >
            <ArrowLeft weight="bold" className="w-3.5 h-3.5" />
            Kembali ke Beranda
          </Link>
        </div>
      </div>
    </div>
  );
}

export default function AdminPage() {
  const [adminKey, setAdminKey] = useState(null);
  const [checkingStorage, setCheckingStorage] = useState(true);
  const [gateError, setGateError] = useState(null);

  const [activeMirror, setActiveMirror] = useState('');
  const [mirrors, setMirrors] = useState([]);

  const [newMirrorUrl, setNewMirrorUrl] = useState('');
  const [activateOnAdd, setActivateOnAdd] = useState(true);

  const [discovering, setDiscovering] = useState(false);
  const [adding, setAdding] = useState(false);
  const [busyUrl, setBusyUrl] = useState(null);

  const [cookiesConfigured, setCookiesConfigured] = useState(false);
  const [cookiesLength, setCookiesLength] = useState(0);
  const [cookieInput, setCookieInput] = useState('');
  const [savingCookies, setSavingCookies] = useState(false);

  const [feedback, setFeedback] = useState(null);

  const applyMirrorData = useCallback((data) => {
    if (!data) return;
    setActiveMirror(data.active_mirror || '');
    setMirrors(Array.isArray(data.mirrors) ? data.mirrors : []);
  }, []);

  useEffect(() => {
    const saved = sessionStorage.getItem(ADMIN_KEY_STORAGE);
    if (!saved) {
      setCheckingStorage(false);
      return;
    }

    let cancelled = false;
    admin
      .getMirrors(saved)
      .then((data) => {
        if (cancelled) return;
        setAdminKey(saved);
        applyMirrorData(data);
        return admin.getCookiesStatus(saved).catch(() => null);
      })
      .then((cookieStatus) => {
        if (cancelled || !cookieStatus) return;
        setCookiesConfigured(Boolean(cookieStatus.configured));
        setCookiesLength(cookieStatus.length || 0);
      })
      .catch((err) => {
        if (cancelled) return;
        sessionStorage.removeItem(ADMIN_KEY_STORAGE);
        if (err instanceof APIError && (err.status === 401 || err.status === 403)) {
          setGateError('Sesi Admin Key berakhir atau tidak valid. Silakan masukkan kembali.');
        } else {
          setGateError(err.message || 'Gagal memuat status mirror.');
        }
      })
      .finally(() => {
        if (!cancelled) setCheckingStorage(false);
      });

    return () => {
      cancelled = true;
    };
  }, [applyMirrorData]);

  const handleAuthenticated = (key, initialData) => {
    setAdminKey(key);
    setGateError(null);
    applyMirrorData(initialData);
    admin
      .getCookiesStatus(key)
      .then((cookieStatus) => {
        if (!cookieStatus) return;
        setCookiesConfigured(Boolean(cookieStatus.configured));
        setCookiesLength(cookieStatus.length || 0);
      })
      .catch(() => {});
  };

  const handleLogout = () => {
    sessionStorage.removeItem(ADMIN_KEY_STORAGE);
    setAdminKey(null);
    setActiveMirror('');
    setMirrors([]);
    setFeedback(null);
    setGateError(null);
  };

  const handleAuthError = (err) => {
    if (err instanceof APIError && (err.status === 401 || err.status === 403)) {
      sessionStorage.removeItem(ADMIN_KEY_STORAGE);
      setAdminKey(null);
      setGateError('Admin Key tidak valid atau ditolak server.');
      return true;
    }
    return false;
  };

  const handleDiscover = async () => {
    try {
      setDiscovering(true);
      setFeedback(null);
      const res = await admin.discoverMirrors(adminKey);
      applyMirrorData(res.details || res);
      setFeedback({
        type: 'success',
        message: `Auto-discover selesai. Active mirror: ${res.active_mirror || res.details?.active_mirror || '-'}`,
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menjalankan auto-discover.' });
      }
    } finally {
      setDiscovering(false);
    }
  };

  const handleAddMirror = async (e) => {
    e.preventDefault();
    const trimmed = newMirrorUrl.trim();
    if (!trimmed) return;

    try {
      setAdding(true);
      setFeedback(null);
      const res = await admin.addMirror(adminKey, trimmed, activateOnAdd);
      applyMirrorData(res.details);
      setNewMirrorUrl('');
      setFeedback({
        type: 'success',
        message: activateOnAdd
          ? `Mirror ${trimmed} berhasil ditambahkan dan diaktifkan.`
          : `Mirror ${trimmed} berhasil ditambahkan.`,
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menambahkan mirror.' });
      }
    } finally {
      setAdding(false);
    }
  };

  const handleSetActive = async (url) => {
    try {
      setBusyUrl(url);
      setFeedback(null);
      await admin.setMirror(adminKey, url);
      const refreshed = await admin.getMirrors(adminKey);
      applyMirrorData(refreshed);
      setFeedback({ type: 'success', message: `Active mirror diubah ke ${url}.` });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal mengubah active mirror.' });
      }
    } finally {
      setBusyUrl(null);
    }
  };

  const handleSaveCookies = async (e) => {
    e.preventDefault();
    const trimmed = cookieInput.trim();
    if (!trimmed) {
      setFeedback({ type: 'error', message: 'Cookie string tidak boleh kosong.' });
      return;
    }

    try {
      setSavingCookies(true);
      setFeedback(null);
      await admin.setCookies(adminKey, trimmed);
      const st = await admin.getCookiesStatus(adminKey);
      setCookiesConfigured(Boolean(st.configured));
      setCookiesLength(st.length || 0);
      setCookieInput('');
      setFeedback({
        type: 'success',
        message: 'Cookie sesi IDLIX berhasil disimpan dan langsung aktif untuk playback.',
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menyimpan cookie IDLIX.' });
      }
    } finally {
      setSavingCookies(false);
    }
  };

  const handleClearCookies = async () => {
    try {
      setSavingCookies(true);
      setFeedback(null);
      await admin.clearCookies(adminKey);
      setCookiesConfigured(false);
      setCookiesLength(0);
      setCookieInput('');
      setFeedback({ type: 'success', message: 'Cookie sesi IDLIX berhasil dihapus.' });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menghapus cookie IDLIX.' });
      }
    } finally {
      setSavingCookies(false);
    }
  };

  const handleDelete = async (url) => {
    try {
      setBusyUrl(url);
      setFeedback(null);
      const res = await admin.deleteMirror(adminKey, url);
      applyMirrorData(res.details);
      setFeedback({ type: 'success', message: `Mirror ${url} berhasil dihapus.` });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menghapus mirror.' });
      }
    } finally {
      setBusyUrl(null);
    }
  };

  const handleSaveCookies = async (e) => {
    e.preventDefault();
    const trimmed = cookieInput.trim();
    if (!trimmed) {
      setFeedback({ type: 'error', message: 'Cookie string tidak boleh kosong.' });
      return;
    }

    try {
      setSavingCookies(true);
      setFeedback(null);
      await admin.setCookies(adminKey, trimmed);
      const st = await admin.getCookiesStatus(adminKey);
      setCookiesConfigured(Boolean(st.configured));
      setCookiesLength(st.length || 0);
      setCookieInput('');
      setFeedback({
        type: 'success',
        message: 'Cookie sesi IDLIX berhasil disimpan dan langsung aktif untuk playback.',
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menyimpan cookie IDLIX.' });
      }
    } finally {
      setSavingCookies(false);
    }
  };

  const handleClearCookies = async () => {
    try {
      setSavingCookies(true);
      setFeedback(null);
      await admin.clearCookies(adminKey);
      setCookiesConfigured(false);
      setCookiesLength(0);
      setCookieInput('');
      setFeedback({ type: 'success', message: 'Cookie sesi IDLIX berhasil dihapus.' });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({ type: 'error', message: err.message || 'Gagal menghapus cookie IDLIX.' });
      }
    } finally {
      setSavingCookies(false);
    }
  };

  if (checkingStorage) {
    return (
      <div className="min-h-screen bg-[#07080b] flex items-center justify-center">
        <div className="w-8 h-8 border-2 border-rose-500 border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  if (!adminKey) {
    return <AdminKeyGate onAuthenticated={handleAuthenticated} initialError={gateError} />;
  }

  const activeDetails = mirrors.find((m) => m.url === activeMirror);

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#07080b] pt-24 pb-16">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 space-y-6">
          {/* Header */}
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 border-b border-white/[0.08] pb-5">
            <div>
              <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
                <Globe weight="duotone" className="w-6 h-6 text-rose-500" />
                Manajemen Mirror IDLIX
              </h1>
              <p className="text-sm text-slate-400 mt-1">
                Pantau kesehatan mirror, jalankan auto-discovery, atau kelola mirror aktif secara manual.
              </p>
            </div>
            <div className="flex items-center gap-2.5">
              <button
                type="button"
                onClick={handleDiscover}
                disabled={discovering}
                className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-gradient-to-r from-rose-600 to-amber-500 hover:from-rose-500 hover:to-amber-400 text-white text-sm font-semibold transition-all disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ArrowsClockwise weight="bold" className={`w-4 h-4 ${discovering ? 'animate-spin' : ''}`} />
                {discovering ? 'Memindai...' : 'Auto-Discover Sekarang'}
              </button>
              <button
                type="button"
                onClick={handleLogout}
                className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-white/[0.08] text-slate-300 text-sm font-medium transition-colors"
              >
                <SignOut weight="bold" className="w-4 h-4" />
                Ganti Key
              </button>
            </div>
          </div>

          {/* Feedback Banner */}
          {feedback && (
            <div
              className={`rounded-lg p-3.5 text-sm flex items-start gap-2.5 border ${
                feedback.type === 'success'
                  ? 'bg-emerald-950/40 border-emerald-800/50 text-emerald-300'
                  : 'bg-red-950/40 border-red-800/50 text-red-300'
              }`}
            >
              {feedback.type === 'success' ? (
                <CheckCircle weight="bold" className="w-4 h-4 mt-0.5 shrink-0" />
              ) : (
                <Warning weight="bold" className="w-4 h-4 mt-0.5 shrink-0" />
              )}
              <span>{feedback.message}</span>
            </div>
          )}

          {/* Active Mirror Banner */}
          <section className="bg-[#0c0d12] border border-white/[0.08] rounded-xl p-5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div className="space-y-1">
              <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                Active Mirror
              </span>
              <div className="text-lg font-bold text-white break-all">
                {activeMirror || 'Belum ada mirror aktif'}
              </div>
            </div>
            <div className="flex items-center gap-3 shrink-0">
              <StatusBadge status={activeDetails?.status || 'untested'} />
              <span className="px-2.5 py-1 rounded bg-zinc-900 border border-white/[0.08] text-xs font-mono text-slate-300">
                {activeDetails?.latency_ms != null ? `${activeDetails.latency_ms} ms` : '- ms'}
              </span>
            </div>
          </section>

          {/* Add Mirror Form */}
          <section className="bg-[#0c0d12] border border-white/[0.08] rounded-xl p-5">
            <h2 className="text-sm font-semibold text-white mb-3">Tambah Mirror Baru</h2>
            <form onSubmit={handleAddMirror} className="space-y-3">
              <div className="flex flex-col sm:flex-row gap-3">
                <input
                  type="url"
                  value={newMirrorUrl}
                  onChange={(e) => setNewMirrorUrl(e.target.value)}
                  required
                  placeholder="https://tv4.idlixku.com"
                  className="flex-1 bg-zinc-900 border border-white/[0.1] rounded-lg px-4 py-2.5 text-white text-sm focus:border-[#E50914] focus:outline-none placeholder-slate-600"
                />
                <button
                  type="submit"
                  disabled={adding}
                  className="inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-lg bg-[#E50914] hover:bg-red-500 text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed shrink-0"
                >
                  <Plus weight="bold" className="w-4 h-4" />
                  {adding
                    ? 'Menambahkan...'
                    : activateOnAdd
                    ? 'Tambah & Aktifkan Mirror'
                    : 'Tambah Mirror'}
                </button>
              </div>
              <label className="inline-flex items-center gap-2 text-xs text-slate-400 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={activateOnAdd}
                  onChange={(e) => setActivateOnAdd(e.target.checked)}
                  className="rounded bg-zinc-800 border-white/20 text-rose-500 focus:ring-rose-500"
                />
                Aktifkan langsung sebagai active mirror setelah ditambahkan
              </label>
            </form>
          </section>

          {/* Mirrors List */}
          <section className="bg-[#0c0d12] border border-white/[0.08] rounded-xl overflow-hidden">
            <div className="px-5 py-4 border-b border-white/[0.08] flex items-center justify-between">
              <h2 className="text-sm font-semibold text-white">Daftar Mirror ({mirrors.length})</h2>
            </div>

            {mirrors.length === 0 ? (
              <div className="p-8 text-center text-sm text-slate-400">
                Belum ada mirror terdaftar.
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                  <thead>
                    <tr className="border-b border-white/[0.06] text-xs uppercase tracking-wider text-slate-400 bg-zinc-950/40">
                      <th className="py-3 px-5 font-semibold">URL</th>
                      <th className="py-3 px-4 font-semibold">Status</th>
                      <th className="py-3 px-4 font-semibold">Latency</th>
                      <th className="py-3 px-4 font-semibold">Last Error</th>
                      <th className="py-3 px-5 font-semibold text-right">Aksi</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-white/[0.06] text-sm">
                    {mirrors.map((mirror) => {
                      const isActive = mirror.url === activeMirror;
                      const isBusy = busyUrl === mirror.url;

                      return (
                        <tr key={mirror.url} className="hover:bg-white/[0.02] transition-colors">
                          <td className="py-3.5 px-5 font-mono text-xs sm:text-sm text-white break-all">
                            {mirror.url}
                          </td>
                          <td className="py-3.5 px-4 whitespace-nowrap">
                            <StatusBadge status={mirror.status} />
                          </td>
                          <td className="py-3.5 px-4 whitespace-nowrap font-mono text-xs text-slate-300">
                            {mirror.latency_ms != null && mirror.latency_ms > 0
                              ? `${mirror.latency_ms} ms`
                              : '-'}
                          </td>
                          <td className="py-3.5 px-4 text-xs text-red-400 max-w-xs truncate" title={mirror.last_error || ''}>
                            {mirror.last_error || <span className="text-slate-600">-</span>}
                          </td>
                          <td className="py-3.5 px-5 whitespace-nowrap text-right">
                            <div className="inline-flex items-center gap-2">
                              {isActive ? (
                                <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-emerald-950/60 border border-emerald-700/50 text-emerald-400 text-xs font-semibold">
                                  Active ✓
                                </span>
                              ) : (
                                <button
                                  type="button"
                                  disabled={isBusy}
                                  onClick={() => handleSetActive(mirror.url)}
                                  className="px-3 py-1 rounded-md bg-zinc-800 hover:bg-zinc-700 border border-white/[0.08] text-white text-xs font-medium transition-colors disabled:opacity-50"
                                >
                                  Set Active
                                </button>
                              )}

                              <button
                                type="button"
                                disabled={isActive || isBusy}
                                onClick={() => handleDelete(mirror.url)}
                                title={isActive ? 'Tidak dapat menghapus mirror yang sedang aktif' : 'Hapus mirror'}
                                className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-red-950/40 hover:bg-red-900/60 border border-red-800/40 text-red-400 text-xs font-medium transition-colors disabled:opacity-30 disabled:cursor-not-allowed"
                              >
                                <Trash weight="bold" className="w-3.5 h-3.5" />
                                Hapus
                              </button>
                            </div>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          {/* Session / Premium Cookies Management */}
          <section className="bg-[#0c0d12] border border-white/[0.08] rounded-xl p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white flex items-center gap-2">
                  <Key weight="duotone" className="w-4 h-4 text-rose-500" />
                  Cookie Sesi IDLIX (Verifikasi / Premium)
                </h2>
                <p className="text-xs text-slate-400 mt-1">
                  Digunakan jika upstream IDLIX meminta <code className="text-slate-300">VERIFICATION_REQUIRED</code> atau untuk stream 1080p.
                </p>
              </div>
              <span
                className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full border text-xs font-semibold ${
                  cookiesConfigured
                    ? 'bg-emerald-950/60 border-emerald-700/50 text-emerald-400'
                    : 'bg-zinc-800 border-white/[0.08] text-slate-400'
                }`}
              >
                <span
                  className={`w-1.5 h-1.5 rounded-full ${
                    cookiesConfigured ? 'bg-emerald-400' : 'bg-slate-400'
                  }`}
                />
                {cookiesConfigured ? `Terkonfigurasi (${cookiesLength} chars)` : 'Belum Diatur'}
              </span>
            </div>

            <div className="rounded-lg bg-zinc-900/70 border border-white/[0.06] p-3 text-xs text-slate-400 space-y-1">
              <p className="text-slate-300 font-medium">Cara mengambil cookie dari browser:</p>
              <p>1. Buka mirror aktif (<span className="font-mono text-slate-300">{activeMirror || 'https://z3.idlixku.com'}</span>) di browser Anda dan putar 1 video sampai verifikasi selesai.</p>
              <p>2. Buka DevTools (<code className="text-slate-300">F12</code>) → tab Network → salin nilai header <code className="text-slate-300">Cookie</code> dari request ke domain tersebut, lalu tempel di bawah.</p>
            </div>

            <form onSubmit={handleSaveCookies} className="space-y-3">
              <textarea
                rows={3}
                value={cookieInput}
                onChange={(e) => setCookieInput(e.target.value)}
                placeholder="cookie1=value1; cookie2=value2; cf_clearance=..."
                className="w-full px-3.5 py-2.5 bg-zinc-900/90 border border-white/[0.08] rounded-lg text-white placeholder-slate-500 text-xs font-mono focus:outline-none focus:border-rose-500 transition-colors"
              />
              <div className="flex flex-wrap items-center gap-3">
                <button
                  type="submit"
                  disabled={savingCookies}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-rose-600 hover:bg-rose-500 text-white text-sm font-semibold transition-colors disabled:opacity-50"
                >
                  <Key weight="bold" className="w-4 h-4" />
                  {savingCookies ? 'Menyimpan...' : 'Simpan Cookie'}
                </button>
                {cookiesConfigured && (
                  <button
                    type="button"
                    onClick={handleClearCookies}
                    disabled={savingCookies}
                    className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-red-950/40 hover:bg-red-900/60 border border-red-800/40 text-red-400 text-sm font-medium transition-colors disabled:opacity-50"
                  >
                    <Trash weight="bold" className="w-4 h-4" />
                    Hapus Cookie
                  </button>
                )}
              </div>
            </form>
          </section>
        </div>
      </main>
      <Footer />
    </>
  );
}
