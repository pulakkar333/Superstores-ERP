import { router } from '@inertiajs/react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useState } from 'react';
import { useForm, type FieldValues, type Path } from 'react-hook-form';
import type { z } from 'zod';

/** A large form: checked in the browser first, then sent through Inertia, whose errors land on the same fields. */
export function useServerForm<Values extends FieldValues>(schema: z.ZodType<Values, Values>, values: Values) {
    const form = useForm<Values>({ resolver: zodResolver(schema), values });
    const [processing, setProcessing] = useState(false);

    const submit = (method: 'post' | 'put', url: string) =>
        form.handleSubmit((data) =>
            router[method](url, data, {
                preserveScroll: true,
                onStart: () => setProcessing(true),
                onFinish: () => setProcessing(false),
                onError: (errors) => {
                    for (const [name, message] of Object.entries(errors)) {
                        const field = name.split('.')[0];
                        if (field in values) form.setError(field as Path<Values>, { message });
                    }
                },
            }),
        );

    return { ...form, processing, submit };
}
