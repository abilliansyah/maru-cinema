'use client';

import { useEffect, useRef } from 'react';
import { DEFAULT_SKIP_SECONDS, resolvePlayerShortcutAction } from '@/lib/playerShortcuts';

/**
 * Registers global keyboard shortcuts for custom video players.
 *
 * @param {object} options
 * @param {boolean} [options.enabled=true]
 * @param {boolean} [options.canControlPlayback=true]
 * @param {number} [options.skipSeconds=5]
 * @param {() => void} [options.onTogglePlay]
 * @param {(deltaSeconds: number) => void} [options.onSeek]
 * @param {() => void} [options.onToggleMute]
 * @param {() => void} [options.onToggleFullscreen]
 * @param {(deltaVolume: number) => void} [options.onAdjustVolume]
 */
export function usePlayerShortcuts({
  enabled = true,
  canControlPlayback = true,
  skipSeconds = DEFAULT_SKIP_SECONDS,
  onTogglePlay,
  onSeek,
  onToggleMute,
  onToggleFullscreen,
  onAdjustVolume,
}) {
  const latestRef = useRef({
    canControlPlayback,
    skipSeconds,
    onTogglePlay,
    onSeek,
    onToggleMute,
    onToggleFullscreen,
    onAdjustVolume,
  });

  latestRef.current = {
    canControlPlayback,
    skipSeconds,
    onTogglePlay,
    onSeek,
    onToggleMute,
    onToggleFullscreen,
    onAdjustVolume,
  };

  useEffect(() => {
    if (!enabled) return;

    const handleKeyDown = (e) => {
      const cfg = latestRef.current;
      const action = resolvePlayerShortcutAction(e, {
        skipSeconds: cfg.skipSeconds,
        canControlPlayback: cfg.canControlPlayback,
      });
      if (!action) return;

      e.preventDefault();
      switch (action.type) {
        case 'togglePlay':
          cfg.onTogglePlay?.();
          break;
        case 'seek':
          cfg.onSeek?.(action.delta);
          break;
        case 'toggleMute':
          cfg.onToggleMute?.();
          break;
        case 'toggleFullscreen':
          cfg.onToggleFullscreen?.();
          break;
        case 'volume':
          cfg.onAdjustVolume?.(action.delta);
          break;
        default:
          break;
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [enabled]);
}
