'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import { useParams, useRouter } from 'next/navigation';
import {
  ArrowLeft,
  CalendarBlank,
  ChartBar,
  ChatText,
  Eye,
  FilmSlate,
  Heart,
  ListBullets,
  NotePencil,
  UserCircle,
  X,
} from '@phosphor-icons/react';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import StarRating from '@/components/community/StarRating';
import RatingHistogram from '@/components/community/RatingHistogram';
import ReviewCard from '@/components/community/ReviewCard';
import ListCollageCard from '@/components/community/ListCollageCard';
import FavoritesShowcase from '@/components/profile/FavoritesShowcase';
import EditFavoritesModal from '@/components/profile/EditFavoritesModal';
import ProfileDiaryTab from '@/components/profile/ProfileDiaryTab';
import ProfileStatsTab from '@/components/profile/ProfileStatsTab';
import { useAuth } from '@/hooks/useAuth';
import { logs, profile } from '@/lib/api';
import {
  formatRelativeDate,
  getMediaHref,
  getUserInitials,
} from '@/lib/communityHelpers';

const TABS = [
  { key: 'logs', label: 'Ditonton & Rating', icon: Eye },
  { key: 'diary', label: 'Diary', icon: CalendarBlank },
  { key: 'reviews', label: 'Review', icon: ChatText },
  { key: 'lists', label: 'List', icon: ListBullets },
  { key: 'stats', label: 'Statistik', icon: ChartBar },
];

const LOG_FILTERS = [
  { key: 'all', label: 'Semua Ditonton' },
  { key: 'rated', label: 'Diberi Rating' },
  { key: 'liked', label: 'Disukai' },
];

const MEDIA_FILTERS = [
  { key: 'all', label: 'Semua' },
  { key: 'film', label: 'Film' },
  { key: 'series', label: 'Serial TV' },
];

const USERNAME_REGEX = /^[a-z0-9_]{3,30}$/;

function ProfilePageSkeleton() {
  return (
    <div className="space-y-8 animate-pulse">
      {/* Header card skeleton */}
      <div className="rounded-2xl bg-[#14181c]/90 border border-white/[0.08] p-6">
        <div className="flex flex-col md:flex-row md:items-start gap-6">
          <div className="w-20 h-20 sm:w-24 sm:h-24 rounded-full bg-zinc-800 shrink-0" />
          <div className="flex-1 space-y-3">
            <div className="h-7 w-48 rounded bg-zinc-800" />
            <div className="h-4 w-32 rounded bg-zinc-800/80" />
            <div className="h-4 w-full max-w-lg rounded bg-zinc-900" />
            <div className="h-3.5 w-40 rounded bg-zinc-900" />
          </div>
        </div>
        <div className="mt-6 pt-6 border-t border-white/[0.08] grid grid-cols-1 lg:grid-cols-12 gap-6 items-center">
          <div className="lg:col-span-7 grid grid-cols-4 gap-3">
            {[0, 1, 2, 3].map((i) => (
              <div key={i} className="space-y-2 py-2">
                <div className="h-6 w-12 rounded bg-zinc-800 mx-auto" />
                <div className="h-3 w-16 rounded bg-zinc-900 mx-auto" />
              </div>
            ))}
          </div>
          <div className="lg:col-span-5 h-28 rounded-xl bg-zinc-900/90 border border-white/[0.06]" />
        </div>
      </div>

      {/* Tabs skeleton */}
      <div className="flex gap-4 border-b border-white/[0.08] pb-3">
        {[0, 1, 2].map((i) => (
          <div key={i} className="h-5 w-28 rounded bg-zinc-800" />
        ))}
      </div>

      {/* Poster grid skeleton */}
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
        {Array.from({ length: 12 }).map((_, i) => (
          <div key={i} className="space-y-2">
            <div className="aspect-[2/3] rounded-xl bg-zinc-900 border border-white/[0.06]" />
            <div className="h-3.5 w-4/5 rounded bg-zinc-800" />
            <div className="h-3 w-1/2 rounded bg-zinc-900" />
          </div>
        ))}
      </div>
    </div>
  );
}

function PosterGridSkeleton() {
  return (
    <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4 animate-pulse">
      {Array.from({ length: 12 }).map((_, i) => (
        <div key={i} className="space-y-2">
          <div className="aspect-[2/3] rounded-xl bg-[#14181c]/90 border border-white/[0.06]" />
          <div className="h-3.5 w-4/5 rounded bg-zinc-800" />
          <div className="h-3 w-1/2 rounded bg-zinc-900" />
        </div>
      ))}
    </div>
  );
}

function ReviewsSkeleton() {
  return (
    <div className="space-y-4 animate-pulse">
      {Array.from({ length: 4 }).map((_, i) => (
        <div
          key={i}
          className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-4 flex gap-4"
        >
          <div className="w-16 sm:w-[72px] aspect-[2/3] rounded-lg bg-zinc-800 shrink-0" />
          <div className="flex-1 space-y-2.5">
            <div className="h-4 w-48 rounded bg-zinc-800" />
            <div className="h-3.5 w-32 rounded bg-zinc-900" />
            <div className="h-3.5 w-full rounded bg-zinc-900" />
            <div className="h-3.5 w-3/4 rounded bg-zinc-900" />
          </div>
        </div>
      ))}
    </div>
  );
}

function ListsSkeleton() {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5 animate-pulse">
      {Array.from({ length: 6 }).map((_, i) => (
        <div
          key={i}
          className="rounded-xl bg-[#14181c]/90 border border-white/[0.08] p-3.5"
        >
          <div className="rounded-lg bg-[#090a0f] p-1.5 border border-white/[0.06]">
            <div className="flex items-center">
              {[0, 1, 2, 3].map((slot) => (
                <div
                  key={slot}
                  className={`flex-1 aspect-[2/3] rounded-md bg-zinc-800/80 ring-1 ring-black/80 ${
                    slot > 0 ? '-ml-3' : ''
                  }`}
                />
              ))}
            </div>
          </div>
          <div className="mt-3 h-4 w-3/4 rounded bg-zinc-800" />
          <div className="mt-3 pt-2.5 border-t border-white/[0.06] flex justify-between">
            <div className="h-3 w-24 rounded bg-zinc-800" />
            <div className="h-3 w-16 rounded bg-zinc-800" />
          </div>
        </div>
      ))}
    </div>
  );
}

function EditProfileModal({ isOpen, onClose, initialProfile, onSaved }) {
  const [displayName, setDisplayName] = useState('');
  const [username, setUsername] = useState('');
  const [bio, setBio] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!isOpen || !initialProfile) return;
    setDisplayName(initialProfile.display_name || '');
    setUsername(initialProfile.username || '');
    setBio(initialProfile.bio || '');
    setError('');
  }, [isOpen, initialProfile]);

  useEffect(() => {
    if (!isOpen) return;
    const handleKeyDown = (event) => {
      if (event.key === 'Escape' && !saving) {
        onClose();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, saving, onClose]);

  if (!isOpen) return null;

  const normalizedUsername = username.trim().toLowerCase();

  const handleSubmit = async (event) => {
    event.preventDefault();
    setError('');

    const trimmedDisplay = displayName.trim();
    const trimmedBio = bio.trim();

    if (trimmedDisplay.length > 80) {
      setError('Nama tampilan maksimal 80 karakter.');
      return;
    }
    if (!USERNAME_REGEX.test(normalizedUsername)) {
      setError(
        'Username harus 3–30 karakter huruf kecil (a-z), angka (0-9), atau garis bawah (_).'
      );
      return;
    }
    if (trimmedBio.length > 300) {
      setError('Bio maksimal 300 karakter.');
      return;
    }

    setSaving(true);
    try {
      const updated = await profile.updateMe({
        display_name: trimmedDisplay,
        username: normalizedUsername,
        bio: trimmedBio,
      });
      await onSaved(updated);
    } catch (err) {
      if (err?.status === 409) {
        setError('Username sudah digunakan. Silakan pilih username lain.');
      } else if (err?.status === 400) {
        const rawMsg = String(err?.message || '').toLowerCase();
        if (rawMsg.includes('username')) {
          setError(
            'Format username tidak valid. Gunakan 3–30 huruf kecil, angka, atau garis bawah (_).'
          );
        } else if (rawMsg.includes('bio')) {
          setError('Bio maksimal 300 karakter.');
        } else if (rawMsg.includes('display_name')) {
          setError('Nama tampilan maksimal 80 karakter.');
        } else {
          setError('Data profil tidak valid. Periksa kembali isian Anda.');
        }
      } else {
        setError('Gagal menyimpan perubahan profil. Coba lagi beberapa saat.');
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/80 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-labelledby="edit-profile-modal-title"
      onClick={(event) => {
        if (event.target === event.currentTarget && !saving) {
          onClose();
        }
      }}
    >
      <div className="w-full max-w-lg rounded-2xl bg-[#14181c] border border-white/[0.1] shadow-2xl shadow-black/80 overflow-hidden">
        {/* Modal Header */}
        <div className="flex items-center justify-between px-6 py-4 border-b border-white/[0.08]">
          <h2
            id="edit-profile-modal-title"
            className="text-base font-bold text-white"
          >
            Edit Profil
          </h2>
          <button
            type="button"
            onClick={onClose}
            disabled={saving}
            aria-label="Tutup modal edit profil"
            className="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-white/[0.06] transition-colors disabled:opacity-50"
          >
            <X size={18} weight="bold" />
          </button>
        </div>

        {/* Modal Body */}
        <form onSubmit={handleSubmit} className="p-6 space-y-5">
          {error && (
            <div
              role="alert"
              className="rounded-xl bg-[#e11d48]/15 border border-[#e11d48]/40 px-4 py-3 text-xs sm:text-sm text-[#fda4af]"
            >
              {error}
            </div>
          )}

          {/* Display Name */}
          <div className="space-y-1.5">
            <div className="flex items-center justify-between">
              <label
                htmlFor="profile-display-name"
                className="text-xs font-semibold uppercase tracking-[0.12em] text-zinc-300"
              >
                Nama Tampilan
              </label>
              <span className="text-[11px] tabular-nums text-zinc-500">
                {displayName.length}/80
              </span>
            </div>
            <input
              id="profile-display-name"
              type="text"
              maxLength={80}
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              placeholder="Nama yang ditampilkan di profil"
              className="w-full rounded-xl bg-[#090a0f] border border-white/[0.1] focus:border-[#e11d48] focus:ring-1 focus:ring-[#e11d48]/60 px-3.5 py-2.5 text-sm text-white placeholder-zinc-500 outline-none transition-colors"
            />
          </div>

          {/* Username */}
          <div className="space-y-1.5">
            <div className="flex items-center justify-between">
              <label
                htmlFor="profile-username"
                className="text-xs font-semibold uppercase tracking-[0.12em] text-zinc-300"
              >
                Username
              </label>
              <span className="text-[11px] tabular-nums text-zinc-500">
                {normalizedUsername.length}/30
              </span>
            </div>
            <div className="relative flex items-center">
              <span className="absolute left-3.5 text-sm font-semibold text-zinc-500 select-none">
                @
              </span>
              <input
                id="profile-username"
                type="text"
                maxLength={30}
                required
                value={username}
                onChange={(e) =>
                  setUsername(e.target.value.toLowerCase().replace(/[^a-z0-9_]/g, ''))
                }
                placeholder="username_kamu"
                className="w-full rounded-xl bg-[#090a0f] border border-white/[0.1] focus:border-[#e11d48] focus:ring-1 focus:ring-[#e11d48]/60 pl-8 pr-3.5 py-2.5 text-sm text-white placeholder-zinc-500 outline-none transition-colors"
              />
            </div>
            <p className="text-[11px] text-zinc-500">
              3–30 karakter. Hanya huruf kecil (a-z), angka (0-9), dan garis bawah (_).
            </p>
          </div>

          {/* Bio */}
          <div className="space-y-1.5">
            <div className="flex items-center justify-between">
              <label
                htmlFor="profile-bio"
                className="text-xs font-semibold uppercase tracking-[0.12em] text-zinc-300"
              >
                Bio
              </label>
              <span className="text-[11px] tabular-nums text-zinc-500">
                {bio.length}/300
              </span>
            </div>
            <textarea
              id="profile-bio"
              rows={3}
              maxLength={300}
              value={bio}
              onChange={(e) => setBio(e.target.value)}
              placeholder="Ceritakan sedikit tentang selera film atau serial favoritmu..."
              className="w-full rounded-xl bg-[#090a0f] border border-white/[0.1] focus:border-[#e11d48] focus:ring-1 focus:ring-[#e11d48]/60 px-3.5 py-2.5 text-sm text-white placeholder-zinc-500 outline-none resize-none transition-colors"
            />
          </div>

          {/* Actions */}
          <div className="pt-2 flex items-center justify-end gap-2.5">
            <button
              type="button"
              onClick={onClose}
              disabled={saving}
              className="px-4 py-2 rounded-xl border border-white/[0.1] text-sm font-medium text-zinc-300 hover:text-white hover:bg-white/[0.06] transition-colors disabled:opacity-50"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saving}
              className="px-5 py-2 rounded-xl bg-[#e11d48] hover:bg-[#f43f5e] text-white text-sm font-semibold shadow-lg shadow-[#e11d48]/25 transition-colors disabled:opacity-60"
            >
              {saving ? 'Menyimpan...' : 'Simpan Perubahan'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default function PublicUserProfilePage() {
  const params = useParams();
  const router = useRouter();
  const { user, isAuthenticated, refreshUser } = useAuth();

  const rawParam = Array.isArray(params?.username)
    ? params.username[0]
    : params?.username || '';
  const username = useMemo(() => {
    try {
      return decodeURIComponent(rawParam);
    } catch {
      return rawParam;
    }
  }, [rawParam]);

  // Profile state
  const [profileData, setProfileData] = useState(null);
  const [profileLoading, setProfileLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [profileError, setProfileError] = useState('');
  const [profileRetry, setProfileRetry] = useState(0);
  const [isEditOpen, setIsEditOpen] = useState(false);
  const [editFavoritesOpen, setEditFavoritesOpen] = useState(false);

  // Active tab & filters
  const [activeTab, setActiveTab] = useState('logs');
  const [logFilter, setLogFilter] = useState('all');
  const [mediaFilter, setMediaFilter] = useState('all');

  // Tab data
  const [logItems, setLogItems] = useState([]);
  const [logsLoading, setLogsLoading] = useState(true);
  const [logsError, setLogsError] = useState('');

  const [diaryData, setDiaryData] = useState(null);
  const [diaryLoading, setDiaryLoading] = useState(false);
  const [diaryError, setDiaryError] = useState('');
  const [diaryYear, setDiaryYear] = useState(0);
  const [diaryLoadedKey, setDiaryLoadedKey] = useState('');
  const [diaryRetry, setDiaryRetry] = useState(0);

  const [reviewItems, setReviewItems] = useState([]);
  const [reviewsLoading, setReviewsLoading] = useState(false);
  const [reviewsError, setReviewsError] = useState('');
  const [likingIds, setLikingIds] = useState({});

  const [userLists, setUserLists] = useState([]);
  const [listsLoading, setListsLoading] = useState(false);
  const [listsError, setListsError] = useState('');

  const [statsData, setStatsData] = useState(null);
  const [statsLoading, setStatsLoading] = useState(false);
  const [statsError, setStatsError] = useState('');
  const [statsYear, setStatsYear] = useState(0);
  const [statsLoadedKey, setStatsLoadedKey] = useState('');
  const [statsRetry, setStatsRetry] = useState(0);

  // Reset user-scoped state cleanly when switching /u/[username]
  useEffect(() => {
    setProfileData(null);
    setIsEditOpen(false);
    setEditFavoritesOpen(false);
    setDiaryData(null);
    setDiaryLoading(false);
    setDiaryError('');
    setDiaryYear(0);
    setDiaryLoadedKey('');
    setDiaryRetry(0);
    setStatsData(null);
    setStatsLoading(false);
    setStatsError('');
    setStatsYear(0);
    setStatsLoadedKey('');
    setStatsRetry(0);
  }, [username]);

  // Load public profile
  useEffect(() => {
    if (!username) return;
    let active = true;

    setProfileLoading(true);
    setNotFound(false);
    setProfileError('');

    profile
      .get(username)
      .then((data) => {
        if (!active) return;
        setProfileData(data);
      })
      .catch((err) => {
        if (!active) return;
        if (err?.status === 404) {
          setNotFound(true);
        } else {
          setProfileError(err?.message || 'Gagal memuat profil pengguna.');
        }
      })
      .finally(() => {
        if (active) setProfileLoading(false);
      });

    return () => {
      active = false;
    };
  }, [username, profileRetry]);

  // Load Tab 1: Ditonton & Rating
  useEffect(() => {
    if (!profileData?.username || activeTab !== 'logs') return;
    let active = true;

    setLogsLoading(true);
    setLogsError('');

    profile
      .getLogs(profileData.username, {
        filter: logFilter,
        media_type: mediaFilter,
        sort: 'recent',
        limit: 36,
      })
      .then((data) => {
        if (!active) return;
        setLogItems(Array.isArray(data) ? data : []);
      })
      .catch((err) => {
        if (!active) return;
        setLogsError(err?.message || 'Gagal memuat daftar tontonan.');
      })
      .finally(() => {
        if (active) setLogsLoading(false);
      });

    return () => {
      active = false;
    };
  }, [profileData?.username, activeTab, logFilter, mediaFilter]);

  // Load Tab 2: Review
  useEffect(() => {
    if (!profileData?.username || activeTab !== 'reviews') return;
    let active = true;

    setReviewsLoading(true);
    setReviewsError('');

    profile
      .getLogs(profileData.username, {
        filter: 'reviews',
        limit: 24,
      })
      .then((data) => {
        if (!active) return;
        setReviewItems(Array.isArray(data) ? data : []);
      })
      .catch((err) => {
        if (!active) return;
        setReviewsError(err?.message || 'Gagal memuat review pengguna.');
      })
      .finally(() => {
        if (active) setReviewsLoading(false);
      });

    return () => {
      active = false;
    };
  }, [profileData?.username, activeTab]);

  // Load Tab 2: Diary (lazy-loaded when active or year changes)
  useEffect(() => {
    if (
      activeTab !== 'diary' ||
      !profileData?.username ||
      profileData.username.toLowerCase() !== username.toLowerCase()
    ) {
      return;
    }
    const targetKey = `${profileData.username}:${diaryYear}`;
    if (diaryLoadedKey === targetKey && !diaryError) return;

    let active = true;
    setDiaryLoading(true);
    setDiaryError('');

    profile
      .getDiary(
        profileData.username,
        diaryYear > 0 ? { year: diaryYear } : {}
      )
      .then((data) => {
        if (!active) return;
        setDiaryData(data);
        setDiaryLoadedKey(targetKey);
      })
      .catch((err) => {
        if (!active) return;
        setDiaryError(err?.message || 'Gagal memuat diary tontonan.');
      })
      .finally(() => {
        if (active) setDiaryLoading(false);
      });

    return () => {
      active = false;
    };
  }, [
    profileData?.username,
    username,
    activeTab,
    diaryYear,
    diaryLoadedKey,
    diaryError,
    diaryRetry,
  ]);

  // Load Tab 5: Statistik (lazy-loaded when active or year changes)
  useEffect(() => {
    if (
      activeTab !== 'stats' ||
      !profileData?.username ||
      profileData.username.toLowerCase() !== username.toLowerCase()
    ) {
      return;
    }
    const targetKey = `${profileData.username}:${statsYear}`;
    if (statsLoadedKey === targetKey && !statsError) return;

    let active = true;
    setStatsLoading(true);
    setStatsError('');

    profile
      .getStats(
        profileData.username,
        statsYear > 0 ? { year: statsYear } : {}
      )
      .then((data) => {
        if (!active) return;
        setStatsData(data);
        setStatsLoadedKey(targetKey);
      })
      .catch((err) => {
        if (!active) return;
        setStatsError(err?.message || 'Gagal memuat statistik tontonan.');
      })
      .finally(() => {
        if (active) setStatsLoading(false);
      });

    return () => {
      active = false;
    };
  }, [
    profileData?.username,
    username,
    activeTab,
    statsYear,
    statsLoadedKey,
    statsError,
    statsRetry,
  ]);

  // Load Tab 3: List
  useEffect(() => {
    if (!profileData?.username || activeTab !== 'lists') return;
    let active = true;

    setListsLoading(true);
    setListsError('');

    profile
      .getLists(profileData.username, { limit: 24 })
      .then((data) => {
        if (!active) return;
        setUserLists(Array.isArray(data) ? data : []);
      })
      .catch((err) => {
        if (!active) return;
        setListsError(err?.message || 'Gagal memuat list pengguna.');
      })
      .finally(() => {
        if (active) setListsLoading(false);
      });

    return () => {
      active = false;
    };
  }, [profileData?.username, activeTab]);

  // Load Tab 2: Diary (lazy-loaded when active or year changes)
  useEffect(() => {
    if (
      activeTab !== 'diary' ||
      !profileData?.username ||
      profileData.username.toLowerCase() !== username.toLowerCase()
    ) {
      return;
    }
    const targetKey = `${profileData.username}:${diaryYear}`;
    if (diaryLoadedKey === targetKey && !diaryError) return;

    let active = true;
    setDiaryLoading(true);
    setDiaryError('');

    profile
      .getDiary(
        profileData.username,
        diaryYear > 0 ? { year: diaryYear } : {}
      )
      .then((data) => {
        if (!active) return;
        setDiaryData(data);
        setDiaryLoadedKey(targetKey);
      })
      .catch((err) => {
        if (!active) return;
        setDiaryError(err?.message || 'Gagal memuat diary tontonan.');
      })
      .finally(() => {
        if (active) setDiaryLoading(false);
      });

    return () => {
      active = false;
    };
  }, [
    profileData?.username,
    username,
    activeTab,
    diaryYear,
    diaryLoadedKey,
    diaryError,
    diaryRetry,
  ]);

  // Load Tab 5: Statistik (lazy-loaded when active or year changes)
  useEffect(() => {
    if (
      activeTab !== 'stats' ||
      !profileData?.username ||
      profileData.username.toLowerCase() !== username.toLowerCase()
    ) {
      return;
    }
    const targetKey = `${profileData.username}:${statsYear}`;
    if (statsLoadedKey === targetKey && !statsError) return;

    let active = true;
    setStatsLoading(true);
    setStatsError('');

    profile
      .getStats(
        profileData.username,
        statsYear > 0 ? { year: statsYear } : {}
      )
      .then((data) => {
        if (!active) return;
        setStatsData(data);
        setStatsLoadedKey(targetKey);
      })
      .catch((err) => {
        if (!active) return;
        setStatsError(err?.message || 'Gagal memuat statistik tontonan.');
      })
      .finally(() => {
        if (active) setStatsLoading(false);
      });

    return () => {
      active = false;
    };
  }, [
    profileData?.username,
    username,
    activeTab,
    statsYear,
    statsLoadedKey,
    statsError,
    statsRetry,
  ]);

  const isOwner = Boolean(
    isAuthenticated &&
      user?.username &&
      profileData?.username &&
      user.username === profileData.username
  );

  const ratingCount = useMemo(() => {
    const buckets = profileData?.stats?.rating_histogram;
    if (!Array.isArray(buckets)) return 0;
    return buckets.reduce((sum, b) => sum + (Number(b?.count) || 0), 0);
  }, [profileData?.stats?.rating_histogram]);

  const handleProfileSaved = useCallback(
    async (updated) => {
      await refreshUser();
      setIsEditOpen(false);
      const nextUsername = updated?.username || profileData?.username;
      if (nextUsername && nextUsername !== profileData?.username) {
        router.push(`/u/${encodeURIComponent(nextUsername)}`);
      } else {
        setProfileData((prev) =>
          prev
            ? {
                ...prev,
                display_name: updated?.display_name ?? prev.display_name,
                username: nextUsername ?? prev.username,
                bio: updated?.bio ?? prev.bio,
              }
            : prev
        );
      }
    },
    [profileData?.username, refreshUser, router]
  );

  const handleToggleReviewLike = async (review) => {
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }
    if (!review?.id || likingIds[review.id]) return;

    const wasLiked = Boolean(review.liked_by_me);
    const prevCount = Number(review.like_count) || 0;
    const optimisticCount = Math.max(0, prevCount + (wasLiked ? -1 : 1));

    setLikingIds((prev) => ({ ...prev, [review.id]: true }));
    setReviewItems((prev) =>
      prev.map((item) =>
        item.id === review.id
          ? { ...item, liked_by_me: !wasLiked, like_count: optimisticCount }
          : item
      )
    );

    try {
      const res = wasLiked
        ? await logs.unlikeReview(review.id)
        : await logs.likeReview(review.id);
      if (res && typeof res.like_count === 'number') {
        setReviewItems((prev) =>
          prev.map((item) =>
            item.id === review.id
              ? {
                  ...item,
                  liked_by_me: !wasLiked,
                  like_count: res.like_count,
                }
              : item
          )
        );
      }
    } catch {
      // Revert on failure
      setReviewItems((prev) =>
        prev.map((item) =>
          item.id === review.id
            ? { ...item, liked_by_me: wasLiked, like_count: prevCount }
            : item
        )
      );
    } finally {
      setLikingIds((prev) => {
        const next = { ...prev };
        delete next[review.id];
        return next;
      });
    }
  };

  const displayName =
    profileData?.display_name || profileData?.username || 'Pengguna';
  const initials = getUserInitials(displayName);
  const joinedDate = formatRelativeDate(profileData?.created_at);
  const stats = profileData?.stats || {};

  const statItems = [
    { label: 'Ditonton', value: Number(stats.watched_count) || 0 },
    { label: 'Disukai', value: Number(stats.liked_count) || 0 },
    { label: 'Review', value: Number(stats.review_count) || 0 },
    { label: 'List', value: Number(stats.list_count) || 0 },
  ];

  return (
    <div className="min-h-screen bg-black text-white flex flex-col">
      <Navbar />

      <main className="flex-1 pt-24 pb-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          {profileLoading ? (
            <ProfilePageSkeleton />
          ) : notFound ? (
            <div className="max-w-md mx-auto py-24 text-center space-y-5">
              <div className="w-20 h-20 mx-auto rounded-full bg-[#14181c] border border-white/[0.08] flex items-center justify-center">
                <UserCircle
                  size={44}
                  weight="duotone"
                  className="text-zinc-600"
                  aria-hidden="true"
                />
              </div>
              <div className="space-y-1.5">
                <h1 className="text-xl font-bold text-white">
                  Pengguna tidak ditemukan
                </h1>
                <p className="text-sm text-zinc-400 leading-relaxed">
                  Profil <span className="text-zinc-200 font-medium">@{username}</span> tidak
                  tersedia atau username telah berubah.
                </p>
              </div>
              <Link
                href="/"
                className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[#e11d48] hover:bg-[#f43f5e] text-white text-sm font-semibold shadow-lg shadow-[#e11d48]/25 transition-colors"
              >
                <ArrowLeft size={16} weight="bold" aria-hidden="true" />
                Kembali ke Beranda
              </Link>
            </div>
          ) : profileError ? (
            <div className="max-w-md mx-auto py-24 text-center space-y-4">
              <p className="text-sm text-[#fda4af]">{profileError}</p>
              <button
                type="button"
                onClick={() => setProfileRetry((n) => n + 1)}
                className="px-5 py-2.5 rounded-xl bg-[#e11d48] hover:bg-[#f43f5e] text-white text-sm font-semibold transition-colors"
              >
                Coba Lagi
              </button>
            </div>
          ) : (
            <div className="space-y-8">
              {/* ── Profile Header Card ───────────────────────────────────── */}
              <section className="rounded-2xl bg-[#14181c]/90 border border-white/[0.08] p-6">
                <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-5">
                  <div className="flex items-start gap-4 sm:gap-5 min-w-0">
                    {/* Circular Initials Avatar */}
                    <div
                      aria-hidden="true"
                      className="w-20 h-20 sm:w-24 sm:h-24 rounded-full bg-gradient-to-br from-[#e11d48] via-[#be123c] to-zinc-900 border border-white/20 ring-4 ring-white/[0.05] flex items-center justify-center text-2xl sm:text-3xl font-black tracking-tight text-white shadow-xl shadow-black/60 shrink-0 select-none"
                    >
                      {initials}
                    </div>

                    {/* Identity & Bio */}
                    <div className="min-w-0 flex-1 space-y-1.5">
                      <div className="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
                        <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight text-white truncate">
                          {displayName}
                        </h1>
                        <span className="text-sm font-medium text-zinc-400">
                          @{profileData.username}
                        </span>
                      </div>

                      {profileData.bio && (
                        <p className="text-sm text-zinc-300 leading-relaxed max-w-2xl whitespace-pre-line break-words pt-0.5">
                          {profileData.bio}
                        </p>
                      )}

                      {joinedDate && (
                        <p className="inline-flex items-center gap-1.5 text-xs text-zinc-500 pt-1">
                          <CalendarBlank size={14} aria-hidden="true" />
                          <span>Bergabung sejak {joinedDate}</span>
                        </p>
                      )}
                    </div>
                  </div>

                  {/* Owner-only Edit Profil Button */}
                  {isOwner && (
                    <button
                      type="button"
                      onClick={() => setIsEditOpen(true)}
                      className="self-start inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-white/[0.06] hover:bg-[#e11d48] border border-white/[0.1] hover:border-[#e11d48] text-xs sm:text-sm font-semibold text-white transition-all duration-200 shrink-0"
                    >
                      <NotePencil size={16} weight="bold" aria-hidden="true" />
                      Edit Profil
                    </button>
                  )}
                </div>

                {/* ── Stats Strip + Compact RatingHistogram ───────────────── */}
                <div className="mt-6 pt-6 border-t border-white/[0.08] grid grid-cols-1 lg:grid-cols-12 gap-6 items-center">
                  <div className="lg:col-span-7 grid grid-cols-2 sm:grid-cols-4 divide-y sm:divide-y-0 sm:divide-x divide-white/[0.08] rounded-xl bg-[#090a0f]/70 border border-white/[0.06]">
                    {statItems.map((stat) => (
                      <div
                        key={stat.label}
                        className="px-4 py-3.5 text-center flex flex-col items-center justify-center"
                      >
                        <span className="text-xl sm:text-2xl font-extrabold tabular-nums text-white">
                          {stat.value}
                        </span>
                        <span className="mt-0.5 text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
                          {stat.label}
                        </span>
                      </div>
                    ))}
                  </div>

                  <div className="lg:col-span-5">
                    <RatingHistogram
                      buckets={stats.rating_histogram}
                      average={stats.average_rating}
                      count={ratingCount}
                      compact
                    />
                  </div>
                </div>
              </section>

              {/* ── Top 4 Favorites Showcase ──────────────────────────────── */}
              <FavoritesShowcase
                favorites={profileData.favorites || []}
                isOwner={isOwner}
                onEdit={() => setEditFavoritesOpen(true)}
              />

              {/* ── Tab Navigation ────────────────────────────────────────── */}
              <div
                role="tablist"
                aria-label="Bagian profil pengguna"
                className="flex items-center gap-1 sm:gap-2 border-b border-white/[0.08] overflow-x-auto"
              >
                {TABS.map(({ key, label, icon: Icon }) => {
                  const active = activeTab === key;
                  return (
                    <button
                      key={key}
                      type="button"
                      role="tab"
                      aria-selected={active}
                      onClick={() => setActiveTab(key)}
                      className={`relative inline-flex items-center gap-2 px-4 py-3 text-sm font-semibold whitespace-nowrap transition-colors ${
                        active
                          ? 'text-white'
                          : 'text-zinc-400 hover:text-zinc-200'
                      }`}
                    >
                      <Icon
                        size={16}
                        weight={active ? 'fill' : 'regular'}
                        className={active ? 'text-[#e11d48]' : 'text-zinc-500'}
                        aria-hidden="true"
                      />
                      <span>{label}</span>
                      {active && (
                        <span
                          aria-hidden="true"
                          className="absolute inset-x-0 -bottom-px h-0.5 bg-[#e11d48] rounded-full"
                        />
                      )}
                    </button>
                  );
                })}
              </div>

              {/* ── Tab 1: Ditonton & Rating ──────────────────────────────── */}
              {activeTab === 'logs' && (
                <section aria-label="Ditonton dan Rating" className="space-y-6">
                  {/* Filter Pills */}
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                    <div className="flex flex-wrap items-center gap-2">
                      {LOG_FILTERS.map((opt) => {
                        const active = logFilter === opt.key;
                        return (
                          <button
                            key={opt.key}
                            type="button"
                            onClick={() => setLogFilter(opt.key)}
                            className={`px-3.5 py-1.5 rounded-full text-xs font-semibold transition-all ${
                              active
                                ? 'bg-[#e11d48] text-white shadow-md shadow-[#e11d48]/30'
                                : 'bg-[#14181c] text-zinc-300 hover:text-white border border-white/[0.08] hover:border-white/[0.18]'
                            }`}
                          >
                            {opt.label}
                          </button>
                        );
                      })}
                    </div>

                    <div className="flex items-center gap-1.5 p-1 rounded-full bg-[#14181c] border border-white/[0.08] self-start sm:self-auto">
                      {MEDIA_FILTERS.map((opt) => {
                        const active = mediaFilter === opt.key;
                        return (
                          <button
                            key={opt.key}
                            type="button"
                            onClick={() => setMediaFilter(opt.key)}
                            className={`px-3 py-1 rounded-full text-xs font-semibold transition-colors ${
                              active
                                ? 'bg-white/[0.12] text-white'
                                : 'text-zinc-400 hover:text-white'
                            }`}
                          >
                            {opt.label}
                          </button>
                        );
                      })}
                    </div>
                  </div>

                  {logsLoading ? (
                    <PosterGridSkeleton />
                  ) : logsError ? (
                    <div className="rounded-xl bg-[#14181c]/90 border border-[#e11d48]/30 p-6 text-center text-sm text-[#fda4af]">
                      {logsError}
                    </div>
                  ) : logItems.length === 0 ? (
                    <div className="rounded-2xl bg-[#14181c]/60 border border-white/[0.06] py-16 px-4 text-center space-y-2">
                      <FilmSlate
                        size={36}
                        weight="duotone"
                        className="mx-auto text-zinc-600"
                        aria-hidden="true"
                      />
                      <p className="text-sm font-semibold text-zinc-200">
                        Belum ada judul pada filter ini
                      </p>
                      <p className="text-xs text-zinc-500">
                        {isOwner
                          ? 'Tandai film atau serial sebagai ditonton untuk mulai mengisi log kamu.'
                          : `@${profileData.username} belum mencatat judul untuk kategori ini.`}
                      </p>
                    </div>
                  ) : (
                    <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
                      {logItems.map((item) => {
                        const href = getMediaHref(
                          item.media_type,
                          item.media_slug
                        );
                        const hasRating =
                          item.rating !== null && item.rating !== undefined;

                        return (
                          <article
                            key={`${item.media_type}-${item.media_slug}-${item.id}`}
                            className="group flex flex-col"
                          >
                            <Link
                              href={href}
                              className="relative aspect-[2/3] rounded-xl overflow-hidden bg-[#14181c] border border-white/[0.08] group-hover:border-white/[0.22] shadow-lg shadow-black/50 transition-all duration-200"
                            >
                              {item.poster_url ? (
                                <Image
                                  src={item.poster_url}
                                  alt={item.title || 'Poster'}
                                  fill
                                  sizes="(max-width: 640px) 50vw, (max-width: 1024px) 25vw, 180px"
                                  className="object-cover transition-transform duration-300 group-hover:scale-105"
                                />
                              ) : (
                                <div className="w-full h-full flex items-center justify-center bg-[#090a0f]">
                                  <FilmSlate
                                    size={28}
                                    weight="duotone"
                                    className="text-zinc-700"
                                    aria-hidden="true"
                                  />
                                </div>
                              )}

                              {item.media_type === 'series' && (
                                <span className="absolute top-2 left-2 px-1.5 py-0.5 rounded-md bg-black/75 backdrop-blur-md border border-indigo-400/35 text-[9px] font-bold uppercase tracking-[0.1em] text-indigo-300">
                                  SERIAL TV
                                </span>
                              )}
                            </Link>

                            <div className="mt-2 space-y-1">
                              <Link
                                href={href}
                                className="block text-xs sm:text-sm font-semibold text-zinc-100 group-hover:text-[#fb7185] transition-colors line-clamp-1"
                              >
                                {item.title || item.media_slug}
                              </Link>

                              <div className="flex items-center gap-1.5 min-h-[18px]">
                                {hasRating && (
                                  <StarRating
                                    value={item.rating}
                                    size={12}
                                    readOnly
                                  />
                                )}
                                {item.liked && (
                                  <span
                                    className="inline-flex items-center text-[#fb7185]"
                                    title="Disukai"
                                    aria-label="Disukai"
                                  >
                                    <Heart
                                      size={12}
                                      weight="fill"
                                      aria-hidden="true"
                                    />
                                  </span>
                                )}
                                {!hasRating && !item.liked && (
                                  <span className="text-[11px] text-zinc-500">
                                    Ditonton
                                  </span>
                                )}
                              </div>
                            </div>
                          </article>
                        );
                      })}
                    </div>
                  )}
                </section>
              )}

              {/* ── Tab 2: Diary ──────────────────────────────────────────── */}
              {activeTab === 'diary' && (
                <ProfileDiaryTab
                  diary={diaryData}
                  loading={diaryLoading}
                  error={diaryError}
                  year={diaryYear}
                  onYearChange={setDiaryYear}
                  onRetry={() => {
                    setDiaryLoadedKey('');
                    setDiaryError('');
                    setDiaryRetry((n) => n + 1);
                  }}
                />
              )}

              {/* ── Tab 3: Review ─────────────────────────────────────────── */}
              {activeTab === 'reviews' && (
                <section aria-label="Review pengguna" className="space-y-4">
                  {reviewsLoading ? (
                    <ReviewsSkeleton />
                  ) : reviewsError ? (
                    <div className="rounded-xl bg-[#14181c]/90 border border-[#e11d48]/30 p-6 text-center text-sm text-[#fda4af]">
                      {reviewsError}
                    </div>
                  ) : reviewItems.length === 0 ? (
                    <div className="rounded-2xl bg-[#14181c]/60 border border-white/[0.06] py-16 px-4 text-center space-y-2">
                      <ChatText
                        size={36}
                        weight="duotone"
                        className="mx-auto text-zinc-600"
                        aria-hidden="true"
                      />
                      <p className="text-sm font-semibold text-zinc-200">
                        Belum ada review yang ditulis
                      </p>
                      <p className="text-xs text-zinc-500">
                        {isOwner
                          ? 'Tulis ulasan pertamamu di halaman detail film atau serial.'
                          : `@${profileData.username} belum menulis review apapun.`}
                      </p>
                    </div>
                  ) : (
                    <div className="space-y-4">
                      {reviewItems.map((review) => (
                        <ReviewCard
                          key={review.id}
                          review={review}
                          showMedia={true}
                          onToggleLike={handleToggleReviewLike}
                        />
                      ))}
                    </div>
                  )}
                </section>
              )}

              {/* ── Tab 3: List ───────────────────────────────────────────── */}
              {activeTab === 'lists' && (
                <section aria-label="List pengguna" className="space-y-4">
                  {listsLoading ? (
                    <ListsSkeleton />
                  ) : listsError ? (
                    <div className="rounded-xl bg-[#14181c]/90 border border-[#e11d48]/30 p-6 text-center text-sm text-[#fda4af]">
                      {listsError}
                    </div>
                  ) : userLists.length === 0 ? (
                    <div className="rounded-2xl bg-[#14181c]/60 border border-white/[0.06] py-16 px-4 text-center space-y-3">
                      <ListBullets
                        size={36}
                        weight="duotone"
                        className="mx-auto text-zinc-600"
                        aria-hidden="true"
                      />
                      <div className="space-y-1">
                        <p className="text-sm font-semibold text-zinc-200">
                          Belum ada list
                        </p>
                        <p className="text-xs text-zinc-500">
                          {isOwner
                            ? 'Buat list kurasi film dan serial favoritmu sekarang.'
                            : `@${profileData.username} belum membuat list publik.`}
                        </p>
                      </div>
                      {isOwner && (
                        <Link
                          href="/lists?tab=mine"
                          className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#e11d48] hover:bg-[#f43f5e] text-white text-xs font-semibold transition-colors"
                        >
                          Kelola List Saya
                        </Link>
                      )}
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
                      {userLists.map((list) => (
                        <ListCollageCard key={list.id} list={list} />
                      ))}
                    </div>
                  )}
                </section>
              )}

              {/* ── Tab 5: Statistik ──────────────────────────────────────── */}
              {activeTab === 'stats' && (
                <ProfileStatsTab
                  stats={statsData}
                  loading={statsLoading}
                  error={statsError}
                  year={statsYear}
                  onYearChange={setStatsYear}
                  onRetry={() => {
                    setStatsLoadedKey('');
                    setStatsError('');
                    setStatsRetry((n) => n + 1);
                  }}
                />
              )}
            </div>
          )}
        </div>
      </main>

      <Footer />

      <EditProfileModal
        isOpen={isEditOpen}
        onClose={() => setIsEditOpen(false)}
        initialProfile={profileData}
        onSaved={handleProfileSaved}
      />

      {isOwner && (
        <EditFavoritesModal
          isOpen={editFavoritesOpen}
          onClose={() => setEditFavoritesOpen(false)}
          initialFavorites={profileData.favorites || []}
          onSaved={(nextFavs) =>
            setProfileData((prev) =>
              prev
                ? {
                    ...prev,
                    favorites: Array.isArray(nextFavs) ? nextFavs : [],
                  }
                : prev
            )
          }
        />
      )}
    </div>
  );
}
