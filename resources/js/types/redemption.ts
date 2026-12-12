import type { Benefit, Merchant, MerchantBranch } from './catalog';

export interface Discount {
    type: string;
    value: number;
    regular_price: number | null;
    final_price: number | null;
    saved: number;
}

export interface Employee {
    name: string;
    phone: string;
    organization: string;
    membership_id: number;
    membership_active: boolean;
}

export interface Prices {
    final_price: number | null;
    savings: number;
    regular_price: number | null;
}

export interface RedemptionResult {
    valid: boolean;
    reason?: string;
    code?: string;
    employee?: Employee;
    prices?: Prices;
    benefit?: Benefit | null;
    merchant?: Merchant | null;
    branch?: MerchantBranch | null;
    branches?: MerchantBranch[];
    discount: Discount;
    expires_at?: string;
    conditions?: string;
}
