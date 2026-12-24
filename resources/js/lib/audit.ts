const names: Record<string, string> = {
    'session.signed_in': 'Signed in',
    'session.signed_out': 'Signed out',
    'session.failed': 'Failed sign-in',
    'user.locked': 'Account locked',
    'payment.token_refused': 'Wrong payment token',
};

/** Turns a stored name such as "user.status_changed" into "User status changed". */
export function humanize(name: string) {
    if (names[name]) return names[name];

    const words = name.replaceAll(/[._]/g, ' ').trim();

    return words.charAt(0).toUpperCase() + words.slice(1);
}

/** Shows an old or new value, which may be a list or missing. */
export function displayValue(value: unknown): string {
    if (value === null || value === undefined || value === '') return '—';
    if (Array.isArray(value)) return value.length ? value.map(displayValue).join(', ') : '—';
    if (typeof value === 'boolean') return value ? 'Yes' : 'No';

    return typeof value === 'string' ? value : JSON.stringify(value);
}
