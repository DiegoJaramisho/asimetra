import { Form } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { ContactMessage } from '../../../types/portfolio';

type Props = {
    messages: ContactMessage[];
};

export default function Index({ messages }: Props) {
    return (
        <AdminLayout title="Mensajes de contacto">
            {messages.length === 0 ? (
                <p className="border border-line bg-paper p-6 text-mute">Aún no hay mensajes.</p>
            ) : (
                <div className="space-y-4">
                    {messages.map((message) => (
                        <article key={message.id} className="border border-line bg-paper p-5">
                            <div className="flex flex-wrap items-start justify-between gap-3">
                                <div>
                                    <h2 className="font-display text-2xl">{message.name}</h2>
                                    <a href={`mailto:${message.email}`} className="text-sm hover:underline">
                                        {message.email}
                                    </a>
                                    <p className="mt-1 text-xs text-mute">
                                        {new Date(message.created_at).toLocaleString('es-CO', { timeZone: 'America/Bogota' })}
                                    </p>
                                </div>
                                <Form action={`/admin/messages/${message.id}`} method="delete">
                                    <button type="submit" className="text-sm text-red-700 hover:underline">
                                        Borrar
                                    </button>
                                </Form>
                            </div>
                            <p className="mt-4 whitespace-pre-line text-mute">{message.message}</p>
                        </article>
                    ))}
                </div>
            )}
        </AdminLayout>
    );
}
