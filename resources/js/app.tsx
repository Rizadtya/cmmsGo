import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';
import AppLayout from '@/layouts/AppLayout';
import GuestLayout from '@/layouts/GuestLayout';
import { realtimeEnabled, reverbConfig } from '@/lib/realtime';
import { initializeTableDensity } from '@/lib/tableDensity';
import { initializeTheme } from '@/lib/theme';
import type { SharedProps } from '@/types';

initializeTheme();
initializeTableDensity();

if (realtimeEnabled) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
        key: reverbConfig.key,
        wsHost: reverbConfig.host,
        wsPort: reverbConfig.port,
        wssPort: reverbConfig.port,
        forceTLS: reverbConfig.secure,
        enabledTransports: reverbConfig.secure ? ['wss'] : ['ws'],
    });
}

// VITE_APP_NAME is not defined in .env.example or vite-env.d.ts, so the tab title uses a fixed product name.
const appName = 'CMMS';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · ${appName}` : appName),
    progress: {
        color: '#0f766e',
    },
    live: realtimeEnabled ? echo() : undefined,
    layout: (name, page) => {
        if (name.startsWith('Auth/')) {
            return GuestLayout;
        }
        // Guests can hit error pages too, and the app shell needs a signed-in user.
        if (name === 'Error') {
            return (page.props as Partial<SharedProps>).auth?.user ? AppLayout : undefined;
        }
        return AppLayout;
    },
});
