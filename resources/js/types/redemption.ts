import type { Benefit, Merchant, MerchantBranch } from './catalog';

export interface Discount {
    type: string;
    value: number;
    regular_price: number | null;
    final_price: number | null;
    saved: number;
}

export interface RedemptionResult {
    valid: boolean;
    reason?: string;
    code?: string;
    benefit?: Benefit | null;
    merchant?: Merchant | null;
    branch?: MerchantBranch | null;
    branches?: MerchantBranch[];
    discount: Discount;
    expires_at?: string;
    conditions?: string;
}
