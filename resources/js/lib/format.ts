import { formatDistanceStrict, parseISO } from 'date-fns';

/** Shows a moment in the company's timezone, whatever the browser's is. */
export function formatDateTime(value: string | null, timeZone: string) {
    if (!value) return '—';

    return new Intl.DateTimeFormat('en-GB', {
        timeZone,
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    }).format(new Date(value));
}

/** Shows a calendar date, which has no timezone. */
export function formatDate(value: string | null) {
    if (!value) return '—';

    return new Intl.DateTimeFormat('en-GB', { day: '2-digit', month: 'short', year: 'numeric' }).format(
        parseISO(value.slice(0, 10)),
    );
}

const taka = new Intl.NumberFormat('en-BD', { style: 'currency', currency: 'BDT' });

export function formatMoney(amount: string | number) {
    return taka.format(Number(amount));
}

export function formatAgo(value: string | null) {
    return value ? formatDistanceStrict(new Date(value), new Date(), { addSuffix: true }) : 'Never';
}
