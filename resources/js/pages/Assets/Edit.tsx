import { Head } from '@inertiajs/react';
import AssetForm from '@/components/assets/AssetForm';
import PageHeader from '@/components/ui/PageHeader';
import type { Asset, Location, Options } from '@/types';

interface Props {
    asset: Asset;
    has_photo: boolean;
    locations: Location[];
    options: Options;
}

export default function Edit({ asset, has_photo, locations, options }: Props) {
    return (
        <>
            <Head title={`Ubah aset ${asset.asset_code}`} />
            <PageHeader
                back={{ href: `/assets/${asset.id}`, label: 'Kembali ke detail aset' }}
                title="Ubah aset"
                description={
                    <>
                        <span className="font-mono tabular-nums">{asset.asset_code}</span> — {asset.name}
                    </>
                }
            />
            <AssetForm asset={asset} hasPhoto={has_photo} locations={locations} options={options} />
        </>
    );
}
