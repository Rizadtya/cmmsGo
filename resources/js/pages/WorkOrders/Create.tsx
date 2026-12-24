import { Head } from '@inertiajs/react';
import PageHeader from '@/components/ui/PageHeader';
import WorkOrderForm from '@/components/workorders/WorkOrderForm';
import type { WorkOrdersCreateProps } from '@/types';

export default function WorkOrdersCreate({ assets, locations, options, can_choose_type }: WorkOrdersCreateProps) {
    return (
        <>
            <Head title="Laporkan kerusakan" />
            <PageHeader
                title="Laporkan kerusakan"
                description="Isi detail masalah agar tim pemeliharaan dapat menindaklanjutinya. Kolom bertanda * wajib diisi."
                back={{ href: '/work-orders', label: 'Kembali ke daftar work order' }}
            />
            <WorkOrderForm assets={assets} locations={locations} options={options} canChooseType={can_choose_type} />
        </>
    );
}
