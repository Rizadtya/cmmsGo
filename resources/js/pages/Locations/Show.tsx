import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { LocationTypeBadge } from '@/components/Badge';
import ConfirmDialog from '@/components/ConfirmDialog';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import { DescriptionItem, DescriptionList } from '@/components/ui/DescriptionList';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { formatNumber } from '@/lib/format';
import type { Location, LocationCrumb } from '@/types';

interface Props {
    location: Location;
    /** Ancestors from the root down to the direct parent. */
    path: LocationCrumb[];
    children: Location[];
    asset_count: number;
}

const linkClass = cx('rounded-sm font-medium text-gray-900 underline-offset-2 hover:underline', focusRing);

export default function Show({ location, path, children, asset_count }: Props) {
    const canManage = usePage().props.auth.can.manage_locations;
    const [confirming, setConfirming] = useState(false);
    const [processing, setProcessing] = useState(false);

    function confirmDelete() {
        router.delete(`/locations/${location.id}`, {
            onStart: () => setProcessing(true),
            onFinish: () => {
                setProcessing(false);
                setConfirming(false);
            },
        });
    }

    return (
        <>
            <Head title={location.name} />

            <PageHeader
                back={{ href: '/locations', label: 'Kembali ke daftar lokasi' }}
                title={<span className="break-words">{location.name}</span>}
                description={
                    <span className="flex flex-wrap items-center gap-2">
                        <span className="font-mono tabular-nums">{location.code}</span>
                        <LocationTypeBadge type={location.type} />
                    </span>
                }
                actions={
                    canManage ? (
                        <>
                            <LinkButton
                                href={`/locations/${location.id}/edit`}
                                variant="secondary"
                                leadingIcon={<Icon name="pencil" size="sm" />}
                            >
                                Ubah
                            </LinkButton>
                            <Button
                                variant="danger"
                                disabled={processing}
                                onClick={() => setConfirming(true)}
                                leadingIcon={<Icon name="trash" size="sm" />}
                            >
                                Hapus
                            </Button>
                        </>
                    ) : undefined
                }
            />

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <Card title="Detail lokasi" className="min-w-0 lg:col-span-2">
                    <DescriptionList>
                        <DescriptionItem label="Kode">
                            <span className="font-mono tabular-nums">{location.code}</span>
                        </DescriptionItem>
                        <DescriptionItem label="Nama">{location.name}</DescriptionItem>
                        <DescriptionItem label="Tipe">
                            <LocationTypeBadge type={location.type} />
                        </DescriptionItem>
                        <DescriptionItem label="Jumlah aset">
                            <Link href={`/assets?location_id=${location.id}`} className={linkClass}>
                                {formatNumber(asset_count)} aset
                            </Link>
                        </DescriptionItem>
                        <DescriptionItem label="Induk" full>
                            {path.length > 0 ? (
                                <nav aria-label="Jalur lokasi">
                                    <ol className="flex flex-wrap items-center gap-x-1 gap-y-0.5">
                                        {path.map((crumb, index) => (
                                            <li key={crumb.id} className="flex items-center gap-1">
                                                {index > 0 && (
                                                    <span aria-hidden="true" className="text-gray-400">
                                                        ›
                                                    </span>
                                                )}
                                                <Link href={`/locations/${crumb.id}`} className={linkClass}>
                                                    {crumb.name}
                                                </Link>
                                            </li>
                                        ))}
                                    </ol>
                                </nav>
                            ) : (
                                <span className="text-gray-600">Lokasi tingkat teratas</span>
                            )}
                        </DescriptionItem>
                        <DescriptionItem label="Deskripsi" full>
                            {location.description ? (
                                <span className="whitespace-pre-line">{location.description}</span>
                            ) : (
                                <span className="text-gray-600">Tidak ada deskripsi.</span>
                            )}
                        </DescriptionItem>
                    </DescriptionList>
                </Card>

                <Card title="Sub-lokasi" className="self-start" padding={children.length === 0 ? 'md' : 'none'}>
                    {children.length === 0 ? (
                        <EmptyState icon="map-pin" title="Tidak ada sub-lokasi." className="py-6" />
                    ) : (
                        <ul className="divide-y divide-gray-200 text-sm">
                            {children.map((child) => (
                                <li key={child.id}>
                                    <Link
                                        href={`/locations/${child.id}`}
                                        className="flex min-h-11 items-center justify-between gap-3 px-4 py-2 hover:bg-gray-50 focus-visible:ring-2 focus-visible:ring-gray-900/40 focus-visible:outline-none focus-visible:ring-inset"
                                    >
                                        <span className="min-w-0">
                                            <span className="block font-medium break-words text-gray-900">
                                                {child.name}
                                            </span>
                                            <span className="block font-mono text-xs text-gray-600 tabular-nums">
                                                {child.code}
                                            </span>
                                        </span>
                                        <LocationTypeBadge type={child.type} />
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>

            <ConfirmDialog
                open={confirming}
                title="Hapus lokasi?"
                message={
                    <>
                        Lokasi <strong>{location.name}</strong> akan dihapus permanen. Lokasi yang masih memiliki
                        sub-lokasi atau aset tidak dapat dihapus.
                    </>
                }
                confirmLabel="Hapus lokasi"
                processing={processing}
                onConfirm={confirmDelete}
                onCancel={() => setConfirming(false)}
            />
        </>
    );
}
