// Amounts arrive in the currency's minor unit; Intl knows how many decimals each currency has...
export function formatMoney(amount: number, currency: string) {
    const format = new Intl.NumberFormat('vi-VN', { style: 'currency', currency });
    const digits = format.resolvedOptions().maximumFractionDigits ?? 0;

    return format.format(amount / 10 ** digits);
}
