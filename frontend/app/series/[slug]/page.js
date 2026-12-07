'use client';

import { useCallback, useEffect, useState, useRef } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Image from 'next/image';
import Link from 'next/link';
import Navbar from '@/components/Navbar';
import Footer from '@/components/Footer';
import { logs, series, watchlist } from '@/lib/api';
import { useAuth } from '@/hooks/useAuth';
import MediaActionBar from '@/components/community/MediaActionBar';
import CommunityReviewsSection from '@/components/community/CommunityReviewsSection';
import Hls from 'hls.js';
import {
  Play,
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
  PictureInPicture,
  BookmarkSimple,
} from '@phosphor-icons/react';

export default function SeriesDetailPage() {
  const params = useParams();
  const router = useRouter();
  const slug = params.slug;
  const { isAuthenticated } = useAuth();

  const [seriesData, setSeriesData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [activeSeason, setActiveSeason] = useState(1);
  const [inWatchlist, setInWatchlist] = useState(false);
  const [watchlistLoading, setWatchlistLoading] = useState(false);
  const [communityStats, setCommunityStats] = useState(null);
  const [communityRefreshKey, setCommunityRefreshKey] = useState(0);
  const [logModalOpen, setLogModalOpen] = useState(false);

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
  const [playerError, setPlayerError] = useState('');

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
  const [activeHeight, setActiveHeight] = useState(null);
  const [skipFeedback, setSkipFeedback] = useState(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError('');

    series.getBySlug(slug)
      .then((data) => {
        if (!active) return;
        setSeriesData(data);
        if (data.seasons && data.seasons.length > 0) {
          setActiveSeason(data.seasons[0].season_number || 1);
        }
      })
      .catch((err) => {
        if (active) setError(err.message || 'Gagal memuat detail series');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => { active = false; };
  }, [slug]);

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
      } else {
        await watchlist.addSeries(slug);
        setInWatchlist(true);
      }
    } catch (err) {
      console.error('Failed to toggle series watchlist:', err);
    } finally {
      setWatchlistLoading(false);
    }
  };

  // Handle Season Change with on-demand episode fetch
  const handleSelectSeason = async (seasonNum) => {
    setActiveSeason(seasonNum);
    const existing = seriesData?.seasons?.find((s) => s.season_number === seasonNum);
    if (!existing?.episodes || existing.episodes.length === 0) {
      try {
        const eps = await series.getSeasonEpisodes(slug, seasonNum);
        if (eps && eps.length > 0) {
          setSeriesData((prev) => ({
            ...prev,
            seasons: prev.seasons.map((s) =>
              s.season_number === seasonNum ? { ...s, episodes: eps } : s
            ),
          }));
        }
      } catch (err) {
        console.error('Failed to load season episodes:', err);
      }
    }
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
  const handlePlayEpisode = async (snNum, epNum, epData) => {
    if (!isAuthenticated) {
      router.push(`/login?redirect=/series/${slug}`);
      return;
    }

    setActiveEpisode({
      seasonNumber: snNum,
      episodeNumber: epNum,
      name: epData?.name || `Episode ${epNum}`,
      stillPath: epData?.still_path || '',
    });
    setStreamURL(null);
    setPlayerLoading(true);
    setPlayerError('');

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
        setPlayerError('Stream URL untuk episode ini belum tersedia.');
      }
    } catch (err) {
      setPlayerError(err.message || 'Gagal menyiapkan stream episode.');
    } finally {
      setPlayerLoading(false);
    }
  };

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
        if (foundLevels.length > 0) {
          const maxLevel = foundLevels.length - 1;
          hls.currentLevel = maxLevel;
          hls.loadLevel = maxLevel;
          setCurrentLevel(maxLevel);
          if (foundLevels[maxLevel]?.height) {
            setActiveHeight(foundLevels[maxLevel].height);
          } else {
            setActiveHeight(1080);
          }
        }
        video.play().catch(() => {});
      });

      hls.on(Hls.Events.LEVEL_SWITCHED, (event, data) => {
        setCurrentLevel(data.level);
        if (hls.levels[data.level]) {
          setActiveHeight(hls.levels[data.level].height);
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
      }
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [streamURL]);

  // Video time & buffer tracking
  const handleTimeUpdate = () => {
    if (!videoRef.current) return;
    const v = videoRef.current;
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
  };

  const handleLoadedMetadata = () => {
    if (!videoRef.current) return;
    setDuration(videoRef.current.duration || 0);
    if (videoRef.current.videoHeight) {
      setActiveHeight(videoRef.current.videoHeight);
    }
    setTimeout(() => {
      applySubtitleMode(selectedSubtitle);
    }, 300);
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
    return (
      <>
        <Navbar />
        <main className="min-h-screen bg-[#07080b]">
          {/* Skeleton hero */}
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

  if (error || !seriesData) {
    return (
      <>
        <Navbar />
        <main className="min-h-screen bg-slate-950 flex items-center justify-center px-4">
          <div className="text-center max-w-md">
            <Television weight="thin" className="w-16 h-16 text-rose-500 mx-auto mb-3" />
            <h1 className="text-xl font-bold text-white mb-2">Series Tidak Ditemukan</h1>
            <p className="text-slate-400 text-sm mb-6">{error || 'Detail serial tidak dapat dimuat.'}</p>
            <Link
              href="/series"
              className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium transition-colors"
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

  return (
    <>
      <Navbar />
      <main className="min-h-screen bg-black pb-20">
        <div className="relative w-full h-[400px] sm:h-[500px] overflow-hidden">
          {seriesData.backdrop_path ? (
            <Image
              src={seriesData.backdrop_path}
              alt={seriesData.title}
              fill
              priority
              className="object-cover object-center"
            />
          ) : seriesData.poster_path ? (
            <Image
              src={seriesData.poster_path}
              alt={seriesData.title}
              fill
              priority
              className="object-cover object-top blur-sm scale-110 opacity-50"
            />
          ) : (
            <div className="w-full h-full bg-zinc-950" />
          )}
          {/* IDLIX gradients */}
          <div className="absolute inset-0 bg-gradient-to-r from-black via-black/60 to-transparent" />
          <div className="absolute inset-0 bg-gradient-to-t from-black via-black/40 to-transparent" />

          {/* Hero Content — bottom-left */}
          <div className="absolute bottom-0 left-0 right-0 max-w-[1400px] mx-auto px-6 sm:px-10 pb-8">
            <div className="flex flex-col sm:flex-row items-start sm:items-end gap-5">
              {/* Poster */}
              <div className="relative w-32 sm:w-44 aspect-[2/3] rounded overflow-hidden shadow-2xl flex-shrink-0 bg-zinc-900 hidden sm:block">
                {seriesData.poster_path ? (
                  <Image
                    src={seriesData.poster_path}
                    alt={seriesData.title}
                    fill
                    className="object-cover"
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center">
                    <Television weight="thin" className="w-12 h-12 text-zinc-600" />
                  </div>
                )}
              </div>

              {/* Info */}
              <div className="flex-1 min-w-0">
                {/* Category badge — NO EMOJI */}
                <span className="inline-flex items-center px-3 py-1 mb-2.5 rounded-full bg-indigo-500/20 text-indigo-300 border border-indigo-500/30 text-[11px] font-bold uppercase tracking-widest">
                  SERIAL TV
                </span>

                {/* Title */}
                <h1 className="text-2xl sm:text-3xl lg:text-4xl font-black text-white tracking-tight leading-tight mb-2">
                  {seriesData.title}
                </h1>
                {seriesData.original_title && seriesData.original_title !== seriesData.title && (
                  <p className="text-slate-400 text-sm italic mb-2">{seriesData.original_title}</p>
                )}

                {/* Meta row */}
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 mb-2 text-sm">
                  {parseFloat(seriesData.vote_average) > 0 && (
                    <span className="flex items-center gap-1 text-amber-400 font-bold px-2 py-0.5 rounded-full bg-amber-400/10 border border-amber-400/20">
                      <Star weight="fill" className="w-3.5 h-3.5" />
                      {parseFloat(seriesData.vote_average).toFixed(1)}
                    </span>
                  )}
                  {seriesData.first_air_year > 0 && (
                    <span className="text-slate-300 font-semibold">{seriesData.first_air_year}</span>
                  )}
                  {seriesData.number_of_seasons > 0 && (
                    <span className="text-slate-300">• {seriesData.number_of_seasons} Season{seriesData.number_of_seasons > 1 ? 's' : ''}</span>
                  )}
                  {seriesData.genres?.map((g) => (
                    <span key={g.ID || g.slug} className="text-slate-300">• {g.Name || g.name}</span>
                  ))}
                </div>

                {/* Overview */}
                <p className="text-slate-300 text-sm leading-relaxed line-clamp-2 max-w-2xl mb-4">
                  {seriesData.overview || 'Sinopsis belum tersedia.'}
                </p>

                {/* CTA */}
                <div className="flex flex-wrap items-center gap-3">
                  {episodesList.length > 0 && (
                    <button
                      onClick={() => handlePlayEpisode(activeSeason, 1, episodesList[0])}
                      className="inline-flex items-center gap-2 px-7 py-3 rounded-full bg-gradient-to-r from-rose-600 via-rose-500 to-amber-500 hover:from-rose-500 hover:to-amber-400 text-white font-bold text-sm transition-all duration-200 hover:scale-105 active:scale-95 shadow-xl shadow-rose-900/40"
                    >
                      <Play weight="fill" className="w-4 h-4" />
                      Putar Episode 1
                    </button>
                  )}

                  <button
                    onClick={handleWatchlistToggle}
                    disabled={watchlistLoading}
                    className="inline-flex items-center gap-2 px-5 py-3 rounded-full bg-white/[0.06] hover:bg-white/[0.12] text-white font-medium text-sm transition-all border border-white/[0.1] backdrop-blur-md disabled:opacity-50"
                  >
                    <BookmarkSimple
                      weight={inWatchlist ? 'fill' : 'bold'}
                      className={`w-4 h-4 ${inWatchlist ? 'text-rose-500' : ''}`}
                    />
                    {watchlistLoading
                      ? 'Memproses...'
                      : inWatchlist
                      ? 'Di Watchlist'
                      : 'Tambah ke Watchlist'}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Letterboxd Community Action Bar */}
        <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-10 mt-5">
          <MediaActionBar
            mediaType="series"
            mediaSlug={seriesData.slug || slug}
            title={seriesData.title}
            posterUrl={seriesData.poster_path || seriesData.backdrop_path || null}
            releaseYear={seriesData.first_air_year}
            myLog={communityStats?.my_log || null}
            onLogUpdated={refreshCommunity}
            logModalOpen={logModalOpen}
            onLogModalOpenChange={setLogModalOpen}
          />
        </div>

        {/* Video Player Section */}
        {activeEpisode && (
          <div ref={playerContainerRef} className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-10 mt-6 mb-10">
            <div className="rounded overflow-hidden bg-black border border-white/[0.08] shadow-2xl relative">
              {/* Header Bar */}
              <div className="flex items-center justify-between px-5 py-3 bg-[#141414] border-b border-white/[0.08]">
                <div className="flex items-center gap-3 min-w-0">
                  <span className="px-2 py-0.5 rounded bg-[#E50914] text-[11px] font-bold text-white uppercase tracking-wider">
                    S{activeEpisode.seasonNumber} : E{activeEpisode.episodeNumber}
                  </span>
                  <h2 className="text-white text-sm font-semibold truncate">
                    {activeEpisode.name}
                  </h2>
                </div>
                <div className="flex items-center gap-3">
                  {activeHeight && (
                    <span className="px-2 py-0.5 rounded bg-emerald-950/80 border border-emerald-600/50 text-emerald-400 text-xs font-bold">
                      {activeHeight >= 1080 ? '1080p FHD' : activeHeight >= 720 ? '720p HD' : `${activeHeight}p`}
                    </span>
                  )}
                  <button
                    onClick={() => {
                      setActiveEpisode(null);
                      setStreamURL(null);
                    }}
                    className="p-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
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
                  onPlay={() => setPlaying(true)}
                  onPause={() => setPlaying(false)}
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
                    <div className="w-12 h-12 border-4 border-indigo-600 border-t-transparent rounded-full animate-spin mb-3" />
                    <p className="text-white text-sm font-medium">Menghubungkan ke streaming server...</p>
                    <p className="text-slate-400 text-xs mt-1">Mengambil HLS stream 1080p resmi</p>
                  </div>
                )}

                {/* Error Overlay */}
                {!playerLoading && playerError && (
                  <div className="absolute inset-0 flex flex-col items-center justify-center bg-black/90 z-10 p-8">
                    <p className="text-rose-400 text-sm font-semibold mb-3">{playerError}</p>
                    <button
                      onClick={() => handlePlayEpisode(activeEpisode.seasonNumber, activeEpisode.episodeNumber)}
                      className="px-4 py-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium"
                    >
                      Coba Muat Ulang
                    </button>
                  </div>
                )}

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

                    {/* Skip Toast Animation */}
                    {skipFeedback && (
                      <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
                        <div className="px-5 py-2.5 rounded-full bg-black/80 backdrop-blur-md text-white font-bold text-lg animate-ping">
                          {skipFeedback.text}
                        </div>
                      </div>
                    )}
                  </>
                )}
              </div>

              {/* Minimal Bottom Controller when playing */}
              {streamURL && (
                <div className="p-4 bg-slate-950/95 border-t border-slate-800">
                  {/* Progress Bar */}
                  <div
                    onClick={handleSeek}
                    className="relative w-full h-2 bg-slate-800 rounded-full cursor-pointer overflow-hidden mb-3 group"
                  >
                    <div
                      className="absolute top-0 bottom-0 left-0 bg-slate-700/60 rounded-full"
                      style={{ width: `${(bufferedEnd / (duration || 1)) * 100}%` }}
                    />
                    <div
                      className="absolute top-0 bottom-0 left-0 bg-indigo-600 rounded-full group-hover:bg-indigo-500 transition-colors"
                      style={{ width: `${(currentTime / (duration || 1)) * 100}%` }}
                    />
                  </div>

                  {/* Buttons Row */}
                  <div className="flex items-center justify-between text-slate-300">
                    <div className="flex items-center gap-3">
                      <button
                        onClick={togglePlay}
                        className="p-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-white transition-colors"
                      >
                        <Play weight="fill" className={`w-4 h-4 ${playing ? 'opacity-0' : 'opacity-100'}`} />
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
                      {/* CC Subtitle Quick Toggle / Menu */}
                      <div className="relative">
                        <button
                          onClick={() => setShowSubtitleMenu(!showSubtitleMenu)}
                          className={`relative px-2 py-1 rounded-lg border font-mono font-bold text-xs tracking-wider transition-all flex items-center gap-1 ${
                            selectedSubtitle !== 'off'
                              ? 'border-indigo-500 bg-indigo-500/20 text-indigo-300'
                              : 'border-slate-700 text-slate-400 hover:text-white'
                          }`}
                          title="Subtitle / Terjemahan (Bahasa Indonesia)"
                        >
                          <span>CC</span>
                          {selectedSubtitle !== 'off' && (
                            <span className="w-1.5 h-1.5 rounded-full bg-indigo-400"></span>
                          )}
                        </button>

                        {/* Subtitle Menu Popover */}
                        {showSubtitleMenu && (
                          <div className="absolute right-0 bottom-10 w-48 rounded-xl bg-slate-900/95 backdrop-blur-xl border border-slate-700 p-2 shadow-2xl text-white text-xs z-50 animate-in fade-in zoom-in-95 duration-150">
                            <div className="px-2.5 py-1.5 font-semibold text-slate-400 border-b border-slate-800 flex justify-between">
                              <span>Subtitle</span>
                              <span className="text-[10px] text-indigo-400 font-mono">WebVTT</span>
                            </div>
                            <div className="flex flex-col gap-1 mt-1">
                              <button
                                onClick={() => handleSubtitleChange('off')}
                                className="flex items-center justify-between px-2.5 py-1.5 rounded-lg hover:bg-slate-800 text-left transition-colors"
                              >
                                <span>Mati</span>
                                {selectedSubtitle === 'off' && <Check weight="bold" className="w-3.5 h-3.5 text-indigo-400" />}
                              </button>
                              <button
                                onClick={() => handleSubtitleChange('id')}
                                className="flex items-center justify-between px-2.5 py-1.5 rounded-lg hover:bg-slate-800 text-left transition-colors"
                              >
                                <span>Bahasa Indonesia</span>
                                {selectedSubtitle === 'id' && <Check weight="bold" className="w-3.5 h-3.5 text-indigo-400" />}
                              </button>
                              {subtitles
                                .filter((s) => s.lang !== 'id' && !s.label?.toLowerCase().includes('indo'))
                                .map((sub, idx) => (
                                  <button
                                    key={`${sub.lang}-${idx}`}
                                    onClick={() => handleSubtitleChange(sub.lang)}
                                    className="flex items-center justify-between px-2.5 py-1.5 rounded-lg hover:bg-slate-800 text-left transition-colors"
                                  >
                                    <span>{sub.label || sub.lang}</span>
                                    {selectedSubtitle === sub.lang && <Check weight="bold" className="w-3.5 h-3.5 text-indigo-400" />}
                                  </button>
                                ))}
                            </div>
                          </div>
                        )}
                      </div>

                      <button onClick={toggleMute} className="hover:text-white transition-colors" title="Suara">
                        {muted ? <SpeakerSlash className="w-5 h-5" /> : <SpeakerHigh className="w-5 h-5" />}
                      </button>
                      <button onClick={toggleFullscreen} className="hover:text-white transition-colors" title="Layar Penuh">
                        {fullscreen ? <ArrowsIn className="w-5 h-5" /> : <ArrowsOut className="w-5 h-5" />}
                      </button>
                    </div>
                  </div>
                </div>
              )}
            </div>
          </div>
        )}

        {/* Seasons & Episodes Section */}
        <div className="max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-10 mt-10">
          {/* Season Selector */}
          <div className="flex items-center justify-between border-b border-white/[0.06] pb-4 mb-6 flex-wrap gap-4">
            <h2 className="text-lg font-bold text-white tracking-tight flex items-center gap-2">
              <Television weight="bold" className="w-5 h-5 text-[#E50914]" />
              Daftar Episode
            </h2>

            {seriesData.seasons && seriesData.seasons.length > 0 && (
              <div className="flex items-center gap-2 overflow-x-auto pb-1 max-w-full">
                {seriesData.seasons.map((s) => (
                  <button
                    key={s.id || s.season_number}
                    onClick={() => handleSelectSeason(s.season_number)}
                    className={`px-4 py-2 rounded text-xs font-semibold whitespace-nowrap transition-all ${
                      activeSeason === s.season_number
                        ? 'bg-[#E50914] text-white'
                        : 'bg-zinc-900 border border-white/[0.08] text-slate-400 hover:text-white hover:bg-zinc-800'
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
            <div className="text-center py-16 bg-slate-900/40 rounded-2xl border border-slate-800/60">
              <Clock weight="thin" className="w-12 h-12 text-slate-600 mx-auto mb-2" />
              <p className="text-slate-400 text-sm">Episode untuk season ini sedang disiapkan.</p>
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 sm:gap-6">
              {episodesList.map((ep) => {
                const isSelected =
                  activeEpisode?.seasonNumber === activeSeason &&
                  activeEpisode?.episodeNumber === ep.episode_number;

                return (
                  <div
                    key={ep.id || ep.episode_number}
                    onClick={() => handlePlayEpisode(activeSeason, ep.episode_number, ep)}
                    className={`group relative rounded-xl overflow-hidden bg-slate-900 border transition-all duration-300 cursor-pointer ${
                      isSelected
                        ? 'border-indigo-500 ring-2 ring-indigo-500/30 bg-slate-850'
                        : 'border-slate-800/80 hover:border-slate-700 hover:bg-slate-850 hover:shadow-xl'
                    }`}
                  >
                    {/* Thumbnail */}
                    <div className="relative aspect-video bg-slate-800 overflow-hidden">
                      {ep.still_path ? (
                        <Image
                          src={ep.still_path}
                          alt={ep.name}
                          fill
                          className="object-cover group-hover:scale-105 transition-transform duration-300"
                          sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 25vw"
                        />
                      ) : (
                        <div className="w-full h-full flex items-center justify-center text-slate-600">
                          <Television weight="thin" className="w-12 h-12 text-indigo-400/50" />
                        </div>
                      )}

                      {/* Episode Badge */}
                      <div className="absolute top-2 left-2 px-2 py-0.5 rounded bg-black/80 backdrop-blur-sm text-[11px] font-bold text-white">
                        EP {ep.episode_number}
                      </div>

                      {/* Duration */}
                      {ep.runtime_min > 0 && (
                        <div className="absolute bottom-2 right-2 px-2 py-0.5 rounded bg-black/80 backdrop-blur-sm text-[11px] font-medium text-slate-300">
                          {ep.runtime_min}m
                        </div>
                      )}

                      {/* Play Hover Overlay */}
                      <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 flex items-center justify-center transition-opacity">
                        <div className="p-3 rounded-full bg-indigo-600 text-white shadow-lg">
                          <Play weight="fill" className="w-5 h-5" />
                        </div>
                      </div>
                    </div>

                    {/* Info */}
                    <div className="p-3.5">
                      <h3 className="text-white font-semibold text-sm line-clamp-1 group-hover:text-indigo-400 transition-colors mb-1">
                        {ep.name || `Episode ${ep.episode_number}`}
                      </h3>
                      <p className="text-slate-400 text-xs line-clamp-2 leading-relaxed">
                        {ep.overview || 'Tonton episode lengkap ini sekarang.'}
                      </p>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* Community Reviews Section */}
        <div className="mt-12">
          <CommunityReviewsSection
            mediaType="series"
            mediaSlug={seriesData.slug || slug}
            communityStats={communityStats}
            onOpenLogModal={() => setLogModalOpen(true)}
            refreshKey={communityRefreshKey}
          />
        </div>
      </main>
      <Footer />
    </>
  );
}

