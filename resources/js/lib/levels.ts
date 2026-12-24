import type { Level } from '@/types';

const ranks: Record<Level, number> = { none: 0, hidden: 0, read: 1, edit: 2, full: 3 };

export function allows(held: Level, needed: Level) {
    return ranks[held] >= ranks[needed];
}

export const levelNames: Record<Level, string> = {
    none: 'None',
    hidden: 'Hidden',
    read: 'Read',
    edit: 'Edit',
    full: 'Full',
};

export type ElementKind = 'field' | 'section' | 'button';

export const pageLevels: { value: Level; label: string }[] = [
    { value: 'none', label: 'None' },
    { value: 'read', label: 'Read' },
    { value: 'edit', label: 'Edit' },
    { value: 'full', label: 'Full' },
];

/** A button is either usable or not, so its levels read differently from a field's. */
export function elementLevels(kind: ElementKind): { value: Level; label: string }[] {
    const button = kind === 'button';

    return [
        { value: 'hidden', label: 'Hidden' },
        { value: 'read', label: button ? 'Disabled' : 'Read' },
        { value: 'edit', label: button ? 'Usable' : 'Edit' },
    ];
}

export function elementLevelName(kind: ElementKind, level: Level) {
    return elementLevels(kind).find((option) => option.value === level)?.label ?? level;
}
