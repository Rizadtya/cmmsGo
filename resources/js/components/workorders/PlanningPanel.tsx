import { type FormEvent, useId, useState } from 'react';
import FormField, { errorId, hintId } from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { label, priorityLabels } from '@/lib/labels';
import type { Priority, WorkOrderDetail } from '@/types';
import { Notice, useWorkflowRequest } from './useWorkflowRequest';

const priorities = Object.keys(priorityLabels) as Priority[];

interface Props {
    workOrder: WorkOrderDetail;
}

/** Edit priority and due date (blank clears it). Renders only when `work_order.can.update`. */
export default function PlanningPanel({ workOrder }: Props) {
    const id = useId();
    const [priority, setPriority] = useState<Priority>(workOrder.priority);
    const [dueDate, setDueDate] = useState(workOrder.due_date ?? '');
    const [saved, setSaved] = useState({ priority: workOrder.priority, dueDate: workOrder.due_date ?? '' });
    const { processing, errors, notice, send } = useWorkflowRequest();

    // Follow the server values when the work order is reloaded (after a save or a live update).
    const serverDueDate = workOrder.due_date ?? '';
    if (saved.priority !== workOrder.priority || saved.dueDate !== serverDueDate) {
        setSaved({ priority: workOrder.priority, dueDate: serverDueDate });
        setPriority(workOrder.priority);
        setDueDate(serverDueDate);
    }

    if (!workOrder.can.update) {
        return null;
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        send('put', `/work-orders/${workOrder.id}`, {
            priority,
            due_date: dueDate === '' ? null : dueDate,
            expected_status: workOrder.status,
        });
    }

    const priorityId = `${id}-priority`;
    const dueId = `${id}-due-date`;

    return (
        <Card title="Perencanaan" description="Atur prioritas dan tenggat pengerjaan.">
            <form onSubmit={submit} noValidate className="flex flex-col gap-3">
                <FormField id={priorityId} label="Prioritas" error={errors.priority}>
                    <Select
                        id={priorityId}
                        name="priority"
                        value={priority}
                        onChange={(event) => setPriority(event.target.value as Priority)}
                        aria-invalid={errors.priority ? true : undefined}
                        aria-describedby={errors.priority ? errorId(priorityId) : undefined}
                        className="min-h-11 sm:min-h-10"
                    >
                        {priorities.map((value) => (
                            <option key={value} value={value}>
                                {label(priorityLabels, value)}
                            </option>
                        ))}
                    </Select>
                </FormField>
                <FormField id={dueId} label="Tenggat" error={errors.due_date} hint="Kosongkan bila tidak ada tenggat.">
                    <Input
                        id={dueId}
                        name="due_date"
                        type="date"
                        value={dueDate}
                        onChange={(event) => setDueDate(event.target.value)}
                        aria-invalid={errors.due_date ? true : undefined}
                        aria-describedby={errors.due_date ? errorId(dueId) : hintId(dueId)}
                        className="min-h-11 sm:min-h-10"
                    />
                </FormField>
                <Notice message={notice} />
                <Button type="submit" variant="secondary" loading={processing} className="w-full">
                    {processing ? 'Menyimpan…' : 'Simpan perencanaan'}
                </Button>
            </form>
        </Card>
    );
}
