import { Head } from '@inertiajs/react';
import AssetForm from '@/components/assets/AssetForm';
import PageHeader from '@/components/ui/PageHeader';
import type { Asset, Location, Options } from '@/types';

interface Props {
    asset: Asset | null;
    has_photo: boolean;
    locations: Location[];
    options: Options;
}

export default function Create({ asset, has_photo, locations, options }: Props) {
    return (
        <>
            <Head title="Tambah aset" />
            <PageHeader
                back={{ href: '/assets', label: 'Kembali ke daftar aset' }}
                title="Tambah aset"
                description="Daftarkan peralatan atau fasilitas baru beserta lokasinya. Kolom bertanda * wajib diisi."
            />
            <AssetForm asset={asset} hasPhoto={has_photo} locations={locations} options={options} />
        </>
    );
}
