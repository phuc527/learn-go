export interface User {
    id: number;
    name: string;
    email: string;
}

export interface SharedProps {
    name: string;
    status: string | null;
    user: User | null;
    [key: string]: unknown;
}

export type OrderStatus = 'pending' | 'paid' | 'cancelled' | 'expired';

export interface Order {
    id: number;
    amount: number;
    currency: string;
    status: OrderStatus;
    created_at: string;
}

export type PaymentStatus = 'pending' | 'succeeded' | 'failed';

export interface Payment {
    id: number;
    amount: number;
    currency: string;
    status: PaymentStatus;
    provider: string;
    provider_ref: string | null;
    created_at: string;
}
