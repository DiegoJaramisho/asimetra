import { Form } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';

const fieldClass = 'mt-1.5 w-full border border-line bg-paper px-3 py-2 outline-none focus:border-ink';

export default function Edit() {
    return (
        <AdminLayout title="Cambiar contraseña">
            <Form action="/admin/password" method="put" className="max-w-md space-y-5 border border-line bg-paper p-6">
                {({ errors, processing }) => (
                    <>
                        <p className="text-sm text-mute">
                            Introduce tu contraseña actual y la nueva. La sesión de este dispositivo se mantiene; las demás se cierran.
                        </p>
                        <label className="block text-sm">
                            Contraseña actual
                            <input
                                type="password"
                                name="current_password"
                                required
                                autoComplete="current-password"
                                className={fieldClass}
                            />
                            {errors.current_password ? (
                                <p className="mt-1 text-red-700">{errors.current_password}</p>
                            ) : null}
                        </label>
                        <label className="block text-sm">
                            Nueva contraseña
                            <input
                                type="password"
                                name="password"
                                required
                                minLength={8}
                                autoComplete="new-password"
                                className={fieldClass}
                            />
                            {errors.password ? <p className="mt-1 text-red-700">{errors.password}</p> : null}
                        </label>
                        <label className="block text-sm">
                            Confirmar nueva contraseña
                            <input
                                type="password"
                                name="password_confirmation"
                                required
                                minLength={8}
                                autoComplete="new-password"
                                className={fieldClass}
                            />
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="border border-ink bg-ink px-4 py-2.5 text-sm text-paper disabled:opacity-60"
                        >
                            Guardar contraseña
                        </button>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
