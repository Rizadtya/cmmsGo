import { useId, useState } from 'react';
import ConfirmDialog from '@/components/ConfirmDialog';
import { errorId } from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Checkbox from '@/components/ui/Checkbox';
import Icon, { type IconName } from '@/components/ui/Icon';
import Textarea from '@/components/ui/Textarea';
import { assetStatusLabels, label } from '@/lib/labels';
import type { WorkOrderAbilities, WorkOrderDetail, WorkOrderStatus } from '@/types';
import { Notice, useWorkflowRequest } from './useWorkflowRequest';

type ActionKey = 'start' | 'hold' | 'resume' | 'complete' | 'cancel';

interface ActionConfig {
    key: ActionKey & keyof WorkOrderAbilities;
    to: WorkOrderStatus;
    button: string;
    title: string;
    confirm: string;
    description: string;
    destructive: boolean;
    /** The textarea shown in the dialog, if any. */
    field: 'note' | 'resolution_notes' | null;
    restoresAsset: boolean;
}

const actions: ActionConfig[] = [
    {
        key: 'start',
        to: 'in_progress',
        button: 'Mulai',
        title: 'Mulai pekerjaan?',
        confirm: 'Mulai',
        description: 'Status work order akan menjadi Dikerjakan.',
        destructive: false,
        field: null,
        restoresAsset: false,
    },
    {
        key: 'hold',
        to: 'on_hold',
        button: 'Tunda',
        title: 'Tunda work order?',
        confirm: 'Tunda',
        description: 'Status work order akan menjadi Ditunda.',
        destructive: false,
        field: 'note',
        restoresAsset: false,
    },
    {
        key: 'resume',
        to: 'in_progress',
        button: 'Lanjutkan',
        title: 'Lanjutkan pekerjaan?',
        confirm: 'Lanjutkan',
        description: 'Status work order akan kembali menjadi Dikerjakan.',
        destructive: false,
        field: null,
        restoresAsset: false,
    },
    {
        key: 'complete',
        to: 'completed',
        button: 'Selesaikan',
        title: 'Selesaikan work order?',
        confirm: 'Selesaikan',
        description: 'Status work order akan menjadi Selesai dan tidak dapat diubah lagi.',
        destructive: false,
        field: 'resolution_notes',
        restoresAsset: true,
    },
    {
        key: 'cancel',
        to: 'cancelled',
        button: 'Batalkan',
        title: 'Batalkan work order?',
        confirm: 'Batalkan work order',
        description: 'Status work order akan menjadi Dibatalkan dan tidak dapat diubah lagi.',
        destructive: true,
        field: 'note',
        restoresAsset: true,
    },
];

const icons: Record<ActionKey, IconName> = {
    start: 'wrench',
    hold: 'clock',
    resume: 'wrench',
    complete: 'check',
    cancel: 'x',
};

// Moving the work order forward is the main next step, so the first of these becomes the primary button.
const forwardKeys: ActionKey[] = ['start', 'resume', 'complete'];

interface Props {
    workOrder: WorkOrderDetail;
}

/** "Tindakan" card with buttons for `work_order.can.start|hold|resume|complete|cancel`, each behind a confirmation dialog. */
export default function StatusActions({ workOrder }: Props) {
    const available = actions.filter((action) => workOrder.can[action.key]);
    const [active, setActive] = useState<ActionConfig | null>(null);
    const [text, setText] = useState('');
    const [restoreAsset, setRestoreAsset] = useState(true);
    const [missingNotes, setMissingNotes] = useState(false);
    const { processing, errors, notice, send } = useWorkflowRequest();
    const fieldId = useId();

    if (available.length === 0) {
        return null;
    }

    function open(action: ActionConfig) {
        setActive(action);
        setText('');
        setRestoreAsset(true);
        setMissingNotes(false);
    }

    function confirm() {
        if (!active) {
            return;
        }
        if (active.field === 'resolution_notes' && text.trim() === '') {
            setMissingNotes(true);
            return;
        }
        const payload: Record<string, unknown> = { to: active.to, expected_status: workOrder.status };
        if (active.field === 'resolution_notes') {
            payload.resolution_notes = text.trim();
        } else if (active.field === 'note' && text.trim() !== '') {
            payload.note = text.trim();
        }
        if (active.restoresAsset && workOrder.asset_hold) {
            payload.restore_asset = restoreAsset;
        }
        send('post', `/work-orders/${workOrder.id}/transitions`, payload, {
            onSuccess: () => setActive(null),
            onFailure: (failed) => {
                if ('status' in failed) {
                    setActive(null);
                }
            },
        });
    }

    const hold = workOrder.asset_hold;
    const fieldError = missingNotes
        ? 'Catatan penyelesaian wajib diisi.'
        : active?.field
          ? (errors[active.field] ?? undefined)
          : undefined;

    const primaryKey = forwardKeys.find((key) => available.some((action) => action.key === key));
    const ordered = [...available].sort((a, b) => rank(a, primaryKey) - rank(b, primaryKey));
    const regular = ordered.filter((action) => !action.destructive);
    const destructive = ordered.filter((action) => action.destructive);

    const actionButton = (action: ActionConfig) => (
        <Button
            key={action.key}
            variant={action.destructive ? 'danger' : action.key === primaryKey ? 'primary' : 'secondary'}
            onClick={() => open(action)}
            leadingIcon={<Icon name={icons[action.key]} size="sm" />}
            className="w-full"
        >
            {action.button}
        </Button>
    );

    return (
        <Card title="Tindakan" description="Ubah status sesuai progres pekerjaan. Setiap perubahan perlu dikonfirmasi.">
            <div className="flex flex-col gap-3">
                {regular.length > 0 && <div className="flex flex-col gap-2">{regular.map(actionButton)}</div>}
                {destructive.length > 0 && (
                    <div className={regular.length > 0 ? 'border-t border-gray-200 pt-3' : undefined}>
                        {destructive.map(actionButton)}
                    </div>
                )}
                <Notice message={notice} />
            </div>
            <ConfirmDialog
                open={active !== null}
                title={active?.title ?? ''}
                message={
                    active && (
                        <div className="flex flex-col gap-3">
                            <p>{active.description}</p>
                            {active.field && (
                                <div className="flex flex-col gap-1">
                                    <label htmlFor={fieldId} className="text-sm font-medium text-gray-700">
                                        {active.field === 'resolution_notes'
                                            ? 'Catatan penyelesaian'
                                            : 'Catatan (opsional)'}
                                        {active.field === 'resolution_notes' && (
                                            <span aria-hidden="true" className="ml-0.5 text-red-600">
                                                *
                                            </span>
                                        )}
                                    </label>
                                    <Textarea
                                        id={fieldId}
                                        value={text}
                                        onChange={(event) => {
                                            setText(event.target.value);
                                            setMissingNotes(false);
                                        }}
                                        required={active.field === 'resolution_notes'}
                                        aria-invalid={fieldError ? true : undefined}
                                        aria-describedby={fieldError ? errorId(fieldId) : undefined}
                                    />
                                    {fieldError && (
                                        <p id={errorId(fieldId)} className="text-sm text-red-600">
                                            {fieldError}
                                        </p>
                                    )}
                                </div>
                            )}
                            {active.restoresAsset && hold && (
                                <div className="flex flex-col gap-1 rounded-md border border-gray-200 bg-gray-50 p-3">
                                    <p>
                                        Status aset akan dikembalikan dari {label(assetStatusLabels, hold.applied)} ke{' '}
                                        {label(assetStatusLabels, hold.before)}.
                                    </p>
                                    <Checkbox
                                        label="Kembalikan status aset"
                                        checked={restoreAsset}
                                        onChange={(event) => setRestoreAsset(event.target.checked)}
                                    />
                                </div>
                            )}
                        </div>
                    )
                }
                confirmLabel={active?.confirm ?? ''}
                destructive={active?.destructive ?? false}
                processing={processing}
                onConfirm={confirm}
                onCancel={() => setActive(null)}
            />
        </Card>
    );
}

/** Primary first, then the other actions in their configured order; cancel always last. */
function rank(action: ActionConfig, primaryKey: ActionKey | undefined): number {
    if (action.key === primaryKey) {
        return -1;
    }
    return actions.indexOf(action);
}
