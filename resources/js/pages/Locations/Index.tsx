import { Head, Link, router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { LocationTypeBadge } from '@/components/Badge';
import ConfirmDialog from '@/components/ConfirmDialog';
import TableWrapper from '@/components/TableWrapper';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { formatNumber } from '@/lib/format';
import { flattenLocationTree } from '@/lib/locations';
import type { Location } from '@/types';

interface Props {
    locations: Location[];
}

// Text-only row actions: 44px tall on touch screens, 36px in the desktop table.
const actionBase = cx(
    'inline-flex min-h-11 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-50 md:min-h-9',
    focusRing,
);
const editAction = cx(actionBase, 'text-gray-700 hover:bg-gray-100 hover:text-gray-900');
const deleteAction = cx(actionBase, 'text-red-700 hover:bg-red-50 hover:text-red-800');

const linkClass = cx('rounded-sm font-medium break-words text-gray-900 hover:underline', focusRing);

export default function Index({ locations }: Props) {
    const canManage = usePage().props.auth.can.manage_locations;
    const nodes = useMemo(() => flattenLocationTree(locations), [locations]);
    const [pending, setPending] = useState<Location | null>(null);
    const [processing, setProcessing] = useState(false);

    function confirmDelete() {
        if (!pending) {
            return;
        }
        router.delete(`/locations/${pending.id}`, {
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => {
                setProcessing(false);
                setPending(null);
            },
        });
    }

    function actions(location: Location) {
        return (
            <>
                <Link
                    href={`/locations/${location.id}/edit`}
                    aria-label={`Ubah lokasi ${location.name}`}
                    className={editAction}
                >
                    <Icon name="pencil" size="sm" />
                    Ubah
                </Link>
                <button
                    type="button"
                    disabled={processing}
                    onClick={() => setPending(location)}
                    aria-label={`Hapus lokasi ${location.name}`}
                    className={deleteAction}
                >
                    <Icon name="trash" size="sm" />
                    Hapus
                </button>
            </>
        );
    }

    const createButton = (
        <LinkButton href="/locations/create" leadingIcon={<Icon name="plus" size="sm" />}>
            Tambah lokasi
        </LinkButton>
    );

    return (
        <>
            <Head title="Lokasi" />

            <PageHeader
                title="Lokasi"
                description="Hierarki gedung, lantai, dan area tempat aset berada."
                actions={canManage ? createButton : undefined}
            />

            {nodes.length === 0 ? (
                <div className="rounded-lg border border-gray-200 bg-white">
                    <EmptyState
                        icon="map-pin"
                        title="Belum ada lokasi."
                        description={
                            canManage
                                ? 'Mulai dengan menambahkan gedung, lalu lantai dan area di dalamnya.'
                                : 'Lokasi akan tampil di sini setelah ditambahkan oleh admin.'
                        }
                        action={canManage ? createButton : undefined}
                    />
                </div>
            ) : (
                <>
                    <p className="mb-3 text-sm text-gray-600">{formatNumber(nodes.length)} lokasi terdaftar</p>

                    <div className="hidden md:block">
                        <TableWrapper caption="Daftar lokasi">
                            <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                                <tr>
                                    <th scope="col" className="px-4 py-3">
                                        Nama
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Kode
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Tipe
                                    </th>
                                    {canManage && (
                                        <th scope="col" className="px-4 py-3 text-right">
                                            Aksi
                                        </th>
                                    )}
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-200">
                                {nodes.map(({ location, depth }) => (
                                    <tr key={location.id} className="hover:bg-gray-50">
                                        <td className="min-w-48 px-4 py-3">
                                            <div
                                                className="flex items-start"
                                                style={{ paddingLeft: `${depth * 1.5}rem` }}
                                            >
                                                {depth > 0 && (
                                                    <span aria-hidden="true" className="mr-2 text-gray-400">
                                                        └
                                                    </span>
                                                )}
                                                <Link href={`/locations/${location.id}`} className={linkClass}>
                                                    {location.name}
                                                </Link>
                                            </div>
                                        </td>
                                        <td className="px-4 py-3 font-mono whitespace-nowrap text-gray-700 tabular-nums">
                                            {location.code}
                                        </td>
                                        <td className="px-4 py-3">
                                            <LocationTypeBadge type={location.type} />
                                        </td>
                                        {canManage && (
                                            <td className="px-4 py-2">
                                                <div className="flex justify-end gap-1 whitespace-nowrap">
                                                    {actions(location)}
                                                </div>
                                            </td>
                                        )}
                                    </tr>
                                ))}
                            </tbody>
                        </TableWrapper>
                    </div>

                    <ul aria-label="Daftar lokasi" className="flex flex-col gap-3 md:hidden">
                        {nodes.map(({ location, depth }) => (
                            <li
                                key={location.id}
                                className="rounded-lg border border-gray-200 bg-white p-4"
                                style={{ marginLeft: `${Math.min(depth, 3) * 0.75}rem` }}
                            >
                                <div className="flex items-start justify-between gap-3">
                                    <div className="min-w-0">
                                        <Link
                                            href={`/locations/${location.id}`}
                                            className={cx(linkClass, 'inline-flex min-h-11 items-center')}
                                        >
                                            {location.name}
                                        </Link>
                                        <p className="font-mono text-xs text-gray-600 tabular-nums">{location.code}</p>
                                    </div>
                                    <LocationTypeBadge type={location.type} />
                                </div>
                                {canManage && (
                                    <div className="mt-3 flex flex-wrap gap-1 border-t border-gray-200 pt-2">
                                        {actions(location)}
                                    </div>
                                )}
                            </li>
                        ))}
                    </ul>
                </>
            )}

            <ConfirmDialog
                open={pending !== null}
                title="Hapus lokasi?"
                message={
                    <>
                        Lokasi <strong>{pending?.name}</strong> akan dihapus permanen. Lokasi yang masih memiliki
                        sub-lokasi atau aset tidak dapat dihapus.
                    </>
                }
                confirmLabel="Hapus lokasi"
                processing={processing}
                onConfirm={confirmDelete}
                onCancel={() => setPending(null)}
            />
        </>
    );
}
