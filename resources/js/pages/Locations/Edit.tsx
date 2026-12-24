import { Head } from '@inertiajs/react';
import LocationForm from '@/components/locations/LocationForm';
import PageHeader from '@/components/ui/PageHeader';
import type { Location } from '@/types';

export default function Edit({ location, parents }: { location: Location; parents: Location[] }) {
    return (
        <>
            <Head title="Ubah lokasi" />
            <PageHeader
                back={{ href: `/locations/${location.id}`, label: 'Kembali ke detail lokasi' }}
                title="Ubah lokasi"
                description={
                    <>
                        <span className="font-mono tabular-nums">{location.code}</span> — {location.name}
                    </>
                }
            />
            <LocationForm location={location} parents={parents} />
        </>
    );
}
