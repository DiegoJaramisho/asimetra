import { Form, Link } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { Experience } from '../../../types/portfolio';

type Props = {
    experiences: Experience[];
};

export default function Index({ experiences }: Props) {
    return (
        <AdminLayout
            title="Experiencia"
            actions={
                <Link href="/admin/experiences/create" className="border border-ink bg-ink px-4 py-2 text-sm text-paper">
                    Nueva experiencia
                </Link>
            }
        >
            <div className="overflow-hidden border border-line bg-paper">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-line bg-soft text-mute">
                        <tr>
                            <th className="px-4 py-3">Orden</th>
                            <th className="px-4 py-3">Cargo</th>
                            <th className="px-4 py-3">Lugar</th>
                            <th className="px-4 py-3">Fechas</th>
                            <th className="px-4 py-3" />
                        </tr>
                    </thead>
                    <tbody>
                        {experiences.map((item) => (
                            <tr key={item.id} className="border-b border-line/70 align-top">
                                <td className="px-4 py-3">{item.sort_order}</td>
                                <td className="px-4 py-3">
                                    <p className="font-medium">{item.title}</p>
                                    <p className="text-mute">{item.organization}</p>
                                </td>
                                <td className="px-4 py-3 text-mute">{item.place}</td>
                                <td className="px-4 py-3 text-mute">
                                    {item.started_on}
                                    {item.ended_on ? ` — ${item.ended_on}` : ' — actualidad'}
                                </td>
                                <td className="px-4 py-3">
                                    <div className="flex justify-end gap-3">
                                        <Link href={`/admin/experiences/${item.id}/edit`} className="hover:underline">
                                            Editar
                                        </Link>
                                        <Form action={`/admin/experiences/${item.id}`} method="delete">
                                            <button type="submit" className="text-red-700 hover:underline">
                                                Borrar
                                            </button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </AdminLayout>
    );
}
