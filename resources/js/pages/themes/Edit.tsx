import { router, useForm } from '@inertiajs/react';
import { LayoutDashboard, Users } from 'lucide-react';
import { useEffect, useId, useRef, type CSSProperties, type FormEvent } from 'react';
import { Badge } from '@/components/badge';
import { Button, LinkButton } from '@/components/button';
import { control, InputField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { cn } from '@/lib/utils';
import type { Option } from '@/types';

type Colors = Record<'accent' | 'sidebar', string>;

interface EditThemeProps {
    company: Option;
    values: Record<keyof Colors, string | null>;
    defaults: Colors;
    preview: Record<'light' | 'dark', Record<string, string>>;
}

export default function EditTheme({ company, values, defaults, preview }: EditThemeProps) {
    const form = useForm<Colors>({ accent: values.accent ?? '', sidebar: values.sidebar ?? '' });
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);

    const change = (colors: Colors) => {
        form.setData(colors);
        clearTimeout(timer.current);
        timer.current = setTimeout(
            () =>
                router.reload({
                    only: ['preview'],
                    preserveUrl: true,
                    data: { accent: colors.accent || defaults.accent, sidebar: colors.sidebar || defaults.sidebar },
                }),
            200,
        );
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put(`/themes/${company.id}`, { preserveScroll: true });
    };

    return (
        <>
            <PageHeader title={`Theme of ${company.name}`} />
            <div className="grid items-start gap-4 lg:grid-cols-[320px_minmax(0,1fr)]">
                <Panel title="Colors">
                    <form onSubmit={submit} className="flex flex-col gap-4" noValidate>
                        <ColorField
                            label="Main color"
                            hint="Buttons, links and the open menu entry."
                            value={form.data.accent}
                            fallback={defaults.accent}
                            onChange={(accent) => change({ ...form.data, accent })}
                            error={form.errors.accent}
                        />
                        <ColorField
                            label="Menu color"
                            hint="The background of the menu."
                            value={form.data.sidebar}
                            fallback={defaults.sidebar}
                            onChange={(sidebar) => change({ ...form.data, sidebar })}
                            error={form.errors.sidebar}
                        />
                        <p className="text-[12px] text-muted">
                            A color that would make text hard to read is made a little darker or lighter.
                        </p>
                        <div className="flex flex-wrap gap-2">
                            <Button type="submit" loading={form.processing}>
                                Save theme
                            </Button>
                            <Button
                                variant="secondary"
                                disabled={!form.data.accent && !form.data.sidebar}
                                onClick={() => change({ accent: '', sidebar: '' })}
                            >
                                Use default colors
                            </Button>
                            <LinkButton variant="ghost" href="/themes">
                                Back to themes
                            </LinkButton>
                        </div>
                    </form>
                </Panel>
                <Panel title="Preview">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Preview mode="light" colors={preview.light} />
                        <Preview mode="dark" colors={preview.dark} />
                    </div>
                </Panel>
            </div>
        </>
    );
}

interface ColorFieldProps {
    label: string;
    hint: string;
    value: string;
    fallback: string;
    onChange: (value: string) => void;
    error?: string;
}

function ColorField({ label, hint, value, fallback, onChange, error }: ColorFieldProps) {
    const id = useId();
    const valid = /^#[0-9a-f]{6}$/i.test(value);

    return (
        <div className="flex items-start gap-2">
            <input
                id={id}
                type="color"
                aria-label={`Pick the ${label.toLowerCase()}`}
                value={valid ? value : fallback}
                onChange={(event) => onChange(event.target.value)}
                className={cn(control, 'mt-[22px] h-8 w-11 shrink-0 cursor-pointer p-1 max-sm:h-10')}
            />
            <InputField
                label={label}
                className="flex-1"
                hint={hint}
                placeholder={`Default (${fallback})`}
                spellCheck={false}
                value={value}
                onChange={(event) => onChange(event.target.value.trim())}
                error={error}
            />
        </div>
    );
}

/** Both modes side by side, whichever one the page itself is in. */
function Preview({ mode, colors }: { mode: 'light' | 'dark'; colors: Record<string, string> }) {
    return (
        <figure>
            <figcaption className="mb-1.5 text-[12px] font-medium capitalize">{mode}</figcaption>
            <div
                className={cn(mode, 'flex overflow-hidden rounded-md border border-line bg-canvas text-ink')}
                style={colors as CSSProperties}
                aria-hidden
            >
                <div className="flex w-28 shrink-0 flex-col gap-0.5 bg-side p-2 text-[12px] text-side-ink">
                    <span className="flex items-center gap-2 rounded bg-side-active px-2 py-1 font-medium text-white">
                        <LayoutDashboard className="size-3.5" /> Open
                    </span>
                    <span className="flex items-center gap-2 px-2 py-1">
                        <Users className="size-3.5" /> Users
                    </span>
                </div>
                <div className="flex min-w-0 flex-1 flex-col items-start gap-3 bg-surface p-3 text-[13px]">
                    <p>
                        Text with a <span className="text-accent underline">link</span>
                    </p>
                    <Badge tone="success">Active</Badge>
                    <span className="inline-flex h-8 items-center rounded-md bg-accent px-3 text-[13px] font-medium text-accent-ink">
                        Button
                    </span>
                </div>
            </div>
        </figure>
    );
}
