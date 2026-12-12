import type { AvatarProps } from './avatar';

export interface ProfileUser {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    is_superadmin: boolean;
    phone: string | null;
}

export interface SessionInfo {
    id: string;
    ip_address: string | null;
    user_agent: string | null;
    last_activity: string;
    current: boolean;
}

export interface ProfileProps {
    user: ProfileUser;
    sessions: SessionInfo[];
    avatar: AvatarProps | null;
}
