import type { AvatarProps } from './avatar';

export interface Category {
    id: number;
    name: string;
    slug: string;
    sort_order: number;
}

export interface Merchant {
    id: number;
    name: string;
    slug: string;
    logo_path: string | null;
    description: string;
    contact_phone: string | null;
    contact_email: string | null;
    status: string;
    avatar?: AvatarProps | null;
}

export interface MerchantBranch {
    id: number;
    merchant_id: number;
    name: string;
    address: string;
    city: string;
    weekly_schedule: Record<string, string>;
}

export interface Benefit {
    id: number;
    merchant_id: number;
    category_id: number;
    title: string;
    description: string;
    type: string;
    regular_price: number | null;
    discount_value: number | null;
    preferred_price: number | null;
    conditions: string;
    starts_at: string;
    ends_at: string;
    coupon_valid_hours: number;
    stock: number | null;
    is_featured: boolean;
    status: string;
    merchant?: Merchant | null;
    category?: Category | null;
}

export interface Membership {
    id: number;
    email: string;
    status: string;
    organization?: { id: number; trade_name: string } | null;
    benefit_program?: { id: number; name: string } | null;
}

export interface CatalogFilters {
    q: string;
    category: number;
    merchant: number;
    city: string;
    type: string;
    availability: string;
}

export interface BeneficiaryUser {
    id: number;
    name: string;
    email: string;
}
