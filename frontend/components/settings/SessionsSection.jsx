'use client';

import { useCallback, useEffect, useState } from 'react';
import { Devices, SignOut, WarningCircle } from '@phosphor-icons/react';
import { account } from '@/lib/api';
import { deviceLabel } from '@/lib/device';
import { translateAuthError } from '@/lib/authMessages';

function formatRelativeTime(timestamp) {
  if (!timestamp) return '-';
  const date = new Date(timestamp);
  if (Number.isNaN(date.getTime())) return '-';

  const rtf = new Intl.RelativeTimeFormat('id', { numeric: 'auto' });
  const diffSeconds = Math.round((date.getTime() - Date.now()) / 1000);
  const absSeconds = Math.abs(diffSeconds);

  if (absSeconds < 60) {
    return rtf.format(diffSeconds, 'second');
  }
  const diffMinutes = Math.round(diffSeconds / 60);
  if (Math.abs(diffMinutes) < 60) {
    return rtf.format(diffMinutes, 'minute');
  }
  const diffHours = Math.round(diffSeconds / 3600);
  if (Math.abs(diffHours) < 24) {
    return rtf.format(diffHours, 'hour');
  }
  const diffDays = Math.round(diffSeconds / 86400);
  if (Math.abs(diffDays) < 30) {
    return rtf.format(diffDays, 'day');
  }
  const diffMonths = Math.round(diffSeconds / 2592000);
  if (Math.abs(diffMonths) < 12) {
    return rtf.format(diffMonths, 'month');
  }
  const diffYears = Math.round(diffSeconds / 31536000);
  return rtf.format(diffYears, 'year');
}

export default function SessionsSection({ refreshTrigger = 0 }) {
  const [sessions, setSessions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [revokingId, setRevokingId] = useState(null);
  const [revokingOthers, setRevokingOthers] = useState(false);

  const loadSessions = useCallback(async () => {
    try {
      setError(null);
      const data = await account.sessions();
      setSessions(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(translateAuthError(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadSessions();
  }, [loadSessions, refreshTrigger]);

  const handleRevoke = async (sessionId) => {
    if (revokingId !== null || revokingOthers) return;

    try {
      setRevokingId(sessionId);
      setError(null);
      await account.revokeSession(sessionId);
      await loadSessions();
    } catch (err) {
      setError(translateAuthError(err));
    } finally {
      setRevokingId(null);
    }
  };

  const handleRevokeOthers = async () => {
    if (revokingOthers || revokingId !== null) return;

    try {
      setRevokingOthers(true);
      setError(null);
      await account.revokeOtherSessions();
      await loadSessions();
    } catch (err) {
      setError(translateAuthError(err));
    } finally {
      setRevokingOthers(false);
    }
  };

  return (
    <section
      id="perangkat"
      className="scroll-mt-24 bg-[#14181c] border border-white/[0.08] rounded-lg p-6"
    >
      <div className="flex flex-wrap items-start justify-between gap-4 mb-6">
        <div>
          <div className="flex items-center gap-2.5 mb-1">
            <Devices weight="bold" className="w-5 h-5 text-zinc-300" aria-hidden="true" />
            <h2 className="text-lg font-bold text-white">Perangkat Aktif</h2>
          </div>
          <p className="text-sm text-zinc-400">
            Daftar perangkat yang saat ini masuk ke akun Anda.
          </p>
        </div>

        {sessions.length >= 2 && (
          <button
            type="button"
            onClick={handleRevokeOthers}
            disabled={revokingOthers || revokingId !== null}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md border border-white/[0.12] bg-[#0b0c0f] hover:border-[#e11d48]/60 hover:text-white text-xs font-semibold text-zinc-200 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <SignOut weight="bold" className="w-3.5 h-3.5" aria-hidden="true" />
            {revokingOthers ? 'Mengeluarkan...' : 'Keluar dari semua perangkat lain'}
          </button>
        )}
      </div>

      {error && (
        <div
          role="alert"
          className="mb-4 bg-red-950/40 border border-red-800/40 text-red-400 rounded-md p-3 text-sm flex items-center gap-2"
        >
          <WarningCircle weight="bold" className="w-4 h-4 shrink-0" aria-hidden="true" />
          <span>{error}</span>
        </div>
      )}

      {loading ? (
        <div className="space-y-3">
          {[1, 2].map((i) => (
            <div
              key={i}
              className="bg-[#0b0c0f] border border-white/[0.06] rounded-md p-4 animate-pulse flex items-center justify-between gap-4"
            >
              <div className="space-y-2 flex-1">
                <div className="h-4 w-44 bg-zinc-800 rounded" />
                <div className="h-3 w-56 bg-zinc-800/70 rounded" />
              </div>
              <div className="h-8 w-24 bg-zinc-800 rounded-md" />
            </div>
          ))}
        </div>
      ) : sessions.length === 0 ? (
        <p className="text-sm text-zinc-400">Tidak ada sesi aktif.</p>
      ) : (
        <ul className="divide-y divide-white/[0.06] border border-white/[0.08] rounded-md bg-[#0b0c0f]">
          {sessions.map((session) => (
            <li
              key={session.id}
              className="p-4 flex flex-wrap items-center justify-between gap-4"
            >
              <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-semibold text-white">
                    {deviceLabel(session.user_agent)}
                  </span>
                  {session.current && (
                    <span className="inline-flex items-center px-2 py-0.5 rounded-md text-xs font-semibold bg-[#00e054]/10 text-[#00e054] border border-[#00e054]/30">
                      Perangkat ini
                    </span>
                  )}
                </div>
                <p className="text-xs text-zinc-400">
                  <span>{session.ip || 'IP tidak diketahui'}</span>
                  <span className="mx-1.5 text-zinc-600">•</span>
                  <span>
                    Terakhir aktif {formatRelativeTime(session.last_seen_at || session.created_at)}
                  </span>
                </p>
              </div>

              {!session.current && (
                <button
                  type="button"
                  onClick={() => handleRevoke(session.id)}
                  disabled={revokingId === session.id || revokingOthers}
                  className="px-3 py-1.5 rounded-md border border-white/[0.12] hover:border-[#e11d48]/60 text-xs font-semibold text-zinc-200 hover:text-white transition-colors disabled:opacity-50 disabled:cursor-not-allowed shrink-0"
                >
                  {revokingId === session.id ? 'Mengeluarkan...' : 'Keluarkan'}
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
