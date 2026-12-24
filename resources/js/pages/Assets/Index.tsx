import { Head, Link, usePage } from '@inertiajs/react';
import AssetFilters, { hasActiveFilters, resetAssetFilters } from '@/components/assets/AssetFilters';
import { CriticalityBadge, StatusBadge } from '@/components/Badge';
import Pagination from '@/components/Pagination';
import TableWrapper from '@/components/TableWrapper';
import Button from '@/components/ui/Button';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { EMPTY, formatNumber } from '@/lib/format';
import { assetCategoryLabels, label } from '@/lib/labels';
import type { AssetFilters as Filters, AssetRow, Location, Options, Paginated } from '@/types';

interface Props {
    assets: Paginated<AssetRow>;
    filters: Filters;
    locations: Location[];
    options: Options;
}

const linkClass = cx('rounded-sm font-medium text-gray-900 hover:underline', focusRing);

function AssetLocation({ asset }: { asset: AssetRow }) {
    if (!asset.location) {
        return <span className="text-gray-600">{EMPTY}</span>;
    }
    return (
        <>
            {asset.location.name}
            <span className="ml-1 font-mono text-xs text-gray-600 tabular-nums">{asset.location.code}</span>
        </>
    );
}

function PhotoMark({ asset }: { asset: AssetRow }) {
    if (!asset.has_photo) {
        return (
            <span className="text-gray-600">
                <span aria-hidden="true">{EMPTY}</span>
                <span className="sr-only">Tidak ada foto</span>
            </span>
        );
    }
    return (
        <span className="inline-flex items-center gap-1 text-gray-700">
            <Icon name="camera" size="sm" className="text-gray-500" />
            Ada foto
        </span>
    );
}

export default function Index({ assets, filters, locations, options }: Props) {
    const canManage = usePage().props.auth.can.manage_assets;
    const filtered = hasActiveFilters(filters);
    const rows = assets.data;
    const total = formatNumber(assets.total);

    const empty = filtered ? (
        <EmptyState
            icon="search"
            title="Tidak ada aset yang cocok."
            description="Ubah kata kunci atau filter, atau hapus semua filter untuk melihat seluruh aset."
            action={
                <Button variant="secondary" onClick={resetAssetFilters} leadingIcon={<Icon name="x" size="sm" />}>
                    Reset filter
                </Button>
            }
        />
    ) : (
        <EmptyState
            icon="cube"
            title="Belum ada aset."
            description={
                canManage
                    ? 'Tambahkan aset pertama agar dapat dipantau dan dilaporkan kerusakannya.'
                    : 'Aset akan tampil di sini setelah ditambahkan oleh admin.'
            }
            action={
                canManage ? (
                    <LinkButton href="/assets/create" leadingIcon={<Icon name="plus" size="sm" />}>
                        Tambah aset
                    </LinkButton>
                ) : undefined
            }
        />
    );

    return (
        <>
            <Head title="Aset" />
            <PageHeader
                title="Aset"
                description="Peralatan dan fasilitas yang dipelihara, lengkap dengan lokasi, status, dan kritikalitasnya."
                actions={
                    canManage ? (
                        <LinkButton href="/assets/create" leadingIcon={<Icon name="plus" size="sm" />}>
                            Tambah aset
                        </LinkButton>
                    ) : undefined
                }
            />

            <AssetFilters filters={filters} locations={locations} options={options} />

            <p className="mb-3 text-sm text-gray-600" aria-live="polite">
                {filtered ? `${total} aset cocok dengan filter` : `${total} aset terdaftar`}
            </p>

            {rows.length === 0 ? (
                <div className="rounded-lg border border-gray-200 bg-white">{empty}</div>
            ) : (
                <>
                    <div className="hidden md:block">
                        <TableWrapper caption="Daftar aset">
                            <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                                <tr>
                                    <th scope="col" className="px-4 py-3">
                                        Kode
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Nama
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Kategori
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Lokasi
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Status
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Kritikalitas
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Foto
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-200">
                                {rows.map((asset) => (
                                    <tr key={asset.id} className="hover:bg-gray-50">
                                        <td className="px-4 py-3 font-mono whitespace-nowrap tabular-nums">
                                            <Link href={`/assets/${asset.id}`} className={linkClass}>
                                                {asset.asset_code}
                                            </Link>
                                        </td>
                                        <td className="max-w-xs min-w-40 px-4 py-3 break-words">
                                            <Link href={`/assets/${asset.id}`} className={linkClass}>
                                                {asset.name}
                                            </Link>
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap text-gray-700">
                                            {label(assetCategoryLabels, asset.category)}
                                        </td>
                                        <td className="max-w-xs min-w-40 px-4 py-3 break-words text-gray-700">
                                            <AssetLocation asset={asset} />
                                        </td>
                                        <td className="px-4 py-3">
                                            <StatusBadge status={asset.status} dot />
                                        </td>
                                        <td className="px-4 py-3">
                                            <CriticalityBadge criticality={asset.criticality} />
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            <PhotoMark asset={asset} />
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </TableWrapper>
                    </div>

                    <ul aria-label="Daftar aset" className="flex flex-col gap-3 md:hidden">
                        {rows.map((asset) => (
                            <li
                                key={asset.id}
                                className="relative rounded-lg border border-gray-200 bg-white p-4 hover:bg-gray-50"
                            >
                                <div className="flex items-start justify-between gap-3">
                                    <div className="min-w-0">
                                        <p className="font-mono text-xs text-gray-600 tabular-nums">
                                            {asset.asset_code}
                                        </p>
                                        <Link
                                            href={`/assets/${asset.id}`}
                                            className="mt-0.5 block text-sm font-medium break-words text-gray-900 after:absolute after:inset-0 after:rounded-lg focus-visible:outline-none focus-visible:after:ring-2 focus-visible:after:ring-gray-900/40"
                                        >
                                            {asset.name}
                                        </Link>
                                    </div>
                                    <Icon name="chevron-right" size="sm" className="mt-1 text-gray-400" />
                                </div>
                                <div className="mt-2 flex flex-wrap gap-1.5">
                                    <StatusBadge status={asset.status} dot />
                                    <CriticalityBadge criticality={asset.criticality} />
                                </div>
                                <dl className="mt-3 grid grid-cols-1 gap-1 text-sm">
                                    <div className="flex gap-2">
                                        <dt className="w-20 shrink-0 text-gray-600">Kategori</dt>
                                        <dd className="min-w-0 text-gray-700">
                                            {label(assetCategoryLabels, asset.category)}
                                        </dd>
                                    </div>
                                    <div className="flex gap-2">
                                        <dt className="w-20 shrink-0 text-gray-600">Lokasi</dt>
                                        <dd className="min-w-0 break-words text-gray-700">
                                            <AssetLocation asset={asset} />
                                        </dd>
                                    </div>
                                    <div className="flex gap-2">
                                        <dt className="w-20 shrink-0 text-gray-600">Foto</dt>
                                        <dd className="min-w-0">
                                            <PhotoMark asset={asset} />
                                        </dd>
                                    </div>
                                </dl>
                            </li>
                        ))}
                    </ul>
                </>
            )}

            <div className="mt-4">
                <Pagination paginator={assets} />
            </div>
        </>
    );
}
