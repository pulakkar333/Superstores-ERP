import { useEffect } from 'react';

/** Follows the company's colors without a full page load, such as after signing in. */
export function useCompanyTheme(css = '') {
    useEffect(() => {
        const sheet = document.getElementById('company-theme');
        if (sheet && sheet.textContent !== css) sheet.textContent = css;
    }, [css]);
}
