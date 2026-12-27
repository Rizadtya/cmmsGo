import Icon, { type IconName } from '@/components/ui/Icon';
import { cx } from '@/components/ui/classes';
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
        if (index < at || status === 'completed') {
            return { status: step, state: 'done' };
        }
        return { status: step, state: index === at ? 'current' : 'upcoming' };
    });
}

const markers: Record<State, string> = {
    done: 'border-brand-700 bg-brand-700 text-white',
    current: 'border-brand-700 bg-white text-brand-700 ring-4 ring-brand-100',
    upcoming: 'border-gray-300 bg-white text-gray-500',
    paused: 'border-orange-600 bg-orange-50 text-orange-800 ring-4 ring-orange-100',
    cancelled: 'border-red-600 bg-red-600 text-white',
};

const texts: Record<State, string> = {
    done: 'text-gray-700',
    current: 'font-semibold text-brand-800',
    upcoming: 'text-gray-600',
    paused: 'font-semibold text-orange-800',
    cancelled: 'font-semibold text-red-700',
};

const stateNames: Record<State, string> = {
    done: 'sudah dilewati',
    current: 'status saat ini',
    upcoming: 'belum dicapai',
    paused: 'status saat ini',
    cancelled: 'status saat ini',
};

const icons: Partial<Record<State, IconName>> = { done: 'check', paused: 'clock', cancelled: 'x' };

/** Colour changes after a status update glide instead of snapping. */
const statusMotion = 'transition duration-200 ease-out motion-reduce:transition-none';

export default function StatusProgress({ workOrder }: { workOrder: WorkOrderDetail }) {
    const steps = stepsFor(workOrder);

    return (
        <ol aria-label="Alur status work order" className="flex">
            {steps.map((step, index) => {
                const icon = icons[step.state];
                const current = step.state === 'current' || step.state === 'paused' || step.state === 'cancelled';
                // The connector leading into a step is filled once that step has been reached.
                const reached = step.state !== 'upcoming';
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
                                    'absolute top-4 right-1/2 h-0.5 w-full -translate-y-1/2',
                                    statusMotion,
                                    reached ? 'bg-brand-700' : 'bg-gray-200',
                                )}
                            />
                        )}
                        <span
                            aria-hidden="true"
                            className={cx(
                                // z-10 keeps the next step's connector from being painted over this marker.
                                'relative z-10 flex size-8 items-center justify-center rounded-full border-2 text-sm font-semibold',
                                statusMotion,
                                markers[step.state],
                            )}
                        >
                            {icon ? <Icon name={icon} size="sm" /> : index + 1}
                        </span>
                        <span className={cx('px-1 text-xs break-words sm:text-sm', statusMotion, texts[step.state])}>
                            {label(workOrderStatusLabels, step.status)}
                            <span className="sr-only">, {stateNames[step.state]}</span>
                        </span>
                    </li>
                );
            })}
        </ol>
    );
}
