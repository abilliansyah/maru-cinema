'use client';

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import Hls from 'hls.js';
import {
  ArrowLeft,
  ArrowCounterClockwise,
  ArrowClockwise,
  ArrowsIn,
  ArrowsOut,
  ChatCircle,
  Check,
  Copy,
  Crown,
  Gear,
  Pause,
  Play,
  SpeakerHigh,
  SpeakerLow,
  SpeakerSlash,
  UsersThree,
  WarningCircle,
} from '@phosphor-icons/react';
import { nobar, playback, series } from '@/lib/api';
import { usePlayerShortcuts } from '@/hooks/usePlayerShortcuts';
import {
  computeTargetPlaybackTime,
  formatNobarRoomShareUrl,
  shouldSeekForSync,
} from '@/lib/nobarSync';
import {
  classifyResolution,
  formatLevelMenuLabel,
  getSortedQualityLevels,
  pickHighestQualityLevelIndex,
} from '@/lib/hlsQuality';
import { formatPlaybackError, shouldRetryPlaybackError } from '@/lib/playbackErrors';
import { shareOrCopyLink } from '@/lib/shareLink';
import { useAuth } from '@/hooks/useAuth';
import { useToast } from '@/hooks/useToast';
import NobarChatPanel from '@/components/nobar/NobarChatPanel';

function formatTime(seconds) {
  if (!Number.isFinite(seconds) || seconds < 0) return '0:00';
  const total = Math.floor(seconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (h > 0) {
    return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }
  return `${m}:${String(s).padStart(2, '0')}`;
}

function normalizeRoomState(state) {
  if (!state) return null;
  return {
    ...state,
    is_playing: Boolean(state.playing ?? state.is_playing),
  };
}

export default function NobarRoomPage() {
  const params = useParams();
  const router = useRouter();
  const toast = useToast();
  const { user, isAuthenticated, loading: authLoading } = useAuth();

  const code = useMemo(
    () => String(params?.code || '').trim().toUpperCase(),
    [params?.code]
  );

  // Room & SSE state
  const [roomLoading, setRoomLoading] = useState(true);
  const [roomError, setRoomError] = useState(null); // { status, title, message } | null
  const [roomState, setRoomState] = useState(null);
  const [participants, setParticipants] = useState([]);
  const [messages, setMessages] = useState([]);
  const [sendingChat, setSendingChat] = useState(false);
  const [sseConnected, setSseConnected] = useState(false);
  const [showMobileChat, setShowMobileChat] = useState(true);

  // Series metadata (for Host episode switching)
  const [seriesDetail, setSeriesDetail] = useState(null);
  const [selectedSeason, setSelectedSeason] = useState(1);
  const [seasonEpisodes, setSeasonEpisodes] = useState([]);
  const [episodesLoading, setEpisodesLoading] = useState(false);

  // Stream & HLS state
  const [streamURL, setStreamURL] = useState(null);
  const [subtitles, setSubtitles] = useState([]);
  const [selectedSubtitle, setSelectedSubtitle] = useState('id');
  const [activeSubtitleText, setActiveSubtitleText] = useState('');
  const [streamLoading, setStreamLoading] = useState(false);
  const [streamError, setStreamError] = useState(null);
  const [retryTick, setRetryTick] = useState(0);

  // Video player state
  const videoRef = useRef(null);
  const playerContainerRef = useRef(null);
  const hlsRef = useRef(null);
  const progressBarRef = useRef(null);
  const controlsTimeoutRef = useRef(null);
  const roomStateRef = useRef(null);
  const isHostRef = useRef(false);
  const hasInitialSyncedRef = useRef(false);

  const [playing, setPlaying] = useState(false);
  const [autoplayBlocked, setAutoplayBlocked] = useState(false);
  const [buffering, setBuffering] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [bufferedEnd, setBufferedEnd] = useState(0);
  const [volume, setVolume] = useState(1);
  const [muted, setMuted] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [playbackRate, setPlaybackRate] = useState(1);
  const [showControls, setShowControls] = useState(true);
  const [showSettings, setShowSettings] = useState(false);
  const [settingsTab, setSettingsTab] = useState('main'); // 'main' | 'quality' | 'subtitles' | 'speed'
  const [levels, setLevels] = useState([]);
  const [currentLevel, setCurrentLevel] = useState(-1);
  const [activeResolution, setActiveResolution] = useState(null);

  const isHost = Boolean(
    user?.id && roomState?.host_user_id && user.id === roomState.host_user_id
  );
  roomStateRef.current = roomState;
  isHostRef.current = isHost;

  // Auth guard
  useEffect(() => {
    if (!authLoading && !isAuthenticated && code) {
      router.replace(`/login?redirect=${encodeURIComponent(`/nobar/${code}`)}`);
    }
  }, [authLoading, isAuthenticated, code, router]);

  // Fetch initial room snapshot
  useEffect(() => {
    if (authLoading || !isAuthenticated || !code) return;
    let active = true;

    async function loadRoom() {
      try {
        setRoomLoading(true);
        setRoomError(null);
        const snap = await nobar.getRoom(code);
        if (!active) return;
        setRoomState(snap.state);
        setParticipants(Array.isArray(snap.participants) ? snap.participants : []);
        setMessages(Array.isArray(snap.messages) ? snap.messages : []);
        if (snap.state?.media_type === 'series' && snap.state?.season_number > 0) {
          setSelectedSeason(snap.state.season_number);
        }
      } catch (err) {
        if (!active) return;
        if (err?.status === 404) {
          setRoomError({
            status: 404,
            title: 'Ruang Nobar Tidak Ditemukan',
            message: 'Kode ruang nobar tidak valid atau sesi nobar sudah berakhir.',
          });
        } else {
          setRoomError({
            status: err?.status || 500,
            title: 'Gagal Memuat Ruang Nobar',
            message: err?.message || 'Terjadi kesalahan saat menghubungkan ke ruang nobar.',
          });
        }
      } finally {
        if (active) setRoomLoading(false);
      }
    }

    loadRoom();
    return () => {
      active = false;
    };
  }, [authLoading, isAuthenticated, code]);

  const mediaType = roomState?.media_type;
  const mediaSlug = roomState?.media_slug;
  const seasonNum = roomState?.season_number || 1;
  const episodeNum = roomState?.episode_number || 1;

  // Fetch series metadata if media_type === 'series'
  useEffect(() => {
    if (mediaType !== 'series' || !mediaSlug) return;
    let active = true;

    series
      .getBySlug(mediaSlug)
      .then((data) => {
        if (active) setSeriesDetail(data);
      })
      .catch(() => {});

    return () => {
      active = false;
    };
  }, [mediaType, mediaSlug]);

  // Fetch episodes for selected season
  useEffect(() => {
    if (mediaType !== 'series' || !mediaSlug || !selectedSeason) {
      return;
    }
    let active = true;
    setEpisodesLoading(true);

    series
      .getSeasonEpisodes(mediaSlug, selectedSeason)
      .then((eps) => {
        if (active) setSeasonEpisodes(Array.isArray(eps) ? eps : []);
      })
      .catch(() => {
        if (active) setSeasonEpisodes([]);
      })
      .finally(() => {
        if (active) setEpisodesLoading(false);
      });

    return () => {
      active = false;
    };
  }, [mediaType, mediaSlug, selectedSeason]);

  // Resolve playable stream URL when media or active episode changes

  useEffect(() => {
    if (!mediaType || !mediaSlug) return;
    let active = true;

    async function fetchStream() {
      try {
        setStreamURL(null);
        setAutoplayBlocked(false);
        setStreamLoading(true);
        setStreamError(null);
        setActiveResolution(null);
        hasInitialSyncedRef.current = false;

        let streamData = null;
        for (let attempt = 1; attempt <= 3; attempt++) {
          try {
            streamData =
              mediaType === 'series'
                ? await series.getEpisodeStream(mediaSlug, seasonNum, episodeNum)
                : await playback.getStreamURL(mediaSlug);
            break;
          } catch (err) {
            if (shouldRetryPlaybackError(err, attempt, 3)) {
              await new Promise((r) => setTimeout(r, 2500 * attempt));
              continue;
            }
            throw err;
          }
        }
        if (!active) return;

        if (!streamData || !streamData.url) {
          setStreamError({
            title: 'Stream Belum Tersedia',
            message: 'Sumber video belum tersedia untuk ditonton saat ini.',
            canRetry: false,
          });
          return;
        }

        const rawSubs = streamData.subtitles || [];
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

        let activeStreamURL = streamData.url;
        if (activeStreamURL.includes('youtube.com/watch?v=')) {
          const vidId = activeStreamURL.split('v=')[1]?.split('&')[0];
          if (vidId) {
            activeStreamURL = `https://www.youtube.com/embed/${vidId}?autoplay=1`;
          }
        }
        setStreamURL(activeStreamURL);
      } catch (err) {
        if (active) {
          setStreamError(formatPlaybackError(err, mediaType));
        }
      } finally {
        if (active) setStreamLoading(false);
      }
    }

    fetchStream();
    return () => {
      active = false;
    };
  }, [mediaType, mediaSlug, seasonNum, episodeNum, retryTick]);

  // Sync video element to a room state
  const syncVideoToState = useCallback((rawState, forceSync = false) => {
    const video = videoRef.current;
    const normalized = normalizeRoomState(rawState);
    if (!video || !normalized) return;
    if (!forceSync && isHostRef.current && hasInitialSyncedRef.current) return;

    const targetTime = computeTargetPlaybackTime(normalized);
    if (shouldSeekForSync(video.currentTime, targetTime, 1.5)) {
      try {
        video.currentTime = targetTime;
      } catch {
        // Ignore seek errors before metadata loads
      }
    }

    if (normalized.is_playing && video.paused) {
      video
        .play()
        .then(() => {
          setAutoplayBlocked(false);
        })
        .catch(() => {
          if (!isHostRef.current) {
            setAutoplayBlocked(true);
          }
        });
    } else if (!normalized.is_playing && !video.paused) {
      video.pause();
      setAutoplayBlocked(false);
    }
    hasInitialSyncedRef.current = true;
  }, []);

  // Subscribe to SSE room events
  useEffect(() => {
    if (authLoading || !isAuthenticated || !code || roomError) return;

    const es = new EventSource(nobar.eventsUrl(code), { withCredentials: true });

    es.onopen = () => {
      setSseConnected(true);
    };

    es.onerror = () => {
      setSseConnected(false);
    };

    es.addEventListener('sync', (event) => {
      try {
        const payload = JSON.parse(event.data);
        if (payload?.state) {
          const prevSeason = roomStateRef.current?.season_number;
          setRoomState(payload.state);
          if (
            payload.state.media_type === 'series' &&
            payload.state.season_number > 0 &&
            payload.state.season_number !== prevSeason
          ) {
            setSelectedSeason(payload.state.season_number);
          }
          syncVideoToState(payload.state, !hasInitialSyncedRef.current);
        }
        if (Array.isArray(payload?.participants)) {
          setParticipants(payload.participants);
        }
        if (Array.isArray(payload?.messages)) {
          setMessages((prev) => {
            const seen = new Set(prev.map((m) => m.id));
            const merged = [...prev];
            for (const msg of payload.messages) {
              if (msg?.id && !seen.has(msg.id)) {
                seen.add(msg.id);
                merged.push(msg);
              }
            }
            return merged;
          });
        }
      } catch {
        // Ignore malformed SSE payload
      }
    });

    es.addEventListener('chat', (event) => {
      try {
        const payload = JSON.parse(event.data);
        const msg = payload?.message;
        if (!msg?.id) return;
        setMessages((prev) => {
          if (prev.some((m) => m.id === msg.id)) return prev;
          return [...prev, msg];
        });
      } catch {
        // Ignore malformed SSE payload
      }
    });

    es.addEventListener('presence', (event) => {
      try {
        const payload = JSON.parse(event.data);
        if (Array.isArray(payload?.participants)) {
          setParticipants(payload.participants);
        }
      } catch {
        // Ignore malformed SSE payload
      }
    });

    return () => {
      es.close();
      setSseConnected(false);
    };
  }, [authLoading, isAuthenticated, code, roomError, syncVideoToState]);

  // Stream format detection
  const isHls =
    streamURL &&
    (streamURL.includes('majorplay.net') ||
      streamURL.includes('.m3u8') ||
      streamURL.includes('config-'));

  const isEmbed =
    streamURL &&
    !isHls &&
    (streamURL.includes('/embed') ||
      streamURL.includes('iframe') ||
      streamURL.includes('youtube.com') ||
      streamURL.includes('youtu.be'));

  // Initialize HLS.js or native HTML5 video
  useEffect(() => {
    if (!streamURL || isEmbed || !videoRef.current) return;
    const videoElement = videoRef.current;

    if (isHls) {
      let tokenQuery = '';
      try {
        const parsed = new URL(streamURL);
        tokenQuery = parsed.search.replace(/^\?/, '');
      } catch {
        // Ignore URL parse error
      }

      if (Hls.isSupported()) {
        class PentosHlsLoader extends Hls.DefaultConfig.loader {
          load(context, config, callbacks) {
            if (tokenQuery && context && context.url && !context.url.includes('t=')) {
              context.url += (context.url.includes('?') ? '&' : '?') + tokenQuery;
            }
            super.load(context, config, callbacks);
          }
        }

        const hls = new Hls({
          loader: PentosHlsLoader,
          enableWorker: true,
          lowLatencyMode: false,
          abrEwmaDefaultEstimate: 50000000,
          capLevelToPlayerSize: false,
          maxBufferLength: 60,
          maxMaxBufferLength: 120,
        });

        hlsRef.current = hls;
        hls.loadSource(streamURL);
        hls.attachMedia(videoElement);

        hls.on(Hls.Events.MANIFEST_PARSED, (_event, data) => {
          const foundLevels = data.levels || [];
          setLevels(foundLevels);

          const maxLevelIdx = pickHighestQualityLevelIndex(foundLevels);
          if (maxLevelIdx >= 0) {
            hls.currentLevel = maxLevelIdx;
            hls.loadLevel = maxLevelIdx;
            setCurrentLevel(maxLevelIdx);
            const highestLvl = foundLevels[maxLevelIdx];
            if (highestLvl && (highestLvl.width > 0 || highestLvl.height > 0)) {
              setActiveResolution({
                width: highestLvl.width || 0,
                height: highestLvl.height || 0,
              });
            }
          }

          if (roomStateRef.current) {
            syncVideoToState(roomStateRef.current, true);
          }
        });

        hls.on(Hls.Events.LEVEL_SWITCHED, (_event, data) => {
          const lvl = hls.levels[data.level];
          if (lvl && (lvl.width > 0 || lvl.height > 0)) {
            setActiveResolution({
              width: lvl.width || 0,
              height: lvl.height || 0,
            });
          }
        });

        hls.on(Hls.Events.ERROR, (_event, data) => {
          if (data.fatal) {
            switch (data.type) {
              case Hls.ErrorTypes.NETWORK_ERROR:
                hls.startLoad();
                break;
              case Hls.ErrorTypes.MEDIA_ERROR:
                hls.recoverMediaError();
                break;
              default:
                hls.destroy();
                break;
            }
          }
        });

        return () => {
          hls.destroy();
          hlsRef.current = null;
        };
      } else if (videoElement.canPlayType('application/vnd.apple.mpegurl')) {
        videoElement.src = streamURL;
        return () => {
          videoElement.removeAttribute('src');
          videoElement.load();
        };
      }
    } else {
      videoElement.src = streamURL;
      return () => {
        videoElement.removeAttribute('src');
        videoElement.load();
      };
    }
  }, [streamURL, isHls, isEmbed, syncVideoToState]);

  // Subtitle track handling
  const applySubtitleMode = useCallback((lang) => {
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
          (lang === 'id' &&
            (track.language === 'ind' ||
              (track.label && track.label.toLowerCase().includes('indo'))));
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
  }, []);

  const handleSubtitleChange = (lang) => {
    setSelectedSubtitle(lang);
    applySubtitleMode(lang);
    setShowSettings(false);
    setSettingsTab('main');
  };

  const handleLoadedMetadata = () => {
    const video = videoRef.current;
    if (!video) return;
    setDuration(video.duration || 0);
    applySubtitleMode(selectedSubtitle);
    if (roomStateRef.current) {
      syncVideoToState(roomStateRef.current, true);
    }
  };

  const handleTimeUpdate = () => {
    const video = videoRef.current;
    if (!video) return;
    setCurrentTime(video.currentTime);

    if (selectedSubtitle !== 'off') {
      const tracks = video.textTracks;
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

    if (video.buffered.length > 0) {
      for (let i = video.buffered.length - 1; i >= 0; i--) {
        if (video.buffered.start(i) <= video.currentTime) {
          setBufferedEnd(video.buffered.end(i));
          break;
        }
      }
    }
  };

  // Host-only playback control dispatcher
  const sendHostControl = async (action, overrides = {}) => {
    if (!isHost || !roomState) return;
    const video = videoRef.current;
    const pos =
      overrides.position_sec !== undefined
        ? overrides.position_sec
        : video
          ? video.currentTime
          : roomState.position_sec || 0;
    const nextSeason = overrides.season_number ?? roomState.season_number ?? 0;
    const nextEpisode = overrides.episode_number ?? roomState.episode_number ?? 0;

    // Optimistic local update
    if (video && action !== 'episode') {
      if (action === 'play') {
        video.play().catch(() => {});
      } else if (action === 'pause') {
        video.pause();
      } else if (action === 'seek') {
        video.currentTime = Math.max(0, pos);
      }
    }

    try {
      const updated = await nobar.control(code, {
        action,
        position_sec: Math.max(0, pos),
        season_number: nextSeason,
        episode_number: nextEpisode,
      });
      const nextState = updated?.state ?? (updated?.code ? updated : null);
      if (nextState) {
        setRoomState(normalizeRoomState(nextState));
      }
    } catch (err) {
      toast.error(err?.message || 'Gagal mengirim kontrol pemutaran.');
    }
  };

  const handleTogglePlay = () => {
    if (!isHost || !videoRef.current) return;
    if (videoRef.current.paused) {
      sendHostControl('play');
    } else {
      sendHostControl('pause');
    }
  };

  const handleSkip = (deltaSec) => {
    if (!isHost || !videoRef.current) return;
    const nextPos = Math.max(
      0,
      Math.min(duration || Number.MAX_SAFE_INTEGER, videoRef.current.currentTime + deltaSec)
    );
    sendHostControl('seek', { position_sec: nextPos });
  };

  const handleProgressBarClick = (e) => {
    if (!isHost || !progressBarRef.current || !duration) return;
    const rect = progressBarRef.current.getBoundingClientRect();
    const ratio = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
    sendHostControl('seek', { position_sec: ratio * duration });
  };

  const handleSelectEpisode = (ep) => {
    if (!isHost) return;
    sendHostControl('episode', {
      position_sec: 0,
      season_number: selectedSeason,
      episode_number: ep.episode_number,
    });
  };

  // Local player controls (Volume, Mute, Quality, Speed, Fullscreen)
  const handleVolumeChange = (e) => {
    const val = parseFloat(e.target.value);
    setVolume(val);
    setMuted(val === 0);
    if (videoRef.current) {
      videoRef.current.volume = val;
      videoRef.current.muted = val === 0;
    }
  };

  const toggleMute = () => {
    if (!videoRef.current) return;
    const nextMuted = !muted;
    setMuted(nextMuted);
    videoRef.current.muted = nextMuted;
    if (!nextMuted && volume === 0) {
      setVolume(0.5);
      videoRef.current.volume = 0.5;
    }
  };

  const handleQualityChange = (lvlIdx) => {
    setCurrentLevel(lvlIdx);
    if (hlsRef.current) {
      hlsRef.current.currentLevel = lvlIdx;
      hlsRef.current.loadLevel = lvlIdx;
      if (lvlIdx >= 0 && hlsRef.current.levels[lvlIdx]) {
        const lvl = hlsRef.current.levels[lvlIdx];
        if (lvl.width > 0 || lvl.height > 0) {
          setActiveResolution({ width: lvl.width || 0, height: lvl.height || 0 });
        }
      }
    }
    setShowSettings(false);
    setSettingsTab('main');
  };

  const handleSpeedChange = (rate) => {
    setPlaybackRate(rate);
    if (videoRef.current) {
      videoRef.current.playbackRate = rate;
    }
    setShowSettings(false);
    setSettingsTab('main');
  };

  const toggleFullscreen = () => {
    const el = playerContainerRef.current;
    if (!el) return;
    if (!document.fullscreenElement) {
      el.requestFullscreen?.().catch(() => {});
      setFullscreen(true);
    } else {
      document.exitFullscreen?.().catch(() => {});
      setFullscreen(false);
    }
  };

  usePlayerShortcuts({
    enabled: Boolean(streamURL && !isEmbed),
    canControlPlayback: isHost,
    skipSeconds: 5,
    onTogglePlay: handleTogglePlay,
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
      revealControls();
    },
  });

  useEffect(() => {
    const onFsChange = () => setFullscreen(Boolean(document.fullscreenElement));
    document.addEventListener('fullscreenchange', onFsChange);
    return () => document.removeEventListener('fullscreenchange', onFsChange);
  }, []);

  useEffect(() => () => clearTimeout(controlsTimeoutRef.current), []);

  const revealControls = () => {
    setShowControls(true);
    if (controlsTimeoutRef.current) clearTimeout(controlsTimeoutRef.current);
    controlsTimeoutRef.current = setTimeout(() => {
      if (!showSettings && playing) {
        setShowControls(false);
      }
    }, 3000);
  };

  const handleShareInvite = async () => {
    const shareUrl = formatNobarRoomShareUrl(window.location.origin, code);
    const outcome = await shareOrCopyLink({
      title: `Nobar ${roomState?.title || 'MARU Cinema'}`,
      text: `Gabung nonton bareng di MARU Cinema! Kode ruang: ${code}`,
      url: shareUrl,
    });
    if (outcome === 'copied') {
      toast.success('Link nobar berhasil disalin.');
    } else if (outcome === 'error') {
      toast.error('Gagal menyalin link nobar.');
    }
  };

  const handleSendChat = async (text) => {
    setSendingChat(true);
    try {
      const res = await nobar.sendChat(code, text);
      const msg = res?.message ?? (res?.id ? res : null);
      if (msg?.id) {
        setMessages((prev) =>
          prev.some((m) => m.id === msg.id) ? prev : [...prev, msg]
        );
      }
    } catch (err) {
      toast.error(err?.message || 'Gagal mengirim pesan.');
      throw err;
    } finally {
      setSendingChat(false);
    }
  };

  const activeResBadge = activeResolution
    ? classifyResolution(activeResolution.width, activeResolution.height)?.badgeLabel
    : null;

  const backHref = roomState
    ? roomState.media_type === 'series'
      ? `/series/${roomState.media_slug}`
      : `/film/${roomState.media_slug}`
    : '/';

  const progressPct = duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0;
  const bufferedPct = duration > 0 ? Math.min(100, (bufferedEnd / duration) * 100) : 0;

  // Loading / Auth pending state
  if (authLoading || roomLoading) {
    return (
      <main className="min-h-screen bg-[#0b0c0f] text-white flex flex-col items-center justify-center px-4">
        <div className="w-10 h-10 rounded-full border-2 border-white/15 border-t-[#e11d48] animate-spin mb-4" />
        <p className="text-sm text-zinc-400">Menyiapkan ruang nobar...</p>
      </main>
    );
  }

  // Room not found / error state
  if (roomError) {
    return (
      <main className="min-h-screen bg-[#0b0c0f] text-white flex items-center justify-center px-4">
        <div className="max-w-md w-full bg-[#14181c] border border-white/[0.08] rounded-lg p-6 text-center space-y-4">
          <div className="w-12 h-12 rounded-full bg-[#e11d48]/15 border border-[#e11d48]/30 flex items-center justify-center mx-auto">
            <WarningCircle weight="fill" className="w-6 h-6 text-[#e11d48]" />
          </div>
          <div className="space-y-1.5">
            <h1 className="text-lg font-bold text-white">{roomError.title}</h1>
            <p className="text-sm text-zinc-400 leading-relaxed">{roomError.message}</p>
          </div>
          <div className="flex items-center justify-center gap-3 pt-2">
            <Link
              href="/"
              className="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-sm font-semibold transition-colors"
            >
              <ArrowLeft weight="bold" className="w-4 h-4" />
              <span>Kembali ke Beranda</span>
            </Link>
          </div>
        </div>
      </main>
    );
  }

  return (
    <div className="min-h-screen bg-[#0b0c0f] text-white flex flex-col">
      {/* Top Header Bar */}
      <header className="border-b border-white/[0.08] bg-[#14181c]/95 backdrop-blur-sm sticky top-0 z-30">
        <div className="max-w-[1600px] mx-auto px-3 sm:px-5 h-14 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 sm:gap-3 min-w-0">
            <Link
              href={backHref}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md bg-[#0b0c0f] hover:bg-white/[0.06] border border-white/[0.08] text-xs font-medium text-zinc-300 hover:text-white transition-colors shrink-0"
            >
              <ArrowLeft weight="bold" className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">Keluar</span>
            </Link>

            <div className="min-w-0">
              <div className="flex items-center gap-2">
                <h1 className="text-sm font-semibold text-white truncate">
                  {roomState?.title || 'Nobar MARU Cinema'}
                </h1>
                {roomState?.media_type === 'series' && roomState?.episode_number > 0 && (
                  <span className="text-[11px] font-medium text-zinc-400 shrink-0">
                    S{roomState.season_number} · E{roomState.episode_number}
                  </span>
                )}
              </div>
              <div className="flex items-center gap-2 text-[11px] text-zinc-400">
                <span className="inline-flex items-center gap-1">
                  <span
                    className={`w-1.5 h-1.5 rounded-full ${
                      sseConnected ? 'bg-[#00e054]' : 'bg-amber-400'
                    }`}
                  />
                  {sseConnected ? 'Terhubung' : 'Menyambung...'}
                </span>
                <span>·</span>
                <span>{participants.length} peserta</span>
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            {/* Room Code Badge */}
            <span className="hidden md:inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md bg-[#0b0c0f] border border-white/[0.08] text-xs font-mono tracking-wider text-zinc-200">
              {code}
            </span>

            {/* Host / Peserta Badge */}
            {isHost ? (
              <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-[#e11d48]/15 border border-[#e11d48]/30 text-rose-400 text-xs font-semibold">
                <Crown weight="fill" className="w-3.5 h-3.5" />
                <span>Host</span>
              </span>
            ) : (
              <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-white/[0.05] border border-white/[0.08] text-zinc-300 text-xs font-medium">
                <UsersThree weight="regular" className="w-3.5 h-3.5" />
                <span>Peserta</span>
              </span>
            )}

            {/* Salin Link */}
            <button
              type="button"
              onClick={handleShareInvite}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-xs font-semibold transition-colors"
            >
              <Copy weight="bold" className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">Salin Link</span>
            </button>

            {/* Mobile Chat Toggle */}
            <button
              type="button"
              onClick={() => setShowMobileChat((prev) => !prev)}
              aria-label="Tampilkan atau sembunyikan panel chat"
              className="lg:hidden inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md bg-[#0b0c0f] border border-white/[0.08] text-zinc-200 text-xs font-medium"
            >
              <ChatCircle weight={showMobileChat ? 'fill' : 'regular'} className="w-4 h-4" />
              <span>Chat</span>
            </button>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="flex-1 max-w-[1600px] w-full mx-auto p-3 sm:p-5 flex flex-col lg:flex-row gap-4">
        {/* Left Column: Video Player + Series Episode Selector */}
        <div className="flex-1 min-w-0 flex flex-col gap-4">
          <div
            ref={playerContainerRef}
            onMouseMove={revealControls}
            onMouseLeave={() => playing && !showSettings && setShowControls(false)}
            className="relative w-full aspect-video bg-black rounded-lg overflow-hidden border border-white/[0.08] select-none"
          >
            {streamLoading ? (
              <div className="absolute inset-0 flex flex-col items-center justify-center bg-black/90 z-20">
                <div className="w-10 h-10 rounded-full border-2 border-white/15 border-t-[#e11d48] animate-spin mb-3" />
                <p className="text-xs text-zinc-400">Memuat stream video...</p>
              </div>
            ) : streamError ? (
              <div className="absolute inset-0 flex flex-col items-center justify-center bg-[#0b0c0f] p-6 text-center z-20">
                <WarningCircle weight="fill" className="w-10 h-10 text-[#e11d48] mb-3" />
                <h2 className="text-base font-bold text-white mb-1">{streamError.title}</h2>
                <p className="text-xs text-zinc-400 max-w-md mb-4">{streamError.message}</p>
                {streamError.canRetry && (
                  <button
                    type="button"
                    onClick={() => setRetryTick((n) => n + 1)}
                    className="px-4 py-2 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white text-xs font-semibold transition-colors"
                  >
                    Coba Lagi
                  </button>
                )}
              </div>
            ) : isEmbed ? (
              <iframe
                src={streamURL}
                className="w-full h-full border-0"
                allowFullScreen
                allow="autoplay; encrypted-media; picture-in-picture"
                title={roomState?.title || 'Pemutar Nobar'}
              />
            ) : (
              <video
                ref={videoRef}
                playsInline
                crossOrigin={isHls ? 'anonymous' : undefined}
                className="w-full h-full object-contain bg-black"
                onClick={() => {
                  if (isHost) {
                    handleTogglePlay();
                  } else {
                    revealControls();
                  }
                }}
                onPlay={() => {
                  setPlaying(true);
                  setAutoplayBlocked(false);
                }}
                onPause={() => setPlaying(false)}
                onWaiting={() => setBuffering(true)}
                onPlaying={() => setBuffering(false)}
                onCanPlay={() => setBuffering(false)}
                onTimeUpdate={handleTimeUpdate}
                onLoadedMetadata={handleLoadedMetadata}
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
            )}

            {/* Custom Subtitle Overlay */}
            {!isEmbed && activeSubtitleText && selectedSubtitle !== 'off' && (
              <div
                className={`absolute left-0 right-0 pointer-events-none flex justify-center text-center z-20 transition-all duration-200 px-4 ${
                  showControls ? 'bottom-20 sm:bottom-24' : 'bottom-6 sm:bottom-10'
                }`}
              >
                <span
                  className="inline-block max-w-3xl px-3 py-1 rounded text-white font-medium text-base sm:text-xl leading-snug whitespace-pre-line text-center"
                  style={{
                    backgroundColor: 'rgba(0, 0, 0, 0.65)',
                    textShadow: '0 1px 2px rgba(0, 0, 0, 0.9)',
                  }}
                >
                  {activeSubtitleText}
                </span>
              </div>
            )}

            {/* Buffering Spinner */}
            {buffering && !isEmbed && !streamLoading && (
              <div className="absolute inset-0 flex items-center justify-center pointer-events-none z-10">
                <div className="w-12 h-12 rounded-full border-2 border-white/20 border-t-[#e11d48] animate-spin" />
              </div>
            )}

            {/* Non-host Autoplay Block Recovery Overlay */}
            {autoplayBlocked && !isHost && !isEmbed && !streamLoading && !streamError && (
              <div className="absolute inset-0 flex items-center justify-center bg-black/60 z-30">
                <button
                  type="button"
                  onClick={() => {
                    const video = videoRef.current;
                    if (!video) return;
                    const state = normalizeRoomState(roomStateRef.current);
                    if (state) {
                      const targetTime = computeTargetPlaybackTime(state);
                      if (shouldSeekForSync(video.currentTime, targetTime, 1.5)) {
                        try {
                          video.currentTime = targetTime;
                        } catch {
                          // Ignore seek errors before metadata loads
                        }
                      }
                    }
                    video
                      .play()
                      .then(() => setAutoplayBlocked(false))
                      .catch(() => setAutoplayBlocked(true));
                  }}
                  className="inline-flex items-center gap-2 px-5 py-3 rounded-lg bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors shadow-lg"
                >
                  <Play size={18} weight="fill" />
                  Klik untuk Sinkronisasi & Putar
                </button>
              </div>
            )}

            {/* Player Controls Overlay */}
            {!isEmbed && !streamLoading && !streamError && (
              <div
                className={`absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/90 via-black/50 to-transparent pt-12 pb-3 px-3 sm:px-4 transition-opacity duration-200 z-20 ${
                  showControls || !playing ? 'opacity-100' : 'opacity-0 pointer-events-none'
                }`}
              >
                {/* Progress Bar */}
                <div
                  ref={progressBarRef}
                  onClick={handleProgressBarClick}
                  className={`relative h-1.5 bg-white/20 rounded-full mb-3 ${
                    isHost ? 'cursor-pointer hover:h-2 transition-all' : 'cursor-default'
                  }`}
                >
                  <div
                    className="absolute inset-y-0 left-0 bg-white/30 rounded-full"
                    style={{ width: `${bufferedPct}%` }}
                  />
                  <div
                    className="absolute inset-y-0 left-0 bg-[#e11d48] rounded-full"
                    style={{ width: `${progressPct}%` }}
                  />
                </div>

                {/* Controls Row */}
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2 sm:gap-3">
                    {isHost ? (
                      <>
                        <button
                          type="button"
                          onClick={handleTogglePlay}
                          aria-label={playing ? 'Jeda' : 'Putar'}
                          className="p-1.5 rounded-md hover:bg-white/10 text-white transition-colors"
                        >
                          {playing ? (
                            <Pause weight="fill" className="w-5 h-5" />
                          ) : (
                            <Play weight="fill" className="w-5 h-5" />
                          )}
                        </button>

                        <button
                          type="button"
                          onClick={() => handleSkip(-10)}
                          aria-label="Mundur 10 detik"
                          className="p-1.5 rounded-md hover:bg-white/10 text-zinc-200 transition-colors"
                        >
                          <ArrowCounterClockwise weight="bold" className="w-4 h-4" />
                        </button>

                        <button
                          type="button"
                          onClick={() => handleSkip(10)}
                          aria-label="Maju 10 detik"
                          className="p-1.5 rounded-md hover:bg-white/10 text-zinc-200 transition-colors"
                        >
                          <ArrowClockwise weight="bold" className="w-4 h-4" />
                        </button>
                      </>
                    ) : (
                      <span className="inline-flex items-center gap-1.5 px-2 py-1 rounded bg-white/10 text-[11px] font-medium text-zinc-200">
                        <Crown weight="fill" className="w-3 h-3 text-[#e11d48]" />
                        <span>Dikontrol oleh Host</span>
                      </span>
                    )}

                    {/* Volume */}
                    <div className="flex items-center gap-1.5">
                      <button
                        type="button"
                        onClick={toggleMute}
                        aria-label={muted ? 'Aktifkan suara' : 'Bisukan'}
                        className="p-1.5 rounded-md hover:bg-white/10 text-zinc-200 transition-colors"
                      >
                        {muted || volume === 0 ? (
                          <SpeakerSlash weight="fill" className="w-4 h-4" />
                        ) : volume < 0.5 ? (
                          <SpeakerLow weight="fill" className="w-4 h-4" />
                        ) : (
                          <SpeakerHigh weight="fill" className="w-4 h-4" />
                        )}
                      </button>
                      <input
                        type="range"
                        min="0"
                        max="1"
                        step="0.05"
                        value={muted ? 0 : volume}
                        onChange={handleVolumeChange}
                        aria-label="Volume"
                        className="hidden sm:block w-16 accent-[#e11d48] cursor-pointer"
                      />
                    </div>

                    <span className="text-[11px] text-zinc-300 font-mono tabular-nums">
                      {formatTime(currentTime)} / {formatTime(duration)}
                    </span>
                  </div>

                  {/* Right Controls: Quality badge, Settings, Fullscreen */}
                  <div className="flex items-center gap-1.5 relative">
                    {activeResBadge && (
                      <span className="hidden sm:inline-block px-1.5 py-0.5 rounded bg-white/10 text-[10px] font-semibold text-zinc-200">
                        {activeResBadge}
                      </span>
                    )}

                    <button
                      type="button"
                      onClick={() => {
                        setShowSettings((prev) => !prev);
                        setSettingsTab('main');
                      }}
                      aria-label="Pengaturan pemutar"
                      className="p-1.5 rounded-md hover:bg-white/10 text-zinc-200 transition-colors"
                    >
                      <Gear weight="fill" className="w-4 h-4" />
                    </button>

                    <button
                      type="button"
                      onClick={toggleFullscreen}
                      aria-label={fullscreen ? 'Keluar layar penuh' : 'Layar penuh'}
                      className="p-1.5 rounded-md hover:bg-white/10 text-zinc-200 transition-colors"
                    >
                      {fullscreen ? (
                        <ArrowsIn weight="bold" className="w-4 h-4" />
                      ) : (
                        <ArrowsOut weight="bold" className="w-4 h-4" />
                      )}
                    </button>

                    {/* Settings Popover */}
                    {showSettings && (
                      <div className="absolute right-0 bottom-10 w-60 bg-[#14181c] border border-white/[0.1] rounded-lg shadow-xl overflow-hidden z-30 text-xs">
                        {settingsTab === 'main' && (
                          <div className="py-1">
                            {levels.length > 0 && (
                              <button
                                type="button"
                                onClick={() => setSettingsTab('quality')}
                                className="w-full px-3.5 py-2.5 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                              >
                                <span>Kualitas</span>
                                <span className="text-zinc-400">
                                  {currentLevel === -1
                                    ? 'Otomatis'
                                    : formatLevelMenuLabel(
                                        levels[currentLevel],
                                        currentLevel,
                                        levels
                                      )}
                                </span>
                              </button>
                            )}
                            <button
                              type="button"
                              onClick={() => setSettingsTab('subtitles')}
                              className="w-full px-3.5 py-2.5 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                            >
                              <span>Subtitle</span>
                              <span className="text-zinc-400">
                                {selectedSubtitle === 'off' ? 'Mati' : selectedSubtitle.toUpperCase()}
                              </span>
                            </button>
                            <button
                              type="button"
                              onClick={() => setSettingsTab('speed')}
                              className="w-full px-3.5 py-2.5 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                            >
                              <span>Kecepatan</span>
                              <span className="text-zinc-400">{playbackRate}x</span>
                            </button>
                          </div>
                        )}

                        {settingsTab === 'quality' && (
                          <div className="py-1 max-h-60 overflow-y-auto">
                            <button
                              type="button"
                              onClick={() => setSettingsTab('main')}
                              className="w-full px-3.5 py-2 text-left text-zinc-400 hover:text-white border-b border-white/[0.08] font-semibold"
                            >
                              Kembali · Kualitas
                            </button>
                            <button
                              type="button"
                              onClick={() => handleQualityChange(-1)}
                              className="w-full px-3.5 py-2 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                            >
                              <span>Otomatis</span>
                              {currentLevel === -1 && <Check className="w-3.5 h-3.5 text-[#e11d48]" />}
                            </button>
                            {getSortedQualityLevels(levels).map(({ index: lvlIdx, level: lvl }) => (
                              <button
                                key={lvlIdx}
                                type="button"
                                onClick={() => handleQualityChange(lvlIdx)}
                                className="w-full px-3.5 py-2 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                              >
                                <span>{formatLevelMenuLabel(lvl, lvlIdx, levels)}</span>
                                {currentLevel === lvlIdx && (
                                  <Check className="w-3.5 h-3.5 text-[#e11d48]" />
                                )}
                              </button>
                            ))}
                          </div>
                        )}

                        {settingsTab === 'subtitles' && (
                          <div className="py-1 max-h-60 overflow-y-auto">
                            <button
                              type="button"
                              onClick={() => setSettingsTab('main')}
                              className="w-full px-3.5 py-2 text-left text-zinc-400 hover:text-white border-b border-white/[0.08] font-semibold"
                            >
                              Kembali · Subtitle
                            </button>
                            <button
                              type="button"
                              onClick={() => handleSubtitleChange('off')}
                              className="w-full px-3.5 py-2 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                            >
                              <span>Nonaktif</span>
                              {selectedSubtitle === 'off' && (
                                <Check className="w-3.5 h-3.5 text-[#e11d48]" />
                              )}
                            </button>
                            {subtitles.map((sub, idx) => {
                              const lang = sub.lang || 'id';
                              return (
                                <button
                                  key={`${lang}-${idx}`}
                                  type="button"
                                  onClick={() => handleSubtitleChange(lang)}
                                  className="w-full px-3.5 py-2 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                                >
                                  <span>{sub.label || lang.toUpperCase()}</span>
                                  {selectedSubtitle === lang && (
                                    <Check className="w-3.5 h-3.5 text-[#e11d48]" />
                                  )}
                                </button>
                              );
                            })}
                          </div>
                        )}

                        {settingsTab === 'speed' && (
                          <div className="py-1">
                            <button
                              type="button"
                              onClick={() => setSettingsTab('main')}
                              className="w-full px-3.5 py-2 text-left text-zinc-400 hover:text-white border-b border-white/[0.08] font-semibold"
                            >
                              Kembali · Kecepatan
                            </button>
                            {[0.5, 0.75, 1, 1.25, 1.5, 2].map((rate) => (
                              <button
                                key={rate}
                                type="button"
                                onClick={() => handleSpeedChange(rate)}
                                className="w-full px-3.5 py-2 flex items-center justify-between hover:bg-white/[0.06] text-zinc-200"
                              >
                                <span>{rate}x</span>
                                {playbackRate === rate && (
                                  <Check className="w-3.5 h-3.5 text-[#e11d48]" />
                                )}
                              </button>
                            ))}
                          </div>
                        )}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            )}
          </div>

          {/* Series Episode Selector (Host can switch episodes) */}
          {roomState?.media_type === 'series' && (
            <section className="bg-[#14181c] border border-white/[0.08] rounded-lg p-4 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-semibold text-white">Daftar Episode</h2>
                  <p className="text-xs text-zinc-400">
                    {isHost
                      ? 'Pilih episode untuk diputar bersama seluruh peserta.'
                      : 'Hanya Host yang dapat mengganti episode.'}
                  </p>
                </div>

                {Array.isArray(seriesDetail?.seasons) && seriesDetail.seasons.length > 0 && (
                  <div className="flex items-center gap-1.5 flex-wrap">
                    {seriesDetail.seasons.map((s) => {
                      const sNum = s.season_number ?? s;
                      return (
                        <button
                          key={sNum}
                          type="button"
                          onClick={() => setSelectedSeason(sNum)}
                          className={`px-2.5 py-1 rounded-md text-xs font-medium border transition-colors ${
                            selectedSeason === sNum
                              ? 'bg-[#e11d48] border-[#e11d48] text-white'
                              : 'bg-[#0b0c0f] border-white/[0.08] text-zinc-300 hover:text-white'
                          }`}
                        >
                          Season {sNum}
                        </button>
                      );
                    })}
                  </div>
                )}
              </div>

              {episodesLoading ? (
                <p className="text-xs text-zinc-400 py-2">Memuat daftar episode...</p>
              ) : seasonEpisodes.length === 0 ? (
                <p className="text-xs text-zinc-500 py-2">Belum ada episode pada season ini.</p>
              ) : (
                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-2 max-h-52 overflow-y-auto pr-1">
                  {seasonEpisodes.map((ep) => {
                    const isActive =
                      roomState.season_number === selectedSeason &&
                      roomState.episode_number === ep.episode_number;
                    return (
                      <button
                        key={ep.episode_number}
                        type="button"
                        disabled={!isHost}
                        onClick={() => handleSelectEpisode(ep)}
                        className={`text-left px-3 py-2 rounded-md border text-xs transition-colors ${
                          isActive
                            ? 'bg-[#e11d48]/15 border-[#e11d48]/50 text-white'
                            : 'bg-[#0b0c0f] border-white/[0.08] text-zinc-300 hover:text-white hover:border-white/20'
                        } disabled:opacity-70 disabled:cursor-not-allowed`}
                      >
                        <div className="font-semibold truncate">
                          Episode {ep.episode_number}
                        </div>
                        {(ep.name || ep.title) && (
                          <div className="text-[11px] text-zinc-400 truncate mt-0.5">
                            {ep.name || ep.title}
                          </div>
                        )}
                      </button>
                    );
                  })}
                </div>
              )}
            </section>
          )}
        </div>

        {/* Right Column: Chat & Participants Sidebar */}
        <div className={`${showMobileChat ? 'block' : 'hidden'} lg:block w-full lg:w-80 xl:w-96 shrink-0`}>
          <NobarChatPanel
            messages={messages}
            participants={participants}
            onSendMessage={handleSendChat}
            sending={sendingChat}
            currentUserId={user?.id}
            className="h-[440px] lg:h-[calc(100vh-6.5rem)] lg:sticky lg:top-[4.5rem]"
          />
        </div>
      </main>
    </div>
  );
}
