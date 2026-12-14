import { Form, Head, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import Lightbox from '../components/Lightbox';
import PhotoCarousel from '../components/PhotoCarousel';
import type { Experience, PhotoApproach, SiteSettings } from '../types/portfolio';

type Props = {
    settings: SiteSettings;
    experiences: Experience[];
    approaches: PhotoApproach[];
};

function formatPeriod(startedOn: string, endedOn: string | null): string {
    const start = startedOn.slice(0, 7).replace('-', ' · ');
    if (!endedOn) {
        return `${start} — actualidad`;
    }
    return `${start} — ${endedOn.slice(0, 7).replace('-', ' · ')}`;
}

export default function Home({ settings, experiences = [], approaches = [] }: Props) {
    const page = usePage();
    const toast = typeof page.flash.toast === 'string' ? page.flash.toast : null;
    const [lightbox, setLightbox] = useState<{ approachIndex: number; photoIndex: number } | null>(null);

    const socials = [
        { label: 'Instagram', href: settings.social_instagram },
        { label: 'LinkedIn', href: settings.social_linkedin },
        { label: 'Vimeo', href: settings.social_vimeo },
        { label: 'YouTube', href: settings.social_youtube },
    ].filter((item) => item.href);

    const lightboxPhoto = useMemo(() => {
        if (!lightbox) {
            return null;
        }
        const approach = approaches[lightbox.approachIndex];
        const photo = approach?.photos[lightbox.photoIndex];
        if (!approach || !photo) {
            return null;
        }
        return { approach, photo };
    }, [approaches, lightbox]);

    return (
        <>
            <Head title={`${settings.hero_name} · ${settings.hero_title}`} />

            <div className="min-h-screen bg-paper text-ink">
                <header className="border-b border-line">
                    <div className="mx-auto flex max-w-5xl items-center justify-between gap-4 px-6 py-5 sm:px-8">
                        <a href="#perfil" className="font-display text-xl text-ink sm:text-2xl">
                            {settings.hero_name}
                        </a>
                        <nav className="hidden gap-6 text-sm tracking-wide text-mute md:flex">
                            <a href="#perfil" className="hover:text-ink">
                                Perfil
                            </a>
                            <a href="#experiencia" className="hover:text-ink">
                                Experiencia
                            </a>
                            <a href="#enfoques" className="hover:text-ink">
                                Enfoques
                            </a>
                            <a href="#contacto" className="hover:text-ink">
                                Contacto
                            </a>
                        </nav>
                    </div>
                </header>

                <section id="perfil" className="mx-auto grid max-w-5xl gap-12 px-6 py-20 sm:px-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-center lg:gap-16 lg:py-28">
                    <div className="reveal aspect-[4/5] overflow-hidden bg-soft">
                        {settings.profile_photo_url ? (
                            <img
                                src={settings.profile_photo_url}
                                alt={settings.hero_name}
                                className="h-full w-full object-cover"
                            />
                        ) : (
                            <div className="flex h-full items-end border border-dashed border-line p-8 text-mute">
                                <p className="text-sm">Espacio para retrato profesional</p>
                            </div>
                        )}
                    </div>
                    <div className="reveal reveal-delay-1">
                        <p className="text-xs tracking-[0.28em] text-mute uppercase">Perfil profesional</p>
                        <h1 className="mt-4 font-display text-5xl leading-none text-ink sm:text-6xl lg:text-7xl">
                            {settings.hero_name}
                        </h1>
                        <p className="mt-5 text-xl text-mute italic">{settings.hero_title}</p>
                        {settings.hero_tagline ? <p className="mt-4 max-w-lg text-lg text-mute">{settings.hero_tagline}</p> : null}
                        <h2 className="mt-12 font-display text-3xl">{settings.about_title}</h2>
                        <p className="mt-4 max-w-xl whitespace-pre-line text-lg leading-relaxed text-mute">{settings.about_body}</p>
                        <dl className="mt-10 space-y-2 text-sm text-mute">
                            {settings.contact_location ? (
                                <div>
                                    <dt className="inline text-ink">Ubicación · </dt>
                                    <dd className="inline">{settings.contact_location}</dd>
                                </div>
                            ) : null}
                            {settings.contact_email ? (
                                <div>
                                    <dt className="inline text-ink">Correo · </dt>
                                    <dd className="inline">
                                        <a href={`mailto:${settings.contact_email}`} className="hover:underline">
                                            {settings.contact_email}
                                        </a>
                                    </dd>
                                </div>
                            ) : null}
                        </dl>
                    </div>
                </section>

                <section id="experiencia" className="border-y border-line bg-soft/50">
                    <div className="mx-auto max-w-5xl px-6 py-20 sm:px-8 lg:py-24">
                        <p className="text-xs tracking-[0.28em] text-mute uppercase">Trayectoria</p>
                        <h2 className="mt-3 font-display text-4xl sm:text-5xl">Experiencia</h2>
                        <ol className="mt-14 space-y-12">
                            {experiences.map((item) => (
                                <li key={item.id} className="grid gap-3 border-t border-line pt-8 md:grid-cols-[12rem_1fr] md:gap-10">
                                    <p className="text-sm text-mute">{formatPeriod(item.started_on, item.ended_on)}</p>
                                    <div>
                                        <h3 className="font-display text-3xl">{item.title}</h3>
                                        <p className="mt-2 text-mute">
                                            {[item.organization, item.place].filter(Boolean).join(' · ')}
                                        </p>
                                        {item.description ? (
                                            <p className="mt-4 max-w-2xl text-lg leading-relaxed text-mute">{item.description}</p>
                                        ) : null}
                                    </div>
                                </li>
                            ))}
                        </ol>
                    </div>
                </section>

                <section id="enfoques" className="mx-auto max-w-5xl px-6 py-20 sm:px-8 lg:py-24">
                    <p className="text-xs tracking-[0.28em] text-mute uppercase">Galería</p>
                    <h2 className="mt-3 font-display text-4xl sm:text-5xl">Enfoques fotográficos</h2>
                    <p className="mt-4 max-w-2xl text-lg text-mute">
                        Cinco miradas. Cada carrusel admite fotos reales desde el panel; sin imágenes, verás espacios elegantes listos para llenar.
                    </p>

                    <div className="mt-16 space-y-20">
                        {approaches.map((approach, approachIndex) => (
                            <article key={approach.id} id={`enfoque-${approach.key}`} className="grid gap-8 lg:grid-cols-[0.85fr_1.15fr] lg:gap-12">
                                <div>
                                    <h3 className="font-display text-3xl sm:text-4xl">{approach.title}</h3>
                                    {approach.description ? (
                                        <p className="mt-4 text-lg leading-relaxed text-mute">{approach.description}</p>
                                    ) : null}
                                </div>
                                <PhotoCarousel
                                    title={approach.title}
                                    photos={approach.photos}
                                    onOpen={(photoIndex) => {
                                        if (approach.photos.length > 0) {
                                            setLightbox({ approachIndex, photoIndex });
                                        }
                                    }}
                                />
                            </article>
                        ))}
                    </div>
                </section>

                <section id="contacto" className="border-t border-line bg-soft/40">
                    <div className="mx-auto grid max-w-5xl gap-14 px-6 py-20 sm:px-8 lg:grid-cols-2 lg:py-24">
                        <div>
                            <p className="text-xs tracking-[0.28em] text-mute uppercase">Conversemos</p>
                            <h2 className="mt-3 font-display text-4xl sm:text-5xl">Contacto</h2>
                            <p className="mt-4 text-lg text-mute">Cuéntame sobre tu proyecto. Respondo con propuesta y tiempos.</p>
                            <dl className="mt-10 space-y-3 text-sm">
                                {settings.contact_email ? (
                                    <div>
                                        <dt className="text-mute">Correo</dt>
                                        <dd>
                                            <a href={`mailto:${settings.contact_email}`} className="text-ink hover:underline">
                                                {settings.contact_email}
                                            </a>
                                        </dd>
                                    </div>
                                ) : null}
                                {settings.contact_phone ? (
                                    <div>
                                        <dt className="text-mute">Teléfono</dt>
                                        <dd>{settings.contact_phone}</dd>
                                    </div>
                                ) : null}
                                {settings.contact_location ? (
                                    <div>
                                        <dt className="text-mute">Ubicación</dt>
                                        <dd>{settings.contact_location}</dd>
                                    </div>
                                ) : null}
                            </dl>
                            {socials.length > 0 ? (
                                <ul className="mt-8 flex flex-wrap gap-5 text-sm">
                                    {socials.map((social) => (
                                        <li key={social.label}>
                                            <a href={social.href!} target="_blank" rel="noreferrer" className="hover:underline">
                                                {social.label}
                                            </a>
                                        </li>
                                    ))}
                                </ul>
                            ) : null}
                        </div>

                        <Form action="/contacto" method="post" className="space-y-5" resetOnSuccess>
                            {({ errors, processing, wasSuccessful }) => (
                                <>
                                    {(toast || wasSuccessful) && (
                                        <p className="border border-line bg-paper px-3 py-2 text-sm text-mute">
                                            {toast ?? 'Gracias. Tu mensaje quedó registrado.'}
                                        </p>
                                    )}
                                    <label className="block text-sm">
                                        <span className="mb-1.5 block text-mute">Nombre</span>
                                        <input
                                            name="name"
                                            required
                                            className="w-full border border-line bg-paper px-3 py-2.5 outline-none focus:border-ink"
                                        />
                                        {errors.name ? <p className="mt-1 text-red-700">{errors.name}</p> : null}
                                    </label>
                                    <label className="block text-sm">
                                        <span className="mb-1.5 block text-mute">Correo</span>
                                        <input
                                            type="email"
                                            name="email"
                                            required
                                            className="w-full border border-line bg-paper px-3 py-2.5 outline-none focus:border-ink"
                                        />
                                        {errors.email ? <p className="mt-1 text-red-700">{errors.email}</p> : null}
                                    </label>
                                    <label className="block text-sm">
                                        <span className="mb-1.5 block text-mute">Mensaje</span>
                                        <textarea
                                            name="message"
                                            required
                                            rows={5}
                                            className="w-full border border-line bg-paper px-3 py-2.5 outline-none focus:border-ink"
                                        />
                                        {errors.message ? <p className="mt-1 text-red-700">{errors.message}</p> : null}
                                    </label>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="border border-ink bg-ink px-5 py-3 text-sm tracking-wide text-paper uppercase disabled:opacity-60"
                                    >
                                        Enviar mensaje
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </section>

                <footer className="border-t border-line">
                    <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 px-6 py-8 text-sm text-mute sm:px-8">
                        <p className="font-display text-lg text-ink">© {new Date().getFullYear()} {settings.hero_name}</p>
                        <a href="/login" className="hover:text-ink">
                            Admin
                        </a>
                    </div>
                </footer>
            </div>

            {lightboxPhoto ? (
                <Lightbox
                    open
                    src={lightboxPhoto.photo.image_url}
                    alt={lightboxPhoto.photo.alt_text ?? lightboxPhoto.approach.title}
                    onClose={() => setLightbox(null)}
                    onPrev={() =>
                        setLightbox((state) => {
                            if (!state) {
                                return state;
                            }
                            const photos = approaches[state.approachIndex]?.photos ?? [];
                            const next = (state.photoIndex - 1 + photos.length) % photos.length;
                            return { ...state, photoIndex: next };
                        })
                    }
                    onNext={() =>
                        setLightbox((state) => {
                            if (!state) {
                                return state;
                            }
                            const photos = approaches[state.approachIndex]?.photos ?? [];
                            const next = (state.photoIndex + 1) % photos.length;
                            return { ...state, photoIndex: next };
                        })
                    }
                />
            ) : null}
        </>
    );
}
