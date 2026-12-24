import { Head } from '@inertiajs/react';
import SparePartForm from '@/components/spareparts/SparePartForm';
import PageHeader from '@/components/ui/PageHeader';

export default function Create() {
    return (
        <>
            <Head title="Tambah suku cadang" />
            <PageHeader
                back={{ href: '/spare-parts', label: 'Kembali ke daftar suku cadang' }}
                title="Tambah suku cadang"
                description="Kolom bertanda * wajib diisi."
            />
            <SparePartForm sparePart={null} />
        </>
    );
}
