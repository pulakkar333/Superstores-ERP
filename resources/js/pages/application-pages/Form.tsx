import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Badge } from '@/components/badge';
import { Button, LinkButton } from '@/components/button';
import { PageHeader, Panel } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import type { ElementKind } from '@/lib/levels';
import { modes, type Mode } from '@/lib/modes';
import { cn } from '@/lib/utils';

interface ApplicationPageProps {
    page: {
        id: number;
        title: string;
        route: string;
        section: string;
        mode: Mode;
        isLocked: boolean;
        isKnown: boolean;
    };
    actions: string[];
    elements: { name: string; label: string; kind: ElementKind; in: string }[];
    companies: string[];
}

const choices: Mode[] = ['controlled', 'always', 'super'];

export default function ApplicationPage({ page, actions, elements, companies }: ApplicationPageProps) {
    const form = useForm({ mode: page.mode });
    const fixed = page.isLocked || !page.isKnown;
    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put(`/application-pages/${page.id}`, { preserveScroll: true });
    };

    return (
        <>
            <PageHeader title={page.title} description={`${page.section} · ${page.route}`} />
            {fixed && (
                <ReadOnlyNotice>
                    {page.isKnown
                        ? "The code fixes who this page is for, so it can't be changed here."
                        : 'This page is no longer in the code.'}
                </ReadOnlyNotice>
            )}
            <div className="grid items-start gap-4 lg:grid-cols-2">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    <Panel title="Who it is for">
                        <fieldset className="flex flex-col gap-2">
                            <legend className="sr-only">Who {page.title} is for</legend>
                            {(fixed ? [page.mode] : choices).map((mode) => (
                                <label
                                    key={mode}
                                    className={cn(
                                        'flex cursor-pointer items-start gap-3 rounded-md border px-3 py-2',
                                        form.data.mode === mode ? 'border-accent bg-accent-soft' : 'border-line',
                                    )}
                                >
                                    <input
                                        type="radio"
                                        name="mode"
                                        value={mode}
                                        checked={form.data.mode === mode}
                                        disabled={fixed}
                                        onChange={() => form.setData('mode', mode)}
                                        className="mt-0.5 size-4 accent-accent"
                                    />
                                    <span>
                                        <span className="block text-[13px] font-medium">{modes[mode].label}</span>
                                        <span className="block text-[12px] text-muted">{modes[mode].hint}</span>
                                    </span>
                                </label>
                            ))}
                        </fieldset>
                        {form.errors.mode && <p className="mt-2 text-[12px] text-danger">{form.errors.mode}</p>}
                    </Panel>
                    <div className="flex flex-wrap items-center gap-2">
                        {!fixed && (
                            <Button type="submit" loading={form.processing} disabled={!form.isDirty}>
                                Save page
                            </Button>
                        )}
                        <LinkButton variant="secondary" href="/application-pages">
                            Back to pages
                        </LinkButton>
                    </div>
                </form>

                <div className="flex flex-col gap-4">
                    <Panel
                        title="Fields, sections and buttons"
                        description="What Page Access can restrict on this page."
                        flush
                    >
                        <ul className="text-[13px]">
                            {elements.map((element) => (
                                <li
                                    key={element.name}
                                    className={cn(
                                        'flex items-center justify-between gap-3 border-b border-line px-4 py-2 last:border-0',
                                        element.in && 'pl-8',
                                    )}
                                >
                                    {element.label}
                                    <Badge>{element.kind}</Badge>
                                </li>
                            ))}
                            {elements.length === 0 && <li className="px-4 py-3 text-muted">None.</li>}
                        </ul>
                    </Panel>
                    <Panel title="Actions that follow this page">
                        {actions.length === 0 && <p className="text-[13px] text-muted">None.</p>}
                        <ul className="flex flex-wrap gap-1.5">
                            {actions.map((route) => (
                                <li key={route}>
                                    <code className="rounded bg-raised px-1.5 py-0.5 text-[12px] text-muted">
                                        {route}
                                    </code>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                    {page.mode === 'controlled' && (
                        <Panel title="Companies that may use it">
                            <p className="text-[13px] text-muted">
                                {companies.length ? companies.join(', ') : 'No company yet.'}
                            </p>
                        </Panel>
                    )}
                </div>
            </div>
        </>
    );
}
