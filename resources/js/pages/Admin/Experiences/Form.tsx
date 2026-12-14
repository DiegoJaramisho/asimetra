import { Form, Link } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { Experience } from '../../../types/portfolio';

type Props = {
    experience: Experience | null;
};

const fieldClass = 'mt-1.5 w-full border border-line bg-paper px-3 py-2 outline-none focus:border-ink';

export default function ExperienceForm({ experience }: Props) {
    const editing = experience !== null;

    return (
        <AdminLayout title={editing ? 'Editar experiencia' : 'Nueva experiencia'}>
            <Form
                action={editing ? `/admin/experiences/${experience.id}` : '/admin/experiences'}
                method={editing ? 'put' : 'post'}
                className="max-w-2xl space-y-4 border border-line bg-paper p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <label className="block text-sm">
                            Cargo / proyecto
                            <input name="title" defaultValue={experience?.title ?? ''} required className={fieldClass} />
                            {errors.title ? <p className="mt-1 text-red-700">{errors.title}</p> : null}
                        </label>
                        <label className="block text-sm">
                            Organización
                            <input name="organization" defaultValue={experience?.organization ?? ''} className={fieldClass} />
                        </label>
                        <label className="block text-sm">
                            Lugar
                            <input name="place" defaultValue={experience?.place ?? ''} className={fieldClass} />
                        </label>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <label className="block text-sm">
                                Fecha inicio
                                <input
                                    type="date"
                                    name="started_on"
                                    defaultValue={experience?.started_on ?? ''}
                                    required
                                    className={fieldClass}
                                />
                                {errors.started_on ? <p className="mt-1 text-red-700">{errors.started_on}</p> : null}
                            </label>
                            <label className="block text-sm">
                                Fecha fin (vacío = actualidad)
                                <input type="date" name="ended_on" defaultValue={experience?.ended_on ?? ''} className={fieldClass} />
                            </label>
                        </div>
                        <label className="block text-sm">
                            Descripción
                            <textarea
                                name="description"
                                rows={4}
                                defaultValue={experience?.description ?? ''}
                                className={fieldClass}
                            />
                        </label>
                        <label className="block text-sm">
                            Orden
                            <input
                                type="number"
                                name="sort_order"
                                min={0}
                                defaultValue={experience?.sort_order ?? 0}
                                className={fieldClass}
                            />
                        </label>
                        <div className="flex gap-3 pt-2">
                            <button
                                type="submit"
                                disabled={processing}
                                className="border border-ink bg-ink px-4 py-2.5 text-sm text-paper disabled:opacity-60"
                            >
                                Guardar
                            </button>
                            <Link href="/admin/experiences" className="border border-line px-4 py-2.5 text-sm">
                                Cancelar
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
