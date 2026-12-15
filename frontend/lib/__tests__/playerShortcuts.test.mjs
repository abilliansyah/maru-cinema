import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  DEFAULT_SKIP_SECONDS,
  isEditableTarget,
  resolvePlayerShortcutAction,
} from '../playerShortcuts.js';

describe('isEditableTarget', () => {
  it('returns true for INPUT, TEXTAREA, SELECT, and contentEditable elements', () => {
    assert.equal(isEditableTarget({ tagName: 'INPUT' }), true);
    assert.equal(isEditableTarget({ tagName: 'textarea' }), true);
    assert.equal(isEditableTarget({ tagName: 'SELECT' }), true);
    assert.equal(isEditableTarget({ tagName: 'DIV', isContentEditable: true }), true);
  });

  it('returns false for non-editable elements and null', () => {
    assert.equal(isEditableTarget(null), false);
    assert.equal(isEditableTarget({ tagName: 'DIV', isContentEditable: false }), false);
    assert.equal(isEditableTarget({ tagName: 'BODY' }), false);
  });
});

describe('resolvePlayerShortcutAction', () => {
  it('defaults skipSeconds to 5', () => {
    assert.equal(DEFAULT_SKIP_SECONDS, 5);
  });

  it('maps ArrowLeft/KeyJ and ArrowRight/KeyL to 5s seek', () => {
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'ArrowLeft' }), {
      type: 'seek',
      delta: -5,
    });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyJ' }), {
      type: 'seek',
      delta: -5,
    });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'ArrowRight' }), {
      type: 'seek',
      delta: 5,
    });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyL' }), {
      type: 'seek',
      delta: 5,
    });
  });

  it('maps Space/KeyK, KeyM, KeyF, ArrowUp, ArrowDown', () => {
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'Space' }), { type: 'togglePlay' });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyK' }), { type: 'togglePlay' });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyM' }), { type: 'toggleMute' });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyF' }), { type: 'toggleFullscreen' });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'ArrowUp' }), {
      type: 'volume',
      delta: 0.1,
    });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'ArrowDown' }), {
      type: 'volume',
      delta: -0.1,
    });
  });

  it('ignores shortcuts inside editable targets or with modifier keys', () => {
    assert.equal(
      resolvePlayerShortcutAction({ code: 'ArrowRight', target: { tagName: 'INPUT' } }),
      null
    );
    assert.equal(
      resolvePlayerShortcutAction({ code: 'Space', target: { tagName: 'TEXTAREA' } }),
      null
    );
    assert.equal(resolvePlayerShortcutAction({ code: 'KeyF', ctrlKey: true }), null);
    assert.equal(resolvePlayerShortcutAction({ code: 'ArrowLeft', altKey: true }), null);
    assert.equal(resolvePlayerShortcutAction({ code: 'KeyM', metaKey: true }), null);
  });

  it('blocks playback shortcuts when canControlPlayback is false while keeping mute/fullscreen/volume', () => {
    const opts = { canControlPlayback: false };
    assert.equal(resolvePlayerShortcutAction({ code: 'ArrowRight' }, opts), null);
    assert.equal(resolvePlayerShortcutAction({ code: 'ArrowLeft' }, opts), null);
    assert.equal(resolvePlayerShortcutAction({ code: 'Space' }, opts), null);
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyM' }, opts), {
      type: 'toggleMute',
    });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'KeyF' }, opts), {
      type: 'toggleFullscreen',
    });
    assert.deepEqual(resolvePlayerShortcutAction({ code: 'ArrowUp' }, opts), {
      type: 'volume',
      delta: 0.1,
    });
  });
});
