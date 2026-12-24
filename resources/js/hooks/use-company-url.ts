import { usePage } from '@inertiajs/react';

/** Keeps a Super Admin in the company they chose as they move between pages. */
export function useCompanyUrl() {
    const chosen = usePage().props.auth?.chosenCompany;

    return (url: string) => {
        if (!chosen || /[?&]company=/.test(url)) return url;

        return `${url}${url.includes('?') ? '&' : '?'}company=${chosen}`;
    };
}
