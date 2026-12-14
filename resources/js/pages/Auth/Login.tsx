import { Form, Head } from '@inertiajs/react';

export default function Login() {
    return (
        <>
            <Head title="Iniciar sesión" />
            <div className="flex min-h-screen items-center justify-center bg-paper px-4">
                <div className="w-full max-w-md border border-line bg-soft/40 p-8">
                    <p className="text-xs tracking-[0.24em] text-mute uppercase">Admin</p>
                    <h1 className="mt-3 font-display text-4xl">Iniciar sesión</h1>
                    <p className="mt-2 text-mute">Edita el portafolio desde aquí.</p>

                    <Form action="/login" method="post" className="mt-8 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm">
                                    <span className="mb-1.5 block text-mute">Correo</span>
                                    <input
                                        type="email"
                                        name="email"
                                        required
                                        autoComplete="username"
                                        className="w-full border border-line bg-paper px-3 py-2.5 outline-none focus:border-ink"
                                    />
                                    {errors.email ? <p className="mt-1 text-sm text-red-700">{errors.email}</p> : null}
                                </label>
                                <label className="block text-sm">
                                    <span className="mb-1.5 block text-mute">Contraseña</span>
                                    <input
                                        type="password"
                                        name="password"
                                        required
                                        autoComplete="current-password"
                                        className="w-full border border-line bg-paper px-3 py-2.5 outline-none focus:border-ink"
                                    />
                                    {errors.password ? <p className="mt-1 text-sm text-red-700">{errors.password}</p> : null}
                                </label>
                                <label className="flex items-center gap-2 text-sm text-mute">
                                    <input type="checkbox" name="remember" value="1" />
                                    Recordarme
                                </label>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full border border-ink bg-ink px-4 py-3 text-sm tracking-wide text-paper uppercase disabled:opacity-60"
                                >
                                    Entrar
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </>
    );
}
