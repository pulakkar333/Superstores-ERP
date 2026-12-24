import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button, LinkButton } from '@/components/button';
import { Checkbox } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import type { Option } from '@/types';

interface PageOption extends Option {
    section: string;
}

interface CompanyPagesFormProps {
    company: Option;
    pages: PageOption[];
    enabled: number[];
}

export default function CompanyPagesForm({ company, pages, enabled }: CompanyPagesFormProps) {
    const form = useForm({ page_ids: enabled });
    const chosen = form.data.page_ids;
    const sections = [...new Set(pages.map((page) => page.section))];
    const taken = pages.filter((page) => enabled.includes(page.id) && !chosen.includes(page.id));

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put(`/company-pages/${company.id}`, { preserveScroll: true });
    };
    const toggle = (ids: number[], on: boolean) =>
        form.setData('page_ids', [...chosen.filter((id) => !ids.includes(id)), ...(on ? ids : [])]);

    return (
        <>
            <PageHeader title="Pages it may use" description={company.name} />
            <form onSubmit={submit} className="flex max-w-3xl flex-col gap-4">
                {sections.map((section) => {
                    const members = pages.filter((page) => page.section === section);
                    const ids = members.map((page) => page.id);
                    const all = ids.every((id) => chosen.includes(id));

                    return (
                        <Panel
                            key={section}
                            title={section}
                            actions={
                                <Button variant="ghost" onClick={() => toggle(ids, !all)}>
                                    {all ? 'Clear all' : 'Select all'}
                                </Button>
                            }
                        >
                            <div className="grid gap-2 sm:grid-cols-2">
                                {members.map((page) => (
                                    <Checkbox
                                        key={page.id}
                                        label={page.name}
                                        checked={chosen.includes(page.id)}
                                        onChange={(event) => toggle([page.id], event.target.checked)}
                                    />
                                ))}
                            </div>
                        </Panel>
                    );
                })}
                {taken.length > 0 && (
                    <p className="text-[13px] text-warning" role="status">
                        Everyone in the company loses {taken.map((page) => page.name).join(', ')} on their next click.
                        The access of its roles is kept and comes back if you enable the page again.
                    </p>
                )}
                {form.errors.page_ids && <p className="text-[13px] text-danger">{form.errors.page_ids}</p>}
                <div className="flex flex-wrap items-center gap-2">
                    <Button type="submit" loading={form.processing}>
                        Save pages
                    </Button>
                    <LinkButton variant="secondary" href="/company-pages">
                        Back to companies
                    </LinkButton>
                </div>
            </form>
        </>
    );
}
