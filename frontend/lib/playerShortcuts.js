export const DEFAULT_SKIP_SECONDS = 5;

const EDITABLE_TAGS = new Set(['INPUT', 'TEXTAREA', 'SELECT']);

/**
 * Checks whether the event target is an editable form control or contentEditable region.
 *
 * @param {EventTarget | null | undefined} target
 * @returns {boolean}
 */
export function isEditableTarget(target) {
  if (!target) return false;
  const tagName = typeof target.tagName === 'string' ? target.tagName.toUpperCase() : '';
  if (EDITABLE_TAGS.has(tagName)) return true;
  if (target.isContentEditable) return true;
  if (typeof target.closest === 'function') {
    return Boolean(target.closest('[contenteditable="true"], [contenteditable=""]'));
  }
  return false;
}

/**
 * Maps a keyboard event to a player shortcut action, or null if ignored.
 *
 * @param {KeyboardEvent | { code?: string, target?: any, ctrlKey?: boolean, metaKey?: boolean, altKey?: boolean }} event
 * @param {{ skipSeconds?: number, canControlPlayback?: boolean }} [options]
 * @returns {{ type: 'togglePlay' | 'toggleMute' | 'toggleFullscreen' | 'seek' | 'volume', delta?: number } | null}
 */
export function resolvePlayerShortcutAction(
  event,
  { skipSeconds = DEFAULT_SKIP_SECONDS, canControlPlayback = true } = {}
) {
  if (!event) return null;
  if (event.ctrlKey || event.metaKey || event.altKey) return null;
  if (isEditableTarget(event.target)) return null;

  switch (event.code) {
    case 'Space':
    case 'KeyK':
      return canControlPlayback ? { type: 'togglePlay' } : null;
    case 'ArrowLeft':
    case 'KeyJ':
      return canControlPlayback ? { type: 'seek', delta: -skipSeconds } : null;
    case 'ArrowRight':
    case 'KeyL':
      return canControlPlayback ? { type: 'seek', delta: skipSeconds } : null;
    case 'ArrowUp':
      return { type: 'volume', delta: 0.1 };
    case 'ArrowDown':
      return { type: 'volume', delta: -0.1 };
    case 'KeyF':
      return { type: 'toggleFullscreen' };
    case 'KeyM':
      return { type: 'toggleMute' };
    default:
      return null;
  }
}
