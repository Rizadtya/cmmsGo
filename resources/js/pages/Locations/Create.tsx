import { Head } from '@inertiajs/react';
import LocationForm from '@/components/locations/LocationForm';
import PageHeader from '@/components/ui/PageHeader';
import type { Location } from '@/types';

export default function Create({ location, parents }: { location: Location | null; parents: Location[] }) {
    return (
        <>
            <Head title="Tambah lokasi" />
            <PageHeader
                back={{ href: '/locations', label: 'Kembali ke daftar lokasi' }}
                title="Tambah lokasi"
                description="Tambahkan gedung, lantai, atau area. Kolom bertanda * wajib diisi."
            />
            <LocationForm location={location} parents={parents} />
        </>
    );
}
