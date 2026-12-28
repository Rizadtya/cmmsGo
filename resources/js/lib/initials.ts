function codePoints(value: string): string[] {
    return Array.from(value.normalize('NFC'));
}

/** Returns at most two deterministic Unicode code-point initials, or "?" for a blank name. */
export function initials(name: string): string {
    const words = name.normalize('NFC').trim().split(/\s+/u).filter(Boolean);
    if (words.length === 0) {
        return '?';
    }

    const value =
        words.length === 1
            ? codePoints(words[0]).slice(0, 2).join('')
            : `${codePoints(words[0])[0] ?? ''}${codePoints(words[words.length - 1])[0] ?? ''}`;
    return value.toLocaleUpperCase('id-ID') || '?';
}
