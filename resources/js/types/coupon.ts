import type { Benefit, Membership, Merchant } from './catalog';

export interface CouponListItem {
    id: string;
    status: string;
    generated_at: string;
    expires_at: string;
    benefit: Benefit | null;
}

export interface CouponDetail {
    id: string;
    status: string;
    generated_at: string;
    expires_at: string;
    used_at: string | null;
    cancelled_at: string | null;
    benefit: (Benefit & { merchant?: Merchant | null }) | null;
    organization_membership: Membership | null;
}

export interface CouponProps {
    coupon: CouponDetail;
    code: string;
    status: string;
    qrURL: string;
    voucherURL: string;
}
