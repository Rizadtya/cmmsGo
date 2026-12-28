import { useId, useState } from 'react';
import ConfirmDialog from '@/components/ConfirmDialog';
import { StatusBadge } from '@/components/Badge';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import { assetStatusLabels, label } from '@/lib/labels';
import type { AssetStatus, WorkOrderDetail } from '@/types';
import { Notice, useWorkflowRequest } from './useWorkflowRequest';

type Choice = Extract<AssetStatus, 'maintenance' | 'down'>;
const choices: Choice[] = ['maintenance', 'down'];

interface Props {
    workOrder: WorkOrderDetail;
}

/** Change the asset status during an urgent work order. Renders only when `work_order.can.change_asset_status`. */
export default function AssetStatusPanel({ workOrder }: Props) {
    const id = useId();
    const [open, setOpen] = useState(false);
    const [choice, setChoice] = useState<Choice>('maintenance');
    const { processing, errors, notice, send } = useWorkflowRequest();

    function confirm() {
        send(
            'post',
            `/work-orders/${workOrder.id}/asset-status`,
            { asset_status: choice, expected_status: workOrder.status },
            { onSuccess: () => setOpen(false), onFailure: () => setOpen(false) },
        );
    }

    const fieldError = errors.asset_status ?? Object.entries(errors).find(([field]) => field !== 'status')?.[1];

    // The dialog sits outside the condition: a successful change removes the card, and the dialog still has
    // to fade out.
    return (
        <>
            {workOrder.can.change_asset_status && (
                <Card title="Status aset" description="Tandai kondisi aset selama pekerjaan darurat berlangsung.">
                    <div className="flex flex-col gap-3">
                        <p
                            role="note"
                            className="flex items-start gap-2 rounded-md border border-yellow-200 bg-yellow-50 px-3 py-2 text-sm text-yellow-800"
                        >
                            <Icon name="alert" size="sm" className="mt-0.5 text-yellow-700" />
                            WO darurat sedang dikerjakan
                        </p>
                        <div className="flex flex-wrap items-center gap-2 text-sm text-gray-700">
                            <span>Status aset saat ini:</span>
                            {workOrder.asset_status ? (
                                <StatusBadge status={workOrder.asset_status} dot />
                            ) : (
                                <span className="text-gray-600">—</span>
                            )}
                        </div>
                        {fieldError && <Alert tone="error">{fieldError}</Alert>}
                        <Notice message={notice} />
                        <Button
                            variant="secondary"
                            onClick={() => {
                                setChoice(workOrder.asset_status === 'maintenance' ? 'down' : 'maintenance');
                                setOpen(true);
                            }}
                            className="w-full"
                        >
                            Ubah status aset
                        </Button>
                    </div>
                </Card>
            )}
            <ConfirmDialog
                open={open}
                title="Ubah status aset?"
                message={
                    <fieldset className="flex flex-col gap-2">
                        <legend className="mb-2">Pilih status baru untuk aset ini selama pekerjaan berlangsung.</legend>
                        {choices.map((value) => (
                            <label
                                key={value}
                                className="flex min-h-11 cursor-pointer items-center gap-3 rounded-lg border border-border bg-surface px-3 text-sm text-ink hover:bg-subtle has-checked:border-brand-700 has-checked:bg-selected has-focus-visible:ring-2 has-focus-visible:ring-focus has-focus-visible:ring-offset-2 has-focus-visible:ring-offset-surface"
                            >
                                <input
                                    type="radio"
                                    name={`${id}-asset-status`}
                                    value={value}
                                    checked={choice === value}
                                    onChange={() => setChoice(value)}
                                    className="size-4 shrink-0 accent-brand-700 focus-visible:outline-none"
                                />
                                {label(assetStatusLabels, value)}
                            </label>
                        ))}
                    </fieldset>
                }
                confirmLabel="Ubah status aset"
                destructive={false}
                processing={processing}
                onConfirm={confirm}
                onCancel={() => setOpen(false)}
            />
        </>
    );
}
