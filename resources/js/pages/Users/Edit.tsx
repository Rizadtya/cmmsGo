import { Head } from '@inertiajs/react';
import UserForm from '@/components/users/UserForm';
import PageHeader from '@/components/ui/PageHeader';
import type { UserRow } from '@/types';

export default function Edit({ user }: { user: UserRow }) {
    return (
        <>
            <Head title="Ubah pengguna" />
            <PageHeader
                back={{ href: '/users', label: 'Kembali ke daftar pengguna' }}
                title="Ubah pengguna"
                description={
                    <span className="break-words">
                        {user.name} · {user.email}
                    </span>
                }
            />
            <UserForm user={user} />
        </>
    );
}
