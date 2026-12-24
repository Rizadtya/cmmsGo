import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { ActiveBadge, RoleBadge } from '@/components/Badge';
import ConfirmDialog from '@/components/ConfirmDialog';
import Pagination from '@/components/Pagination';
import TableWrapper from '@/components/TableWrapper';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { formatNumber } from '@/lib/format';
import type { Paginated, UserRow } from '@/types';

interface Props {
    users: Paginated<UserRow>;
}

type Pending = { kind: 'deactivate' | 'delete'; user: UserRow } | null;

// Text-only row actions: 44px tall on touch screens, 36px in the desktop table.
const actionBase = cx(
    'inline-flex min-h-11 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-50 md:min-h-9',
    focusRing,
);
const actionTones = {
    gray: 'text-gray-700 hover:bg-gray-100 hover:text-gray-900',
    green: 'text-green-700 hover:bg-green-50 hover:text-green-800',
    yellow: 'text-yellow-800 hover:bg-yellow-50 hover:text-yellow-900',
    red: 'text-red-700 hover:bg-red-50 hover:text-red-800',
};

export default function Index({ users }: Props) {
    const currentUserId = usePage().props.auth.user?.id;
    const [pending, setPending] = useState<Pending>(null);
    const [processing, setProcessing] = useState(false);

    const visitOptions = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            setPending(null);
        },
    };

    function activate(user: UserRow) {
        router.post(`/users/${user.id}/activation`, {}, visitOptions);
    }

    function confirm() {
        if (!pending) {
            return;
        }
        const url =
            pending.kind === 'deactivate' ? `/users/${pending.user.id}/activation` : `/users/${pending.user.id}`;
        router.delete(url, visitOptions);
    }

    function actions(user: UserRow) {
        // The server rejects deactivating or deleting your own account.
        const self = user.id === currentUserId;
        return (
            <>
                <Link
                    href={`/users/${user.id}/edit`}
                    aria-label={`Ubah pengguna ${user.name}`}
                    className={cx(actionBase, actionTones.gray)}
                >
                    <Icon name="pencil" size="sm" />
                    Ubah
                </Link>
                {!user.is_active && (
                    <button
                        type="button"
                        disabled={processing}
                        onClick={() => activate(user)}
                        aria-label={`Aktifkan akun ${user.name}`}
                        className={cx(actionBase, actionTones.green)}
                    >
                        <Icon name="power" size="sm" />
                        Aktifkan
                    </button>
                )}
                {user.is_active && !self && (
                    <button
                        type="button"
                        disabled={processing}
                        onClick={() => setPending({ kind: 'deactivate', user })}
                        aria-label={`Nonaktifkan akun ${user.name}`}
                        className={cx(actionBase, actionTones.yellow)}
                    >
                        <Icon name="power" size="sm" />
                        Nonaktifkan
                    </button>
                )}
                {!self && (
                    <button
                        type="button"
                        disabled={processing}
                        onClick={() => setPending({ kind: 'delete', user })}
                        aria-label={`Hapus pengguna ${user.name}`}
                        className={cx(actionBase, actionTones.red)}
                    >
                        <Icon name="trash" size="sm" />
                        Hapus
                    </button>
                )}
            </>
        );
    }

    function name(user: UserRow) {
        return (
            <>
                <span className="font-medium break-words text-gray-900">{user.name}</span>
                {user.id === currentUserId && <span className="ml-1.5 text-sm text-gray-600">(Anda)</span>}
            </>
        );
    }

    const createButton = (
        <LinkButton href="/users/create" leadingIcon={<Icon name="plus" size="sm" />}>
            Tambah pengguna
        </LinkButton>
    );
    const rows = users.data;

    return (
        <>
            <Head title="Pengguna" />
            <PageHeader
                title="Pengguna"
                description="Kelola akun, peran, dan status aktif setiap pengguna CMMS."
                actions={createButton}
            />

            {rows.length === 0 ? (
                <div className="rounded-lg border border-gray-200 bg-white">
                    <EmptyState
                        icon="users"
                        title="Belum ada pengguna."
                        description="Tambahkan akun untuk admin, teknisi, atau pelapor."
                        action={createButton}
                    />
                </div>
            ) : (
                <>
                    <p className="mb-3 text-sm text-gray-600">{formatNumber(users.total)} pengguna terdaftar</p>

                    <div className="hidden md:block">
                        <TableWrapper caption="Daftar pengguna">
                            <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                                <tr>
                                    <th scope="col" className="px-4 py-3">
                                        Nama
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Email
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Peran
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Status
                                    </th>
                                    <th scope="col" className="px-4 py-3 text-right">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-200">
                                {rows.map((user) => (
                                    <tr key={user.id} className="hover:bg-gray-50">
                                        <td className="max-w-xs min-w-40 px-4 py-3">{name(user)}</td>
                                        <td className="max-w-xs px-4 py-3 break-all text-gray-700">{user.email}</td>
                                        <td className="px-4 py-3">
                                            <RoleBadge role={user.role} />
                                        </td>
                                        <td className="px-4 py-3">
                                            <ActiveBadge active={user.is_active} dot />
                                        </td>
                                        <td className="px-4 py-2">
                                            <div className="flex justify-end gap-1 whitespace-nowrap">
                                                {actions(user)}
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </TableWrapper>
                    </div>

                    <ul aria-label="Daftar pengguna" className="flex flex-col gap-3 md:hidden">
                        {rows.map((user) => (
                            <li key={user.id} className="rounded-lg border border-gray-200 bg-white p-4">
                                <p className="text-sm">{name(user)}</p>
                                <p className="mt-0.5 text-sm break-all text-gray-700">{user.email}</p>
                                <div className="mt-2 flex flex-wrap gap-1.5">
                                    <RoleBadge role={user.role} />
                                    <ActiveBadge active={user.is_active} dot />
                                </div>
                                <div className="mt-3 flex flex-wrap gap-1 border-t border-gray-200 pt-2">
                                    {actions(user)}
                                </div>
                            </li>
                        ))}
                    </ul>
                </>
            )}

            <div className="mt-4">
                <Pagination paginator={users} />
            </div>

            <ConfirmDialog
                open={pending !== null}
                title={pending?.kind === 'delete' ? 'Hapus pengguna?' : 'Nonaktifkan akun?'}
                message={
                    pending?.kind === 'delete' ? (
                        <>
                            Pengguna <strong>{pending.user.name}</strong> akan dihapus permanen. Tindakan ini tidak
                            dapat dibatalkan.
                        </>
                    ) : (
                        <>
                            Akun <strong>{pending?.user.name}</strong> tidak akan dapat masuk sampai diaktifkan kembali.
                        </>
                    )
                }
                confirmLabel={pending?.kind === 'delete' ? 'Hapus pengguna' : 'Nonaktifkan'}
                processing={processing}
                onConfirm={confirm}
                onCancel={() => setPending(null)}
            />
        </>
    );
}
