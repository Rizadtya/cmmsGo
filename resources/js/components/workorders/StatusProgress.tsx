import { cx } from '@/components/ui/classes';
import Icon, { type IconName } from '@/components/ui/Icon';
import { label, workOrderStatusLabels } from '@/lib/labels';
import type { WorkOrderDetail, WorkOrderStatus } from '@/types';

const flow: WorkOrderStatus[] = ['open', 'assigned', 'in_progress', 'completed'];

type State = 'done' | 'current' | 'upcoming' | 'paused' | 'cancelled';

interface Step {
    status: WorkOrderStatus;
    state: State;
}

/** A paused ticket sits on "Dikerjakan"; a cancelled one ends after the last step it actually reached. */
function stepsFor(workOrder: WorkOrderDetail): Step[] {
    const { status } = workOrder;
    if (status === 'cancelled') {
        const reached = workOrder.started_at ? 2 : workOrder.assignee ? 1 : 0;
        return [
            ...flow.slice(0, reached + 1).map((step): Step => ({ status: step, state: 'done' })),
            { status: 'cancelled', state: 'cancelled' },
        ];
    }
    const at = status === 'on_hold' ? 2 : flow.indexOf(status);
    return flow.map((step, index): Step => {
        if (status === 'on_hold' && index === at) {
            return { status: 'on_hold', state: 'paused' };
        }
        if (index < at) {
            return { status: step, state: 'done' };
        }
        return { status: step, state: index === at ? 'current' : 'upcoming' };
    });
}

const markers: Record<State, string> = {
    done: 'border-brand bg-brand text-white dark:border-teal-400 dark:bg-teal-400 dark:text-slate-950',
    current: 'border-brand bg-surface text-selected-ink ring-4 ring-selected dark:border-teal-400 dark:text-teal-200',
    upcoming: 'border-border bg-surface text-muted',
    paused: 'border-orange-600 bg-orange-50 text-orange-800 ring-4 ring-orange-100 dark:border-orange-400 dark:bg-orange-950/70 dark:text-orange-200 dark:ring-orange-900/80',
    cancelled: 'border-red-600 bg-red-600 text-white dark:border-red-400 dark:bg-red-500',
};

const texts: Record<State, string> = {
    done: 'text-ink',
    current: 'font-semibold text-selected-ink',
    upcoming: 'text-muted',
    paused: 'font-semibold text-orange-800 dark:text-orange-200',
    cancelled: 'font-semibold text-red-700 dark:text-red-300',
};

const stateNames: Record<State, string> = {
    done: 'sudah dilewati',
    current: 'status saat ini',
    upcoming: 'belum dicapai',
    paused: 'status saat ini, pekerjaan dijeda',
    cancelled: 'status saat ini, alur dihentikan',
};

const visibleState: Partial<Record<State, string>> = {
    current: 'Saat ini',
    paused: 'Pekerjaan dijeda',
    cancelled: 'Alur berhenti',
};

const icons: Partial<Record<State, IconName>> = { done: 'check', paused: 'clock', cancelled: 'x' };

/** Colour changes after a status update glide instead of snapping. */
const statusMotion = 'transition duration-200 ease-out motion-reduce:transition-none';

function connectorClass(step: Step): string {
    if (step.state === 'cancelled') {
        return 'bg-red-600 dark:bg-red-400';
    }
    if (step.state === 'paused') {
        return 'bg-orange-500 dark:bg-orange-400';
    }
    return step.state === 'upcoming' ? 'bg-border' : 'bg-brand dark:bg-teal-400';
}

export default function StatusProgress({ workOrder }: { workOrder: WorkOrderDetail }) {
    const steps = stepsFor(workOrder);

    return (
        <ol aria-label="Alur status work order" className="isolate flex w-full">
            {steps.map((step, index) => {
                const icon = step.state === 'current' && step.status === 'completed' ? 'check' : icons[step.state];
                const current = step.state === 'current' || step.state === 'paused' || step.state === 'cancelled';
                const stateLabel = visibleState[step.state];
                return (
                    <li
                        // Keyed by position, not status, so a changed step (Dikerjakan → Ditunda) keeps its element
                        // and its colours transition.
                        key={index}
                        aria-current={current ? 'step' : undefined}
                        className="relative flex min-w-0 flex-1 flex-col items-center gap-2 text-center"
                    >
                        {index > 0 && (
                            <span
                                aria-hidden="true"
                                className={cx(
                                    'absolute top-4 right-1/2 -z-10 h-0.5 w-full -translate-y-1/2',
                                    statusMotion,
                                    connectorClass(step),
                                )}
                            />
                        )}
                        <span
                            aria-hidden="true"
                            className={cx(
                                'relative flex size-8 items-center justify-center rounded-full border-2 text-sm font-semibold',
                                statusMotion,
                                markers[step.state],
                            )}
                        >
                            {icon ? <Icon name={icon} size="sm" /> : index + 1}
                        </span>
                        <span className={cx('px-1 text-xs break-words sm:text-sm', statusMotion, texts[step.state])}>
                            <span className="block">{label(workOrderStatusLabels, step.status)}</span>
                            {stateLabel && (
                                <span className="mt-0.5 block text-[0.6875rem] leading-tight font-medium">
                                    {stateLabel}
                                </span>
                            )}
                            <span className="sr-only">, {stateNames[step.state]}</span>
                        </span>
                    </li>
                );
            })}
        </ol>
    );
}
