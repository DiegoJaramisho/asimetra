import { Form } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { SiteSettings } from '../../../types/portfolio';

type Props = {
    settings: SiteSettings;
};

const fieldClass = 'mt-1.5 w-full border border-line bg-paper px-3 py-2 outline-none focus:border-ink';

export default function Edit({ settings }: Props) {
    return (
        <AdminLayout title="Perfil profesional">
            <Form
                action="/admin/settings"
                method="post"
                encType="multipart/form-data"
                className="space-y-8 border border-line bg-paper p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <section className="space-y-4">
                            <h2 className="font-display text-2xl">Identidad</h2>
                            <label className="block text-sm">
                                Nombre
                                <input name="hero_name" defaultValue={settings.hero_name} required className={fieldClass} />
                                {errors.hero_name ? <p className="mt-1 text-red-700">{errors.hero_name}</p> : null}
                            </label>
                            <label className="block text-sm">
                                Título profesional
                                <input name="hero_title" defaultValue={settings.hero_title} required className={fieldClass} />
                            </label>
                            <label className="block text-sm">
                                Frase breve
                                <textarea
                                    name="hero_tagline"
                                    rows={2}
                                    defaultValue={settings.hero_tagline ?? ''}
                                    className={fieldClass}
                                />
                            </label>
                            <label className="block text-sm">
                                Foto de perfil
                                <input type="file" name="profile_photo" accept="image/*" className={fieldClass} />
                                {errors.profile_photo ? <p className="mt-1 text-red-700">{errors.profile_photo}</p> : null}
                            </label>
                            {settings.profile_photo_url ? (
                                <div className="space-y-2">
                                    <img src={settings.profile_photo_url} alt="" className="h-40 object-cover" />
                                    <label className="flex items-center gap-2 text-sm">
                                        <input type="checkbox" name="clear_photo" value="1" />
                                        Quitar foto actual
                                    </label>
                                </div>
                            ) : null}
                        </section>

                        <section className="space-y-4">
                            <h2 className="font-display text-2xl">Texto de perfil</h2>
                            <label className="block text-sm">
                                Título de sección
                                <input name="about_title" defaultValue={settings.about_title} required className={fieldClass} />
                            </label>
                            <label className="block text-sm">
                                Biografía
                                <textarea
                                    name="about_body"
                                    rows={6}
                                    defaultValue={settings.about_body}
                                    required
                                    className={fieldClass}
                                />
                            </label>
                        </section>

                        <section className="space-y-4">
                            <h2 className="font-display text-2xl">Contacto y redes</h2>
                            <div className="grid gap-4 sm:grid-cols-3">
                                <label className="block text-sm">
                                    Email
                                    <input
                                        name="contact_email"
                                        type="email"
                                        defaultValue={settings.contact_email ?? ''}
                                        className={fieldClass}
                                    />
                                </label>
                                <label className="block text-sm">
                                    Teléfono
                                    <input name="contact_phone" defaultValue={settings.contact_phone ?? ''} className={fieldClass} />
                                </label>
                                <label className="block text-sm">
                                    Ubicación
                                    <input
                                        name="contact_location"
                                        defaultValue={settings.contact_location ?? ''}
                                        className={fieldClass}
                                    />
                                </label>
                            </div>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <label className="block text-sm">
                                    Instagram
                                    <input
                                        name="social_instagram"
                                        defaultValue={settings.social_instagram ?? ''}
                                        className={fieldClass}
                                    />
                                </label>
                                <label className="block text-sm">
                                    LinkedIn
                                    <input
                                        name="social_linkedin"
                                        defaultValue={settings.social_linkedin ?? ''}
                                        className={fieldClass}
                                    />
                                </label>
                                <label className="block text-sm">
                                    Vimeo
                                    <input name="social_vimeo" defaultValue={settings.social_vimeo ?? ''} className={fieldClass} />
                                </label>
                                <label className="block text-sm">
                                    YouTube
                                    <input
                                        name="social_youtube"
                                        defaultValue={settings.social_youtube ?? ''}
                                        className={fieldClass}
                                    />
                                </label>
                            </div>
                        </section>

                        <button
                            type="submit"
                            disabled={processing}
                            className="border border-ink bg-ink px-4 py-2.5 text-sm text-paper disabled:opacity-60"
                        >
                            Guardar perfil
                        </button>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
