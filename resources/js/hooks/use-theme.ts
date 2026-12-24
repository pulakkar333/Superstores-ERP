import { useEffect } from 'react';
import type { ThemeMode } from '@/types';

export function useTheme(mode: ThemeMode) {
    useEffect(() => {
        const system = matchMedia('(prefers-color-scheme: dark)');
        const apply = () => {
            const dark = mode === 'dark' || (mode === 'system' && system.matches);
            document.documentElement.classList.toggle('dark', dark);
        };

        apply();
        system.addEventListener('change', apply);

        return () => system.removeEventListener('change', apply);
    }, [mode]);
}
