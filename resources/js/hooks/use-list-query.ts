import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

export type ListQuery = Record<string, string | number | null | undefined>;

/** Keeps a list's search, sort, filters and page in the address bar. */
export function useListQuery(query: ListQuery) {
    const chosen = usePage().props.auth?.chosenCompany;
    const [loading, setLoading] = useState(false);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

    useEffect(() => () => clearTimeout(timer.current), []);

    const visit = (changes: ListQuery) => {
        const next = { company: chosen, ...query, page: undefined, ...changes };
        const filled = Object.entries(next).filter(
            ([, value]) => value !== '' && value !== null && value !== undefined,
        );

        router.get(window.location.pathname, Object.fromEntries(filled) as Record<string, string | number>, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
            onStart: () => setLoading(true),
            onFinish: () => setLoading(false),
        });
    };

    const update = (changes: ListQuery, delay = 0) => {
        clearTimeout(timer.current);
        if (delay === 0) visit(changes);
        else timer.current = setTimeout(() => visit(changes), delay);
    };

    return { update, loading };
}
