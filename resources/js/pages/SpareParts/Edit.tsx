import { Head } from '@inertiajs/react';
import SparePartForm from '@/components/spareparts/SparePartForm';
import StockAdjustCard from '@/components/spareparts/StockAdjustCard';
import PageHeader from '@/components/ui/PageHeader';
import type { SparePart } from '@/types';

export default function Edit({ spare_part: sparePart }: { spare_part: SparePart }) {
    return (
        <>
            <Head title="Ubah suku cadang" />
            <PageHeader
                back={{ href: '/spare-parts', label: 'Kembali ke daftar suku cadang' }}
                title="Ubah suku cadang"
                description={
                    <>
                        <span className="font-mono tabular-nums">{sparePart.part_number}</span> — {sparePart.name}
                    </>
                }
            />
            <div className="flex max-w-3xl flex-col gap-6">
                <StockAdjustCard sparePart={sparePart} />
                <SparePartForm sparePart={sparePart} />
            </div>
        </>
    );
}
