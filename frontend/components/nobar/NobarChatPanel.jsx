'use client';

import { useEffect, useRef, useState } from 'react';
import {
  ChatCircle,
  UsersThree,
  PaperPlaneTilt,
  Crown,
} from '@phosphor-icons/react';

function formatRelativeTime(isoDate) {
  if (!isoDate) return '';
  const ts = Date.parse(isoDate);
  if (!Number.isFinite(ts)) return '';
  const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
  if (diffSec < 15) return 'Baru saja';
  if (diffSec < 60) return `${diffSec} dtk lalu`;
  const diffMin = Math.floor(diffSec / 60);
  if (diffMin < 60) return `${diffMin} mnt lalu`;
  const diffHour = Math.floor(diffMin / 60);
  if (diffHour < 24) return `${diffHour} jam lalu`;
  return new Date(ts).toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
  });
}

function getInitials(name) {
  const clean = String(name || '').trim();
  if (!clean) return '?';
  const parts = clean.split(/\s+/);
  if (parts.length >= 2) {
    return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
  }
  return clean.slice(0, 2).toUpperCase();
}

export default function NobarChatPanel({
  messages = [],
  participants = [],
  onSendMessage,
  sending = false,
  currentUserId = null,
  className = '',
}) {
  const [activeTab, setActiveTab] = useState('chat'); // 'chat' | 'participants'
  const [draft, setDraft] = useState('');
  const messagesEndRef = useRef(null);

  useEffect(() => {
    if (activeTab === 'chat') {
      messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }
  }, [messages, activeTab]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const trimmed = draft.trim();
    if (!trimmed || sending || !onSendMessage) return;
    setDraft('');
    try {
      await onSendMessage(trimmed);
    } catch {
      setDraft(trimmed);
    }
  };

  return (
    <aside
      aria-label="Panel Obrolan dan Peserta Nobar"
      className={`bg-[#14181c] border border-white/[0.08] rounded-lg flex flex-col overflow-hidden ${className}`}
    >
      {/* Tabs */}
      <div className="grid grid-cols-2 border-b border-white/[0.08] bg-[#0f1216]">
        <button
          type="button"
          onClick={() => setActiveTab('chat')}
          className={`flex items-center justify-center gap-2 py-3 px-3 text-xs font-semibold transition-colors border-b-2 ${
            activeTab === 'chat'
              ? 'border-[#e11d48] text-white bg-[#14181c]'
              : 'border-transparent text-zinc-400 hover:text-zinc-200'
          }`}
        >
          <ChatCircle weight={activeTab === 'chat' ? 'fill' : 'regular'} className="w-4 h-4" />
          <span>Chat</span>
        </button>

        <button
          type="button"
          onClick={() => setActiveTab('participants')}
          className={`flex items-center justify-center gap-2 py-3 px-3 text-xs font-semibold transition-colors border-b-2 ${
            activeTab === 'participants'
              ? 'border-[#e11d48] text-white bg-[#14181c]'
              : 'border-transparent text-zinc-400 hover:text-zinc-200'
          }`}
        >
          <UsersThree weight={activeTab === 'participants' ? 'fill' : 'regular'} className="w-4 h-4" />
          <span>Peserta ({participants.length})</span>
        </button>
      </div>

      {/* Chat Tab */}
      {activeTab === 'chat' ? (
        <>
          <div className="flex-1 overflow-y-auto p-3.5 space-y-3 min-h-[260px]">
            {messages.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center text-center py-10 px-4">
                <ChatCircle weight="thin" className="w-10 h-10 text-zinc-600 mb-2" />
                <p className="text-xs text-zinc-400 leading-relaxed">
                  Belum ada pesan. Mulai obrolan nobar!
                </p>
              </div>
            ) : (
              messages.map((msg) => {
                const senderName = msg.display_name || msg.username || 'Pengguna';
                const isSelf = currentUserId && msg.user_id === currentUserId;
                return (
                  <div
                    key={msg.id}
                    className={`rounded-md px-3 py-2 border ${
                      isSelf
                        ? 'bg-white/[0.04] border-white/[0.08]'
                        : 'bg-[#0b0c0f]/60 border-white/[0.05]'
                    }`}
                  >
                    <div className="flex items-center justify-between gap-2 mb-1">
                      <div className="flex items-center gap-1.5 min-w-0">
                        <span className="text-xs font-semibold text-zinc-100 truncate">
                          {senderName}
                        </span>
                        {msg.is_host && (
                          <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-[10px] font-semibold bg-[#e11d48]/15 text-rose-400 border border-[#e11d48]/30 shrink-0">
                            <Crown weight="fill" className="w-2.5 h-2.5" />
                            Host
                          </span>
                        )}
                      </div>
                      <span className="text-[10px] text-zinc-500 shrink-0">
                        {formatRelativeTime(msg.sent_at)}
                      </span>
                    </div>
                    <p className="text-xs text-zinc-200 leading-relaxed break-words whitespace-pre-wrap">
                      {msg.text}
                    </p>
                  </div>
                );
              })
            )}
            <div ref={messagesEndRef} />
          </div>

          <form
            onSubmit={handleSubmit}
            className="p-3 border-t border-white/[0.08] bg-[#0f1216] space-y-1.5"
          >
            <div className="flex items-center gap-2">
              <input
                type="text"
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
                maxLength={500}
                placeholder="Tulis pesan nobar..."
                aria-label="Tulis pesan nobar"
                className="flex-1 min-w-0 bg-[#0b0c0f] border border-white/[0.1] focus:border-[#e11d48] rounded-md px-3 py-2 text-xs text-white placeholder-zinc-500 focus:outline-none transition-colors"
              />
              <button
                type="submit"
                disabled={!draft.trim() || sending}
                aria-label="Kirim pesan"
                className="inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] disabled:opacity-40 disabled:cursor-not-allowed text-white text-xs font-semibold transition-colors shrink-0"
              >
                <PaperPlaneTilt weight="fill" className="w-3.5 h-3.5" />
                <span>Kirim</span>
              </button>
            </div>
            {draft.length > 400 && (
              <div className="text-right text-[10px] text-zinc-500">
                {draft.length}/500
              </div>
            )}
          </form>
        </>
      ) : (
        /* Participants Tab */
        <div className="flex-1 overflow-y-auto p-3 space-y-2 min-h-[260px]">
          {participants.length === 0 ? (
            <div className="h-full flex flex-col items-center justify-center text-center py-10 px-4">
              <UsersThree weight="thin" className="w-10 h-10 text-zinc-600 mb-2" />
              <p className="text-xs text-zinc-400">Belum ada peserta terhubung.</p>
            </div>
          ) : (
            participants.map((p) => {
              const name = p.display_name || p.username || 'Pengguna';
              const isSelf = currentUserId && p.user_id === currentUserId;
              return (
                <div
                  key={p.user_id}
                  className="flex items-center justify-between gap-2.5 px-3 py-2 rounded-md bg-[#0b0c0f]/60 border border-white/[0.06]"
                >
                  <div className="flex items-center gap-2.5 min-w-0">
                    <div className="w-8 h-8 rounded-full bg-white/10 border border-white/[0.08] flex items-center justify-center text-xs font-semibold text-zinc-200 shrink-0">
                      {getInitials(name)}
                    </div>
                    <div className="min-w-0">
                      <p className="text-xs font-semibold text-zinc-100 truncate">
                        {name}
                        {isSelf ? ' (Kamu)' : ''}
                      </p>
                      {p.username && (
                        <p className="text-[11px] text-zinc-500 truncate">@{p.username}</p>
                      )}
                    </div>
                  </div>
                  {p.is_host && (
                    <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-semibold bg-[#e11d48]/15 text-rose-400 border border-[#e11d48]/30 shrink-0">
                      <Crown weight="fill" className="w-2.5 h-2.5" />
                      Host
                    </span>
                  )}
                </div>
              );
            })
          )}
        </div>
      )}
    </aside>
  );
}
