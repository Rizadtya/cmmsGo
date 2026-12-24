import { Head } from '@inertiajs/react';
import ScheduleForm from '@/components/maintenance/ScheduleForm';
import PageHeader from '@/components/ui/PageHeader';
import type { ScheduleFormProps } from '@/types';

export default function ScheduleCreate({ schedule, assets, locations, technicians, options }: ScheduleFormProps) {
    return (
        <>
            <Head title="Tambah jadwal PM" />
            <PageHeader
                title="Tambah jadwal PM"
                description="Work order perawatan dibuat otomatis setiap kali jadwal jatuh tempo."
                back={{ href: '/maintenance-schedules', label: 'Kembali ke daftar jadwal' }}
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
