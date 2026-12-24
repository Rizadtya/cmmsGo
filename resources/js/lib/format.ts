/**
 * The single place for Indonesian date, number, and size formatting. Empty values become "—";
 * values that cannot be parsed are returned unchanged so bad data stays visible instead of hidden.
 */

export const EMPTY = '—';

const TIME_ZONE = 'Asia/Jakarta';

const shortDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
const longDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'long', year: 'numeric' });
const shortDateJakarta = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    timeZone: TIME_ZONE,
});
const longDateJakarta = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    timeZone: TIME_ZONE,
});
const dateTimeJakarta = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
    timeZone: TIME_ZONE,
});
const integer = new Intl.NumberFormat('id-ID');
const oneDecimal = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 1 });

function isEmpty(value: unknown): value is null | undefined | '' {
    return value === null || value === undefined || value === '';
}

/** Server dates (`YYYY-MM-DD`) are calendar days, so they are built in local time and never shift a day. */
function parseCalendarDate(value: string): Date | null {
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
    return match ? new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3])) : null;
}

function parseTimestamp(value: string): Date | null {
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? null : date;
}

function formatDay(
    value: string | null | undefined,
    calendar: Intl.DateTimeFormat,
    timestamp: Intl.DateTimeFormat,
): string {
    if (isEmpty(value)) {
        return EMPTY;
    }
    const day = parseCalendarDate(value);
    if (day) {
        return calendar.format(day);
    }
    const instant = parseTimestamp(value);
    return instant ? timestamp.format(instant) : value;
}

/** "2026-12-24" → "24 Des 2026". A full timestamp is shown as its day in WIB. */
export function formatDate(value: string | null | undefined): string {
    return formatDay(value, shortDate, shortDateJakarta);
}

/** "2026-12-24" → "24 Desember 2026". */
export function formatDateLong(value: string | null | undefined): string {
    return formatDay(value, longDate, longDateJakarta);
}

/** RFC 3339 timestamp → "24 Des 2026, 14.05 WIB" (always in Asia/Jakarta). */
export function formatDateTime(value: string | null | undefined): string {
    if (isEmpty(value)) {
        return EMPTY;
    }
    const instant = parseTimestamp(value);
    if (!instant) {
        return value;
    }
    // Built from parts so the separator does not depend on the browser's ICU version ("," vs "pukul").
    const parts = Object.fromEntries(dateTimeJakarta.formatToParts(instant).map((part) => [part.type, part.value]));
    return `${parts.day} ${parts.month} ${parts.year}, ${parts.hour}.${parts.minute} WIB`;
}

/** 1234 → "1.234". */
export function formatNumber(value: number | null | undefined): string {
    return value === null || value === undefined || Number.isNaN(value) ? EMPTY : integer.format(value);
}

/** 1.5 → "1,5 jam", 2 → "2 jam", null → "—". */
export function formatHours(value: number | null | undefined): string {
    return value === null || value === undefined || Number.isNaN(value) ? EMPTY : `${oneDecimal.format(value)} jam`;
}

/** 1536 → "1,5 KB", 2097152 → "2 MB". */
export function formatFileSize(bytes: number | null | undefined): string {
    if (bytes === null || bytes === undefined || Number.isNaN(bytes) || bytes < 0) {
        return EMPTY;
    }
    if (bytes < 1024) {
        return `${integer.format(bytes)} B`;
    }
    if (bytes < 1024 * 1024) {
        return `${oneDecimal.format(bytes / 1024)} KB`;
    }
    if (bytes < 1024 * 1024 * 1024) {
        return `${oneDecimal.format(bytes / (1024 * 1024))} MB`;
    }
    return `${oneDecimal.format(bytes / (1024 * 1024 * 1024))} GB`;
}
