import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import FormField, { errorId, hintId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import LinkButton from '@/components/ui/LinkButton';
import Select from '@/components/ui/Select';
import { roleLabels } from '@/lib/labels';
import type { Role, UserRow } from '@/types';

const roles = Object.keys(roleLabels) as Role[];

interface Props {
    /** Null on the create page. */
    user: UserRow | null;
}

// Sticks to the bottom of the viewport below `md` so Simpan stays reachable on long forms.
const formFooterClass =
    'sticky bottom-0 z-10 flex flex-col-reverse gap-2 rounded-lg border border-gray-200 bg-white p-3 shadow-sm sm:flex-row sm:justify-end md:static md:border-0 md:bg-transparent md:p-0 md:shadow-none';

export default function UserForm({ user }: Props) {
    const editing = user !== null;
    const { data, setData, post, put, processing, errors, reset } = useForm({
        name: user?.name ?? '',
        email: user?.email ?? '',
        role: (user?.role ?? '') as Role | '',
        password: '',
        password_confirmation: '',
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        // The server never sends passwords back, so clear them after a failed attempt.
        const options = { onError: () => reset('password', 'password_confirmation') };
        if (editing) {
            put(`/users/${user.id}`, options);
        } else {
            post('/users', options);
        }
    }

    type Field = keyof typeof errors;
    const withHint: Field[] = ['email', 'role', 'password', 'password_confirmation'];
    const describedBy = (field: Field) =>
        errors[field] ? errorId(field) : withHint.includes(field) ? hintId(field) : undefined;
    const invalid = (field: Field) => (errors[field] ? true : undefined);
    const hasErrors = Object.keys(errors).length > 0;

    return (
        <form onSubmit={submit} noValidate className="flex max-w-3xl flex-col gap-6">
            {hasErrors && (
                <Alert tone="error" title="Data pengguna belum dapat disimpan.">
                    Periksa kembali kolom yang ditandai di bawah.
                    {(errors.password || errors.password_confirmation) && ' Kata sandi perlu diisi ulang.'}
                </Alert>
            )}

            <Card title="Informasi akun">
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    <FormField id="name" label="Nama" error={errors.name} required>
                        <Input
                            id="name"
                            name="name"
                            autoComplete="name"
                            maxLength={150}
                            required
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            aria-invalid={invalid('name')}
                            aria-describedby={describedBy('name')}
                        />
                    </FormField>

                    <FormField
                        id="email"
                        label="Email"
                        error={errors.email}
                        hint="Dipakai untuk masuk ke aplikasi."
                        required
                    >
                        <Input
                            id="email"
                            name="email"
                            type="email"
                            autoComplete="off"
                            maxLength={255}
                            required
                            value={data.email}
                            onChange={(event) => setData('email', event.target.value)}
                            aria-invalid={invalid('email')}
                            aria-describedby={describedBy('email')}
                        />
                    </FormField>

                    <FormField
                        id="role"
                        label="Peran"
                        error={errors.role}
                        hint="Menentukan menu dan tindakan yang dapat diakses."
                        required
                    >
                        <Select
                            id="role"
                            name="role"
                            required
                            value={data.role}
                            onChange={(event) => setData('role', event.target.value as Role | '')}
                            aria-invalid={invalid('role')}
                            aria-describedby={describedBy('role')}
                        >
                            <option value="" disabled>
                                Pilih peran
                            </option>
                            {roles.map((role) => (
                                <option key={role} value={role}>
                                    {roleLabels[role]}
                                </option>
                            ))}
                        </Select>
                    </FormField>
                </div>
            </Card>

            <Card
                title="Kata sandi"
                description={
                    editing
                        ? 'Isi hanya bila ingin mengganti kata sandi pengguna ini.'
                        : 'Kata sandi awal yang dipakai pengguna untuk masuk.'
                }
            >
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    <FormField
                        id="password"
                        label="Kata sandi"
                        error={errors.password}
                        hint={editing ? 'Kosongkan bila tidak ingin mengubah.' : 'Minimal 8 karakter.'}
                        required={!editing}
                    >
                        <Input
                            id="password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            required={!editing}
                            value={data.password}
                            onChange={(event) => setData('password', event.target.value)}
                            aria-invalid={invalid('password')}
                            aria-describedby={describedBy('password')}
                        />
                    </FormField>

                    <FormField
                        id="password_confirmation"
                        label="Konfirmasi kata sandi"
                        error={errors.password_confirmation}
                        hint="Ketik ulang kata sandi yang sama."
                        required={!editing}
                    >
                        <Input
                            id="password_confirmation"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required={!editing}
                            value={data.password_confirmation}
                            onChange={(event) => setData('password_confirmation', event.target.value)}
                            aria-invalid={invalid('password_confirmation')}
                            aria-describedby={describedBy('password_confirmation')}
                        />
                    </FormField>
                </div>
            </Card>

            <div className={formFooterClass}>
                <LinkButton href="/users" variant="secondary">
                    Batal
                </LinkButton>
                <Button type="submit" loading={processing} leadingIcon={<Icon name="check" size="sm" />}>
                    {processing ? 'Menyimpan…' : 'Simpan'}
                </Button>
            </div>
        </form>
    );
}
