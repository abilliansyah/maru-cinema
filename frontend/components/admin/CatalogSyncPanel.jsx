'use client';

import { useCallback, useEffect, useState } from 'react';
import {
  ArrowsClockwise,
  CheckCircle,
  Clock,
  Database,
  FilmSlate,
  Television,
  Warning,
} from '@phosphor-icons/react';
import { admin, APIError } from '@/lib/api';

function formatTimestamp(isoString) {
  if (!isoString) return 'Tidak dijadwalkan';
  const date = new Date(isoString);
  if (Number.isNaN(date.getTime())) return 'Tidak dijadwalkan';
  return date.toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function formatNumber(value) {
  if (typeof value !== 'number' || Number.isNaN(value)) return '0';
  return value.toLocaleString('id-ID');
}

export default function CatalogSyncPanel({ adminKey, refreshTrigger = 0 }) {
  const [status, setStatus] = useState(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [feedback, setFeedback] = useState(null);

  const [backfillTarget, setBackfillTarget] = useState('movies');
  const [startPage, setStartPage] = useState(1);
  const [pages, setPages] = useState(10);

  const fetchStatus = useCallback(
    async ({ silent = false } = {}) => {
      if (!adminKey) return;
      if (!silent) setLoading(true);
      try {
        const data = await admin.getSyncStatus(adminKey);
        setStatus(data);
      } catch (err) {
        if (!silent) {
          setFeedback({
            type: 'error',
            message: err.message || 'Gagal memuat status sinkronisasi katalog.',
          });
        }
      } finally {
        if (!silent) setLoading(false);
      }
    },
    [adminKey]
  );

  useEffect(() => {
    fetchStatus({ silent: false });
  }, [fetchStatus, refreshTrigger]);

  const isRunning = Boolean(status?.running);

  useEffect(() => {
    if (!isRunning || !adminKey) return undefined;
    const timer = setInterval(() => {
      fetchStatus({ silent: true });
    }, 3000);
    return () => clearInterval(timer);
  }, [isRunning, adminKey, fetchStatus]);

  const triggerSync = async (payload, successMessage) => {
    try {
      setSubmitting(true);
      setFeedback(null);
      const res = await admin.runSync(adminKey, payload);
      if (res?.status) {
        setStatus(res.status);
      } else {
        await fetchStatus({ silent: true });
      }
      setFeedback({ type: 'success', message: successMessage });
    } catch (err) {
      if (err instanceof APIError && err.status === 409) {
        setFeedback({
          type: 'info',
          message: 'Sinkronisasi sedang berjalan. Status akan diperbarui otomatis.',
        });
        await fetchStatus({ silent: true });
      } else {
        setFeedback({
          type: 'error',
          message: err.message || 'Gagal memulai sinkronisasi katalog.',
        });
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleQuickSync = () => {
    triggerSync(
      { target: 'all', mode: 'incremental', start_page: 1, pages: 5 },
      'Sinkronisasi katalog terbaru dimulai di latar belakang.'
    );
  };

  const handleBackfillSubmit = (e) => {
    e.preventDefault();
    const parsedStart = Math.max(1, parseInt(startPage, 10) || 1);
    const parsedPages = Math.min(50, Math.max(1, parseInt(pages, 10) || 10));
    setStartPage(parsedStart);
    setPages(parsedPages);

    const targetLabel = backfillTarget === 'series' ? 'Serial TV' : 'Film';
    triggerSync(
      {
        target: backfillTarget,
        mode: 'backfill',
        start_page: parsedStart,
        pages: parsedPages,
      },
      `Backfill ${targetLabel} (halaman ${parsedStart}–${parsedStart + parsedPages - 1}) dimulai.`
    );
  };

  const lastResult = status?.last_result;
  const counts = status?.catalog_counts || { films: 0, series: 0 };

  return (
    <section className="bg-[#0c0d12] border border-white/[0.08] rounded-xl p-5 space-y-5">
      {/* Header & Live Status Pill */}
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold text-white flex items-center gap-2">
            <Database weight="duotone" className="w-5 h-5 text-rose-500" />
            Sinkronisasi Katalog Otomatis
          </h2>
          <p className="text-xs text-slate-400 mt-1">
            Perbarui katalog film &amp; serial TV dari mirror IDLIX aktif secara otomatis maupun manual.
          </p>
        </div>

        <span
          className={`inline-flex items-center gap-2 px-3 py-1 rounded-full border text-xs font-semibold ${
            isRunning
              ? 'bg-rose-950/60 border-rose-700/50 text-rose-300'
              : 'bg-emerald-950/60 border-emerald-700/50 text-emerald-400'
          }`}
        >
          <span
            className={`w-2 h-2 rounded-full ${
              isRunning ? 'bg-rose-400 animate-pulse' : 'bg-emerald-400'
            }`}
          />
          {isRunning ? 'Sedang Sync...' : 'Idle'}
        </span>
      </div>

      {/* Feedback Banner */}
      {feedback && (
        <div
          className={`rounded-lg p-3 text-xs flex items-start gap-2 border ${
            feedback.type === 'success'
              ? 'bg-emerald-950/40 border-emerald-800/50 text-emerald-300'
              : feedback.type === 'info'
              ? 'bg-amber-950/40 border-amber-800/50 text-amber-300'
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

      {/* Stat Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div className="bg-zinc-900/60 border border-white/[0.08] rounded-lg p-4">
          <div className="flex items-center justify-between text-xs text-slate-400 mb-1.5">
            <span>Total Film di MARU</span>
            <FilmSlate weight="duotone" className="w-4 h-4 text-rose-400" />
          </div>
          <div className="text-2xl font-bold text-white tabular-nums">
            {loading && !status ? '—' : formatNumber(counts.films)}
          </div>
        </div>

        <div className="bg-zinc-900/60 border border-white/[0.08] rounded-lg p-4">
          <div className="flex items-center justify-between text-xs text-slate-400 mb-1.5">
            <span>Total Serial TV di MARU</span>
            <Television weight="duotone" className="w-4 h-4 text-emerald-400" />
          </div>
          <div className="text-2xl font-bold text-white tabular-nums">
            {loading && !status ? '—' : formatNumber(counts.series)}
          </div>
        </div>

        <div className="bg-zinc-900/60 border border-white/[0.08] rounded-lg p-4">
          <div className="flex items-center justify-between text-xs text-slate-400 mb-1.5">
            <span>Jadwal Auto-Sync Berikutnya</span>
            <Clock weight="duotone" className="w-4 h-4 text-slate-400" />
          </div>
          <div className="text-sm font-semibold text-white mt-1">
            {loading && !status ? '—' : formatTimestamp(status?.next_auto_sync_at)}
          </div>
        </div>
      </div>

      {/* Last Sync Summary Banner */}
      {lastResult && (
        <div
          className={`rounded-lg p-3.5 border text-xs ${
            lastResult.error
              ? 'bg-red-950/30 border-red-800/40 text-red-300'
              : 'bg-zinc-900/60 border-white/[0.08] text-slate-300'
          }`}
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <span className="font-semibold text-white">Hasil Sync Terakhir:</span>
              {lastResult.error ? (
                <span className="text-red-300">Error: {lastResult.error}</span>
              ) : (
                <>
                  <span className="text-emerald-400 font-semibold">
                    +{formatNumber(lastResult.movies_added)} film baru
                  </span>
                  <span className="text-emerald-400 font-semibold">
                    +{formatNumber(lastResult.series_added)} serial baru
                  </span>
                  <span className="text-slate-400">
                    {formatNumber(lastResult.pages_scanned)} halaman dipindai
                  </span>
                </>
              )}
            </div>
            {status?.finished_at && (
              <span className="text-slate-400">
                Selesai: {formatTimestamp(status.finished_at)}
              </span>
            )}
          </div>
        </div>
      )}

      {/* Primary Action & Backfill Form */}
      <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-4 pt-1 border-t border-white/[0.06]">
        <div className="space-y-1.5">
          <p className="text-xs text-slate-400">
            Pindai 5 halaman terbaru film &amp; serial TV (berhenti otomatis jika semua sudah ada).
          </p>
          <button
            type="button"
            onClick={handleQuickSync}
            disabled={isRunning || submitting}
            className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ArrowsClockwise
              weight="bold"
              className={`w-4 h-4 ${isRunning || submitting ? 'animate-spin' : ''}`}
            />
            {isRunning ? 'Sedang Sync...' : 'Sync Terbaru Sekarang'}
          </button>
        </div>

        {/* Compact Backfill Form */}
        <form
          onSubmit={handleBackfillSubmit}
          className="bg-zinc-900/60 border border-white/[0.08] rounded-lg p-3.5 space-y-2.5"
        >
          <div className="text-xs font-semibold text-white">Backfill Halaman Lama</div>
          <div className="flex flex-wrap items-end gap-2.5">
            <div>
              <label htmlFor="backfill-target" className="block text-[11px] text-slate-400 mb-1">
                Tipe
              </label>
              <select
                id="backfill-target"
                value={backfillTarget}
                onChange={(e) => setBackfillTarget(e.target.value)}
                disabled={isRunning || submitting}
                className="bg-zinc-900 border border-white/[0.1] rounded-md px-2.5 py-1.5 text-xs text-white focus:border-rose-500 focus:outline-none disabled:opacity-50"
              >
                <option value="movies">Film</option>
                <option value="series">Serial TV</option>
              </select>
            </div>

            <div>
              <label htmlFor="backfill-start" className="block text-[11px] text-slate-400 mb-1">
                Mulai Halaman
              </label>
              <input
                id="backfill-start"
                type="number"
                min={1}
                value={startPage}
                onChange={(e) => setStartPage(e.target.value)}
                disabled={isRunning || submitting}
                className="w-24 bg-zinc-900 border border-white/[0.1] rounded-md px-2.5 py-1.5 text-xs text-white focus:border-rose-500 focus:outline-none disabled:opacity-50"
              />
            </div>

            <div>
              <label htmlFor="backfill-pages" className="block text-[11px] text-slate-400 mb-1">
                Jumlah Halaman
              </label>
              <input
                id="backfill-pages"
                type="number"
                min={1}
                max={50}
                value={pages}
                onChange={(e) => setPages(e.target.value)}
                disabled={isRunning || submitting}
                className="w-24 bg-zinc-900 border border-white/[0.1] rounded-md px-2.5 py-1.5 text-xs text-white focus:border-rose-500 focus:outline-none disabled:opacity-50"
              />
            </div>

            <button
              type="submit"
              disabled={isRunning || submitting}
              className="px-3.5 py-1.5 rounded-md bg-zinc-800 hover:bg-zinc-700 border border-white/[0.1] text-white text-xs font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Jalankan Backfill
            </button>
          </div>
        </form>
      </div>
    </section>
  );
}
