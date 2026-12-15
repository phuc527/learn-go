import { Head } from '@inertiajs/react';

type OrderStatus = 'pending' | 'paid' | 'cancelled' | 'expired';

interface Order {
    id: number;
    amount: number;
    currency: string;
    status: OrderStatus;
    created_at: string;
}

interface Props {
    orders: Order[];
}

const statusStyles: Record<OrderStatus, string> = {
    pending: 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300',
    paid: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300',
    cancelled: 'bg-zinc-200 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
    expired: 'bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300',
};

// Amounts arrive in the currency's minor unit; Intl knows how many decimals each currency has.
function formatMoney(amount: number, currency: string) {
    const format = new Intl.NumberFormat('vi-VN', { style: 'currency', currency });
    const digits = format.resolvedOptions().maximumFractionDigits ?? 0;

    return format.format(amount / 10 ** digits);
}

export default function Index({ orders }: Props) {
    return (
        <>
            <Head title="Orders" />

            <div className="min-h-screen bg-white text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
                <main className="mx-auto flex max-w-3xl flex-col gap-6 p-6">
                    <h1 className="text-2xl font-semibold">Orders</h1>

                    {orders.length === 0 ? (
                        <p className="text-zinc-500">No orders yet. Run `laravel db:seed` to add sample data.</p>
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
                                            <td className="py-2 pr-4 text-zinc-500">{order.id}</td>
                                            <td className="py-2 pr-4 text-right font-mono tabular-nums">
                                                {formatMoney(order.amount, order.currency)}
                                            </td>
                                            <td className="py-2 pr-4">
                                                <span
                                                    className={`rounded px-2 py-0.5 text-xs font-medium ${statusStyles[order.status]}`}
                                                >
                                                    {order.status}
                                                </span>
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
