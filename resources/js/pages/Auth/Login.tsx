import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import FormField, { errorId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Checkbox from '@/components/ui/Checkbox';
import Input from '@/components/ui/Input';

export default function Login() {
    const { data, setData, post, processing, errors, reset } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    // Credential and rate-limit errors come back on `email`; anything else is shown above the form.
    const generalErrors = Object.entries(errors as Record<string, string | undefined>)
        .filter(([field, message]) => field !== 'email' && field !== 'password' && message)
        .map(([, message]) => message);

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post('/login', {
            onError: () => reset('password'),
        });
    }

    return (
        <>
            <Head title="Masuk" />
            <div className="mb-6">
                <h1 className="text-xl font-semibold text-gray-900">Masuk ke akun Anda</h1>
                <p className="mt-1 text-sm text-gray-600">Gunakan email dan kata sandi yang terdaftar.</p>
            </div>

            {generalErrors.length > 0 && (
                <Alert tone="error" className="mb-4">
                    {generalErrors.join(' ')}
                </Alert>
            )}

            <form onSubmit={submit} noValidate className="flex flex-col gap-4">
                <FormField id="email" label="Email" error={errors.email} required>
                    <Input
                        id="email"
                        name="email"
                        type="email"
                        inputMode="email"
                        autoComplete="email"
                        autoFocus
                        required
                        value={data.email}
                        onChange={(event) => setData('email', event.target.value)}
                        aria-invalid={errors.email ? true : undefined}
                        aria-describedby={errors.email ? errorId('email') : undefined}
                    />
                </FormField>

                <FormField id="password" label="Kata sandi" error={errors.password} required>
                    <Input
                        id="password"
                        name="password"
                        type="password"
                        autoComplete="current-password"
                        required
                        value={data.password}
                        onChange={(event) => setData('password', event.target.value)}
                        aria-invalid={errors.password ? true : undefined}
                        aria-describedby={errors.password ? errorId('password') : undefined}
                    />
                </FormField>

                <Checkbox
                    name="remember"
                    label="Ingat saya"
                    checked={data.remember}
                    onChange={(event) => setData('remember', event.target.checked)}
                />

                <Button type="submit" loading={processing} className="mt-2 w-full">
                    {processing ? 'Memproses…' : 'Masuk'}
                </Button>
            </form>
        </>
    );
}
