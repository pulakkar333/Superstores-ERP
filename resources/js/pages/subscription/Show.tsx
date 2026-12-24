import { useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button } from '@/components/button';
import { InputField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { EmptyState, ReadOnlyNotice } from '@/components/states';
import { describeState, PaymentHistory, SubscriptionBadge, type Payment } from '@/components/subscription';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import type { ListQuery } from '@/hooks/use-list-query';
import type { Paginator, SubscriptionState } from '@/types';

interface SubscriptionProps {
    company: { name: string; isSystem: boolean };
    state: SubscriptionState;
    payments: Paginator<Payment>;
    query: ListQuery;
}

export default function Subscription({ company, state, payments, query }: SubscriptionProps) {
    const { auth } = usePage().props;
    const access = useAccess();

    if (company.isSystem) {
        return (
            <>
                <PageHeader title="Subscription" />
                <EmptyState title={`${company.name} isn't billed`}>
                    {auth?.isSuperAdmin && 'Choose a company in the header to see its subscription.'}
                </EmptyState>
            </>
        );
    }

    return (
        <>
            <PageHeader title="Subscription" description={company.name} />
            {!access.canEdit && <ReadOnlyNotice />}
            <div className="grid items-start gap-4 lg:grid-cols-2">
                <Panel title="Now" actions={<SubscriptionBadge state={state} />}>
                    <p className="text-[14px]">{describeState(state)}</p>
                </Panel>
                {access.canEdit && <TokenPanel />}
            </div>
            <h2 className="mt-2 text-[15px] font-semibold">Payment history</h2>
            <PaymentHistory payments={payments} query={query} hint="Payments show here once they are recorded." />
        </>
    );
}

function TokenPanel() {
    const companyUrl = useCompanyUrl();
    const form = useForm({ token: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post(companyUrl('/subscription/token'), { preserveScroll: true, onSuccess: () => form.reset() });
    };

    return (
        <Panel title="Enter an access token">
            <form onSubmit={submit} className="flex flex-col gap-4" noValidate>
                <InputField
                    label="Token"
                    required
                    hint="You get one after paying. It works once."
                    placeholder="XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XX"
                    autoComplete="off"
                    autoCapitalize="characters"
                    spellCheck={false}
                    value={form.data.token}
                    onChange={(event) => form.setData('token', event.target.value)}
                    error={form.errors.token}
                />
                <div>
                    <Button type="submit" loading={form.processing}>
                        Activate
                    </Button>
                </div>
            </form>
        </Panel>
    );
}
