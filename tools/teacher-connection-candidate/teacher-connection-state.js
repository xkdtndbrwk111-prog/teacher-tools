'use strict';

// Display-only projection. No credentials, connection attempts, or commands.
// Input must come from the trusted native host, never directly from a page.
function teacherConnectionState(input) {
  if (!input || typeof input !== 'object' || Array.isArray(input)) return { state: 'check', canOpen: false };
  const { registration, transport, identityVerified, receiptResolved, gameInProgress } = input;
  const booleanValues = [identityVerified, receiptResolved, gameInProgress];
  if (!['missing', 'registered', 'unknown'].includes(registration) ||
      !['usb', 'relay', 'transition', 'offline', 'unknown'].includes(transport) ||
      booleanValues.some(value => typeof value !== 'boolean')) return { state: 'check', canOpen: false };
  if (registration === 'missing') return { state: 'register', canOpen: false };
  if (registration !== 'registered') return { state: 'check', canOpen: false };
  if (transport === 'transition') return { state: 'connecting', canOpen: false };
  if (!identityVerified || transport === 'offline' || transport === 'unknown') return { state: 'check', canOpen: false };
  if (!receiptResolved) return { state: 'checking', canOpen: false };
  if (transport === 'usb') return { state: 'connected', canOpen: true };
  if (transport === 'relay') return { state: 'limited', canOpen: false };
  return { state: 'check', canOpen: false };
}

module.exports = { teacherConnectionState };
