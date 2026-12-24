import { usePage } from '@inertiajs/react';
import type { Level } from '@/types';

/** What the user may do on this page. It only decides what to show: the server checks every request again. */
export function useAccess() {
    const access = usePage().props.access;
    const level: Level = access?.level ?? 'none';
    const element = (name: string): Level => access?.elements[name] ?? 'edit';

    return {
        canEdit: level === 'edit' || level === 'full',
        canDelete: level === 'full',
        shows: (name: string) => element(name) !== 'hidden',
        locks: (name: string) => element(name) !== 'edit',
        /** Props for a button that an administrator may hide or disable. */
        button: (name: string) => ({ hidden: element(name) === 'hidden', disabled: element(name) !== 'edit' }),
    };
}
