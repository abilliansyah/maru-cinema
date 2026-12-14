'use client';

import { useEffect, useState, useRef, useCallback } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import {
  ArrowLeft,
  Play,
  Pause,
  SpeakerHigh,
  SpeakerLow,
  SpeakerSlash,
  ArrowsOut,
  ArrowsIn,
  ArrowCounterClockwise,
  ArrowClockwise,
  Gear,
  Check,
  PictureInPicture,
  WarningCircle,
  Key,
} from '@phosphor-icons/react';
import Hls from 'hls.js';
import { catalog, playback, history } from '@/lib/api';
import { shouldRetryPlaybackError, formatPlaybackError } from '@/lib/playbackErrors';
import {
  classifyResolution,
  pickHighestQualityLevelIndex,
  getSortedQualityLevels,
  formatLevelMenuLabel,
} from '@/lib/hlsQuality';
import { useAuth } from '@/hooks/useAuth';

export default function WatchPage() {
  const params = useParams();
  const router = useRouter();
  const { isAuthenticated } = useAuth();
  const videoRef = useRef(null);
  const containerRef = useRef(null);
  const hlsRef = useRef(null);
  const controlsTimeoutRef = useRef(null);
  const savedProgressRef = useRef(0);
  const hasRestoredProgressRef = useRef(false);

  // Film & Stream States
  const [film, setFilm] = useState(null);
  const [streamURL, setStreamURL] = useState(null);
  const [subtitles, setSubtitles] = useState([]);
  const [selectedSubtitle, setSelectedSubtitle] = useState('id'); // 'id' | 'off' | etc.
  const [activeSubtitleText, setActiveSubtitleText] = useState('');
  const [showSubtitleMenu, setShowSubtitleMenu] = useState(false);
  const [loading, setLoading] = useState(true);
  const [buffering, setBuffering] = useState(false);
  const [error, setError] = useState(null);
  const [elapsedSeconds, setElapsedSeconds] = useState(0);
  const [retryTick, setRetryTick] = useState(0);

  // Playback States
  const [playing, setPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [bufferedEnd, setBufferedEnd] = useState(0);
  const [volume, setVolume] = useState(1);
  const [muted, setMuted] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [playbackRate, setPlaybackRate] = useState(1);

  // UI & Menu States
  const [showControls, setShowControls] = useState(true);
  const [showSettings, setShowSettings] = useState(false);
  const [settingsTab, setSettingsTab] = useState('main'); // 'main' | 'quality' | 'speed' | 'subtitles'
  const [skipFeedback, setSkipFeedback] = useState(null); // { text, key }

  // Hover Scrubber States
  const [hoverTime, setHoverTime] = useState(null);
  const [hoverPos, setHoverPos] = useState(0);
  const [isScrubbing, setIsScrubbing] = useState(false);
  const progressBarRef = useRef(null);

  // HLS Levels / Quality
  const [levels, setLevels] = useState([]);
  const [currentLevel, setCurrentLevel] = useState(-1); // -1 = Auto
  const [activeResolution, setActiveResolution] = useState(null); // { width, height } | null

  // Countdown timer for stream gate unlock
  useEffect(() => {
    if (!loading) return;
    const interval = setInterval(() => {
      setElapsedSeconds((prev) => prev + 1);
    }, 1000);
    return () => clearInterval(interval);
  }, [loading]);

  const handleRetry = useCallback(() => {
    setElapsedSeconds(0);
    setError(null);
    setActiveResolution(null);
    setLoading(true);
    setRetryTick((n) => n + 1);
  }, []);

  // Fetch Film and Stream URL
  useEffect(() => {
    if (!isAuthenticated) {
      router.push(`/login?redirect=/watch/${params.slug}`);
      return;
    }

    let active = true;

    async function fetchData() {
      try {
        setLoading(true);
        setElapsedSeconds(0);
        setError(null);

        const filmData = await catalog.getBySlug(params.slug);
        if (!active) return;
        setFilm(filmData);

        if (filmData.licensed === false) {
          setError({
            title: 'Film Tidak Tersedia',
            message: 'Film ini tidak tersedia untuk ditonton saat ini.',
            isSessionExpired: false,
            canRetry: false,
          });
          return;
        }

        // Retry only transient 502 upstream errors; fail fast on expired IDLIX session
        let streamData = null;
        for (let attempt = 1; attempt <= 3; attempt++) {
          try {
            streamData = await playback.getStreamURL(params.slug);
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
          setError({
            title: 'Stream Belum Tersedia',
            message: 'Film ini belum tersedia untuk ditonton. Silakan coba film lain.',
            isSessionExpired: false,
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
          setError(formatPlaybackError(err, 'film'));
        }
      } finally {
        if (active) setLoading(false);
      }
    }

    fetchData();

    return () => {
      active = false;
    };
  }, [params.slug, isAuthenticated, router, retryTick]);

  // Stream format check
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
      } catch (e) {
        console.warn('[Player] URL parse error:', e);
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

        hls.on(Hls.Events.MANIFEST_PARSED, (event, data) => {
          console.log('[Player] HLS manifest parsed. Levels found:', data.levels.length);
          const foundLevels = data.levels || [];
          setLevels(foundLevels);

          // Select true highest resolution/bitrate level regardless of playlist order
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

          videoElement.play().catch(() => {});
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
            console.error('[Player] HLS fatal error:', data.type, data.details);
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
      }
    } else {
      videoElement.src = streamURL;
    }
  }, [streamURL, isHls, isEmbed]);

  // Video Event Handlers (Time, Buffer, Events)
  const handleTimeUpdate = () => {
    if (!videoRef.current || isScrubbing) return;
    setCurrentTime(videoRef.current.currentTime);

    // Sync active subtitle text with current playback time
    if (selectedSubtitle !== 'off') {
      const tracks = videoRef.current.textTracks;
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

    // Calculate buffered range
    const video = videoRef.current;
    if (video.buffered.length > 0) {
      for (let i = video.buffered.length - 1; i >= 0; i--) {
        if (video.buffered.start(i) <= video.currentTime) {
          setBufferedEnd(video.buffered.end(i));
          break;
        }
      }
    }
  };

  // Apply Subtitle Track Mode (gunakan mode 'hidden' agar WebVTT cue tetap aktif tanpa shadow-DOM glitch)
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
  }, []);

  const handleSubtitleChange = (lang) => {
    setSelectedSubtitle(lang);
    applySubtitleMode(lang);
    setShowSubtitleMenu(false);
  };

  const toggleSubtitlesQuick = () => {
    if (selectedSubtitle === 'off') {
      const nextLang = subtitles.length > 0 ? (subtitles[0].lang || 'id') : 'id';
      handleSubtitleChange(nextLang);
    } else {
      handleSubtitleChange('off');
    }
  };

  const tryRestoreProgress = useCallback(() => {
    const video = videoRef.current;
    const saved = savedProgressRef.current;
    if (
      !video ||
      hasRestoredProgressRef.current ||
      video.readyState < 1 ||
      saved <= 5
    ) {
      return;
    }
    const videoDuration = video.duration || 0;
    if (videoDuration > 0 && saved < videoDuration - 10) {
      video.currentTime = saved;
      hasRestoredProgressRef.current = true;
    }
  }, []);

  const handleLoadedMetadata = () => {
    if (videoRef.current) {
      setDuration(videoRef.current.duration || 0);
      tryRestoreProgress();
      if (videoRef.current.videoWidth > 0 || videoRef.current.videoHeight > 0) {
        setActiveResolution({
          width: videoRef.current.videoWidth || 0,
          height: videoRef.current.videoHeight || 0,
        });
      }
      setTimeout(() => {
        applySubtitleMode(selectedSubtitle);
      }, 300);
    }
  };

  // Load saved watch history progress for this film
  useEffect(() => {
    if (!isAuthenticated || !film) return;
    let active = true;
    hasRestoredProgressRef.current = false;
    savedProgressRef.current = 0;

    history
      .list(20)
      .then((items) => {
        if (!active || !Array.isArray(items)) return;
        const match = items.find(
          (item) => item.media_type === 'film' && item.media_slug === params.slug
        );
        if (!match || !match.progress_seconds) return;
        savedProgressRef.current = match.progress_seconds;
        tryRestoreProgress();
      })
      .catch(() => {});

    return () => {
      active = false;
    };
  }, [isAuthenticated, film, params.slug, tryRestoreProgress]);

  // Periodically record playback progress while playing, and on pause/cleanup
  const reportProgress = useCallback(() => {
    const video = videoRef.current;
    if (!isAuthenticated || !film || !video) return;
    const progressSec = Math.floor(video.currentTime || 0);
    const durationSec = Math.floor(video.duration || 0);
    if (progressSec <= 5) return;

    history
      .record({
        media_type: 'film',
        media_slug: params.slug,
        title: film.title || '',
        poster_url: film.poster_url || '',
        progress_seconds: progressSec,
        duration_seconds: durationSec,
      })
      .catch(() => {});
  }, [isAuthenticated, film, params.slug]);

  useEffect(() => {
    if (!playing) return;
    const interval = setInterval(reportProgress, 15000);
    return () => {
      clearInterval(interval);
      reportProgress();
    };
  }, [playing, reportProgress]);

  const handleVideoResize = () => {
    if (
      videoRef.current &&
      (videoRef.current.videoWidth > 0 || videoRef.current.videoHeight > 0)
    ) {
      setActiveResolution({
        width: videoRef.current.videoWidth || 0,
        height: videoRef.current.videoHeight || 0,
      });
    }
  };

  // Auto-hide controls
  const resetControlsTimeout = useCallback(() => {
    if (controlsTimeoutRef.current) {
      clearTimeout(controlsTimeoutRef.current);
    }
    setShowControls(true);

    if (playing && !showSettings) {
      controlsTimeoutRef.current = setTimeout(() => {
        setShowControls(false);
      }, 2800);
    }
  }, [playing, showSettings]);

  useEffect(() => {
    return () => {
      if (controlsTimeoutRef.current) {
        clearTimeout(controlsTimeoutRef.current);
      }
    };
  }, []);

  // Play / Pause
  const togglePlay = useCallback(() => {
    if (!videoRef.current) return;
    if (videoRef.current.paused) {
      videoRef.current.play().then(() => setPlaying(true)).catch(() => {});
    } else {
      videoRef.current.pause();
      setPlaying(false);
    }
    resetControlsTimeout();
  }, [resetControlsTimeout]);

  // Skip Seconds (-10s / +10s)
  const skip = useCallback(
    (seconds) => {
      if (!videoRef.current) return;
      const newTime = Math.max(0, Math.min(duration || 999999, videoRef.current.currentTime + seconds));
      videoRef.current.currentTime = newTime;
      setCurrentTime(newTime);

      setSkipFeedback({
        text: seconds > 0 ? `+${seconds}s` : `${seconds}s`,
        direction: seconds > 0 ? 'right' : 'left',
        key: Date.now(),
      });

      resetControlsTimeout();
    },
    [duration, resetControlsTimeout]
  );

  // Volume & Mute
  const handleVolumeChange = (e) => {
    const newVol = parseFloat(e.target.value);
    setVolume(newVol);
    if (videoRef.current) {
      videoRef.current.volume = newVol;
      videoRef.current.muted = newVol === 0;
      setMuted(newVol === 0);
    }
    resetControlsTimeout();
  };

  const toggleMute = useCallback(() => {
    if (!videoRef.current) return;
    const newMuted = !muted;
    videoRef.current.muted = newMuted;
    setMuted(newMuted);
    if (!newMuted && volume === 0) {
      setVolume(0.5);
      videoRef.current.volume = 0.5;
    }
    resetControlsTimeout();
  }, [muted, volume, resetControlsTimeout]);

  // Fullscreen
  const toggleFullscreen = useCallback(() => {
    const container = containerRef.current || document.getElementById('video-container');
    if (!document.fullscreenElement) {
      if (container.requestFullscreen) {
        container.requestFullscreen();
      } else if (container.webkitRequestFullscreen) {
        container.webkitRequestFullscreen();
      }
      setFullscreen(true);
    } else {
      if (document.exitFullscreen) {
        document.exitFullscreen();
      } else if (document.webkitExitFullscreen) {
        document.webkitExitFullscreen();
      }
      setFullscreen(false);
    }
    resetControlsTimeout();
  }, [resetControlsTimeout]);

  // Picture in Picture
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

  // Change HLS Quality Level
  const handleQualityChange = (levelIdx) => {
    if (hlsRef.current) {
      hlsRef.current.currentLevel = levelIdx;
      setCurrentLevel(levelIdx);
    }
    setShowSettings(false);
    setSettingsTab('main');
    resetControlsTimeout();
  };

  // Change Playback Speed
  const handleSpeedChange = (rate) => {
    if (videoRef.current) {
      videoRef.current.playbackRate = rate;
      setPlaybackRate(rate);
    }
    setShowSettings(false);
    setSettingsTab('main');
    resetControlsTimeout();
  };

  // Seek bar scrubber click & drag
  const seekToPosition = (e) => {
    if (!progressBarRef.current || !videoRef.current || duration <= 0) return;
    const rect = progressBarRef.current.getBoundingClientRect();
    const pos = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
    const targetTime = pos * duration;
    videoRef.current.currentTime = targetTime;
    setCurrentTime(targetTime);
  };

  const handleScrubberMouseMove = (e) => {
    if (!progressBarRef.current || duration <= 0) return;
    const rect = progressBarRef.current.getBoundingClientRect();
    const pos = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
    setHoverPos(pos * 100);
    setHoverTime(pos * duration);

    if (isScrubbing) {
      seekToPosition(e);
    }
  };

  // Keyboard Shortcuts (Space, Left, Right, Up, Down, M, F)
  useEffect(() => {
    const handleKeyDown = (e) => {
      // Ignore if user is typing inside an input
      if (['INPUT', 'TEXTAREA'].includes(document.activeElement?.tagName)) return;

      switch (e.code) {
        case 'Space':
        case 'KeyK':
          e.preventDefault();
          togglePlay();
          break;
        case 'ArrowLeft':
        case 'KeyJ':
          e.preventDefault();
          skip(-10);
          break;
        case 'ArrowRight':
        case 'KeyL':
          e.preventDefault();
          skip(10);
          break;
        case 'ArrowUp':
          e.preventDefault();
          setVolume((prev) => {
            const next = Math.min(1, prev + 0.1);
            if (videoRef.current) videoRef.current.volume = next;
            return next;
          });
          setMuted(false);
          resetControlsTimeout();
          break;
        case 'ArrowDown':
          e.preventDefault();
          setVolume((prev) => {
            const next = Math.max(0, prev - 0.1);
            if (videoRef.current) videoRef.current.volume = next;
            return next;
          });
          resetControlsTimeout();
          break;
        case 'KeyF':
          e.preventDefault();
          toggleFullscreen();
          break;
        case 'KeyM':
          e.preventDefault();
          toggleMute();
          break;
        default:
          break;
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [skip, resetControlsTimeout, togglePlay, toggleMute, toggleFullscreen]);

  // Format seconds to mm:ss or hh:mm:ss
  const formatTime = (seconds) => {
    if (isNaN(seconds) || seconds < 0) return '00:00';
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = Math.floor(seconds % 60);
    if (h > 0) {
      return `${h}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
    }
    return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
  };

  // Loading Screen
  if (loading) {
    return (
      <div className="min-h-screen bg-[#07080b] flex items-center justify-center p-4">
        <div className="text-center text-white max-w-md">
          <div className="animate-spin rounded-full h-14 w-14 border-4 border-slate-800 border-t-rose-500 mx-auto"></div>
          <h3 className="mt-6 font-bold text-xl text-white">Menyiapkan Video Streaming</h3>
          <p className="mt-2 text-sm text-slate-400">
            {elapsedSeconds < 2
              ? 'Menghubungkan ke server katalog...'
              : elapsedSeconds < 16
              ? `Membuka antrean stream sinematik MARU (${elapsedSeconds}s / ~15s)...`
              : 'Memuat master playlist HLS...'}
          </p>
          <div className="mt-4 w-48 h-1.5 bg-zinc-800 rounded-full mx-auto overflow-hidden">
            <div
              className="h-full bg-[#e11d48] transition-all duration-1000"
              style={{ width: `${Math.min(100, Math.max(10, elapsedSeconds * 6.5))}%` }}
            ></div>
          </div>
        </div>
      </div>
    );
  }

  // Error Screen
  if (error || !film || !streamURL) {
    const errorInfo =
      typeof error === 'string'
        ? {
            title: 'Tidak Dapat Memutar Video',
            message: error,
            isSessionExpired: false,
            canRetry: true,
          }
        : error || {
            title: 'Tidak Dapat Memutar Video',
            message: 'Video tidak tersedia saat ini.',
            isSessionExpired: false,
            canRetry: true,
          };

    return (
      <div className="min-h-screen bg-[#0b0c0f] flex items-center justify-center p-4">
        <div className="w-full max-w-md bg-[#14181c] border border-white/[0.08] rounded-lg p-6 sm:p-8 text-center">
          <div
            className={`w-14 h-14 rounded-full flex items-center justify-center mx-auto mb-4 border ${
              errorInfo.isSessionExpired
                ? 'bg-amber-950/60 border-amber-700/50 text-amber-400'
                : 'bg-rose-950/60 border-rose-800/50 text-rose-400'
            }`}
          >
            {errorInfo.isSessionExpired ? (
              <Key weight="duotone" className="w-7 h-7" />
            ) : (
              <WarningCircle weight="duotone" className="w-7 h-7" />
            )}
          </div>
          <h2 className="text-xl font-bold text-white mb-2">{errorInfo.title}</h2>
          <p className="text-zinc-400 mb-6 text-sm leading-relaxed">{errorInfo.message}</p>

          <div className="flex flex-col sm:flex-row items-center justify-center gap-2.5">
            {errorInfo.canRetry !== false && (
              <button
                type="button"
                onClick={handleRetry}
                className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] text-white font-semibold text-sm transition-colors"
              >
                <ArrowClockwise weight="bold" className="w-4 h-4" />
                Coba Lagi
              </button>
            )}

            {errorInfo.isSessionExpired && (
              <Link
                href="/admin"
                className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md bg-zinc-800 hover:bg-zinc-700 border border-white/[0.08] text-white font-semibold text-sm transition-colors"
              >
                <Key weight="bold" className="w-4 h-4" />
                Buka Panel Admin
              </Link>
            )}
          </div>

          <div className="mt-5 pt-4 border-t border-white/[0.08]">
            <Link
              href={`/film/${params.slug}`}
              className="inline-flex items-center gap-1.5 text-zinc-400 hover:text-white text-xs font-medium transition-colors"
            >
              <ArrowLeft weight="bold" className="w-3.5 h-3.5" />
              Kembali ke Detail Film
            </Link>
          </div>
        </div>
      </div>
    );
  }

  const playedPercent = duration > 0 ? (currentTime / duration) * 100 : 0;
  const bufferedPercent = duration > 0 ? (bufferedEnd / duration) * 100 : 0;
  const activeQualityInfo = classifyResolution(
    activeResolution?.width,
    activeResolution?.height
  );

  return (
    <div className="min-h-screen bg-black select-none overflow-hidden">
      {/* Video Container */}
      <div
        id="video-container"
        ref={containerRef}
        className={`relative w-full h-screen bg-black overflow-hidden flex items-center justify-center ${
          !showControls && playing ? 'cursor-none' : 'cursor-default'
        }`}
        onMouseMove={resetControlsTimeout}
        onMouseLeave={() => playing && !showSettings && setShowControls(false)}
      >
        {/* Video / Embed Element */}
        {isEmbed ? (
          <iframe
            src={streamURL}
            className="w-full h-full border-0"
            allowFullScreen
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
          />
        ) : (
          <video
            ref={videoRef}
            className="w-full h-full object-contain"
            crossOrigin="anonymous"
            style={{
              imageRendering: '-webkit-optimize-contrast',
            }}
            playsInline
            controls={false}
            onClick={togglePlay}
            onDoubleClick={toggleFullscreen}
            onPlay={() => setPlaying(true)}
            onPause={() => setPlaying(false)}
            onWaiting={() => setBuffering(true)}
            onPlaying={() => setBuffering(false)}
            onCanPlay={() => setBuffering(false)}
            onTimeUpdate={handleTimeUpdate}
            onLoadedMetadata={handleLoadedMetadata}
            onResize={handleVideoResize}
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

        {/* Custom IDLIX-style Subtitle Overlay (Agak besar, background hitam transparan, posisi pas di atas timeline) */}
        {!isEmbed && activeSubtitleText && selectedSubtitle !== 'off' && (
          <div
            className={`absolute left-0 right-0 pointer-events-none flex justify-center text-center z-25 transition-all duration-200 px-4 ${
              showControls ? 'bottom-20 sm:bottom-24' : 'bottom-8 sm:bottom-11'
            }`}
          >
            <span
              className="inline-block max-w-4xl px-3 py-1 sm:px-4 sm:py-1.5 rounded-[3px] text-white font-medium text-lg sm:text-2xl lg:text-[1.7rem] leading-snug tracking-normal select-none whitespace-pre-line text-center"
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

        {/* Buffering Indicator */}
        {buffering && !isEmbed && (
          <div className="absolute inset-0 flex items-center justify-center pointer-events-none z-10">
            <div className="w-16 h-16 rounded-full border-4 border-white/20 border-t-rose-500 animate-spin"></div>
          </div>
        )}

        {/* Skip Animation Overlay Toast (+10s / -10s) */}
        {skipFeedback && (
          <div
            key={skipFeedback.key}
            className={`absolute top-1/2 transform -translate-y-1/2 z-20 pointer-events-none transition-all duration-500 ${
              skipFeedback.direction === 'right' ? 'right-16' : 'left-16'
            }`}
          >
            <div className="flex items-center gap-2 px-5 py-3 rounded-2xl bg-black/80 backdrop-blur-md border border-white/10 text-white font-bold text-lg shadow-2xl animate-pulse">
              {skipFeedback.direction === 'right' ? (
                <ArrowClockwise weight="bold" className="w-6 h-6 text-rose-500" />
              ) : (
                <ArrowCounterClockwise weight="bold" className="w-6 h-6 text-rose-500" />
              )}
              <span>{skipFeedback.text}</span>
            </div>
          </div>
        )}

        {/* Top Header Bar (Back button & Film Title) */}
        <div
          className={`absolute top-0 left-0 right-0 p-6 z-30 transition-all duration-300 pointer-events-none ${
            showControls || isEmbed ? 'opacity-100 translate-y-0' : 'opacity-0 -translate-y-4'
          }`}
        >
          <div className="flex items-center gap-4 pointer-events-auto">
            <Link
              href={`/film/${params.slug}`}
              className="p-2.5 rounded-md bg-black/70 hover:bg-black/90 text-white border border-white/10 transition-colors"
              title="Kembali ke Detail Film"
            >
              <ArrowLeft weight="bold" className="w-5 h-5" />
            </Link>
            <div className="bg-black/60 px-5 py-2.5 rounded-2xl backdrop-blur-md border border-white/10 shadow-xl">
              <h1 className="text-base font-bold text-white tracking-wide">{film.title}</h1>
              <div className="flex items-center gap-2 text-xs text-slate-400">
                <span>{film.release_year}</span>
                {film.runtime_min > 0 && (
                  <>
                    <span>•</span>
                    <span>{film.runtime_min} Menit</span>
                  </>
                )}
                {activeQualityInfo && (
                  <>
                    <span>•</span>
                    <span className="px-2 py-0.5 rounded-md bg-[#e11d48] text-white font-bold text-xs tracking-wider">
                      {activeQualityInfo.badgeLabel}
                    </span>
                  </>
                )}
              </div>
            </div>
          </div>
        </div>

        {/* Overlay Controls for Native HLS Video */}
        {!isEmbed && (
          <div
            className={`absolute inset-0 bg-gradient-to-t from-black/90 via-transparent to-black/60 transition-opacity duration-300 pointer-events-none z-20 ${
              showControls ? 'opacity-100' : 'opacity-0'
            }`}
          >
            {/* Center Big Play Button (when paused) */}
            {!playing && (
              <div className="absolute inset-0 flex items-center justify-center pointer-events-auto">
                <button
                  onClick={togglePlay}
                  className="p-6 rounded-full bg-[#e11d48] hover:bg-[#be123c] text-white transition-colors shadow-xl"
                  title="Putar Film (Spasi)"
                >
                  <Play weight="fill" className="w-12 h-12 translate-x-0.5" />
                </button>
              </div>
            )}

            {/* Bottom Controls Bar */}
            <div className="absolute bottom-0 left-0 right-0 p-4 sm:p-6 pointer-events-auto flex flex-col gap-3">
              {/* Timeline / Progress Scrubber Bar */}
              <div
                ref={progressBarRef}
                className="relative group w-full h-3 flex items-center cursor-pointer"
                onClick={seekToPosition}
                onMouseDown={() => setIsScrubbing(true)}
                onMouseUp={() => setIsScrubbing(false)}
                onMouseMove={handleScrubberMouseMove}
                onMouseLeave={() => setHoverTime(null)}
              >
                {/* Background Track */}
                <div className="w-full h-1 group-hover:h-2 bg-white/20 rounded-full transition-all duration-150 overflow-hidden relative">
                  {/* Buffer Progress */}
                  <div
                    className="absolute top-0 bottom-0 left-0 bg-white/40 rounded-full"
                    style={{ width: `${bufferedPercent}%` }}
                  ></div>
                  {/* Played Progress */}
                  <div
                    className="absolute top-0 bottom-0 left-0 bg-rose-600 rounded-full"
                    style={{ width: `${playedPercent}%` }}
                  ></div>
                </div>

                {/* Scrubber Thumb */}
                <div
                  className="absolute w-3.5 h-3.5 bg-rose-500 rounded-full shadow-md scale-0 group-hover:scale-100 transition-transform -translate-x-1/2 pointer-events-none border-2 border-white"
                  style={{ left: `${playedPercent}%` }}
                ></div>

                {/* Hover Time Tooltip */}
                {hoverTime !== null && (
                  <div
                    className="absolute bottom-5 -translate-x-1/2 px-2 py-1 rounded bg-black/90 border border-white/10 text-white text-xs font-semibold pointer-events-none whitespace-nowrap shadow-lg"
                    style={{ left: `${hoverPos}%` }}
                  >
                    {formatTime(hoverTime)}
                  </div>
                )}
              </div>

              {/* Controls Row */}
              <div className="flex items-center justify-between gap-2 sm:gap-4">
                {/* Left Side Controls: Play, Skip-10, Skip+10, Volume, Duration */}
                <div className="flex items-center gap-2 sm:gap-3">
                  {/* Play / Pause Toggle */}
                  <button
                    onClick={togglePlay}
                    className="p-2 rounded-xl text-white hover:bg-white/10 transition-colors"
                    title={playing ? 'Jeda (Spasi)' : 'Putar (Spasi)'}
                  >
                    {playing ? (
                      <Pause weight="fill" className="w-6 h-6" />
                    ) : (
                      <Play weight="fill" className="w-6 h-6" />
                    )}
                  </button>

                  {/* Skip Backward 10 Seconds */}
                  <button
                    onClick={() => skip(-10)}
                    className="relative p-2 rounded-xl text-white hover:bg-white/10 transition-colors flex items-center justify-center group"
                    title="Mundur 10 Detik (Panah Kiri)"
                  >
                    <ArrowCounterClockwise weight="bold" className="w-5 h-5 group-hover:-rotate-45 transition-transform" />
                    <span className="text-[10px] font-bold absolute bottom-0.5">10</span>
                  </button>

                  {/* Skip Forward 10 Seconds */}
                  <button
                    onClick={() => skip(10)}
                    className="relative p-2 rounded-xl text-white hover:bg-white/10 transition-colors flex items-center justify-center group"
                    title="Maju 10 Detik (Panah Kanan)"
                  >
                    <ArrowClockwise weight="bold" className="w-5 h-5 group-hover:rotate-45 transition-transform" />
                    <span className="text-[10px] font-bold absolute bottom-0.5">10</span>
                  </button>

                  {/* Volume & Mute */}
                  <div className="flex items-center gap-1.5 group/vol">
                    <button
                      onClick={toggleMute}
                      className="p-2 rounded-xl text-white hover:bg-white/10 transition-colors"
                      title={muted ? 'Aktifkan Suara (M)' : 'Matikan Suara (M)'}
                    >
                      {muted || volume === 0 ? (
                        <SpeakerSlash weight="fill" className="w-6 h-6 text-rose-500" />
                      ) : volume < 0.5 ? (
                        <SpeakerLow weight="fill" className="w-6 h-6" />
                      ) : (
                        <SpeakerHigh weight="fill" className="w-6 h-6" />
                      )}
                    </button>
                    <input
                      type="range"
                      min="0"
                      max="1"
                      step="0.05"
                      value={muted ? 0 : volume}
                      onChange={handleVolumeChange}
                      className="w-0 group-hover/vol:w-20 transition-all duration-200 accent-rose-600 h-1 bg-white/30 rounded-lg cursor-pointer"
                      title="Volume Suara"
                    />
                  </div>

                  {/* Time Display */}
                  <div className="text-xs sm:text-sm text-slate-300 font-mono pl-1">
                    <span>{formatTime(currentTime)}</span>
                    <span className="text-slate-500 mx-1">/</span>
                    <span className="text-slate-400">{formatTime(duration)}</span>
                  </div>
                </div>

                {/* Right Side Controls: CC / Subtitles, Settings (Quality/Speed), PiP, Fullscreen */}
                <div className="relative flex items-center gap-1 sm:gap-2">
                  {/* CC / Subtitle Quick Button */}
                  <div className="relative">
                    <button
                      onClick={() => setShowSubtitleMenu(!showSubtitleMenu)}
                      className={`relative px-2.5 py-1.5 rounded-xl border font-bold text-xs tracking-wider transition-all flex items-center gap-1 ${
                        selectedSubtitle !== 'off'
                          ? 'border-rose-500 bg-rose-500/20 text-rose-300 shadow-md shadow-rose-900/30'
                          : 'border-white/20 text-slate-400 hover:text-white hover:border-white/40 hover:bg-white/5'
                      }`}
                      title="Subtitle / Terjemahan (Bahasa Indonesia)"
                    >
                      <span className="font-mono text-xs">CC</span>
                      {selectedSubtitle !== 'off' && (
                        <span className="w-1.5 h-1.5 rounded-full bg-rose-500"></span>
                      )}
                    </button>

                    {/* Subtitle Popover Menu */}
                    {showSubtitleMenu && (
                      <div className="absolute right-0 bottom-12 w-52 rounded-2xl bg-slate-900/95 backdrop-blur-xl border border-slate-700/80 p-2 shadow-2xl text-white text-sm z-50 animate-in fade-in zoom-in-95 duration-150">
                        <div className="px-3 py-2 text-xs font-semibold text-slate-400 border-b border-slate-800 flex items-center justify-between">
                          <span>Pilihan Subtitle</span>
                          <span className="text-[10px] text-rose-400 font-mono">WebVTT</span>
                        </div>
                        <div className="flex flex-col gap-1 mt-1">
                          {/* Subtitle off */}
                          <button
                            onClick={() => handleSubtitleChange('off')}
                            className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                          >
                            <span>Nonaktifkan</span>
                            {selectedSubtitle === 'off' && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                          </button>

                          {/* Indonesian subtitle */}
                          <button
                            onClick={() => handleSubtitleChange('id')}
                            className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                          >
                            <div className="flex flex-col">
                              <span className="font-medium">Bahasa Indonesia</span>
                              <span className="text-[11px] text-slate-400">Resmi MARU Cinema</span>
                            </div>
                            {selectedSubtitle === 'id' && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                          </button>

                          {/* Extra Subtitles if available */}
                          {subtitles
                            .filter((s) => s.lang !== 'id' && !s.label?.toLowerCase().includes('indo'))
                            .map((sub, idx) => (
                              <button
                                key={`${sub.lang}-${idx}`}
                                onClick={() => handleSubtitleChange(sub.lang)}
                                className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                              >
                                <span>{sub.label || sub.lang}</span>
                                {selectedSubtitle === sub.lang && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                              </button>
                            ))}
                        </div>
                      </div>
                    )}
                  </div>

                  {/* Settings / Gear Button */}
                  <div className="relative">
                    <button
                      onClick={() => setShowSettings(!showSettings)}
                      className={`p-2 rounded-xl text-white hover:bg-white/10 transition-all ${
                        showSettings ? 'bg-white/20 rotate-45' : ''
                      }`}
                      title="Pengaturan Resolusi & Kecepatan"
                    >
                      <Gear weight="fill" className="w-6 h-6" />
                    </button>

                    {/* Settings Popover Menu */}
                    {showSettings && (
                      <div className="absolute right-0 bottom-12 w-56 rounded-2xl bg-slate-900/95 backdrop-blur-xl border border-slate-700/80 p-2 shadow-2xl text-white text-sm z-50">
                        {settingsTab === 'main' && (
                          <div className="flex flex-col gap-1">
                            <div className="px-3 py-2 text-xs font-semibold text-slate-400 border-b border-slate-800">
                              Pengaturan Pemutaran
                            </div>
                            {/* Quality Option */}
                            <button
                              onClick={() => setSettingsTab('quality')}
                              className="w-full flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                            >
                              <span>Kualitas Resolusi</span>
                              <span className="text-xs text-rose-400 font-semibold">
                                {currentLevel === -1
                                  ? activeQualityInfo
                                    ? `Otomatis (${activeQualityInfo.badgeLabel})`
                                    : 'Otomatis'
                                  : formatLevelMenuLabel(
                                      levels[currentLevel] || {},
                                      currentLevel,
                                      levels
                                    )}
                              </span>
                            </button>
                            {/* Subtitles Option */}
                            <button
                              onClick={() => setSettingsTab('subtitles')}
                              className="w-full flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                            >
                              <span>Subtitle</span>
                              <span className="text-xs text-rose-400 font-semibold">
                                {selectedSubtitle === 'id'
                                  ? 'Indonesia'
                                  : selectedSubtitle === 'off'
                                  ? 'Mati'
                                  : selectedSubtitle}
                              </span>
                            </button>
                            {/* Speed Option */}
                            <button
                              onClick={() => setSettingsTab('speed')}
                              className="w-full flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                            >
                              <span>Kecepatan Putar</span>
                              <span className="text-xs text-rose-400 font-semibold">
                                {playbackRate === 1 ? 'Normal' : `${playbackRate}x`}
                              </span>
                            </button>
                          </div>
                        )}

                        {/* Subtitles Submenu in Settings */}
                        {settingsTab === 'subtitles' && (
                          <div className="flex flex-col gap-1">
                            <button
                              onClick={() => setSettingsTab('main')}
                              className="flex items-center gap-2 px-3 py-1.5 text-xs font-semibold text-slate-400 hover:text-white transition-colors border-b border-slate-800"
                            >
                              <ArrowLeft className="w-3.5 h-3.5" />
                              Kembali
                            </button>
                            <button
                              onClick={() => handleSubtitleChange('off')}
                              className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                            >
                              <span>Nonaktifkan</span>
                              {selectedSubtitle === 'off' && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                            </button>
                            <button
                              onClick={() => handleSubtitleChange('id')}
                              className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                            >
                              <span>Bahasa Indonesia</span>
                              {selectedSubtitle === 'id' && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                            </button>
                            {subtitles
                              .filter((s) => s.lang !== 'id' && !s.label?.toLowerCase().includes('indo'))
                              .map((sub, idx) => (
                                <button
                                  key={`${sub.lang}-${idx}`}
                                  onClick={() => handleSubtitleChange(sub.lang)}
                                  className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                                >
                                  <span>{sub.label || sub.lang}</span>
                                  {selectedSubtitle === sub.lang && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                                </button>
                              ))}
                          </div>
                        )}

                        {/* Quality Submenu */}
                        {settingsTab === 'quality' && (
                          <div className="flex flex-col gap-1">
                            <button
                              onClick={() => setSettingsTab('main')}
                              className="flex items-center gap-2 px-3 py-1.5 text-xs font-semibold text-slate-400 hover:text-white transition-colors border-b border-slate-800"
                            >
                              <ArrowLeft className="w-3.5 h-3.5" />
                              Kembali
                            </button>
                            {/* Available HLS Levels (Highest quality first) */}
                            {getSortedQualityLevels(levels).map(({ index: lvlIdx, level: lvl }) => {
                              const isSelected = currentLevel === lvlIdx;
                              return (
                                <button
                                  key={lvlIdx}
                                  onClick={() => handleQualityChange(lvlIdx)}
                                  className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                                >
                                  <span>{formatLevelMenuLabel(lvl, lvlIdx, levels)}</span>
                                  {isSelected && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                                </button>
                              );
                            })}
                            {/* Auto Level */}
                            <button
                              onClick={() => handleQualityChange(-1)}
                              className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                            >
                              <span>Otomatis (Adaptif)</span>
                              {currentLevel === -1 && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                            </button>
                          </div>
                        )}

                        {/* Speed Submenu */}
                        {settingsTab === 'speed' && (
                          <div className="flex flex-col gap-1">
                            <button
                              onClick={() => setSettingsTab('main')}
                              className="flex items-center gap-2 px-3 py-1.5 text-xs font-semibold text-slate-400 hover:text-white transition-colors border-b border-slate-800"
                            >
                              <ArrowLeft className="w-3.5 h-3.5" />
                              Kembali
                            </button>
                            {[0.5, 0.75, 1, 1.25, 1.5, 2].map((rate) => (
                              <button
                                key={rate}
                                onClick={() => handleSpeedChange(rate)}
                                className="flex items-center justify-between px-3 py-2 rounded-xl hover:bg-slate-800/80 text-left transition-colors"
                              >
                                <span>{rate === 1 ? '1x (Normal)' : `${rate}x`}</span>
                                {playbackRate === rate && <Check weight="bold" className="w-4 h-4 text-rose-500" />}
                              </button>
                            ))}
                          </div>
                        )}
                      </div>
                    )}
                  </div>

                  {/* Picture-in-Picture */}
                  <button
                    onClick={togglePiP}
                    className="p-2 rounded-xl text-white hover:bg-white/10 transition-colors hidden sm:block"
                    title="Picture-in-Picture (PiP)"
                  >
                    <PictureInPicture weight="bold" className="w-6 h-6" />
                  </button>

                  {/* Fullscreen */}
                  <button
                    onClick={toggleFullscreen}
                    className="p-2 rounded-xl text-white hover:bg-white/10 transition-colors"
                    title={fullscreen ? 'Keluar Layar Penuh (F)' : 'Layar Penuh (F)'}
                  >
                    {fullscreen ? (
                      <ArrowsIn weight="bold" className="w-6 h-6" />
                    ) : (
                      <ArrowsOut weight="bold" className="w-6 h-6" />
                    )}
                  </button>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
