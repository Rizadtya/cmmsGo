import { type ReactNode, useState } from 'react';
import {
    assetStatusLabels,
    criticalityLabels,
    label,
    locationTypeLabels,
    priorityLabels,
    roleLabels,
    workOrderStatusLabels,
    workOrderTypeLabels,
} from '@/lib/labels';

import { cx, fadeIn, type Tone } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';

const toneClasses: Record<Tone, string> = {
    gray: 'bg-subtle text-ink ring-border',
    green: 'bg-green-50 text-green-800 ring-green-200 dark:bg-green-950/60 dark:text-green-200 dark:ring-green-800',
    yellow: 'bg-yellow-50 text-yellow-800 ring-yellow-200 dark:bg-yellow-950/60 dark:text-yellow-200 dark:ring-yellow-800',
    orange: 'bg-orange-50 text-orange-800 ring-orange-200 dark:bg-orange-950/60 dark:text-orange-200 dark:ring-orange-800',
    red: 'bg-red-50 text-red-700 ring-red-200 dark:bg-red-950/60 dark:text-red-200 dark:ring-red-800',
    blue: 'bg-blue-50 text-blue-700 ring-blue-200 dark:bg-blue-950/60 dark:text-blue-200 dark:ring-blue-800',
    indigo: 'bg-indigo-50 text-indigo-700 ring-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-200 dark:ring-indigo-800',
};

const dotClasses: Record<Tone, string> = {
    gray: 'bg-gray-500 dark:bg-gray-400',
    green: 'bg-green-600 dark:bg-green-400',
    yellow: 'bg-yellow-500 dark:bg-yellow-400',
    orange: 'bg-orange-500 dark:bg-orange-400',
    red: 'bg-red-600 dark:bg-red-400',
    blue: 'bg-blue-600 dark:bg-blue-400',
    indigo: 'bg-indigo-600 dark:bg-indigo-400',
};

interface BadgeProps {
    tone?: Tone;
    /** Adds a small coloured dot before the text; the text itself still carries the meaning. */
    dot?: boolean;
    className?: string;
    children: ReactNode;
}

export default function Badge({ tone = 'gray', dot = false, className, children }: BadgeProps) {
    // Fades in when its text changes (a status update), never on first paint or when data is reloaded unchanged.
    const text = typeof children === 'string' ? children : '';
    const [firstText] = useState(text);
    const [changed, setChanged] = useState(false);
    if (!changed && text !== firstText) {
        setChanged(true);
    }

    return (
        <span
            key={changed ? text : 'initial'}
            className={cx(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap ring-1 ring-inset',
                toneClasses[tone],
                changed && fadeIn,
                className,
            )}
        >
            {dot && <span aria-hidden="true" className={cx('size-1.5 shrink-0 rounded-full', dotClasses[tone])} />}
            {children}
        </span>
    );
}

interface DotProps {
    dot?: boolean;
}

const statusTones: Record<string, Tone> = {
    operational: 'green',
    maintenance: 'yellow',
    down: 'red',
    retired: 'gray',
};

const criticalityTones: Record<string, Tone> = {
    low: 'gray',
    medium: 'blue',
    high: 'orange',
    critical: 'red',
};

const roleTones: Record<string, Tone> = {
    admin: 'blue',
    technician: 'green',
    requester: 'gray',
};

export function StatusBadge({ status, dot }: { status: string } & DotProps) {
    return (
        <Badge dot={dot} tone={statusTones[status] ?? 'gray'}>
            {label(assetStatusLabels, status)}
        </Badge>
    );
}

export function CriticalityBadge({ criticality, dot }: { criticality: string } & DotProps) {
    return (
        <Badge dot={dot} tone={criticalityTones[criticality] ?? 'gray'}>
            {label(criticalityLabels, criticality)}
        </Badge>
    );
}

export function RoleBadge({ role, dot }: { role: string } & DotProps) {
    return (
        <Badge dot={dot} tone={roleTones[role] ?? 'gray'}>
            {label(roleLabels, role)}
        </Badge>
    );
}

const locationTypeTones: Record<string, Tone> = {
    building: 'blue',
    floor: 'green',
    area: 'gray',
};

export function LocationTypeBadge({ type, dot }: { type: string } & DotProps) {
    return (
        <Badge dot={dot} tone={locationTypeTones[type] ?? 'gray'}>
            {label(locationTypeLabels, type)}
        </Badge>
    );
}

export function ActiveBadge({ active, dot }: { active: boolean } & DotProps) {
    return (
        <Badge dot={dot} tone={active ? 'green' : 'gray'}>
            {active ? 'Aktif' : 'Nonaktif'}
        </Badge>
    );
}

const workOrderStatusTones: Record<string, Tone> = {
    open: 'blue',
    assigned: 'indigo',
    in_progress: 'yellow',
    on_hold: 'orange',
    completed: 'green',
    cancelled: 'gray',
};

const priorityTones: Record<string, Tone> = {
    low: 'gray',
    medium: 'blue',
    high: 'orange',
    urgent: 'red',
};

const workOrderTypeTones: Record<string, Tone> = {
    corrective: 'orange',
    preventive: 'blue',
    inspection: 'gray',
};

/** Solid fill for charts, in the same colour as the status badge. */
export function workOrderStatusFill(status: string): string {
    return dotClasses[workOrderStatusTones[status] ?? 'gray'];
}

export function WorkOrderStatusBadge({ status, dot }: { status: string } & DotProps) {
    return (
        <Badge dot={dot} tone={workOrderStatusTones[status] ?? 'gray'}>
            {status === 'cancelled' && <Icon name="x" size="sm" />}
            {label(workOrderStatusLabels, status)}
        </Badge>
    );
}

export function PriorityBadge({ priority, dot }: { priority: string } & DotProps) {
    return (
        <Badge dot={dot} tone={priorityTones[priority] ?? 'gray'}>
            {label(priorityLabels, priority)}
        </Badge>
    );
}

export function WorkOrderTypeBadge({ type, dot }: { type: string } & DotProps) {
    return (
        <Badge dot={dot} tone={workOrderTypeTones[type] ?? 'gray'}>
            {label(workOrderTypeLabels, type)}
        </Badge>
    );
}
