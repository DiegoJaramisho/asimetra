export type SiteSettings = {
    id: number;
    hero_name: string;
    hero_title: string;
    hero_tagline: string | null;
    about_title: string;
    about_body: string;
    profile_photo_path?: string | null;
    profile_photo_url?: string | null;
    contact_email: string | null;
    contact_phone: string | null;
    contact_location: string | null;
    social_instagram: string | null;
    social_vimeo: string | null;
    social_youtube: string | null;
    social_linkedin: string | null;
};

export type Experience = {
    id: number;
    title: string;
    organization: string | null;
    place: string | null;
    started_on: string;
    ended_on: string | null;
    description: string | null;
    sort_order: number;
};

export type ApproachPhoto = {
    id: number;
    image_url: string;
    alt_text: string | null;
    sort_order: number;
};

export type PhotoApproach = {
    id: number;
    key: string;
    title: string;
    description: string | null;
    sort_order?: number;
    photos: ApproachPhoto[];
    photos_count?: number;
};

export type ContactMessage = {
    id: number;
    name: string;
    email: string;
    message: string;
    created_at: string;
};

export type AuthUser = {
    id: number;
    name: string;
    email: string;
};
