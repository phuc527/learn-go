import { Form, Head, Link } from '@inertiajs/react';

import { Field } from '../../components/field';

export default function Register() {
    return (
        <>
            <Head title="Register" />

            <div className="flex min-h-screen items-center justify-center bg-white p-6 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
                <main className="flex w-full max-w-sm flex-col gap-6">
                    <h1 className="text-2xl font-semibold">Create an account</h1>

                    <Form
                        action="/register"
                        method="post"
                        resetOnError={['password', 'password_confirmation']}
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field
                                    name="name"
                                    label="Name"
                                    autoComplete="name"
                                    required
                                    autoFocus
                                    error={errors.name}
                                />
                                <Field
                                    name="email"
                                    label="Email"
                                    type="email"
                                    autoComplete="email"
                                    required
                                    error={errors.email}
                                />
                                <Field
                                    name="password"
                                    label="Password"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    minLength={8}
                                    error={errors.password}
                                />
                                <Field
                                    name="password_confirmation"
                                    label="Confirm password"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                />

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded bg-zinc-900 px-4 py-2 font-medium text-white disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900"
                                >
                                    {processing ? 'Creating account…' : 'Register'}
                                </button>
                            </>
                        )}
                    </Form>

                    <p className="text-sm text-zinc-500">
                        Already registered?{' '}
                        <Link href="/login" className="font-medium text-zinc-900 underline dark:text-zinc-100">
                            Log in
                        </Link>
                    </p>
                </main>
            </div>
        </>
    );
}
