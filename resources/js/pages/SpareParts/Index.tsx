import { Head, Link, router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import Badge from '@/components/Badge';
import ConfirmDialog from '@/components/ConfirmDialog';
import TableWrapper from '@/components/TableWrapper';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { formatNumber } from '@/lib/format';
import type { SparePartRow } from '@/types';

interface Props {
    spare_parts: SparePartRow[];
    low_count: number;
}

const actionBase = cx(
    'inline-flex min-h-11 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-50 md:min-h-9',
    focusRing,
);
const editAction = cx(actionBase, 'text-gray-700 hover:bg-gray-100 hover:text-gray-900');
const deleteAction = cx(actionBase, 'text-red-700 hover:bg-red-50 hover:text-red-800');

function StockBadge({ part }: { part: SparePartRow }) {
    return (
        <span className="inline-flex flex-wrap items-center gap-2">
            <span className="tabular-nums">
                {formatNumber(part.stock)} {part.unit}
            </span>
            {part.low_stock && (
                <Badge tone="red" dot>
                    Stok menipis
                </Badge>
            )}
        </span>
    );
}

export default function Index({ spare_parts: spareParts, low_count: lowCount }: Props) {
    const canManage = usePage().props.auth.can.manage_spare_parts;
    const [query, setQuery] = useState('');
    const [pending, setPending] = useState<SparePartRow | null>(null);
    const [processing, setProcessing] = useState(false);

    const visible = useMemo(() => {
        const needle = query.trim().toLowerCase();
        if (needle === '') {
            return spareParts;
        }
        return spareParts.filter(
            (part) => part.name.toLowerCase().includes(needle) || part.part_number.toLowerCase().includes(needle),
        );
    }, [spareParts, query]);

    function confirmDelete() {
        if (!pending) {
            return;
        }
        router.delete(`/spare-parts/${pending.id}`, {
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => {
                setProcessing(false);
                setPending(null);
            },
        });
    }

    function actions(part: SparePartRow) {
        return (
            <>
                <Link href={`/spare-parts/${part.id}/edit`} aria-label={`Ubah ${part.name}`} className={editAction}>
                    <Icon name="pencil" size="sm" />
                    Ubah
                </Link>
                <button
                    type="button"
                    disabled={processing}
                    onClick={() => setPending(part)}
                    aria-label={`Hapus ${part.name}`}
                    className={deleteAction}
                >
                    <Icon name="trash" size="sm" />
                    Hapus
                </button>
            </>
        );
    }

    const createButton = (
        <LinkButton href="/spare-parts/create" leadingIcon={<Icon name="plus" size="sm" />}>
            Tambah suku cadang
        </LinkButton>
    );

    return (
        <>
            <Head title="Suku cadang" />

            <PageHeader
                title="Suku cadang"
                description="Stok suku cadang dan pemakaiannya pada work order."
                actions={canManage ? createButton : undefined}
            />

            {spareParts.length === 0 ? (
                <div className="rounded-lg border border-gray-200 bg-white">
                    <EmptyState
                        icon="inbox"
                        title="Belum ada suku cadang."
                        description={
                            canManage
                                ? 'Tambahkan suku cadang agar pemakaiannya bisa dicatat pada work order.'
                                : 'Suku cadang akan tampil di sini setelah ditambahkan oleh admin.'
                        }
                        action={canManage ? createButton : undefined}
                    />
                </div>
            ) : (
                <>
                    <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
                        <p className="text-sm text-gray-600">
                            {formatNumber(spareParts.length)} suku cadang
                            {lowCount > 0 && <>, {formatNumber(lowCount)} stok menipis</>}
                        </p>
                        <div className="w-full sm:w-72">
                            <Input
                                type="search"
                                aria-label="Cari suku cadang"
                                placeholder="Cari nama atau nomor"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                            />
                        </div>
                    </div>

                    {visible.length === 0 ? (
                        <p className="rounded-lg border border-gray-200 bg-white p-6 text-sm text-gray-600">
                            Tidak ada suku cadang yang cocok.
                        </p>
                    ) : (
                        <>
                            <div className="hidden md:block">
                                <TableWrapper caption="Daftar suku cadang">
                                    <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                                        <tr>
                                            <th scope="col" className="px-4 py-3">
                                                Nomor
                                            </th>
                                            <th scope="col" className="px-4 py-3">
                                                Nama
                                            </th>
                                            <th scope="col" className="px-4 py-3">
                                                Stok
                                            </th>
                                            <th scope="col" className="px-4 py-3">
                                                Minimum
                                            </th>
                                            {canManage && (
                                                <th scope="col" className="px-4 py-3 text-right">
                                                    Aksi
                                                </th>
                                            )}
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-gray-200">
                                        {visible.map((part) => (
                                            <tr key={part.id} className="hover:bg-gray-50">
                                                <td className="px-4 py-3 font-mono whitespace-nowrap text-gray-700 tabular-nums">
                                                    {part.part_number}
                                                </td>
                                                <td className="min-w-48 px-4 py-3 font-medium text-gray-900">
                                                    {part.name}
                                                </td>
                                                <td className="px-4 py-3">
                                                    <StockBadge part={part} />
                                                </td>
                                                <td className="px-4 py-3 text-gray-700 tabular-nums">
                                                    {formatNumber(part.min_stock)}
                                                </td>
                                                {canManage && (
                                                    <td className="px-4 py-2">
                                                        <div className="flex justify-end gap-1 whitespace-nowrap">
                                                            {actions(part)}
                                                        </div>
                                                    </td>
                                                )}
                                            </tr>
                                        ))}
                                    </tbody>
                                </TableWrapper>
                            </div>

                            <ul aria-label="Daftar suku cadang" className="flex flex-col gap-3 md:hidden">
                                {visible.map((part) => (
                                    <li key={part.id} className="rounded-lg border border-gray-200 bg-white p-4">
                                        <p className="font-medium break-words text-gray-900">{part.name}</p>
                                        <p className="font-mono text-xs text-gray-600 tabular-nums">
                                            {part.part_number}
                                        </p>
                                        <p className="mt-2 text-sm text-gray-700">
                                            <StockBadge part={part} />
                                        </p>
                                        {canManage && (
                                            <div className="mt-3 flex flex-wrap gap-1 border-t border-gray-200 pt-2">
                                                {actions(part)}
                                            </div>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        </>
                    )}
                </>
            )}

            <ConfirmDialog
                open={pending !== null}
                title="Hapus suku cadang?"
                message={
                    <>
                        <strong>{pending?.name}</strong> akan dihapus permanen. Suku cadang yang sudah dipakai pada
                        work order tidak dapat dihapus.
                    </>
                }
                confirmLabel="Hapus suku cadang"
                processing={processing}
                onConfirm={confirmDelete}
                onCancel={() => setPending(null)}
            />
        </>
    );
}
