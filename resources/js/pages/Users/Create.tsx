import { Head } from '@inertiajs/react';
import UserForm from '@/components/users/UserForm';
import PageHeader from '@/components/ui/PageHeader';
import type { UserRow } from '@/types';

export default function Create({ user }: { user: UserRow | null }) {
    return (
        <>
            <Head title="Tambah pengguna" />
            <PageHeader
                back={{ href: '/users', label: 'Kembali ke daftar pengguna' }}
                title="Tambah pengguna"
                description="Buat akun baru dan tentukan perannya. Kolom bertanda * wajib diisi."
            />
            <UserForm user={user} />
        </>
    );
}
