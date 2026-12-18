export interface AvatarProps {
    urls: Partial<Record<'sm' | 'md' | 'lg', string>>
    initials: string
    has_image: boolean
}
