import test from 'node:test';
import assert from 'node:assert/strict';
import {normalizeClientPreferences as read} from '../../shared/client-preferences.ts';

// 兼容旧偏好和无效的主题字段，回退到默认颜色时仍应保留用户已经设置的字号。
test('legacy and invalid theme settings keep the default palette', () => {
  assert.equal(read(null).theme, 'charcoal');
  assert.equal(read({fontSize: 20}).fontSize, 20);
  assert.equal(read({fontSize: 20}).theme, 'charcoal');
  assert.equal(read({theme: 'custom'}).theme, 'charcoal');
  assert.equal(read({theme: 'sky', scenery: 'false'}).scenery, true);
});

test('the sky theme works without artwork and preserves existing client preferences', () => {
  const prefs = read({theme: 'sky', scenery: false, sendShortcut: 'ctrl_enter', autoScroll: false});
  assert.equal(prefs.theme, 'sky');
  assert.equal(prefs.scenery, false);
  assert.equal(prefs.sendShortcut, 'ctrl_enter');
  assert.equal(prefs.autoScroll, false);
  assert.deepEqual(read(JSON.parse(JSON.stringify(prefs))), prefs);
});
