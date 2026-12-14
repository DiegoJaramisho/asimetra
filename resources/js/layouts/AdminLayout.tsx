import { Form, Link, usePage } from '@inertiajs/react';
import type { PropsWithChildren, ReactNode } from 'react';

import type { AuthUser } from '../types/portfolio';

type SharedProps = {
    auth?: { user: AuthUser | null };
};

const nav = [
    { href: '/admin', label: 'Panel' },
    { href: '/admin/settings', label: 'Perfil' },
    { href: '/admin/password', label: 'Contraseña' },
    { href: '/admin/experiences', label: 'Experiencia' },
    { href: '/admin/approaches', label: 'Enfoques' },
    { href: '/admin/messages', label: 'Mensajes' },
];

export default function AdminLayout({
    title,
    children,
    actions,
}: PropsWithChildren<{ title: string; actions?: ReactNode }>) {
    const page = usePage<SharedProps>();
    const toast = typeof page.flash.toast === 'string' ? page.flash.toast : null;
    const current = page.url.split('?')[0];

    return (
        <div className="min-h-screen bg-paper text-ink">
            <header className="border-b border-line bg-ink text-paper">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-4 sm:px-6">
                    <div>
                        <p className="font-display text-2xl">Admin</p>
                        <p className="text-sm text-paper/60">{page.props.auth?.user?.email}</p>
                    </div>
                    <div className="flex items-center gap-3 text-sm">
                        <a href="/" className="hover:underline" target="_blank" rel="noreferrer">
                            Ver landing
                        </a>
                        <Form action="/admin/logout" method="post">
                            <button type="submit" className="border border-paper/30 px-3 py-1.5 hover:bg-paper/10">
                                Salir
                            </button>
                        </Form>
                    </div>
                </div>
                <nav className="mx-auto flex max-w-6xl gap-1 overflow-x-auto px-4 pb-3 sm:px-6">
                    {nav.map((item) => {
                        const active = current === item.href || (item.href !== '/admin' && current.startsWith(item.href));
                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`rounded px-3 py-1.5 text-sm whitespace-nowrap ${
                                    active ? 'bg-paper text-ink' : 'text-paper/75 hover:bg-paper/10 hover:text-paper'
                                }`}
                            >
                                {item.label}
                            </Link>
                        );
                    })}
                </nav>
            </header>

            <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
                {toast ? <div className="mb-6 border border-line bg-soft px-4 py-3 text-sm text-mute">{toast}</div> : null}
                <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
                    <h1 className="font-display text-4xl tracking-tight">{title}</h1>
                    {actions}
                </div>
                {children}
            </main>
        </div>
    );
}
