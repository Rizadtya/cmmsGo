import { type FormEvent, useId, useState } from 'react';
import ConfirmDialog from '@/components/ConfirmDialog';
import FormField, { errorId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { formatDateTime, formatNumber } from '@/lib/format';
import type { SparePartUsageRow, WorkOrderDetail } from '@/types';
import { Notice, useWorkflowRequest } from './useWorkflowRequest';

interface Props {
    workOrder: WorkOrderDetail;
}

/** Spare parts used on the work order. Renders only for staff, who get `work_order.spare_parts`. */
export default function SparePartsPanel({ workOrder }: Props) {
    const [removing, setRemoving] = useState<SparePartUsageRow | null>(null);
    const { processing, notice, send } = useWorkflowRequest();

    if (workOrder.spare_parts === undefined) {
        return null;
    }
    const usages = workOrder.spare_parts;

    function remove() {
        if (!removing) {
            return;
        }
        send(
            'delete',
            `/work-orders/${workOrder.id}/spare-parts/${removing.id}`,
            {},
            {
                onSuccess: () => setRemoving(null),
                onFailure: () => setRemoving(null),
            },
        );
    }

    return (
        <Card title="Suku cadang" description="Pemakaian suku cadang mengurangi stok. Pembatalan mengembalikannya.">
            <div className="flex flex-col gap-4">
                <Notice message={notice} />
                {usages.length === 0 ? (
                    <p className="text-sm text-gray-600">Belum ada suku cadang yang dipakai.</p>
                ) : (
                    <ul className="flex flex-col divide-y divide-gray-200 rounded-md border border-gray-200">
                        {usages.map((usage) => (
                            <li key={usage.id} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
                                <div className="min-w-0">
                                    <p className="text-sm font-medium break-words text-gray-900">
                                        {usage.name}{' '}
                                        <span className="font-mono text-xs font-normal text-gray-600">
                                            {usage.part_number}
                                        </span>
                                    </p>
                                    <p className="text-xs text-gray-600">
                                        {formatNumber(usage.quantity)} {usage.unit}
                                        {usage.used_by && <> · {usage.used_by.name}</>} ·{' '}
                                        <time dateTime={usage.created_at}>{formatDateTime(usage.created_at)}</time>
                                    </p>
                                </div>
                                {usage.can_remove && (
                                    <Button
                                        variant="secondary"
                                        onClick={() => setRemoving(usage)}
                                        aria-label={`Batalkan pemakaian ${usage.name}`}
                                        leadingIcon={<Icon name="trash" size="sm" />}
                                    >
                                        Batalkan
                                    </Button>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
                {workOrder.can.record_spare_part && <UsageForm workOrder={workOrder} />}
            </div>
            <ConfirmDialog
                open={removing !== null}
                title="Batalkan pemakaian?"
                message={
                    <>
                        <strong>{removing?.name}</strong> sebanyak {removing?.quantity} {removing?.unit} akan
                        dikembalikan ke stok.
                    </>
                }
                confirmLabel="Batalkan pemakaian"
                processing={processing}
                onConfirm={remove}
                onCancel={() => setRemoving(null)}
            />
        </Card>
    );
}

function UsageForm({ workOrder }: Props) {
    const id = useId();
    const options = workOrder.part_options ?? [];
    const [partId, setPartId] = useState('');
    const [quantity, setQuantity] = useState('1');
    const { processing, errors, notice, send } = useWorkflowRequest();
    const selected = options.find((option) => String(option.id) === partId);
    const parsedQuantity = Number(quantity);
    const validQuantity =
        selected !== undefined &&
        quantity.trim() !== '' &&
        Number.isInteger(parsedQuantity) &&
        parsedQuantity >= 1 &&
        parsedQuantity <= selected.stock
            ? parsedQuantity
            : null;
    const projectedStock = selected !== undefined && validQuantity !== null ? selected.stock - validQuantity : null;
    const projectedLow = selected !== undefined && projectedStock !== null && projectedStock <= selected.min_stock;

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        send(
            'post',
            `/work-orders/${workOrder.id}/spare-parts`,
            { spare_part_id: Number(partId), quantity: Number(quantity) },
            {
                onSuccess: () => {
                    setPartId('');
                    setQuantity('1');
                },
            },
        );
    }

    const partField = `${id}-part`;
    const quantityField = `${id}-quantity`;

    return (
        <form onSubmit={submit} noValidate className="flex flex-col gap-3 rounded-md bg-gray-50 p-3">
            <Notice message={notice} />
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                <div className="sm:col-span-2">
                    <FormField id={partField} label="Suku cadang" error={errors.spare_part_id} required>
                        <Select
                            id={partField}
                            value={partId}
                            onChange={(event) => setPartId(event.target.value)}
                            aria-invalid={errors.spare_part_id ? true : undefined}
                            aria-describedby={errors.spare_part_id ? errorId(partField) : undefined}
                        >
                            <option value="" disabled>
                                Pilih suku cadang
                            </option>
                            {options.map((option) => (
                                <option key={option.id} value={option.id}>
                                    {option.part_number} — {option.name} (stok {formatNumber(option.stock)}{' '}
                                    {option.unit} · minimum {formatNumber(option.min_stock)} {option.unit})
                                </option>
                            ))}
                        </Select>
                    </FormField>
                </div>
                <FormField
                    id={quantityField}
                    label={selected ? `Jumlah (${selected.unit})` : 'Jumlah'}
                    error={errors.quantity}
                    required
                >
                    <Input
                        id={quantityField}
                        type="number"
                        min={1}
                        max={selected?.stock}
                        inputMode="numeric"
                        value={quantity}
                        onChange={(event) => setQuantity(event.target.value)}
                        aria-invalid={errors.quantity ? true : undefined}
                        aria-describedby={errors.quantity ? errorId(quantityField) : undefined}
                    />
                </FormField>
            </div>
            {selected !== undefined && (selected.low_stock || projectedLow) && (
                <Alert tone="warning" title="Perhatian stok">
                    <div className="flex flex-col gap-1">
                        {selected.low_stock && (
                            <p>
                                Stok saat ini {formatNumber(selected.stock)} {selected.unit}, sudah pada atau di bawah
                                minimum {formatNumber(selected.min_stock)} {selected.unit}.
                            </p>
                        )}
                        {projectedLow && projectedStock !== null && validQuantity !== null && (
                            <p>
                                Perkiraan setelah pemakaian {formatNumber(validQuantity)} {selected.unit}: stok menjadi{' '}
                                {formatNumber(projectedStock)} {selected.unit}, pada atau di bawah minimum.
                            </p>
                        )}
                        <p>
                            Batas minimum hanya pengingat dan tidak memblokir pemakaian. Stok aktual tetap diperiksa
                            saat data disimpan.
                        </p>
                    </div>
                </Alert>
            )}
            <Button
                type="submit"
                variant="secondary"
                loading={processing}
                disabled={partId === ''}
                aria-describedby={partId === '' ? `${id}-reason` : undefined}
                leadingIcon={<Icon name="plus" size="sm" />}
                className="self-start"
            >
                Catat pemakaian
            </Button>
            {partId === '' && (
                <p id={`${id}-reason`} className="text-sm text-gray-600">
                    Tombol aktif setelah Anda memilih suku cadang.
                </p>
            )}
        </form>
    );
}
