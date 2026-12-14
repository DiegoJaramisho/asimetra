import { Form, Link } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { PhotoApproach } from '../../../types/portfolio';

type Props = {
    approach: PhotoApproach;
};

const fieldClass = 'mt-1.5 w-full border border-line bg-paper px-3 py-2 outline-none focus:border-ink';

export default function Edit({ approach }: Props) {
    return (
        <AdminLayout
            title={approach.title}
            actions={
                <Link href="/admin/approaches" className="border border-line px-4 py-2 text-sm">
                    Volver
                </Link>
            }
        >
            <Form action={`/admin/approaches/${approach.id}`} method="put" className="mb-10 space-y-4 border border-line bg-paper p-6">
                {({ processing }) => (
                    <>
                        <h2 className="font-display text-2xl">Descripción del enfoque</h2>
                        <label className="block text-sm">
                            Texto
                            <textarea
                                name="description"
                                rows={3}
                                defaultValue={approach.description ?? ''}
                                className={fieldClass}
                            />
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="border border-ink bg-ink px-4 py-2 text-sm text-paper disabled:opacity-60"
                        >
                            Guardar descripción
                        </button>
                    </>
                )}
            </Form>

            <section className="mb-10 border border-line bg-paper p-6">
                <h2 className="font-display text-2xl">Añadir fotografía</h2>
                <Form
                    action={`/admin/approaches/${approach.id}/photos`}
                    method="post"
                    encType="multipart/form-data"
                    className="mt-4 grid gap-4 sm:grid-cols-3"
                    resetOnSuccess
                >
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm sm:col-span-2">
                                Imagen
                                <input type="file" name="image" accept="image/*" required className={fieldClass} />
                                {errors.image ? <p className="mt-1 text-red-700">{errors.image}</p> : null}
                            </label>
                            <label className="block text-sm">
                                Orden
                                <input type="number" name="sort_order" min={0} defaultValue={approach.photos.length + 1} className={fieldClass} />
                            </label>
                            <label className="block text-sm sm:col-span-2">
                                Texto alternativo (opcional)
                                <input name="alt_text" className={fieldClass} />
                            </label>
                            <div className="flex items-end">
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full border border-ink bg-ink px-4 py-2.5 text-sm text-paper disabled:opacity-60"
                                >
                                    Subir
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </section>

            <section className="space-y-4">
                <h2 className="font-display text-2xl">Galería ({approach.photos.length})</h2>
                {approach.photos.length === 0 ? (
                    <p className="border border-dashed border-line bg-soft/50 p-6 text-mute">
                        Aún no hay fotos. En la landing se mostrarán 3 placeholders elegantes.
                    </p>
                ) : (
                    approach.photos.map((photo) => (
                        <article key={photo.id} className="grid gap-4 border border-line bg-paper p-4 md:grid-cols-[10rem_1fr]">
                            <img src={photo.image_url} alt={photo.alt_text ?? ''} className="aspect-[4/3] w-full object-cover" />
                            <div className="space-y-3">
                                <Form action={`/admin/approaches/photos/${photo.id}`} method="put" className="grid gap-3 sm:grid-cols-2">
                                    {({ processing }) => (
                                        <>
                                            <label className="block text-sm sm:col-span-2">
                                                Texto alternativo
                                                <input name="alt_text" defaultValue={photo.alt_text ?? ''} className={fieldClass} />
                                            </label>
                                            <label className="block text-sm">
                                                Orden
                                                <input
                                                    type="number"
                                                    name="sort_order"
                                                    min={0}
                                                    defaultValue={photo.sort_order}
                                                    className={fieldClass}
                                                />
                                            </label>
                                            <div className="flex items-end gap-3">
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="border border-ink px-4 py-2 text-sm disabled:opacity-60"
                                                >
                                                    Guardar
                                                </button>
                                            </div>
                                        </>
                                    )}
                                </Form>
                                <Form action={`/admin/approaches/photos/${photo.id}`} method="delete">
                                    <button type="submit" className="text-sm text-red-700 hover:underline">
                                        Borrar fotografía
                                    </button>
                                </Form>
                            </div>
                        </article>
                    ))
                )}
            </section>
        </AdminLayout>
    );
}
