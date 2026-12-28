import { Head } from '@inertiajs/react';
import PageHeader from '@/components/ui/PageHeader';
import WorkOrderForm from '@/components/workorders/WorkOrderForm';
import type { WorkOrdersCreateProps } from '@/types';

export default function WorkOrdersCreate({
    assets,
    locations,
    options,
    can_choose_type,
    selected_asset_id,
}: WorkOrdersCreateProps) {
    return (
        <>
            <Head title="Laporkan kerusakan" />
            <PageHeader
                title="Laporkan kerusakan"
                description="Isi detail masalah agar tim pemeliharaan dapat menindaklanjutinya. Kolom bertanda * wajib diisi."
                breadcrumbs={[
                    { label: 'Dashboard', href: '/dashboard' },
                    { label: 'Work Order', href: '/work-orders' },
                    { label: 'Laporkan kerusakan' },
                ]}
            />
            <WorkOrderForm
                assets={assets}
                locations={locations}
                options={options}
                canChooseType={can_choose_type}
                selectedAssetId={selected_asset_id}
            />
        </>
    );
}
