'use strict';
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { teacherConnectionState } = require('./teacher-connection-state');
const ready = { registration: 'registered', transport: 'usb', identityVerified: true, receiptResolved: true, gameInProgress: false };
test('unregistered device cannot open games', () => assert.deepEqual(teacherConnectionState({ ...ready, registration: 'missing' }), { state: 'register', canOpen: false }));
test('only verified USB is presented as connected', () => {
  assert.deepEqual(teacherConnectionState(ready), { state: 'connected', canOpen: true });
  assert.deepEqual(teacherConnectionState({ ...ready, identityVerified: false }), { state: 'check', canOpen: false });
});
test('transitions and uncertain receipts do not enable commands', () => {
  assert.deepEqual(teacherConnectionState({ ...ready, transport: 'transition' }), { state: 'connecting', canOpen: false });
  assert.deepEqual(teacherConnectionState({ ...ready, receiptResolved: false }), { state: 'checking', canOpen: false });
});
test('relay is clearly limited and cannot open while a game is in progress', () => {
  assert.deepEqual(teacherConnectionState({ ...ready, transport: 'relay', gameInProgress: true }), { state: 'limited', canOpen: false });
  assert.deepEqual(teacherConnectionState({ ...ready, transport: 'relay' }), { state: 'limited', canOpen: false });
});
test('unknown, missing and wrong typed evidence fails closed', () => {
  for (const input of [null, {}, { ...ready, receiptResolved: 'true' }, { ...ready, registration: 'unknown' }, { ...ready, transport: 'offline' }]) {
    assert.equal(teacherConnectionState(input).canOpen, false);
  }
});
