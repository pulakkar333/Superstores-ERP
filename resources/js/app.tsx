import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import AdminLayout from '@/layouts/admin-layout';
import AuthLayout from '@/layouts/auth-layout';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#159b50',
    },
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error') return undefined;

        return name.startsWith('auth/') ? AuthLayout : AdminLayout;
    },
});
