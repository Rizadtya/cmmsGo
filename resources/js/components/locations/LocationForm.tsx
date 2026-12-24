import { useForm } from '@inertiajs/react';
import { type FormEvent, useMemo } from 'react';
import FormField, { errorId, hintId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import LinkButton from '@/components/ui/LinkButton';
import Select from '@/components/ui/Select';
import Textarea from '@/components/ui/Textarea';
import { locationTypeLabels } from '@/lib/labels';
import { allowedParentTypes, descendantIds } from '@/lib/locations';
import type { Location, LocationType } from '@/types';

const types = Object.keys(locationTypeLabels) as LocationType[];

interface Props {
    /** Null on the create page. */
    location: Location | null;
    parents: Location[];
}

// Sticks to the bottom of the viewport below `md` so Simpan stays reachable on long forms.
const formFooterClass =
    'sticky bottom-0 z-10 flex flex-col-reverse gap-2 rounded-lg border border-gray-200 bg-white p-3 shadow-sm sm:flex-row sm:justify-end md:static md:border-0 md:bg-transparent md:p-0 md:shadow-none';

function parentHint(type: LocationType | ''): string {
    switch (type) {
        case 'building':
            return 'Gedung tidak memiliki induk.';
        case 'floor':
            return 'Lantai berada di bawah gedung.';
        case 'area':
            return 'Area berada di bawah lantai atau gedung.';
        default:
            return 'Pilih tipe terlebih dahulu; daftar induk menyesuaikan tipe.';
    }
}

export default function LocationForm({ location, parents }: Props) {
    const editing = location !== null;
    const { data, setData, transform, post, put, processing, errors } = useForm({
        name: location?.name ?? '',
        code: location?.code ?? '',
        type: (location?.type ?? '') as LocationType | '',
        parent_id: location?.parent_id ?? null,
        description: location?.description ?? '',
    });

    // A location cannot sit under itself or its own descendants; the server enforces the same rule.
    const excluded = useMemo(() => {
        if (!location) {
            return new Set<number>();
        }
        const ids = descendantIds(parents, location.id);
        ids.add(location.id);
        return ids;
    }, [location, parents]);

    const parentOptions = parents.filter(
        (parent) =>
            !excluded.has(parent.id) && (data.type === '' || allowedParentTypes[data.type].includes(parent.type)),
    );

    transform((form) => ({
        ...form,
        description: form.description.trim() === '' ? null : form.description,
    }));

    function changeType(type: LocationType | '') {
        setData((form) => {
            const parent = parents.find((candidate) => candidate.id === form.parent_id);
            const keepParent = type === '' || !parent || allowedParentTypes[type].includes(parent.type);
            return { ...form, type, parent_id: keepParent ? form.parent_id : null };
        });
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (editing) {
            put(`/locations/${location.id}`);
        } else {
            post('/locations');
        }
    }

    type Field = keyof typeof errors;
    const withHint: Field[] = ['code', 'parent_id', 'description'];
    const describedBy = (field: Field) =>
        errors[field] ? errorId(field) : withHint.includes(field) ? hintId(field) : undefined;
    const invalid = (field: Field) => (errors[field] ? true : undefined);
    const hasErrors = Object.keys(errors).length > 0;

    return (
        <form onSubmit={submit} noValidate className="flex max-w-3xl flex-col gap-6">
            {hasErrors && (
                <Alert tone="error" title="Data lokasi belum dapat disimpan.">
                    Periksa kembali kolom yang ditandai di bawah.
                </Alert>
            )}

            <Card title="Informasi utama">
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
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
                        id="code"
                        label="Kode"
                        error={errors.code}
                        hint="Disimpan dalam huruf besar, misalnya GD-A."
                        required
                    >
                        <Input
                            id="code"
                            name="code"
                            autoComplete="off"
                            maxLength={50}
                            required
                            value={data.code}
                            onChange={(event) => setData('code', event.target.value)}
                            aria-invalid={invalid('code')}
                            aria-describedby={describedBy('code')}
                            className="font-mono"
                        />
                    </FormField>
                </div>
            </Card>

            <Card title="Posisi dalam hierarki" description="Tentukan tipe lokasi dan di mana lokasi ini berada.">
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    <FormField id="type" label="Tipe" error={errors.type} required>
                        <Select
                            id="type"
                            name="type"
                            required
                            value={data.type}
                            onChange={(event) => changeType(event.target.value as LocationType | '')}
                            aria-invalid={invalid('type')}
                            aria-describedby={describedBy('type')}
                        >
                            <option value="" disabled>
                                Pilih tipe
                            </option>
                            {types.map((type) => (
                                <option key={type} value={type}>
                                    {locationTypeLabels[type]}
                                </option>
                            ))}
                        </Select>
                    </FormField>

                    <FormField id="parent_id" label="Induk" error={errors.parent_id} hint={parentHint(data.type)}>
                        <Select
                            id="parent_id"
                            name="parent_id"
                            value={data.parent_id === null ? '' : String(data.parent_id)}
                            onChange={(event) =>
                                setData('parent_id', event.target.value === '' ? null : Number(event.target.value))
                            }
                            aria-invalid={invalid('parent_id')}
                            aria-describedby={describedBy('parent_id')}
                        >
                            <option value="">Tanpa induk</option>
                            {parentOptions.map((parent) => (
                                <option key={parent.id} value={parent.id}>
                                    {parent.code} — {parent.name} ({locationTypeLabels[parent.type] ?? parent.type})
                                </option>
                            ))}
                        </Select>
                    </FormField>
                </div>
            </Card>

            <Card title="Detail tambahan">
                <FormField
                    id="description"
                    label="Deskripsi"
                    error={errors.description}
                    hint="Opsional, misalnya petunjuk akses atau penanggung jawab area."
                >
                    <Textarea
                        id="description"
                        name="description"
                        rows={4}
                        value={data.description}
                        onChange={(event) => setData('description', event.target.value)}
                        aria-invalid={invalid('description')}
                        aria-describedby={describedBy('description')}
                    />
                </FormField>
            </Card>

            <div className={formFooterClass}>
                <LinkButton href={editing ? `/locations/${location.id}` : '/locations'} variant="secondary">
                    Batal
                </LinkButton>
                <Button type="submit" loading={processing} leadingIcon={<Icon name="check" size="sm" />}>
                    {processing ? 'Menyimpan…' : 'Simpan'}
                </Button>
            </div>
        </form>
    );
}
