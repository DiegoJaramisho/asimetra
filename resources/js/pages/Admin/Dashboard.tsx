import { Link } from '@inertiajs/react';

import AdminLayout from '../../layouts/AdminLayout';
import type { SiteSettings } from '../../types/portfolio';

type Props = {
    settings: SiteSettings;
    experiencesCount: number;
    photosCount: number;
    messagesCount: number;
};

export default function Dashboard({ settings, experiencesCount, photosCount, messagesCount }: Props) {
    return (
        <AdminLayout title="Panel">
            <p className="mb-8 text-mute">
                Editando el portafolio de <span className="font-display text-2xl text-ink">{settings.hero_name}</span>.
            </p>
            <div className="grid gap-4 sm:grid-cols-3">
                <Link href="/admin/experiences" className="border border-line bg-paper p-5 hover:border-ink/40">
                    <p className="text-sm text-mute">Experiencias</p>
                    <p className="mt-2 font-display text-4xl">{experiencesCount}</p>
                </Link>
                <Link href="/admin/approaches" className="border border-line bg-paper p-5 hover:border-ink/40">
                    <p className="text-sm text-mute">Fotos en enfoques</p>
                    <p className="mt-2 font-display text-4xl">{photosCount}</p>
                </Link>
                <Link href="/admin/messages" className="border border-line bg-paper p-5 hover:border-ink/40">
                    <p className="text-sm text-mute">Mensajes</p>
                    <p className="mt-2 font-display text-4xl">{messagesCount}</p>
                </Link>
            </div>
            <div className="mt-8 flex flex-wrap gap-3">
                <Link href="/admin/settings" className="border border-ink bg-ink px-4 py-2.5 text-sm text-paper">
                    Editar perfil
                </Link>
                <Link href="/admin/approaches" className="border border-line px-4 py-2.5 text-sm">
                    Gestionar galerías
                </Link>
            </div>
        </AdminLayout>
    );
}
