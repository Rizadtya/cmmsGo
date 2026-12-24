import { useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';
import FormField, { errorId, hintId } from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import { formatNumber } from '@/lib/format';
import type { SparePart } from '@/types';

/** Signed stock change: positive adds stock, negative removes it. Every change is logged. */
export default function StockAdjustCard({ sparePart }: { sparePart: SparePart }) {
    const { data, setData, transform, post, processing, errors, reset } = useForm({ change: '' });

    transform((form) => ({ change: Number(form.change) }));

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post(`/spare-parts/${sparePart.id}/stock`, {
            preserveScroll: true,
            onSuccess: () => reset(),
        });
    }

    return (
        <Card
            title="Penyesuaian stok"
            description={`Stok saat ini: ${formatNumber(sparePart.stock)} ${sparePart.unit}.`}
        >
            <form onSubmit={submit} noValidate className="flex max-w-md flex-col gap-3">
                <FormField
                    id="change"
                    label="Perubahan stok"
                    error={errors.change}
                    hint="Isi angka positif untuk menambah, negatif untuk mengurangi."
                    required
                >
                    <Input
                        id="change"
                        name="change"
                        type="number"
                        inputMode="numeric"
                        value={data.change}
                        onChange={(event) => setData('change', event.target.value)}
                        aria-invalid={errors.change ? true : undefined}
                        aria-describedby={errors.change ? errorId('change') : hintId('change')}
                    />
                </FormField>
                <Button
                    type="submit"
                    loading={processing}
                    disabled={data.change === ''}
                    leadingIcon={<Icon name="check" size="sm" />}
                    className="self-start"
                >
                    {processing ? 'Menyimpan…' : 'Terapkan'}
                </Button>
            </form>
        </Card>
    );
}
