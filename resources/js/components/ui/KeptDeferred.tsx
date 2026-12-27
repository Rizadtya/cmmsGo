import { Deferred } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';

interface Props<T> {
    data: string;
    value: T | undefined;
    /** Shown only until the first load. */
    fallback: ReactNode;
    children: (value: T) => ReactNode;
}

/**
 * `<Deferred>` that keeps the previous data on screen while it is fetched again. The redirect back after a
 * save drops deferred props until they reload, which would flash the skeleton, jump the layout, and replay
 * entrance animations. Give it a `key` tied to the record so one record's data never shows under another.
 */
export default function KeptDeferred<T>({ data, value, fallback, children }: Props<T>) {
    const [kept, setKept] = useState(value);
    if (value !== undefined && value !== kept) {
        setKept(value);
    }

    return (
        <Deferred data={data} fallback={kept === undefined ? fallback : children(kept)}>
            {value === undefined ? null : children(value)}
        </Deferred>
    );
}
