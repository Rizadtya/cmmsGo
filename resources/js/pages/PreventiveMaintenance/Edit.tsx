import { Head } from '@inertiajs/react';
import ScheduleForm from '@/components/maintenance/ScheduleForm';
import PageHeader from '@/components/ui/PageHeader';
import type { ScheduleFormProps } from '@/types';

export default function ScheduleEdit({ schedule, assets, locations, technicians, options }: ScheduleFormProps) {
    const back = schedule
        ? { href: `/maintenance-schedules/${schedule.id}`, label: 'Kembali ke detail jadwal' }
        : { href: '/maintenance-schedules', label: 'Kembali ke daftar jadwal' };

    return (
        <>
            <Head title="Ubah jadwal PM" />
            <PageHeader
                title="Ubah jadwal PM"
                description={schedule ? <span className="break-words">{schedule.title}</span> : undefined}
                back={back}
            />
            <ScheduleForm
                schedule={schedule}
                assets={assets}
                locations={locations}
                technicians={technicians}
                options={options}
            />
        </>
    );
}
