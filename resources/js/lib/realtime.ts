const connection = import.meta.env.VITE_BROADCAST_CONNECTION?.trim().toLowerCase();
const key = import.meta.env.VITE_REVERB_APP_KEY?.trim() ?? '';
const host = import.meta.env.VITE_REVERB_HOST?.trim() ?? '';
const scheme = import.meta.env.VITE_REVERB_SCHEME?.trim().toLowerCase();
const port = Number(import.meta.env.VITE_REVERB_PORT);

const validHost = host !== '' && !host.includes('://') && !host.includes('/');
const validPort = Number.isInteger(port) && port > 0 && port <= 65_535;
const pageUsesHTTPS = typeof window !== 'undefined' && window.location.protocol === 'https:';
const secureTransport = scheme === 'https';

/**
 * Live props require a complete Reverb endpoint. An HTTPS page only enables
 * realtime for an HTTPS Reverb endpoint, so the browser never attempts an
 * insecure WebSocket connection. Missing configuration disables realtime.
 */
export const realtimeEnabled =
    connection === 'reverb' &&
    key !== '' &&
    validHost &&
    validPort &&
    (secureTransport || (!pageUsesHTTPS && scheme === 'http'));

export const reverbConfig = {
    key,
    host,
    port,
    secure: secureTransport,
};
