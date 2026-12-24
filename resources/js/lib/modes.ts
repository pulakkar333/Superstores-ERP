import type { Tone } from '@/components/badge';

export type Mode = 'public' | 'always' | 'super' | 'controlled';

export const modes: Record<Mode, { label: string; hint: string; tone: Tone }> = {
    controlled: {
        label: 'Decided per company',
        hint: 'Enabled in Company Pages. Then roles and Page Access decide who can open it.',
        tone: 'success',
    },
    always: {
        label: 'Any signed-in user',
        hint: 'Everyone in every company can open it and use all of it.',
        tone: 'info',
    },
    super: { label: 'Super Admin only', hint: 'Nobody else can open it.', tone: 'warning' },
    public: { label: 'Open to guests', hint: 'Anyone can open it without signing in.', tone: 'neutral' },
};
