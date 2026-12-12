export interface AvatarProps {
    public_id: string;
    urls: Partial<Record<'sm' | 'md' | 'lg', string>>;
    initials: string;
    has_image: boolean;
}
