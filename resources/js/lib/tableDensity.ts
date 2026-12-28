export type TableDensity = 'comfortable' | 'compact';

export const TABLE_DENSITY_STORAGE_KEY = 'cmms-table-density';

const densityEvent = 'cmms:table-density-change';
let fallbackDensity: TableDensity = 'comfortable';
let initialized = false;

function isTableDensity(value: string | null): value is TableDensity {
    return value === 'comfortable' || value === 'compact';
}

export function getTableDensity(): TableDensity {
    if (typeof window === 'undefined') {
        return fallbackDensity;
    }

    try {
        const stored = window.localStorage.getItem(TABLE_DENSITY_STORAGE_KEY);
        if (isTableDensity(stored)) {
            fallbackDensity = stored;
        }
    } catch {
        // The in-memory preference still works when storage is unavailable.
    }

    return fallbackDensity;
}

export function applyTableDensity(density: TableDensity = getTableDensity()): void {
    if (typeof document === 'undefined') {
        return;
    }
    document.documentElement.dataset.tableDensity = density;
}

function announceTableDensityChange(): void {
    window.dispatchEvent(new Event(densityEvent));
}

export function setTableDensity(density: TableDensity): void {
    fallbackDensity = density;
    try {
        window.localStorage.setItem(TABLE_DENSITY_STORAGE_KEY, density);
    } catch {
        // Applying the selected density is still useful when persistence is blocked.
    }
    applyTableDensity(density);
    announceTableDensityChange();
}

export function subscribeToTableDensity(callback: () => void): () => void {
    if (typeof window === 'undefined') {
        return () => undefined;
    }
    window.addEventListener(densityEvent, callback);
    return () => window.removeEventListener(densityEvent, callback);
}

export function initializeTableDensity(): void {
    if (typeof window === 'undefined') {
        return;
    }

    applyTableDensity();
    if (initialized) {
        return;
    }
    initialized = true;

    window.addEventListener('storage', (event) => {
        if (event.key !== TABLE_DENSITY_STORAGE_KEY) {
            return;
        }
        fallbackDensity = isTableDensity(event.newValue) ? event.newValue : 'comfortable';
        applyTableDensity(fallbackDensity);
        announceTableDensityChange();
    });
}
