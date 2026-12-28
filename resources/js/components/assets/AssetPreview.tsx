import { useState } from 'react';
import { CriticalityBadge, StatusBadge } from '@/components/Badge';
import Icon from '@/components/ui/Icon';
import { assetCategoryLabels, label } from '@/lib/labels';
import type { AssetOption } from '@/types';

interface LocationSummary {
    code: string;
    name: string;
}

interface Props {
    asset: AssetOption;
    location: LocationSummary | null;
}

export function assetOptionLabel(asset: AssetOption): string {
    return `${asset.asset_code} — ${asset.name}`;
}

export default function AssetPreview({ asset, location }: Props) {
    const [failedPhotoURL, setFailedPhotoURL] = useState<string | null>(null);
    const photoURL = asset.photo_url;

    return (
        <section
            aria-label={`Pratinjau aset ${asset.name}`}
            className="overflow-hidden rounded-lg border border-border bg-surface"
        >
            <div className="grid grid-cols-1 sm:grid-cols-[12rem_minmax(0,1fr)]">
                <div className="aspect-4/3 min-h-36 bg-subtle sm:aspect-auto sm:min-h-48">
                    {photoURL !== null && failedPhotoURL !== photoURL ? (
                        <img
                            src={photoURL}
                            alt={`Foto aset ${asset.name}`}
                            loading="lazy"
                            onError={() => setFailedPhotoURL(photoURL)}
                            className="size-full object-cover"
                        />
                    ) : (
                        <div className="flex size-full flex-col items-center justify-center gap-2 px-4 py-6 text-center text-muted">
                            <span className="flex size-12 items-center justify-center rounded-lg border border-border bg-surface shadow-sm">
                                <Icon name="wrench" size="lg" />
                            </span>
                            <span className="text-xs font-medium">
                                {photoURL === null ? 'Foto aset belum tersedia.' : 'Foto aset gagal dimuat.'}
                            </span>
                        </div>
                    )}
                </div>

                <div className="flex min-w-0 flex-col gap-4 p-4">
                    <div>
                        <p className="font-mono text-xs font-semibold tracking-wide text-muted">{asset.asset_code}</p>
                        <h3 className="mt-1 text-base font-semibold break-words text-ink">{asset.name}</h3>
                    </div>

                    <dl className="grid grid-cols-1 gap-x-4 gap-y-3 text-sm sm:grid-cols-2">
                        <div className="min-w-0 sm:col-span-2">
                            <dt className="text-xs font-medium text-muted">Lokasi</dt>
                            <dd className="mt-0.5 break-words text-ink">
                                {location ? `${location.code} — ${location.name}` : 'Lokasi tidak tersedia'}
                            </dd>
                        </div>
                        <div>
                            <dt className="text-xs font-medium text-muted">Kategori</dt>
                            <dd className="mt-1 text-ink">{label(assetCategoryLabels, asset.category)}</dd>
                        </div>
                        <div>
                            <dt className="text-xs font-medium text-muted">Status</dt>
                            <dd className="mt-1">
                                <StatusBadge status={asset.status} dot />
                            </dd>
                        </div>
                        <div>
                            <dt className="text-xs font-medium text-muted">Kritikalitas</dt>
                            <dd className="mt-1">
                                <CriticalityBadge criticality={asset.criticality} />
                            </dd>
                        </div>
                    </dl>
                </div>
            </div>
        </section>
    );
}
