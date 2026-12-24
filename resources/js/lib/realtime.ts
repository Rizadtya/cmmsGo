/**
 * Live props only work when the server broadcasts through Reverb. With
 * `BROADCAST_CONNECTION=log` the server rejects every private subscription,
 * so the client must not configure Echo at all.
 */
export const realtimeEnabled =
    import.meta.env.VITE_BROADCAST_CONNECTION === 'reverb' && Boolean(import.meta.env.VITE_REVERB_APP_KEY);
