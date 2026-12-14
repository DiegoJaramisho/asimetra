import { Link } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { PhotoApproach } from '../../../types/portfolio';

type Props = {
    approaches: PhotoApproach[];
};

export default function Index({ approaches }: Props) {
    return (
        <AdminLayout title="Enfoques fotográficos">
            <p className="mb-6 max-w-2xl text-mute">
                Hay cinco enfoques fijos. Entra a cada uno para editar la descripción y gestionar su galería (subir, ordenar, borrar, texto
                alternativo).
            </p>
            <div className="grid gap-4">
                {approaches.map((approach) => (
                    <article key={approach.id} className="flex flex-wrap items-center justify-between gap-4 border border-line bg-paper p-5">
                        <div>
                            <h2 className="font-display text-2xl">{approach.title}</h2>
                            <p className="mt-1 text-sm text-mute">{approach.photos_count ?? approach.photos.length} fotografías</p>
                        </div>
                        <Link href={`/admin/approaches/${approach.id}/edit`} className="border border-ink px-4 py-2 text-sm">
                            Administrar
                        </Link>
                    </article>
                ))}
            </div>
        </AdminLayout>
    );
}
