import { Form, Head, Link, router, usePage } from '@inertiajs/react';

import { Field, inputClass } from '../../components/field';
import { formatMoney } from '../../components/money';
import { StatusBadge } from '../../components/status-badge';
import type { Order, SharedProps } from '../../types';

interface Props {
    orders: Order[];
    currencies: string[];
}

export default function Index({ orders, currencies }: Props) {
    const { user } = usePage<SharedProps>().props;

    return (
        <>
            <Head title="Orders" />

            <div className="min-h-screen bg-white text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
                <main className="mx-auto flex max-w-3xl flex-col gap-6 p-6">
                    <header className="flex items-center justify-between gap-4">
                        <h1 className="text-2xl font-semibold">Orders</h1>
                        <div className="flex items-center gap-3 text-sm">
                            <span className="text-zinc-500">{user?.name}</span>
                            <button
                                type="button"
                                onClick={() => router.delete('/logout')}
                                className="font-medium underline"
                            >
                                Log out
                            </button>
                        </div>
                    </header>

                    <Form
                        action="/orders"
                        method="post"
                        resetOnSuccess={['amount']}
                        className="flex flex-wrap items-start gap-3"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="min-w-40 grow">
                                    <Field
                                        name="amount"
                                        label="Amount"
                                        inputMode="decimal"
                                        placeholder="125000"
                                        required
                                        error={errors.amount}
                                    />
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="currency" className="text-sm font-medium">
                                        Currency
                                    </label>
                                    <select
                                        id="currency"
                                        name="currency"
                                        className={inputClass}
                                        aria-invalid={Boolean(errors.currency)}
                                        aria-describedby={errors.currency ? 'currency-error' : undefined}
                                    >
                                        {currencies.map((currency) => (
                                            <option key={currency}>{currency}</option>
                                        ))}
                                    </select>
                                    {errors.currency && (
                                        <p id="currency-error" className="text-sm text-red-600 dark:text-red-400">
                                            {errors.currency}
                                        </p>
                                    )}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="mt-6 rounded bg-zinc-900 px-4 py-2 font-medium text-white disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900"
                                >
                                    {processing ? 'Creating…' : 'Create order'}
                                </button>
                            </>
                        )}
                    </Form>

                    {orders.length === 0 ? (
                        <p className="text-zinc-500">No orders yet. Create your first one above.</p>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="w-full text-left text-sm">
                                <thead className="border-b border-zinc-200 text-zinc-500 dark:border-zinc-800">
                                    <tr>
                                        <th scope="col" className="py-2 pr-4 font-medium">
                                            #
                                        </th>
                                        <th scope="col" className="py-2 pr-4 text-right font-medium">
                                            Amount
                                        </th>
                                        <th scope="col" className="py-2 pr-4 font-medium">
                                            Status
                                        </th>
                                        <th scope="col" className="py-2 font-medium">
                                            Created
                                        </th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
                                    {orders.map((order) => (
                                        <tr key={order.id}>
                                            <td className="py-2 pr-4">
                                                <Link href={`/orders/${order.id}`} className="font-medium underline">
                                                    #{order.id}
                                                </Link>
                                            </td>
                                            <td className="py-2 pr-4 text-right font-mono tabular-nums">
                                                {formatMoney(order.amount, order.currency)}
                                            </td>
                                            <td className="py-2 pr-4">
                                                <StatusBadge status={order.status} />
                                            </td>
                                            <td className="py-2 text-zinc-500">
                                                {new Date(order.created_at).toLocaleString('vi-VN')}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </main>
            </div>
        </>
    );
}
