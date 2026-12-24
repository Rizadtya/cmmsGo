import { type FormEvent, useId, useState } from 'react';
import FormField, { errorId } from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Select from '@/components/ui/Select';
import type { UserRef, WorkOrderDetail } from '@/types';
import { Notice, useWorkflowRequest } from './useWorkflowRequest';

interface Props {
    workOrder: WorkOrderDetail;
    /** Active technicians; the server only sends this to users who can manage work orders. */
    technicians: UserRef[];
}

/** Assign or reassign a technician. Renders only when `work_order.can.assign`. */
export default function AssignmentPanel({ workOrder, technicians }: Props) {
    const id = useId();
    const [technicianId, setTechnicianId] = useState('');
    const { processing, errors, notice, send } = useWorkflowRequest();

    if (!workOrder.can.assign) {
        return null;
    }

    const reassigning = workOrder.assignee !== null;
    const unchanged = technicianId === '' || Number(technicianId) === workOrder.assignee?.id;

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (unchanged) {
            return;
        }
        send(
            'post',
            `/work-orders/${workOrder.id}/assignment`,
            { assigned_to: Number(technicianId), expected_status: workOrder.status },
            { onSuccess: () => setTechnicianId('') },
        );
    }

    const error = errors.assigned_to ?? Object.entries(errors).find(([field]) => field !== 'status')?.[1];

    return (
        <Card
            title="Penugasan"
            description={
                reassigning
                    ? `Saat ini ditangani ${workOrder.assignee?.name}. Pilih teknisi lain untuk mengganti.`
                    : 'Pilih teknisi yang akan menangani work order ini.'
            }
        >
            <form onSubmit={submit} noValidate className="flex flex-col gap-3">
                <FormField id={id} label={reassigning ? 'Teknisi pengganti' : 'Teknisi'} error={error}>
                    <Select
                        id={id}
                        name="assigned_to"
                        value={technicianId}
                        onChange={(event) => setTechnicianId(event.target.value)}
                        aria-invalid={error ? true : undefined}
                        aria-describedby={error ? errorId(id) : undefined}
                        className="min-h-11 sm:min-h-10"
                    >
                        <option value="">Pilih teknisi</option>
                        {technicians.map((technician) => (
                            <option key={technician.id} value={technician.id}>
                                {technician.name}
                            </option>
                        ))}
                    </Select>
                </FormField>
                <Notice message={notice} />
                <Button type="submit" variant="secondary" loading={processing} disabled={unchanged} className="w-full">
                    {processing ? 'Menyimpan…' : reassigning ? 'Ganti teknisi' : 'Tugaskan'}
                </Button>
            </form>
        </Card>
    );
}
