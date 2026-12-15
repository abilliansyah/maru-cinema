'use client';

import { Suspense, useCallback, useEffect, useState, useRef } from 'react';
import { useParams, useRouter, useSearchParams } from 'next/navigation';
import Image from 'next/image';
import Link from 'next/link';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import { history, logs, nobar, series, watchlist } from '@/lib/api';
import { formatPlaybackError } from '@/lib/playbackErrors';
import {
  classifyResolution,
  formatLevelMenuLabel,
  getSortedQualityLevels,
  pickHighestQualityLevelIndex,
} from '@/lib/hlsQuality';
import { genreNameToSlug } from '@/lib/catalogFilters';
import { hasValidTrailer } from '@/lib/youtube';
import { shareOrCopyLink } from '@/lib/shareLink';
import {
  AUTO_NEXT_SECONDS,
  AUTO_NEXT_STORAGE_KEY,
  buildEpisodeProgressMap,
  computeProgressPercent,
  findNextEpisode,
  shouldResumeFromPosition,
} from '@/lib/seriesPlayback';
import { useAuth } from '@/hooks/useAuth';
import { useToast } from '@/hooks/useToast';
import { usePlayerShortcuts } from '@/hooks/usePlayerShortcuts';
import MediaActionBar from '@/components/community/MediaActionBar';
import CommunityReviewsSection from '@/components/community/CommunityReviewsSection';
import AutoNextOverlay from '@/components/detail/AutoNextOverlay';
import CastCarousel from '@/components/detail/CastCarousel';
import TrailerModal from '@/components/detail/TrailerModal';
import RelatedMediaRow from '@/components/detail/RelatedMediaRow';
import Hls from 'hls.js';
import {
  Play,
  PlayCircle,
  Pause,
  Star,
  Calendar,
  Television,
  Clock,
  ArrowLeft,
  X,
  Gear,
  SpeakerHigh,
  SpeakerLow,
  SpeakerSlash,
  ArrowsOut,
  ArrowsIn,
  ArrowCounterClockwise,
  ArrowClockwise,
  Check,
  CheckCircle,
  PictureInPicture,
  BookmarkSimple,
  ShareNetwork,
  WarningCircle,
  Key,
  UsersThree,
} from '@phosphor-icons/react';

function SeriesDetailFallback() {
  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f]">
        <div className="relative w-full h-[400px] sm:h-[480px] bg-zinc-950 animate-pulse">
          <div className="absolute bottom-0 left-0 right-0 max-w-[1400px] mx-auto px-6 pb-10 flex gap-6 items-end">
            <div className="w-36 sm:w-44 aspect-[2/3] rounded bg-zinc-800 flex-shrink-0" />
            <div className="flex-1 space-y-3 pb-2">
              <div className="h-4 bg-zinc-800 rounded w-20" />
              <div className="h-8 bg-zinc-800 rounded w-64" />
              <div className="h-4 bg-zinc-800 rounded w-40" />
              <div className="h-4 bg-zinc-800 rounded w-80" />
              <div className="h-10 bg-zinc-800 rounded w-32 mt-2" />
            </div>
          </div>
        </div>
      </main>
    </>
  );
}

function SeriesDetailContent() {
  const params = useParams();
  const router = useRouter();
  const searchParams = useSearchParams();
  const slug = params.slug;
  const { isAuthenticated, loading: authLoading } = useAuth();
  const toast = useToast();

  const [seriesData, setSeriesData] = useState(null);
  const [tmdb, setTmdb] = useState(null);
  const [relatedSeries, setRelatedSeries] = useState([]);
  const [relatedLoading, setRelatedLoading] = useState(false);
  const [trailerModalOpen, setTrailerModalOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [activeSeason, setActiveSeason] = useState(1);
  const [inWatchlist, setInWatchlist] = useState(false);
  const [watchlistLoading, setWatchlistLoading] = useState(false);
  const [nobarLoading, setNobarLoading] = useState(false);

  const handleStartNobar = async () => {
    if (!isAuthenticated) {
      router.push(`/login?redirect=${encodeURIComponent(`/series/${slug}`)}`);
      return;
    }
    if (nobarLoading) return;
    setNobarLoading(true);
    try {
      const seasonNum =
        activeEpisode?.seasonNumber ||
        (hasResumeTarget ? lastWatched?.season_number : null) ||
        activeSeason ||
        1;
      const episodeNum =
        activeEpisode?.episodeNumber ||
        (hasResumeTarget ? lastWatched?.episode_number : null) ||
        1;
      const snap = await nobar.createRoom({
        media_type: 'series',
        media_slug: slug,
        season_number: seasonNum,
        episode_number: episodeNum,
      });
      if (snap?.state?.code) {
        router.push(`/nobar/${snap.state.code}`);
      }
    } catch (err) {
      toast.error(err?.message || 'Gagal membuat ruang nobar.');
    } finally {
      setNobarLoading(false);
    }
  };
  const [communityStats, setCommunityStats] = useState(null);
  const [communityRefreshKey, setCommunityRefreshKey] = useState(0);
  const [logModalOpen, setLogModalOpen] = useState(false);
  const [seriesProgress, setSeriesProgress] = useState(null);
  const [seriesProgressLoaded, setSeriesProgressLoaded] = useState(false);
  const [seriesProgressSlug, setSeriesProgressSlug] = useState(null);
  const [autoNextEnabled, setAutoNextEnabled] = useState(true);
  const [autoNextState, setAutoNextState] = useState({
    visible: false,
    nextEpisode: null,
    isSeriesFinale: false,
    countdown: AUTO_NEXT_SECONDS,
    loadingNext: false,
  });

  const pendingResumeRef = useRef(0);
  const lastSavedAtRef = useRef(0);
  const deepLinkHandledRef = useRef(false);
  const activeEpisodeRef = useRef(null);
  const seriesDataRef = useRef(null);
  const currentTimeRef = useRef(0);
  const durationRef = useRef(0);
  const autoNextTimerRef = useRef(null);
  const autoNextEpochRef = useRef(0);
  const episodeProgressMapRef = useRef({});
  const isAuthenticatedRef = useRef(isAuthenticated);
  const slugRef = useRef(slug);
  const isMountedRef = useRef(true);

  const fetchCommunityStats = useCallback(async () => {
    if (!slug) return;
    try {
      const stats = await logs.getCommunity('series', slug);
      setCommunityStats(stats);
    } catch {
      // Community stats are non-blocking for series detail rendering
    }
  }, [slug]);

  const refreshCommunity = useCallback(async () => {
    await fetchCommunityStats();
    setCommunityRefreshKey((k) => k + 1);
  }, [fetchCommunityStats]);

  // Playback state
  const [activeEpisode, setActiveEpisode] = useState(null); // { seasonNumber, episodeNumber, name, stillPath }
  const [streamURL, setStreamURL] = useState(null);
  const [subtitles, setSubtitles] = useState([]);
  const [selectedSubtitle, setSelectedSubtitle] = useState('id'); // 'id' | 'off'
  const [activeSubtitleText, setActiveSubtitleText] = useState('');
  const [showSubtitleMenu, setShowSubtitleMenu] = useState(false);
  const [playerLoading, setPlayerLoading] = useState(false);
  const [playerError, setPlayerError] = useState(null);

  // Video Player Controls
  const videoRef = useRef(null);
  const hlsRef = useRef(null);
  const playerContainerRef = useRef(null);
  const controlsTimeoutRef = useRef(null);

  const [playing, setPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [bufferedEnd, setBufferedEnd] = useState(0);
  const [volume, setVolume] = useState(1);
  const [muted, setMuted] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [playbackRate, setPlaybackRate] = useState(1);
  const [showControls, setShowControls] = useState(true);
  const [showSettings, setShowSettings] = useState(false);
  const [settingsTab, setSettingsTab] = useState('main');
  const [levels, setLevels] = useState([]);
  const [currentLevel, setCurrentLevel] = useState(-1);
  const [activeResolution, setActiveResolution] = useState(null);
  const [skipFeedback, setSkipFeedback] = useState(null);

  const episodeProgressMap = buildEpisodeProgressMap(seriesProgress?.episodes);
  episodeProgressMapRef.current = episodeProgressMap;
  activeEpisodeRef.current = activeEpisode;
  seriesDataRef.current = seriesData;
  durationRef.current = duration;
  isAuthenticatedRef.current = isAuthenticated;
  slugRef.current = slug;

  const clearAutoNextTimer = useCallback(() => {
    if (autoNextTimerRef.current) {
      clearInterval(autoNextTimerRef.current);
      autoNextTimerRef.current = null;
    }
  }, []);

  const saveEpisodeProgress = useCallback(({ force = false, overrideSeconds = null } = {}) => {
    if (!isAuthenticatedRef.current) return;
    const ep = activeEpisodeRef.current;
    const video = videoRef.current;
    const data = seriesDataRef.current;
    if (!ep || !data) return;

    const rawDuration =
      video && Number.isFinite(video.duration) && video.duration > 0
        ? video.duration
        : durationRef.current;
    if (!Number.isFinite(rawDuration) || rawDuration <= 0) return;

    const dur = Math.round(rawDuration);
    const rawCurrentTime =
      video && Number.isFinite(video.currentTime) && video.currentTime > 0
        ? video.currentTime
        : currentTimeRef.current;
    const seconds =
      overrideSeconds != null
        ? Math.round(overrideSeconds)
        : Math.floor(rawCurrentTime || 0);

    if (overrideSeconds == null && seconds < 5) return;

    const now = Date.now();
    if (!force && now - lastSavedAtRef.current < 10000) return;
    lastSavedAtRef.current = now;

    const mediaSlug = data.slug || slugRef.current;
    history
      .record({
        media_type: 'series',
        media_slug: mediaSlug,
        title: data.title,
        poster_url: data.poster_path || '',
        progress_seconds: seconds,
        duration_seconds: dur,
        season_number: ep.seasonNumber,
        episode_number: ep.episodeNumber,
      })
      .catch(() => {});

    if (!isMountedRef.current) return;
    setSeriesProgress((prev) => {
      const prevEpisodes = Array.isArray(prev?.episodes) ? prev.episodes : [];
      const idx = prevEpisodes.findIndex(
        (item) =>
          item.season_number === ep.seasonNumber &&
          item.episode_number === ep.episodeNumber
      );
      const prevCompleted = idx >= 0 ? Boolean(prevEpisodes[idx].completed) : false;
      const completed = prevCompleted || (dur > 0 && seconds * 100 >= dur * 90);
      const updatedEntry = {
        ...(idx >= 0 ? prevEpisodes[idx] : {}),
        season_number: ep.seasonNumber,
        episode_number: ep.episodeNumber,
        progress_seconds: seconds,
        duration_seconds: dur,
        completed,
      };
      const nextEpisodes =
        idx >= 0
          ? prevEpisodes.map((item, i) => (i === idx ? updatedEntry : item))
          : [...prevEpisodes, updatedEntry];

      return {
        ...(prev || {}),
        last_watched: {
          season_number: ep.seasonNumber,
          episode_number: ep.episodeNumber,
          progress_seconds: seconds,
          duration_seconds: dur,
        },
        episodes: nextEpisodes,
      };
    });
  }, []);

  useEffect(() => {
    isMountedRef.current = true;
    try {
      const saved = window.localStorage.getItem(AUTO_NEXT_STORAGE_KEY);
      if (saved === 'false') {
        setAutoNextEnabled(false);
      } else {
        setAutoNextEnabled(true);
      }
    } catch {
      // Ignore storage access errors
    }
    return () => {
      isMountedRef.current = false;
      autoNextEpochRef.current += 1;
      clearAutoNextTimer();
      saveEpisodeProgress({ force: true });
    };
  }, [clearAutoNextTimer, saveEpisodeProgress]);

  const toggleAutoNext = () => {
    const next = !autoNextEnabled;
    setAutoNextEnabled(next);
    try {
      window.localStorage.setItem(AUTO_NEXT_STORAGE_KEY, String(next));
    } catch {
      // Ignore storage access errors
    }
    if (!next) {
      autoNextEpochRef.current += 1;
      clearAutoNextTimer();
      setAutoNextState((prev) =>
        prev.visible ? { ...prev, countdown: 0, loadingNext: false } : prev
      );
    }
  };

  useEffect(() => {
    if (!slug) return;
    let active = true;
    setLoading(true);
    setError('');
    setSeriesData(null);
    setTmdb(null);
    setRelatedSeries([]);
    setTrailerModalOpen(false);
    setRelatedLoading(true);
    setActiveEpisode(null);
    setStreamURL(null);
    setSubtitles([]);
    setActiveSubtitleText('');
    setPlayerLoading(false);
    setPlayerError('');
    setCommunityStats(null);
    setLogModalOpen(false);
    setSeriesProgress(null);
    setSeriesProgressLoaded(false);
    setSeriesProgressSlug(null);
    autoNextEpochRef.current += 1;
    clearAutoNextTimer();
    setAutoNextState({
      visible: false,
      nextEpisode: null,
      isSeriesFinale: false,
      countdown: AUTO_NEXT_SECONDS,
      loadingNext: false,
    });
    currentTimeRef.current = 0;
    durationRef.current = 0;
    pendingResumeRef.current = 0;
    lastSavedAtRef.current = 0;
    deepLinkHandledRef.current = false;

    series.getBySlug(slug)
      .then((data) => {
        if (!active) return;
        setSeriesData(data);
        if (data.seasons && data.seasons.length > 0) {
          setActiveSeason(data.seasons[0].season_number || 1);
        }
        if (data?.title) {
          fetch(`/api/tmdb?title=${encodeURIComponent(data.title)}&year=${data.first_air_year || ''}&type=series`)
            .then((r) => (r.ok ? r.json() : null))
            .then((t) => {
              if (active && t) setTmdb(t);
            })
            .catch(() => {});
        }
      })
      .catch((err) => {
        if (active) setError(err.message || 'Gagal memuat detail series');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    series.related(slug, 12)
      .then((items) => {
        if (active) setRelatedSeries(Array.isArray(items) ? items : []);
      })
      .catch(() => {
        if (active) setRelatedSeries([]);
      })
      .finally(() => {
        if (active) setRelatedLoading(false);
      });

    return () => { active = false; };
  }, [slug, clearAutoNextTimer]);

  useEffect(() => {
    if (!isAuthenticated || !slug) {
      setInWatchlist(false);
      return;
    }
    let active = true;
    watchlist.listSeries()
      .then((list) => {
        if (active && Array.isArray(list)) {
          setInWatchlist(list.some((s) => s.slug === slug));
        }
      })
      .catch(() => {});
    return () => { active = false; };
  }, [isAuthenticated, slug]);

  useEffect(() => {
    if (slug) {
      fetchCommunityStats();
    }
  }, [slug, isAuthenticated, fetchCommunityStats]);

  useEffect(() => {
    if (authLoading) return;
    if (!isAuthenticated || !slug) {
      setSeriesProgress(null);
      setSeriesProgressLoaded(true);
      setSeriesProgressSlug(slug || null);
      return;
    }
    let active = true;
    setSeriesProgressLoaded(false);
    setSeriesProgressSlug(null);
    history
      .getSeriesProgress(slug)
      .then((data) => {
        if (active) setSeriesProgress(data || null);
      })
      .catch(() => {
        if (active) setSeriesProgress(null);
      })
      .finally(() => {
        if (active) {
          setSeriesProgressLoaded(true);
          setSeriesProgressSlug(slug);
        }
      });
    return () => {
      active = false;
    };
  }, [isAuthenticated, authLoading, slug]);

  const handleWatchlistToggle = async () => {
    if (!isAuthenticated) {
      router.push(`/login?redirect=/series/${slug}`);
      return;
    }
    try {
      setWatchlistLoading(true);
      if (inWatchlist) {
        await watchlist.removeSeries(slug);
        setInWatchlist(false);
        toast.info('Dihapus dari Daftar.');
      } else {
        await watchlist.addSeries(slug);
        setInWatchlist(true);
        toast.success('Ditambahkan ke Daftar.');
      }
    } catch (err) {
      console.error('Failed to toggle series watchlist:', err);
      toast.error('Gagal memperbarui Daftar.');
    } finally {
      setWatchlistLoading(false);
    }
  };

  const ensureSeasonEpisodes = useCallback(
    async (seasonNum) => {
      setActiveSeason(seasonNum);
      const existing = seriesDataRef.current?.seasons?.find(
        (s) => s.season_number === seasonNum
      );
      if (existing?.episodes && existing.episodes.length > 0) {
        return existing.episodes;
      }
      try {
        const eps = await series.getSeasonEpisodes(slug, seasonNum);
        if (eps && eps.length > 0) {
          setSeriesData((prev) => {
            if (!prev) return prev;
            return {
              ...prev,
              seasons: prev.seasons.map((s) =>
                s.season_number === seasonNum ? { ...s, episodes: eps } : s
              ),
            };
          });
          return eps;
        }
      } catch (err) {
        console.error('Failed to load season episodes:', err);
      }
      return [];
    },
    [slug]
  );

  // Handle Season Change with on-demand episode fetch
  const handleSelectSeason = async (seasonNum) => {
    await ensureSeasonEpisodes(seasonNum);
  };

  // Apply Subtitle Mode with Custom Overlay
  const applySubtitleMode = (lang) => {
    if (!videoRef.current) return;
    const tracks = videoRef.current.textTracks;
    if (!tracks || tracks.length === 0) {
      setActiveSubtitleText('');
      return;
    }

    let matchedTrack = null;

    for (let i = 0; i < tracks.length; i++) {
      const track = tracks[i];
      if (lang === 'off') {
        track.mode = 'disabled';
        track.oncuechange = null;
      } else {
        const isMatch =
          track.language === lang ||
          (track.label && track.label.toLowerCase().includes(lang.toLowerCase())) ||
          (lang === 'id' && (track.language === 'ind' || (track.label && track.label.toLowerCase().includes('indo'))));
        if (isMatch) {
          matchedTrack = track;
          track.mode = 'hidden';
          const updateCues = () => {
            const cues = track.activeCues;
            if (cues && cues.length > 0) {
              const texts = [];
              for (let c = 0; c < cues.length; c++) {
                if (cues[c].text) texts.push(cues[c].text);
              }
              setActiveSubtitleText(texts.join('\n'));
            } else {
              setActiveSubtitleText('');
            }
          };
          updateCues();
          track.oncuechange = updateCues;
        } else {
          track.mode = 'disabled';
          track.oncuechange = null;
        }
      }
    }

    if (lang === 'off' || !matchedTrack) {
      setActiveSubtitleText('');
    }
  };

  const handleSubtitleChange = (lang) => {
    setSelectedSubtitle(lang);
    applySubtitleMode(lang);
    setShowSubtitleMenu(false);
  };

  // Handle Play Episode
  const handlePlayEpisode = useCallback(
    async (snNum, epNum, epData) => {
      if (!isAuthenticatedRef.current) {
        router.push(`/login?redirect=/series/${slug}`);
        return;
      }

      if (activeEpisodeRef.current) {
        saveEpisodeProgress({ force: true });
      }

      autoNextEpochRef.current += 1;
      clearAutoNextTimer();
      setAutoNextState({
        visible: false,
        nextEpisode: null,
        isSeriesFinale: false,
        countdown: AUTO_NEXT_SECONDS,
        loadingNext: false,
      });

      const saved = episodeProgressMapRef.current[`${snNum}:${epNum}`];
      if (
        saved &&
        shouldResumeFromPosition(saved.progress_seconds, saved.duration_seconds)
      ) {
        pendingResumeRef.current = Math.floor(saved.progress_seconds);
      } else {
        pendingResumeRef.current = 0;
      }
      currentTimeRef.current = 0;
      durationRef.current = 0;
      setCurrentTime(0);
      setDuration(0);
      lastSavedAtRef.current = 0;

      setActiveEpisode({
        seasonNumber: snNum,
        episodeNumber: epNum,
        name: epData?.name || `Episode ${epNum}`,
        stillPath: epData?.still_path || '',
      });
      setStreamURL(null);
      setLevels([]);
      setCurrentLevel(-1);
      setActiveResolution(null);
      setPlaybackRate(1);
      if (videoRef.current) {
        videoRef.current.playbackRate = 1;
      }
      setShowSettings(false);
      setSettingsTab('main');
      setShowSubtitleMenu(false);
      setPlayerLoading(true);
      setPlayerError(null);

      // Scroll to player container
      if (playerContainerRef.current) {
        playerContainerRef.current.scrollIntoView({ behavior: 'smooth' });
      }

      try {
        const res = await series.getEpisodeStream(slug, snNum, epNum);
        if (res && res.url) {
          setStreamURL(res.url);
          const rawSubs = res.subtitles || [];
          setSubtitles(rawSubs);
          const hasIndo = rawSubs.some(
            (s) => s.lang === 'id' || s.label?.toLowerCase().includes('indo') || s.default
          );
          if (hasIndo) {
            setSelectedSubtitle('id');
          } else if (rawSubs.length > 0) {
            setSelectedSubtitle(rawSubs[0].lang || 'id');
          } else {
            setSelectedSubtitle('off');
          }
        } else {
          setPlayerError({
            title: 'Episode Belum Tersedia',
            message: 'Stream URL untuk episode ini belum tersedia.',
            isSessionExpired: false,
            canRetry: true,
          });
        }
      } catch (err) {
        setPlayerError(formatPlaybackError(err, 'series'));
      } finally {
        setPlayerLoading(false);
      }
    },
    [clearAutoNextTimer, router, saveEpisodeProgress, slug]
  );

  const handleContinueWatching = async () => {
    const lastWatched = seriesProgress?.last_watched;
    if (lastWatched?.season_number > 0 && lastWatched?.episode_number > 0) {
      const eps = await ensureSeasonEpisodes(lastWatched.season_number);
      const epObj =
        eps.find((ep) => ep.episode_number === lastWatched.episode_number) ||
        { episode_number: lastWatched.episode_number };
      await handlePlayEpisode(
        lastWatched.season_number,
        lastWatched.episode_number,
        epObj
      );
      return;
    }
    const currentSeasonData =
      seriesData?.seasons?.find((s) => s.season_number === activeSeason) ||
      seriesData?.seasons?.[0];
    const firstEp = currentSeasonData?.episodes?.[0];
    if (firstEp) {
      await handlePlayEpisode(
        activeSeason,
        firstEp.episode_number || 1,
        firstEp
      );
    }
  };

  useEffect(() => {
    if (
      !seriesData ||
      seriesData.slug !== slug ||
      authLoading ||
      !seriesProgressLoaded ||
      (isAuthenticated && seriesProgressSlug !== slug) ||
      deepLinkHandledRef.current
    ) {
      return;
    }
    const rawSeason = searchParams.get('season');
    const rawEpisode = searchParams.get('episode');
    if (!rawSeason || !rawEpisode) return;

    const seasonNum = Number.parseInt(rawSeason, 10);
    const episodeNum = Number.parseInt(rawEpisode, 10);
    if (!Number.isInteger(seasonNum) || seasonNum <= 0 || !Number.isInteger(episodeNum) || episodeNum <= 0) {
      return;
    }

    deepLinkHandledRef.current = true;
    const shouldAutoplay = searchParams.get('autoplay') === '1';

    let active = true;
    ensureSeasonEpisodes(seasonNum).then((eps) => {
      if (!active) return;
      if (shouldAutoplay && isAuthenticatedRef.current) {
        const epObj =
          eps.find((ep) => ep.episode_number === episodeNum) ||
          { episode_number: episodeNum };
        handlePlayEpisode(seasonNum, episodeNum, epObj);
      }
    });

    return () => {
      active = false;
    };
  }, [
    slug,
    seriesData,
    authLoading,
    isAuthenticated,
    seriesProgressLoaded,
    seriesProgressSlug,
    searchParams,
    ensureSeasonEpisodes,
    handlePlayEpisode,
  ]);

  // HLS.js Setup — satu-satunya tempat init, dipanggil via useEffect([streamURL])
  // Video selalu di-render (tidak conditional), jadi videoRef.current TIDAK pernah null
  useEffect(() => {
    if (!streamURL || !videoRef.current) return;
    const video = videoRef.current;

    // Destroy instance HLS lama jika ada
    if (hlsRef.current) {
      hlsRef.current.destroy();
      hlsRef.current = null;
    }

    const isHls = streamURL.includes('.m3u8') || streamURL.includes('majorplay.net') || streamURL.includes('config-');

    if (isHls && Hls.isSupported()) {
      // Ekstrak token dari URL untuk diteruskan ke semua segment/data request
      let tokenQuery = '';
      try {
        const parsed = new URL(streamURL);
        tokenQuery = parsed.search.replace(/^\?/, '');
      } catch (e) {}

      // Custom loader: tambahkan token ke setiap request HLS
      class MajorplayHlsLoader extends Hls.DefaultConfig.loader {
        load(context, config, callbacks) {
          if (tokenQuery && context && context.url && !context.url.includes('t=')) {
            context.url += (context.url.includes('?') ? '&' : '?') + tokenQuery;
          }
          super.load(context, config, callbacks);
        }
      }

      const hls = new Hls({
        loader: MajorplayHlsLoader,
        enableWorker: true,
        lowLatencyMode: false,
        abrEwmaDefaultEstimate: 50000000,
        startLevel: -1,
        capLevelToPlayerSize: false,
        maxBufferLength: 60,
        maxMaxBufferLength: 120,
      });
      hlsRef.current = hls;

      hls.loadSource(streamURL);
      hls.attachMedia(video);

      hls.on(Hls.Events.MANIFEST_PARSED, (event, data) => {
        const foundLevels = data.levels || [];
        setLevels(foundLevels);
        const maxLevel = pickHighestQualityLevelIndex(foundLevels);
        if (maxLevel >= 0) {
          hls.currentLevel = maxLevel;
          hls.loadLevel = maxLevel;
          setCurrentLevel(maxLevel);
          const highestLvl = foundLevels[maxLevel];
          if (highestLvl && (highestLvl.width > 0 || highestLvl.height > 0)) {
            setActiveResolution({
              width: highestLvl.width || 0,
              height: highestLvl.height || 0,
            });
          }
        }
        video.play().catch(() => {});
      });

      hls.on(Hls.Events.LEVEL_SWITCHED, (event, data) => {
        const lvl = hls.levels[data.level];
        if (lvl && (lvl.width > 0 || lvl.height > 0)) {
          setActiveResolution({
            width: lvl.width || 0,
            height: lvl.height || 0,
          });
        }
      });

      hls.on(Hls.Events.ERROR, (event, data) => {
        if (data.fatal) {
          switch (data.type) {
            case Hls.ErrorTypes.NETWORK_ERROR:
              hls.startLoad();
              break;
            case Hls.ErrorTypes.MEDIA_ERROR:
              hls.recoverMediaError();
              break;
            default:
              setPlayerError('Gagal memuat stream. Silakan coba lagi.');
              hls.destroy();
              break;
          }
        }
      });
    } else if (video.canPlayType('application/vnd.apple.mpegurl') || !isHls) {
      video.src = streamURL;
      video.load();
      video.addEventListener('loadedmetadata', () => {
        video.play().catch(() => {});
      }, { once: true });
    }

    return () => {
      if (hlsRef.current) {
        hlsRef.current.destroy();
        hlsRef.current = null;
      } else {
        video.pause();
        video.removeAttribute('src');
        video.load();
      }
      setPlaying(false);
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [streamURL]);

  // Video time & buffer tracking
  const handleTimeUpdate = () => {
    if (!videoRef.current) return;
    const v = videoRef.current;
    currentTimeRef.current = v.currentTime;
    setCurrentTime(v.currentTime);

    // Sync active subtitle text
    if (selectedSubtitle !== 'off') {
      const tracks = v.textTracks;
      if (tracks) {
        for (let i = 0; i < tracks.length; i++) {
          if (tracks[i].mode === 'hidden' && tracks[i].activeCues) {
            const cues = tracks[i].activeCues;
            if (cues.length > 0) {
              const texts = [];
              for (let c = 0; c < cues.length; c++) {
                if (cues[c].text) texts.push(cues[c].text);
              }
              const joined = texts.join('\n');
              setActiveSubtitleText((prev) => (prev !== joined ? joined : prev));
            } else {
              setActiveSubtitleText((prev) => (prev !== '' ? '' : prev));
            }
            break;
          }
        }
      }
    }

    if (v.buffered.length > 0) {
      setBufferedEnd(v.buffered.end(v.buffered.length - 1));
    }

    saveEpisodeProgress();
  };

  const handleLoadedMetadata = () => {
    if (!videoRef.current) return;
    const dur = videoRef.current.duration || 0;
    setDuration(dur);
    durationRef.current = dur;

    if (
      pendingResumeRef.current > 0 &&
      dur > 2 &&
      pendingResumeRef.current < dur - 2
    ) {
      videoRef.current.currentTime = pendingResumeRef.current;
      pendingResumeRef.current = 0;
    }

    if (videoRef.current.videoWidth || videoRef.current.videoHeight) {
      setActiveResolution({
        width: videoRef.current.videoWidth || 0,
        height: videoRef.current.videoHeight || 0,
      });
    }
    setTimeout(() => {
      applySubtitleMode(selectedSubtitle);
    }, 300);
  };

  const handlePlayNextEpisode = async (targetNext) => {
    const nextEp = targetNext || autoNextState.nextEpisode;
    if (!nextEp) return;
    clearAutoNextTimer();
    const requestEpoch = ++autoNextEpochRef.current;

    let episodeObj = nextEp.episode;
    if (nextEp.needsSeasonFetch) {
      setAutoNextState((prev) => ({ ...prev, loadingNext: true }));
      const fetched = await ensureSeasonEpisodes(nextEp.seasonNumber);
      if (!isMountedRef.current || autoNextEpochRef.current !== requestEpoch) {
        return;
      }
      episodeObj =
        fetched.find((ep) => ep.episode_number === nextEp.episodeNumber) ||
        fetched[0] ||
        { episode_number: nextEp.episodeNumber };
    } else {
      setActiveSeason(nextEp.seasonNumber);
    }

    if (!isMountedRef.current || autoNextEpochRef.current !== requestEpoch) {
      return;
    }

    setAutoNextState({
      visible: false,
      nextEpisode: null,
      isSeriesFinale: false,
      countdown: AUTO_NEXT_SECONDS,
      loadingNext: false,
    });

    await handlePlayEpisode(
      nextEp.seasonNumber,
      episodeObj?.episode_number || nextEp.episodeNumber,
      episodeObj
    );
  };

  const handleCancelAutoNext = () => {
    autoNextEpochRef.current += 1;
    clearAutoNextTimer();
    setAutoNextState((prev) =>
      prev.visible || prev.loadingNext
        ? {
            visible: false,
            nextEpisode: null,
            isSeriesFinale: false,
            countdown: AUTO_NEXT_SECONDS,
            loadingNext: false,
          }
        : prev
    );
  };

  const handleEpisodeEnded = () => {
    setPlaying(false);
    const finalDuration = Math.round(videoRef.current?.duration || durationRef.current || 0);
    saveEpisodeProgress({ force: true, overrideSeconds: finalDuration });

    const ep = activeEpisodeRef.current;
    if (!ep) return;

    const nextEp = findNextEpisode(
      seriesDataRef.current?.seasons,
      ep.seasonNumber,
      ep.episodeNumber
    );

    clearAutoNextTimer();
    if (!nextEp) {
      setAutoNextState({
        visible: true,
        nextEpisode: null,
        isSeriesFinale: true,
        countdown: 0,
        loadingNext: false,
      });
      return;
    }

    setAutoNextState({
      visible: true,
      nextEpisode: nextEp,
      isSeriesFinale: false,
      countdown: AUTO_NEXT_SECONDS,
      loadingNext: false,
    });

    if (autoNextEnabled) {
      let remaining = AUTO_NEXT_SECONDS;
      autoNextTimerRef.current = setInterval(() => {
        remaining -= 1;
        if (remaining <= 0) {
          clearAutoNextTimer();
          setAutoNextState((prev) => ({ ...prev, countdown: 0 }));
          handlePlayNextEpisode(nextEp);
        } else {
          setAutoNextState((prev) => ({ ...prev, countdown: remaining }));
        }
      }, 1000);
    }
  };

  const togglePlay = () => {
    if (!videoRef.current) return;
    if (playing) {
      videoRef.current.pause();
    } else {
      videoRef.current.play().catch(() => {});
    }
    setPlaying(!playing);
  };

  const handleSkip = (seconds) => {
    if (!videoRef.current) return;
    const v = videoRef.current;
    v.currentTime = Math.max(0, Math.min(v.duration || 0, v.currentTime + seconds));
    setSkipFeedback({
      text: seconds > 0 ? `+${seconds}s` : `${seconds}s`,
      key: Date.now(),
    });
    setTimeout(() => setSkipFeedback(null), 900);
  };

  const handleSeek = (e) => {
    if (!videoRef.current || !duration) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const pos = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
    videoRef.current.currentTime = pos * duration;
  };

  const handleVolumeChange = (newVol) => {
    if (!videoRef.current) return;
    videoRef.current.volume = newVol;
    setVolume(newVol);
    setMuted(newVol === 0);
  };

  const toggleMute = () => {
    if (!videoRef.current) return;
    const next = !muted;
    videoRef.current.muted = next;
    setMuted(next);
  };

  const toggleFullscreen = () => {
    if (!playerContainerRef.current) return;
    if (!document.fullscreenElement) {
      playerContainerRef.current.requestFullscreen().catch(() => {});
      setFullscreen(true);
    } else {
      document.exitFullscreen().catch(() => {});
      setFullscreen(false);
    }
  };

  usePlayerShortcuts({
    enabled: Boolean(activeEpisode && streamURL),
    skipSeconds: 5,
    onTogglePlay: togglePlay,
    onSeek: handleSkip,
    onToggleMute: toggleMute,
    onToggleFullscreen: toggleFullscreen,
    onAdjustVolume: (delta) => {
      if (!videoRef.current) return;
      const next = Math.max(0, Math.min(1, videoRef.current.volume + delta));
      videoRef.current.volume = next;
      if (delta > 0) videoRef.current.muted = false;
      setVolume(next);
      setMuted(next === 0);
    },
  });

  const handleQualityChange = (levelIdx) => {
    if (hlsRef.current) {
      hlsRef.current.currentLevel = levelIdx;
      setCurrentLevel(levelIdx);
    }
    setShowSettings(false);
    setSettingsTab('main');
  };

  const handleSpeedChange = (rate) => {
    if (videoRef.current) {
      videoRef.current.playbackRate = rate;
      setPlaybackRate(rate);
    }
    setShowSettings(false);
    setSettingsTab('main');
  };

  const togglePiP = async () => {
    if (!videoRef.current) return;
    try {
      if (document.pictureInPictureElement) {
        await document.exitPictureInPicture();
      } else if (document.pictureInPictureEnabled) {
        await videoRef.current.requestPictureInPicture();
      }
    } catch (err) {
      console.warn('PiP error:', err);
    }
  };

  const formatTime = (secs) => {
    if (!secs || isNaN(secs)) return '00:00';
    const h = Math.floor(secs / 3600);
    const m = Math.floor((secs % 3600) / 60);
    const s = Math.floor(secs % 60);
    if (h > 0) {
      return `${h}:${m < 10 ? '0' : ''}${m}:${s < 10 ? '0' : ''}${s}`;
    }
    return `${m < 10 ? '0' : ''}${m}:${s < 10 ? '0' : ''}${s}`;
  };

  if (loading) {
    return <SeriesDetailFallback />;
  }

  if (error || !seriesData) {
    return (
      <>
        <Navbar />
        <main className="min-h-screen bg-[#0b0c0f] flex items-center justify-center px-4">
          <div className="text-center max-w-md">
            <Television weight="thin" className="w-16 h-16 text-zinc-500 mx-auto mb-3" />
            <h1 className="text-xl font-bold text-white mb-2">Series Tidak Ditemukan</h1>
            <p className="text-zinc-400 text-sm mb-6">{error || 'Detail serial tidak dapat dimuat.'}</p>
            <Link
              href="/series"
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors"
            >
              <ArrowLeft weight="bold" className="w-4 h-4" />
              Kembali ke Katalog Series
            </Link>
          </div>
        </main>
      </>
    );
  }

  const currentSeasonData = seriesData.seasons?.find((s) => s.season_number === activeSeason) || seriesData.seasons?.[0];
  const episodesList = currentSeasonData?.episodes || [];
  const lastWatched = seriesProgress?.last_watched;
  const hasResumeTarget = Boolean(
    lastWatched?.season_number > 0 && lastWatched?.episode_number > 0
  );
  const heroBackdrop = seriesData.backdrop_path || tmdb?.backdropUrl || null;
  const hasTrailer = hasValidTrailer({
    youtubeKey: tmdb?.trailerKey,
    embedUrl: seriesData.trailer_url,
  });

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-[#0b0c0f] pb-20">
        {/* ── Full-Bleed Cinema Backdrop + 2-Column Editorial Hero ─── */}
        <section className="relative w-full overflow-hidden bg-[#0b0c0f]">
          {/* Backdrop spans full height down to the bottom of the review bar */}
          <div className="absolute inset-0 pointer-events-none select-none">
            {heroBackdrop ? (
              <Image
                src={heroBackdrop}
                alt={seriesData.title}
                fill
                priority
                className="object-cover object-[center_20%] opacity-75"
              />
            ) : seriesData.poster_path ? (
              <Image
                src={seriesData.poster_path}
                alt={seriesData.title}
                fill
                priority
                className="object-cover object-center blur-md scale-110 opacity-25"
              />
            ) : null}

            {/* Top navbar scrim */}
            <div className="absolute inset-x-0 top-0 h-28 bg-gradient-to-b from-[#0b0c0f]/70 to-transparent" />
            {/* Smooth vertical fade down to the bottom of the review bar */}
            <div
              className="absolute inset-0"
              style={{
                background:
                  'linear-gradient(to bottom, rgba(11,12,15,0.12) 0%, rgba(11,12,15,0.42) 34%, rgba(11,12,15,0.86) 66%, #0b0c0f 100%)',
              }}
            />
            {/* Subtle horizontal vignette */}
            <div className="absolute inset-0 bg-gradient-to-r from-[#0b0c0f]/75 via-transparent to-[#0b0c0f]/45" />
          </div>

          {/* ── Main 2-Column Editorial Layout (IDLIX × Letterboxd) ──── */}
          <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 pt-48 sm:pt-56 lg:pt-64 pb-10 relative z-10">
            <div className="grid grid-cols-1 md:grid-cols-[220px_minmax(0,1fr)] lg:grid-cols-[248px_minmax(0,1fr)] gap-7 lg:gap-10 items-stretch">
            {/* ── Col 1: Poster & Streaming CTAs ── */}
            <div className="flex flex-col gap-3 w-44 sm:w-52 md:w-full">
              <div className="relative aspect-[2/3] w-full rounded-md overflow-hidden bg-zinc-900 ring-1 ring-white/15 shadow-2xl shadow-black/70">
                {seriesData.poster_path ? (
                  <Image
                    src={seriesData.poster_path}
                    alt={seriesData.title}
                    fill
                    priority
                    className="object-cover"
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center">
                    <Television weight="thin" className="w-12 h-12 text-zinc-600" />
                  </div>
                )}
              </div>

              {(episodesList.length > 0 || hasResumeTarget) && (
                <button
                  type="button"
                  onClick={handleContinueWatching}
                  className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors"
                >
                  <Play weight="fill" className="w-4 h-4" />
                  <span>
                    {hasResumeTarget
                      ? `Lanjutkan S${lastWatched.season_number} · E${lastWatched.episode_number}`
                      : 'Putar Episode 1'}
                  </span>
                </button>
              )}

              <button
                type="button"
                onClick={handleStartNobar}
                disabled={nobarLoading}
                className="w-full inline-flex items-center justify-center gap-2 px-4 py-2 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-200 hover:text-white text-xs font-semibold transition-colors disabled:opacity-50"
              >
                <UsersThree weight="regular" className="w-4 h-4 shrink-0" />
                <span>{nobarLoading ? 'Membuat Ruang...' : 'Nobar'}</span>
              </button>

              {hasTrailer && (
                <button
                  type="button"
                  onClick={() => setTrailerModalOpen(true)}
                  className="w-full inline-flex items-center justify-center gap-2 px-4 py-2 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-200 hover:text-white text-xs font-semibold transition-colors"
                >
                  <PlayCircle weight="regular" className="w-4 h-4 shrink-0" />
                  <span>Tonton Trailer</span>
                </button>
              )}

              <div className="grid grid-cols-2 gap-2">
                <button
                  type="button"
                  onClick={handleWatchlistToggle}
                  disabled={watchlistLoading}
                  className={`inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-md text-xs font-medium border transition-colors disabled:opacity-50 ${
                    inWatchlist
                      ? 'bg-[#14181c] border-[#e11d48]/50 text-rose-400'
                      : 'bg-[#14181c] hover:bg-[#1c2228] border-white/[0.08] text-zinc-300 hover:text-white'
                  }`}
                >
                  <BookmarkSimple
                    weight={inWatchlist ? 'fill' : 'regular'}
                    className="w-3.5 h-3.5 shrink-0"
                  />
                  <span className="truncate">
                    {watchlistLoading ? '...' : inWatchlist ? 'Tersimpan' : 'Daftar'}
                  </span>
                </button>

                <button
                  type="button"
                  onClick={async () => {
                    const outcome = await shareOrCopyLink({
                      title: seriesData.title,
                      text: seriesData.overview,
                      url: window.location.href,
                    });
                    if (outcome === 'copied') {
                      toast.success('Tautan serial berhasil disalin.');
                    } else if (outcome === 'error') {
                      toast.error('Gagal menyalin tautan.');
                    }
                  }}
                  className="inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-md bg-[#14181c] hover:bg-[#1c2228] border border-white/[0.08] text-zinc-300 hover:text-white text-xs font-medium transition-colors"
                >
                  <ShareNetwork weight="regular" className="w-3.5 h-3.5 shrink-0" />
                  <span>Bagikan</span>
                </button>
              </div>
            </div>

            {/* ── Col 2: Editorial Series Info ── */}
            <div className="min-w-0 flex flex-col gap-4">
              <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-zinc-300 font-medium [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                <span className="uppercase tracking-[0.16em] text-zinc-300 font-semibold">
                  Serial TV
                </span>
                {seriesData.first_air_year > 0 && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span className="text-zinc-200 tabular-nums">{seriesData.first_air_year}</span>
                  </>
                )}
                {tmdb?.certification && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span className="border border-white/20 px-1.5 py-0.5 rounded text-[11px] text-zinc-200">
                      {tmdb.certification}
                    </span>
                  </>
                )}
                {seriesData.number_of_seasons > 0 && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span>{seriesData.number_of_seasons} Season</span>
                  </>
                )}
                {parseFloat(seriesData.vote_average) > 0 && (
                  <>
                    <span className="text-zinc-600">·</span>
                    <span className="inline-flex items-center gap-1 text-amber-400 font-semibold tabular-nums">
                      <Star weight="fill" className="w-3.5 h-3.5" />
                      {parseFloat(seriesData.vote_average).toFixed(1)}
                    </span>
                  </>
                )}
              </div>

              <div>
                {tmdb?.logoUrl ? (
                  <div>
                    {/* eslint-disable-next-line @next/next/no-img-element */}
                    <img
                      src={tmdb.logoUrl}
                      alt={seriesData.title}
                      className="max-h-20 sm:max-h-24 max-w-[300px] sm:max-w-[360px] object-contain object-left filter drop-shadow-[0_4px_14px_rgba(0,0,0,0.85)]"
                    />
                  </div>
                ) : (
                  <h1 className="text-3xl sm:text-4xl font-bold text-white tracking-tight leading-tight">
                    {seriesData.title}
                  </h1>
                )}
                {seriesData.original_title && seriesData.original_title !== seriesData.title && (
                  <p className="text-zinc-400 text-sm italic mt-1">{seriesData.original_title}</p>
                )}
              </div>

              {tmdb?.directors?.length > 0 && (
                <p className="text-xs text-zinc-300 [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                  <span className="text-zinc-400">Kreator: </span>
                  <span className="font-medium">
                    {tmdb.directors.map((name, idx) => (
                      <span key={`${name}-${idx}`}>
                        {idx > 0 && ', '}
                        <Link
                          href={`/explore?kind=person&name=${encodeURIComponent(name)}&role=crew`}
                          className="text-zinc-200 hover:text-white underline decoration-white/20 hover:decoration-[#e11d48] underline-offset-4 transition-colors"
                        >
                          {name}
                        </Link>
                      </span>
                    ))}
                  </span>
                </p>
              )}

              <p className="text-zinc-200 text-[15px] leading-7 max-w-prose [text-shadow:0_1px_8px_rgba(0,0,0,0.85)]">
                {seriesData.overview || 'Sinopsis belum tersedia.'}
              </p>

              {seriesData.genres && seriesData.genres.length > 0 && (
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {seriesData.genres.map((g) => {
                    const label = g.Name || g.name;
                    const genreSlug = g.slug || genreNameToSlug(label);
                    if (!genreSlug) return null;
                    return (
                      <Link
                        key={g.ID || g.slug || label}
                        href={`/series?genre=${encodeURIComponent(genreSlug)}`}
                        className="text-xs text-zinc-300 bg-white/[0.04] border border-white/[0.08] px-2.5 py-1 rounded hover:border-[#e11d48]/50 hover:text-white transition-colors"
                      >
                        {label}
                      </Link>
                    );
                  })}
                </div>
              )}

              {/* ── Landscape Action & Rating Bar ── */}
              <div className="mt-auto pt-4">
                <MediaActionBar
                  layout="bar"
                  mediaType="series"
                  mediaSlug={seriesData.slug || slug}
                  title={seriesData.title}
                  posterUrl={seriesData.poster_path || seriesData.backdrop_path || null}
                  releaseYear={seriesData.first_air_year}
                  myLog={communityStats?.my_log || null}
                  stats={communityStats}
                  onLogUpdated={refreshCommunity}
                  logModalOpen={logModalOpen}
                  onLogModalOpenChange={setLogModalOpen}
                />
              </div>
            </div>
          </div>
          </div>
        </section>

        {/* Video Player Section */}
        {activeEpisode && (
          <div ref={playerContainerRef} className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 mt-8 mb-10">
            <div className="rounded-lg overflow-hidden bg-black border border-white/[0.08] shadow-2xl relative">
              {/* Header Bar */}
              <div className="flex items-center justify-between px-5 py-3 bg-[#14181c] border-b border-white/[0.08]">
                <div className="flex items-center gap-3 min-w-0">
                  <span className="px-2 py-0.5 rounded bg-[#e11d48] text-[11px] font-bold text-white uppercase tracking-wider">
                    S{activeEpisode.seasonNumber} : E{activeEpisode.episodeNumber}
                  </span>
                  <h2 className="text-white text-sm font-semibold truncate">
                    {activeEpisode.name}
                  </h2>
                </div>
                <div className="flex items-center gap-3">
                  {(() => {
                    const activeQualityInfo = classifyResolution(
                      activeResolution?.width,
                      activeResolution?.height
                    );
                    if (!activeQualityInfo) return null;
                    return (
                      <span className="px-2 py-0.5 rounded bg-emerald-950/80 border border-emerald-600/50 text-emerald-400 text-xs font-bold">
                        {activeQualityInfo.badgeLabel}
                      </span>
                    );
                  })()}
                  <button
                    type="button"
                    aria-label="Tutup pemutar video"
                    onClick={() => {
                      saveEpisodeProgress({ force: true });
                      clearAutoNextTimer();
                      setAutoNextState({
                        visible: false,
                        nextEpisode: null,
                        isSeriesFinale: false,
                        countdown: AUTO_NEXT_SECONDS,
                        loadingNext: false,
                      });
                      setActiveEpisode(null);
                      setStreamURL(null);
                      setLevels([]);
                      setCurrentLevel(-1);
                      setPlaybackRate(1);
                      if (videoRef.current) {
                        videoRef.current.playbackRate = 1;
                      }
                      setShowSettings(false);
                      setSettingsTab('main');
                      setShowSubtitleMenu(false);
                    }}
                    className="p-1.5 rounded-md text-zinc-400 hover:text-white hover:bg-white/[0.08] transition-colors"
                  >
                    <X weight="bold" className="w-5 h-5" />
                  </button>
                </div>
              </div>

              {/* Video Viewport */}
              <div className="relative aspect-video bg-black flex items-center justify-center">
                {/* Video selalu di-render agar ref stabil — overlay ditampilkan di atasnya */}
                <video
                  ref={videoRef}
                  className={`w-full h-full object-contain cursor-pointer ${playerLoading || playerError ? 'invisible' : 'visible'}`}
                  crossOrigin="anonymous"
                  onClick={togglePlay}
                  onTimeUpdate={handleTimeUpdate}
                  onLoadedMetadata={handleLoadedMetadata}
                  onResize={() => {
                    if (
                      videoRef.current &&
                      (videoRef.current.videoWidth > 0 || videoRef.current.videoHeight > 0)
                    ) {
                      setActiveResolution({
                        width: videoRef.current.videoWidth || 0,
                        height: videoRef.current.videoHeight || 0,
                      });
                    }
                  }}
                  onDurationChange={() => {
                    if (videoRef.current && Number.isFinite(videoRef.current.duration)) {
                      durationRef.current = videoRef.current.duration;
                      setDuration(videoRef.current.duration);
                    }
                  }}
                  onPlay={() => {
                    setPlaying(true);
                    handleCancelAutoNext();
                  }}
                  onPause={() => {
                    setPlaying(false);
                    saveEpisodeProgress({ force: true });
                  }}
                  onEnded={handleEpisodeEnded}
                  playsInline
                >
                  {subtitles.map((sub, idx) => (
                    <track
                      key={`${sub.lang || 'id'}-${idx}`}
                      kind="subtitles"
                      src={sub.src}
                      srcLang={sub.lang || 'id'}
                      label={sub.label || (sub.lang === 'id' ? 'Bahasa Indonesia' : 'Subtitle')}
                      default={sub.default || sub.lang === 'id'}
                    />
                  ))}
                </video>

                {/* Loading Overlay */}
                {playerLoading && (
                  <div className="absolute inset-0 flex flex-col items-center justify-center bg-black z-10">
                    <div className="w-10 h-10 border-2 border-zinc-700 border-t-[#e11d48] rounded-full animate-spin mb-3" />
                    <p className="text-white text-sm font-medium">Menghubungkan ke streaming server...</p>
                    <p className="text-zinc-400 text-xs mt-1">Mengambil HLS stream 1080p resmi</p>
                  </div>
                )}

                {/* Error Overlay */}
                {!playerLoading && playerError && (() => {
                  const errInfo =
                    typeof playerError === 'string'
                      ? {
                          title: 'Tidak Dapat Memutar Episode',
                          message: playerError,
                          isSessionExpired: false,
                          canRetry: true,
                        }
                      : playerError;

                  return (
                    <div className="absolute inset-0 flex items-center justify-center bg-[#0b0c0f]/95 z-10 p-4 sm:p-8">
                      <div className="w-full max-w-md bg-[#14181c] border border-white/[0.08] rounded-lg p-5 sm:p-6 text-center">
                        <div
                          className={`w-11 h-11 rounded-full flex items-center justify-center mx-auto mb-3 border ${
                            errInfo.isSessionExpired
                              ? 'bg-amber-950/60 border-amber-700/50 text-amber-400'
                              : 'bg-rose-950/60 border-rose-800/50 text-rose-400'
                          }`}
                        >
                          {errInfo.isSessionExpired ? (
                            <Key weight="duotone" className="w-5 h-5" />
                          ) : (
                            <WarningCircle weight="duotone" className="w-5 h-5" />
                          )}
                        </div>
                        <h3 className="text-white text-base font-bold mb-1.5">{errInfo.title}</h3>
                        <p className="text-zinc-400 text-xs sm:text-sm leading-relaxed mb-4">
                          {errInfo.message}
                        </p>
                        <div className="flex flex-wrap items-center justify-center gap-2.5">
                          {errInfo.canRetry !== false && (
                            <button
                              type="button"
                              onClick={() =>
                                handlePlayEpisode(
                                  activeEpisode.seasonNumber,
                                  activeEpisode.episodeNumber,
                                  {
                                    name: activeEpisode.name,
                                    still_path: activeEpisode.stillPath,
                                  }
                                )
                              }
                              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-xs font-semibold transition-colors"
                            >
                              <ArrowClockwise weight="bold" className="w-3.5 h-3.5" />
                              Coba Muat Ulang
                            </button>
                          )}
                          {errInfo.isSessionExpired && (
                            <Link
                              href="/admin"
                              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-md bg-zinc-800 hover:bg-zinc-700 border border-white/[0.08] text-white text-xs font-semibold transition-colors"
                            >
                              <Key weight="bold" className="w-3.5 h-3.5" />
                              Buka Panel Admin
                            </Link>
                          )}
                        </div>
                      </div>
                    </div>
                  );
                })()}

                {!playerLoading && !playerError && (
                  <>

                    {/* IDLIX Style Subtitle Custom Overlay */}
                    {activeSubtitleText && selectedSubtitle !== 'off' && (
                      <div className="absolute left-0 right-0 bottom-6 pointer-events-none flex justify-center text-center z-25 px-4">
                        <span
                          className="inline-block max-w-3xl px-3 py-1 sm:px-4 sm:py-1.5 rounded-[3px] text-white font-medium text-base sm:text-xl lg:text-2xl leading-snug tracking-normal select-none whitespace-pre-line text-center"
                          style={{
                            backgroundColor: 'rgba(0, 0, 0, 0.58)',
                            fontFamily: '"Plus Jakarta Sans", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif',
                            textShadow: '0 1px 2px rgba(0, 0, 0, 0.9)',
                          }}
                        >
                          {activeSubtitleText}
                        </span>
                      </div>
                    )}

                    {/* Skip Toast */}
                    {skipFeedback && (
                      <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
                        <div className="px-4 py-2 rounded-md bg-black/80 border border-white/10 text-white font-semibold text-base">
                          {skipFeedback.text}
                        </div>
                      </div>
                    )}
                  </>
                )}

                <AutoNextOverlay
                  visible={autoNextState.visible}
                  nextEpisode={autoNextState.nextEpisode}
                  isSeriesFinale={autoNextState.isSeriesFinale}
                  autoNextEnabled={autoNextEnabled}
                  countdownSeconds={autoNextState.countdown}
                  loadingNext={autoNextState.loadingNext}
                  onPlayNow={() => handlePlayNextEpisode(autoNextState.nextEpisode)}
                  onCancel={handleCancelAutoNext}
                />
              </div>

              {/* Minimal Bottom Controller when playing */}
              {streamURL && (
                <div className="p-4 bg-[#14181c] border-t border-white/[0.08]">
                  {/* Progress Bar */}
                  <div
                    onClick={handleSeek}
                    className="relative w-full h-1.5 bg-zinc-800 rounded-full cursor-pointer overflow-hidden mb-3 group"
                  >
                    <div
                      className="absolute top-0 bottom-0 left-0 bg-zinc-600/70 rounded-full"
                      style={{ width: `${(bufferedEnd / (duration || 1)) * 100}%` }}
                    />
                    <div
                      className="absolute top-0 bottom-0 left-0 bg-[#e11d48] rounded-full transition-colors"
                      style={{ width: `${(currentTime / (duration || 1)) * 100}%` }}
                    />
                  </div>

                  {/* Buttons Row */}
                  <div className="flex flex-wrap items-center justify-between gap-2 text-zinc-300">
                    <div className="flex items-center gap-3">
                      <button
                        onClick={togglePlay}
                        aria-label={playing ? 'Jeda' : 'Putar'}
                        className="p-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white transition-colors"
                      >
                        {playing ? (
                          <Pause weight="fill" className="w-4 h-4" />
                        ) : (
                          <Play weight="fill" className="w-4 h-4" />
                        )}
                      </button>
                      <button onClick={() => handleSkip(-10)} className="hover:text-white transition-colors">
                        <ArrowCounterClockwise weight="bold" className="w-5 h-5" />
                      </button>
                      <button onClick={() => handleSkip(10)} className="hover:text-white transition-colors">
                        <ArrowClockwise weight="bold" className="w-5 h-5" />
                      </button>
                      <span className="text-xs font-mono ml-2">
                        {formatTime(currentTime)} / {formatTime(duration)}
                      </span>
                    </div>

                    <div className="flex items-center gap-3">
                      {/* Putar Otomatis Toggle */}
                      <button
                        type="button"
                        onClick={toggleAutoNext}
                        aria-pressed={autoNextEnabled}
                        aria-label={
                          autoNextEnabled
                            ? 'Nonaktifkan Putar Otomatis'
                            : 'Aktifkan Putar Otomatis'
                        }
                        className={`px-2.5 py-1 rounded-md border text-xs font-medium transition-colors flex items-center gap-1.5 ${
                          autoNextEnabled
                            ? 'border-[#e11d48]/60 bg-[#e11d48]/15 text-rose-300'
                            : 'border-white/[0.08] bg-white/[0.04] text-zinc-400 hover:text-white'
                        }`}
                      >
                        <span
                          className={`w-1.5 h-1.5 rounded-full ${
                            autoNextEnabled ? 'bg-[#e11d48]' : 'bg-zinc-500'
                          }`}
                        />
                        <span>Putar Otomatis</span>
                      </button>

                      {/* CC Subtitle Quick Toggle / Menu */}
                      <div className="relative">
                        <button
                          type="button"
                          onClick={() => {
                            setShowSubtitleMenu((prev) => !prev);
                            setShowSettings(false);
                            setSettingsTab('main');
                          }}
                          className={`relative px-2 py-1 rounded-md border font-mono font-bold text-xs tracking-wider transition-all flex items-center gap-1 ${
                            selectedSubtitle !== 'off'
                              ? 'border-[#e11d48] bg-[#e11d48]/15 text-rose-300'
                              : 'border-white/[0.08] text-zinc-400 hover:text-white'
                          }`}
                          title="Subtitle / Terjemahan (Bahasa Indonesia)"
                          aria-label="Subtitle"
                        >
                          <span>CC</span>
                          {selectedSubtitle !== 'off' && (
                            <span className="w-1.5 h-1.5 rounded-full bg-[#e11d48]"></span>
                          )}
                        </button>

                        {/* Subtitle Menu Popover */}
                        {showSubtitleMenu && (
                          <div className="absolute right-0 bottom-10 w-48 rounded-lg bg-[#14181c] border border-white/[0.08] p-2 shadow-2xl text-white text-xs z-50 animate-in fade-in zoom-in-95 duration-150">
                            <div className="px-2.5 py-1.5 font-semibold text-zinc-400 border-b border-white/[0.08] flex justify-between">
                              <span>Subtitle</span>
                              <span className="text-[10px] text-[#e11d48] font-mono">WebVTT</span>
                            </div>
                            <div className="flex flex-col gap-1 mt-1">
                              <button
                                type="button"
                                onClick={() => handleSubtitleChange('off')}
                                className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                              >
                                <span>Mati</span>
                                {selectedSubtitle === 'off' && <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />}
                              </button>
                              <button
                                type="button"
                                onClick={() => handleSubtitleChange('id')}
                                className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                              >
                                <span>Bahasa Indonesia</span>
                                {selectedSubtitle === 'id' && <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />}
                              </button>
                              {subtitles
                                .filter((s) => s.lang !== 'id' && !s.label?.toLowerCase().includes('indo'))
                                .map((sub, idx) => (
                                  <button
                                    type="button"
                                    key={`${sub.lang}-${idx}`}
                                    onClick={() => handleSubtitleChange(sub.lang)}
                                    className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span>{sub.label || sub.lang}</span>
                                    {selectedSubtitle === sub.lang && <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />}
                                  </button>
                                ))}
                            </div>
                          </div>
                        )}
                      </div>

                      {/* Settings Gear Popover */}
                      <div className="relative">
                        <button
                          type="button"
                          onClick={() => {
                            setShowSettings((prev) => !prev);
                            setSettingsTab('main');
                            setShowSubtitleMenu(false);
                          }}
                          className={`p-1.5 rounded-md border transition-colors ${
                            showSettings
                              ? 'border-[#e11d48] bg-[#e11d48]/15 text-rose-300'
                              : 'border-transparent text-zinc-300 hover:text-white hover:bg-white/[0.06]'
                          }`}
                          title="Pengaturan Pemutaran"
                          aria-label="Pengaturan Pemutaran"
                        >
                          <Gear className="w-5 h-5" />
                        </button>

                        {showSettings && (
                          <div className="absolute right-0 bottom-10 w-64 rounded-lg bg-[#14181c] border border-white/[0.08] p-2 shadow-2xl text-white text-xs z-50 animate-in fade-in zoom-in-95 duration-150">
                            {settingsTab === 'main' && (
                              <>
                                <div className="px-2.5 py-1.5 font-semibold text-zinc-400 border-b border-white/[0.08]">
                                  Pengaturan Pemutaran
                                </div>
                                <div className="flex flex-col gap-1 mt-1">
                                  <button
                                    type="button"
                                    onClick={() => setSettingsTab('quality')}
                                    className="flex items-center justify-between px-2.5 py-2 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span className="text-zinc-200">Kualitas Resolusi</span>
                                    <span className="text-zinc-400 truncate max-w-[115px] text-right">
                                      {(() => {
                                        const activeQualityInfo = classifyResolution(
                                          activeResolution?.width,
                                          activeResolution?.height
                                        );
                                        if (currentLevel === -1) {
                                          return activeQualityInfo
                                            ? `Otomatis (${activeQualityInfo.badgeLabel})`
                                            : 'Otomatis';
                                        }
                                        return formatLevelMenuLabel(
                                          levels[currentLevel] || {},
                                          currentLevel,
                                          levels
                                        );
                                      })()}
                                    </span>
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => setSettingsTab('subtitles')}
                                    className="flex items-center justify-between px-2.5 py-2 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span className="text-zinc-200">Subtitle</span>
                                    <span className="text-zinc-400 truncate max-w-[115px] text-right">
                                      {selectedSubtitle === 'off'
                                        ? 'Mati'
                                        : selectedSubtitle === 'id'
                                          ? 'Indonesia'
                                          : selectedSubtitle}
                                    </span>
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => setSettingsTab('speed')}
                                    className="flex items-center justify-between px-2.5 py-2 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span className="text-zinc-200">Kecepatan Putar</span>
                                    <span className="text-zinc-400">
                                      {playbackRate === 1 ? 'Normal' : `${playbackRate}x`}
                                    </span>
                                  </button>
                                </div>
                              </>
                            )}

                            {settingsTab === 'quality' && (
                              <>
                                <button
                                  type="button"
                                  onClick={() => setSettingsTab('main')}
                                  className="w-full flex items-center gap-2 px-2.5 py-1.5 font-semibold text-zinc-300 hover:text-white border-b border-white/[0.08] text-left transition-colors"
                                >
                                  <ArrowLeft className="w-3.5 h-3.5" />
                                  <span>Kembali</span>
                                </button>
                                <div className="flex flex-col gap-1 mt-1 max-h-56 overflow-y-auto">
                                  {getSortedQualityLevels(levels).map(({ index: lvlIdx, level: lvl }) => (
                                    <button
                                      type="button"
                                      key={lvlIdx}
                                      onClick={() => handleQualityChange(lvlIdx)}
                                      className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                    >
                                      <span>{formatLevelMenuLabel(lvl, lvlIdx, levels)}</span>
                                      {currentLevel === lvlIdx && (
                                        <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />
                                      )}
                                    </button>
                                  ))}
                                  <button
                                    type="button"
                                    onClick={() => handleQualityChange(-1)}
                                    className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span>Otomatis (Adaptif)</span>
                                    {currentLevel === -1 && (
                                      <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />
                                    )}
                                  </button>
                                </div>
                              </>
                            )}

                            {settingsTab === 'subtitles' && (
                              <>
                                <button
                                  type="button"
                                  onClick={() => setSettingsTab('main')}
                                  className="w-full flex items-center gap-2 px-2.5 py-1.5 font-semibold text-zinc-300 hover:text-white border-b border-white/[0.08] text-left transition-colors"
                                >
                                  <ArrowLeft className="w-3.5 h-3.5" />
                                  <span>Kembali</span>
                                </button>
                                <div className="flex flex-col gap-1 mt-1 max-h-56 overflow-y-auto">
                                  <button
                                    type="button"
                                    onClick={() => {
                                      handleSubtitleChange('off');
                                      setShowSettings(false);
                                      setSettingsTab('main');
                                    }}
                                    className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span>Nonaktifkan</span>
                                    {selectedSubtitle === 'off' && (
                                      <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />
                                    )}
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => {
                                      handleSubtitleChange('id');
                                      setShowSettings(false);
                                      setSettingsTab('main');
                                    }}
                                    className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                  >
                                    <span>Bahasa Indonesia</span>
                                    {selectedSubtitle === 'id' && (
                                      <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />
                                    )}
                                  </button>
                                  {subtitles
                                    .filter((s) => s.lang !== 'id' && !s.label?.toLowerCase().includes('indo'))
                                    .map((sub, idx) => (
                                      <button
                                        type="button"
                                        key={`${sub.lang}-${idx}`}
                                        onClick={() => {
                                          handleSubtitleChange(sub.lang);
                                          setShowSettings(false);
                                          setSettingsTab('main');
                                        }}
                                        className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                      >
                                        <span>{sub.label || sub.lang}</span>
                                        {selectedSubtitle === sub.lang && (
                                          <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />
                                        )}
                                      </button>
                                    ))}
                                </div>
                              </>
                            )}

                            {settingsTab === 'speed' && (
                              <>
                                <button
                                  type="button"
                                  onClick={() => setSettingsTab('main')}
                                  className="w-full flex items-center gap-2 px-2.5 py-1.5 font-semibold text-zinc-300 hover:text-white border-b border-white/[0.08] text-left transition-colors"
                                >
                                  <ArrowLeft className="w-3.5 h-3.5" />
                                  <span>Kembali</span>
                                </button>
                                <div className="flex flex-col gap-1 mt-1">
                                  {[0.5, 0.75, 1, 1.25, 1.5, 2].map((rate) => (
                                    <button
                                      type="button"
                                      key={rate}
                                      onClick={() => handleSpeedChange(rate)}
                                      className="flex items-center justify-between px-2.5 py-1.5 rounded-md hover:bg-white/[0.06] text-left transition-colors"
                                    >
                                      <span>{rate === 1 ? '1x (Normal)' : `${rate}x`}</span>
                                      {playbackRate === rate && (
                                        <Check weight="bold" className="w-3.5 h-3.5 text-[#e11d48]" />
                                      )}
                                    </button>
                                  ))}
                                </div>
                              </>
                            )}
                          </div>
                        )}
                      </div>

                      <button type="button" onClick={toggleMute} className="hover:text-white transition-colors" title="Suara" aria-label="Suara">
                        {muted ? <SpeakerSlash className="w-5 h-5" /> : <SpeakerHigh className="w-5 h-5" />}
                      </button>
                      <button type="button" onClick={toggleFullscreen} className="hover:text-white transition-colors" title="Layar Penuh" aria-label="Layar Penuh">
                        {fullscreen ? <ArrowsIn className="w-5 h-5" /> : <ArrowsOut className="w-5 h-5" />}
                      </button>
                      <button
                        type="button"
                        onClick={togglePiP}
                        className="hidden sm:inline-flex hover:text-white transition-colors"
                        title="Picture in Picture"
                        aria-label="Picture in Picture"
                      >
                        <PictureInPicture className="w-5 h-5" />
                      </button>
                    </div>
                  </div>
                </div>
              )}
            </div>
          </div>
        )}

        {/* Seasons & Episodes Section */}
        <div className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 mt-12 pt-10 border-t border-white/[0.07]">
          {/* Season Selector */}
          <div className="flex items-center justify-between pb-4 mb-6 flex-wrap gap-4">
            <h2 className="text-base font-bold text-white tracking-tight flex items-center gap-2">
              <span className="w-1 h-5 rounded-sm bg-[#e11d48]" />
              Daftar Episode
            </h2>

            {seriesData.seasons && seriesData.seasons.length > 0 && (
              <div className="flex items-center gap-2 overflow-x-auto pb-1 max-w-full">
                {seriesData.seasons.map((s) => (
                  <button
                    key={s.id || s.season_number}
                    onClick={() => handleSelectSeason(s.season_number)}
                    className={`px-3.5 py-1.5 rounded-md text-xs font-semibold whitespace-nowrap transition-colors ${
                      activeSeason === s.season_number
                        ? 'bg-[#e11d48] text-white'
                        : 'bg-[#14181c] border border-white/[0.08] text-zinc-400 hover:text-white hover:bg-[#1c2228]'
                    }`}
                  >
                    Season {s.season_number}
                  </button>
                ))}
              </div>
            )}
          </div>

          {/* Episodes List Grid */}
          {episodesList.length === 0 ? (
            <div className="text-center py-16 bg-[#14181c] rounded-lg border border-white/[0.08]">
              <Clock weight="thin" className="w-10 h-10 text-zinc-600 mx-auto mb-2" />
              <p className="text-zinc-400 text-sm">Episode untuk season ini sedang disiapkan.</p>
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              {episodesList.map((ep) => {
                const isSelected =
                  activeEpisode?.seasonNumber === activeSeason &&
                  activeEpisode?.episodeNumber === ep.episode_number;
                const epProg = episodeProgressMap[`${activeSeason}:${ep.episode_number}`];
                const epPercent = epProg
                  ? computeProgressPercent(epProg.progress_seconds, epProg.duration_seconds)
                  : 0;

                return (
                  <div
                    key={ep.id || ep.episode_number}
                    onClick={() => handlePlayEpisode(activeSeason, ep.episode_number, ep)}
                    className={`group relative rounded-lg overflow-hidden bg-[#14181c] border transition-colors cursor-pointer ${
                      isSelected
                        ? 'border-[#e11d48] ring-1 ring-[#e11d48]/40'
                        : 'border-white/[0.08] hover:border-white/25'
                    }`}
                  >
                    {/* Thumbnail */}
                    <div className="relative aspect-video bg-zinc-950 overflow-hidden">
                      {ep.still_path ? (
                        <Image
                          src={ep.still_path}
                          alt={ep.name}
                          fill
                          className="object-cover"
                          sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 25vw"
                        />
                      ) : (
                        <div className="w-full h-full flex items-center justify-center text-zinc-600">
                          <Television weight="thin" className="w-10 h-10" />
                        </div>
                      )}

                      {/* Episode Badge */}
                      <div className="absolute top-2 left-2 px-2 py-0.5 rounded bg-black/85 text-[11px] font-semibold text-white tabular-nums">
                        EP {ep.episode_number}
                      </div>

                      {/* Completed Badge */}
                      {epProg?.completed && (
                        <div className="absolute top-2 right-2 px-2 py-0.5 rounded bg-black/85 border border-[#00e054]/40 text-[#00e054] text-[11px] font-semibold inline-flex items-center gap-1">
                          <CheckCircle weight="fill" className="w-3.5 h-3.5" aria-hidden="true" />
                          <span>Selesai</span>
                        </div>
                      )}

                      {/* Duration */}
                      {ep.runtime_min > 0 && (
                        <div className="absolute bottom-2 right-2 px-2 py-0.5 rounded bg-black/85 text-[11px] font-medium text-zinc-300 tabular-nums">
                          {ep.runtime_min}m
                        </div>
                      )}

                      {/* Play Hover Overlay */}
                      <div className="absolute inset-0 bg-black/45 opacity-0 group-hover:opacity-100 flex items-center justify-center transition-opacity">
                        <div className="p-2.5 rounded-full bg-[#e11d48] text-white shadow-lg">
                          <Play weight="fill" className="w-4 h-4" />
                        </div>
                      </div>

                      {/* Per-Episode Progress Bar */}
                      {epProg?.completed ? (
                        <div className="absolute inset-x-0 bottom-0 h-1 bg-[#00e054]" />
                      ) : epProg?.progress_seconds > 0 ? (
                        <div className="absolute inset-x-0 bottom-0 h-1 bg-zinc-800">
                          <div
                            className="h-full bg-[#e11d48]"
                            style={{ width: `${epPercent}%` }}
                          />
                        </div>
                      ) : null}
                    </div>

                    {/* Info */}
                    <div className="p-3.5">
                      <h3 className="text-white font-semibold text-sm line-clamp-1 group-hover:text-rose-400 transition-colors mb-1">
                        {ep.name || `Episode ${ep.episode_number}`}
                      </h3>
                      <p className="text-zinc-400 text-xs line-clamp-2 leading-relaxed">
                        {ep.overview || 'Tonton episode lengkap ini sekarang.'}
                      </p>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* Cast Carousel Section */}
        {tmdb?.cast?.length > 0 && (
          <div className="mt-12 border-t border-white/[0.07]">
            <CastCarousel
              mediaType="series"
              cast={tmdb.cast}
              directors={tmdb?.directors || []}
            />
          </div>
        )}

        {/* Community Reviews Section */}
        <div className="mt-12 border-t border-white/[0.07]">
          <CommunityReviewsSection
            mediaType="series"
            mediaSlug={seriesData.slug || slug}
            communityStats={communityStats}
            onOpenLogModal={() => setLogModalOpen(true)}
            refreshKey={communityRefreshKey}
          />
        </div>

        {/* Related Series Section */}
        {(relatedLoading || relatedSeries.length > 0) && (
          <div className="border-t border-white/[0.07]">
            <RelatedMediaRow
              mediaType="series"
              items={relatedSeries}
              loading={relatedLoading}
            />
          </div>
        )}
      </main>
      <TrailerModal
        isOpen={trailerModalOpen}
        onClose={() => setTrailerModalOpen(false)}
        title={seriesData.title}
        youtubeKey={tmdb?.trailerKey || null}
        embedUrl={seriesData.trailer_url || null}
      />
      <Footer />
    </>
  );
}

export default function SeriesDetailPage() {
  return (
    <Suspense fallback={<SeriesDetailFallback />}>
      <SeriesDetailContent />
    </Suspense>
  );
}

