import { useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';
import FormField, { errorId, hintId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import LinkButton from '@/components/ui/LinkButton';
import Textarea from '@/components/ui/Textarea';
import type { SparePart } from '@/types';

interface Props {
    /** Null on the create page. */
    sparePart: SparePart | null;
}

const formFooterClass =
    'sticky bottom-0 z-10 flex flex-col-reverse gap-2 rounded-lg border border-gray-200 bg-white p-3 shadow-sm sm:flex-row sm:justify-end md:static md:border-0 md:bg-transparent md:p-0 md:shadow-none';

export default function SparePartForm({ sparePart }: Props) {
    const editing = sparePart !== null;
    const { data, setData, transform, post, put, processing, errors } = useForm({
        part_number: sparePart?.part_number ?? '',
        name: sparePart?.name ?? '',
        unit: sparePart?.unit ?? '',
        stock: sparePart?.stock ?? 0,
        min_stock: sparePart?.min_stock ?? 0,
        description: sparePart?.description ?? '',
    });

    transform((form) => ({
        ...form,
        description: form.description.trim() === '' ? null : form.description,
    }));

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (editing) {
            put(`/spare-parts/${sparePart.id}`);
        } else {
            post('/spare-parts');
        }
    }

    type Field = keyof typeof errors;
    const invalid = (field: Field) => (errors[field] ? true : undefined);
    const describedBy = (field: Field) => (errors[field] ? errorId(field) : undefined);
    const hasErrors = Object.keys(errors).length > 0;

    return (
        <form onSubmit={submit} noValidate className="flex max-w-3xl flex-col gap-6">
            {hasErrors && (
                <Alert tone="error" title="Data suku cadang belum dapat disimpan.">
                    Periksa kembali kolom yang ditandai di bawah.
                </Alert>
            )}

            <Card title="Informasi utama">
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    <FormField
                        id="part_number"
                        label="Nomor suku cadang"
                        error={errors.part_number}
                        hint="Disimpan dalam huruf besar, misalnya SP-BRG-6204."
                        required
                    >
                        <Input
                            id="part_number"
                            name="part_number"
                            autoComplete="off"
                            maxLength={50}
                            required
                            value={data.part_number}
                            onChange={(event) => setData('part_number', event.target.value)}
                            aria-invalid={invalid('part_number')}
                            aria-describedby={errors.part_number ? errorId('part_number') : hintId('part_number')}
                            className="font-mono"
                        />
                    </FormField>
                    <FormField id="name" label="Nama" error={errors.name} required>
                        <Input
                            id="name"
                            name="name"
                            maxLength={150}
                            required
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            aria-invalid={invalid('name')}
                            aria-describedby={describedBy('name')}
                        />
                    </FormField>
                    <FormField
                        id="unit"
                        label="Satuan"
                        error={errors.unit}
                        hint="Misalnya pcs, liter, atau meter."
                        required
                    >
                        <Input
                            id="unit"
                            name="unit"
                            maxLength={20}
                            required
                            value={data.unit}
                            onChange={(event) => setData('unit', event.target.value)}
                            aria-invalid={invalid('unit')}
                            aria-describedby={errors.unit ? errorId('unit') : hintId('unit')}
                        />
                    </FormField>
                </div>
            </Card>

            <Card
                title="Stok"
                description="Stok awal hanya diisi saat membuat. Untuk mengubahnya sesudah itu, gunakan penyesuaian stok."
            >
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    {!editing && (
                        <FormField id="stock" label="Stok awal" error={errors.stock}>
                            <Input
                                id="stock"
                                name="stock"
                                type="number"
                                min={0}
                                inputMode="numeric"
                                value={data.stock}
                                onChange={(event) => setData('stock', Number(event.target.value))}
                                aria-invalid={invalid('stock')}
                                aria-describedby={describedBy('stock')}
                            />
                        </FormField>
                    )}
                    <FormField
                        id="min_stock"
                        label="Stok minimum"
                        error={errors.min_stock}
                        hint="Peringatan stok menipis muncul saat stok sama atau di bawah angka ini."
                    >
                        <Input
                            id="min_stock"
                            name="min_stock"
                            type="number"
                            min={0}
                            inputMode="numeric"
                            value={data.min_stock}
                            onChange={(event) => setData('min_stock', Number(event.target.value))}
                            aria-invalid={invalid('min_stock')}
                            aria-describedby={errors.min_stock ? errorId('min_stock') : hintId('min_stock')}
                        />
                    </FormField>
                </div>
            </Card>

            <Card title="Detail tambahan">
                <FormField id="description" label="Deskripsi" error={errors.description} hint="Opsional.">
                    <Textarea
                        id="description"
                        name="description"
                        rows={4}
                        value={data.description}
                        onChange={(event) => setData('description', event.target.value)}
                        aria-invalid={invalid('description')}
                        aria-describedby={errors.description ? errorId('description') : hintId('description')}
                    />
                </FormField>
            </Card>

            <div className={formFooterClass}>
                <LinkButton href="/spare-parts" variant="secondary">
                    Batal
                </LinkButton>
                <Button type="submit" loading={processing} leadingIcon={<Icon name="check" size="sm" />}>
                    Simpan
                </Button>
            </div>
        </form>
    );
}
