import { Form, Head, Link } from '@inertiajs/react';

import { formatMoney } from '../../components/money';
import { StatusBadge } from '../../components/status-badge';
import type { Order, Payment } from '../../types';

interface Props {
    order: Order;
    payments: Payment[];
}

export default function Show({ order, payments }: Props) {
    const payable = order.status === 'pending';

    return (
        <>
            <Head title={`Order #${order.id}`} />

            <div className="min-h-screen bg-white text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
                <main className="mx-auto flex max-w-3xl flex-col gap-6 p-6">
                    <Link href="/orders" className="text-sm font-medium underline">
                        ← All orders
                    </Link>

                    <header className="flex flex-wrap items-center justify-between gap-4">
                        <div className="flex flex-col gap-1">
                            <h1 className="text-2xl font-semibold">Order #{order.id}</h1>
                            <div className="flex items-center gap-3">
                                <span className="font-mono text-lg tabular-nums">
                                    {formatMoney(order.amount, order.currency)}
                                </span>
                                <StatusBadge status={order.status} />
                            </div>
                        </div>

                        <Form action={`/orders/${order.id}/payments`} method="post">
                            {({ errors, processing }) => (
                                <div className="flex flex-col items-end gap-1">
                                    <button
                                        type="submit"
                                        disabled={!payable || processing}
                                        aria-describedby={errors.order ? 'order-error' : undefined}
                                        className="rounded bg-zinc-900 px-4 py-2 font-medium text-white disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900"
                                    >
                                        {processing ? 'Paying…' : 'Pay'}
                                    </button>
                                    {errors.order && (
                                        <p id="order-error" className="text-sm text-red-600 dark:text-red-400">
                                            {errors.order}
                                        </p>
                                    )}
                                </div>
                            )}
                        </Form>
                    </header>

                    <section className="flex flex-col gap-2">
                        <h2 className="text-lg font-semibold">Payments</h2>
                        {payments.length === 0 ? (
                            <p className="text-zinc-500">No payments yet.</p>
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
                                            <th scope="col" className="py-2 pr-4 font-medium">
                                                Provider
                                            </th>
                                            <th scope="col" className="py-2 font-medium">
                                                Created
                                            </th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
                                        {payments.map((payment) => (
                                            <tr key={payment.id}>
                                                <td className="py-2 pr-4 text-zinc-500">{payment.id}</td>
                                                <td className="py-2 pr-4 text-right font-mono tabular-nums">
                                                    {formatMoney(payment.amount, payment.currency)}
                                                </td>
                                                <td className="py-2 pr-4">
                                                    <StatusBadge status={payment.status} />
                                                </td>
                                                <td className="py-2 pr-4 text-zinc-500">{payment.provider}</td>
                                                <td className="py-2 text-zinc-500">
                                                    {new Date(payment.created_at).toLocaleString('vi-VN')}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </section>
                </main>
            </div>
        </>
    );
}
