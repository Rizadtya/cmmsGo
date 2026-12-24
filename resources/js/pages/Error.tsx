import { Head, usePage } from '@inertiajs/react';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

interface ErrorText {
    title: string;
    message: string;
}

const serverError: ErrorText = {
    title: 'Terjadi kesalahan',
    message: 'Terjadi kesalahan pada server. Silakan coba lagi nanti.',
};

const errorTexts: Record<number, ErrorText> = {
    403: { title: 'Akses ditolak', message: 'Anda tidak memiliki izin untuk membuka halaman ini.' },
    404: { title: 'Halaman tidak ditemukan', message: 'Halaman yang Anda cari tidak ada atau sudah dipindahkan.' },
    419: { title: 'Sesi berakhir', message: 'Sesi Anda sudah berakhir. Muat ulang halaman lalu coba lagi.' },
    429: { title: 'Terlalu banyak permintaan', message: 'Coba lagi beberapa saat.' },
};

export default function ErrorPage({ error }: Props) {
    const signedIn = Boolean(usePage().props.auth?.user);
    const { title, message } = errorTexts[error.status] ?? serverError;

    const content = (
        <Card className="mx-auto w-full max-w-md shadow-sm">
            <div className="flex flex-col items-center px-2 py-6 text-center">
                <span className="flex size-12 items-center justify-center rounded-full bg-gray-100 text-gray-600">
                    <Icon name="alert" size="lg" />
                </span>
                <p className="mt-4 text-4xl font-bold tracking-tight text-gray-500 tabular-nums">
                    <span className="sr-only">Kode status </span>
                    {error.status}
                </p>
                <h1 className="mt-2 text-xl font-semibold text-gray-900">{title}</h1>
                <p className="mt-2 text-sm text-gray-600">{message}</p>
                <div className="mt-6">
                    {signedIn ? (
                        <LinkButton href="/dashboard" leadingIcon={<Icon name="arrow-left" size="sm" />}>
                            Kembali ke dashboard
                        </LinkButton>
                    ) : (
                        <LinkButton href="/login">Masuk</LinkButton>
                    )}
                </div>
            </div>
        </Card>
    );

    return (
        <>
            <Head title={title} />
            {signedIn ? (
                <div className="py-10 sm:py-16">{content}</div>
            ) : (
                <main className="flex min-h-screen items-center justify-center bg-gray-50 px-4 py-12 text-gray-900">
                    {content}
                </main>
            )}
        </>
    );
}
