import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import FormField, { errorId, hintId } from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';

export default function Edit() {
    const { data, setData, put, processing, errors, reset } = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        // The server never sends passwords back, so clear every field after each try.
        put('/password', { preserveScroll: true, onFinish: () => reset() });
    }

    return (
        <>
            <Head title="Ganti kata sandi" />
            <PageHeader
                title="Ganti kata sandi"
                description="Setelah diganti, perangkat lain yang memakai akun Anda akan keluar."
            />

            <form onSubmit={submit} noValidate className="max-w-md">
                <Card>
                    <div className="flex flex-col gap-4">
                        <FormField
                            id="current_password"
                            label="Kata sandi saat ini"
                            error={errors.current_password}
                            required
                        >
                            <Input
                                id="current_password"
                                name="current_password"
                                type="password"
                                autoComplete="current-password"
                                required
                                value={data.current_password}
                                onChange={(event) => setData('current_password', event.target.value)}
                                aria-invalid={errors.current_password ? true : undefined}
                                aria-describedby={errors.current_password ? errorId('current_password') : undefined}
                            />
                        </FormField>

                        <FormField
                            id="password"
                            label="Kata sandi baru"
                            error={errors.password}
                            hint="Minimal 8 karakter."
                            required
                        >
                            <Input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                required
                                value={data.password}
                                onChange={(event) => setData('password', event.target.value)}
                                aria-invalid={errors.password ? true : undefined}
                                aria-describedby={errors.password ? errorId('password') : hintId('password')}
                            />
                        </FormField>

                        <FormField id="password_confirmation" label="Konfirmasi kata sandi baru" required>
                            <Input
                                id="password_confirmation"
                                name="password_confirmation"
                                type="password"
                                autoComplete="new-password"
                                required
                                value={data.password_confirmation}
                                onChange={(event) => setData('password_confirmation', event.target.value)}
                            />
                        </FormField>

                        <div className="flex justify-end">
                            <Button type="submit" loading={processing} leadingIcon={<Icon name="check" size="sm" />}>
                                Simpan
                            </Button>
                        </div>
                    </div>
                </Card>
            </form>
        </>
    );
}
