import { router, useForm, usePage } from '@inertiajs/react';
import { Ban, Check, Copy, KeyRound } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { Button, IconButton } from '@/components/button';
import { ConfirmDialog, Dialog } from '@/components/dialog';
import { Checkbox, InputField, TextareaField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { describeState, PaymentHistory, SubscriptionBadge, type Payment } from '@/components/subscription';
import type { ListQuery } from '@/hooks/use-list-query';
import type { Option, Paginator, SubscriptionState } from '@/types';

interface EditSubscriptionProps {
    company: Option;
    state: SubscriptionState;
    billing: { enabled: boolean; trial_ends_on: string | null };
    next: { starts_on: string; ends_on: string };
    payments: Paginator<Payment>;
    query: ListQuery;
}

export default function EditSubscription({ company, state, billing, next, payments, query }: EditSubscriptionProps) {
    const [open, setOpen] = useState<{ kind: 'void' | 'token'; payment: Payment } | null>(null);
    const [processing, setProcessing] = useState(false);
    const path = `/subscriptions/${company.id}`;
    const visit = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            setOpen(null);
        },
    };

    return (
        <>
            <PageHeader title={`Subscription of ${company.name}`} description={describeState(state)} />
            <div className="grid items-start gap-4 lg:grid-cols-2">
                <BillingPanel path={path} billing={billing} state={state} />
                <PaymentPanel
                    key={`${next.starts_on}-${payments.total}`}
                    path={path}
                    next={next}
                    plan={payments.data[0]}
                />
            </div>
            <h2 className="mt-2 text-[15px] font-semibold">Payment history</h2>
            <PaymentHistory
                payments={payments}
                query={query}
                hint="Record the first one above."
                actions={(payment) => (
                    <>
                        {payment.status === 'pending' && (
                            <IconButton label="Issue a new token" onClick={() => setOpen({ kind: 'token', payment })}>
                                <KeyRound className="size-4" />
                            </IconButton>
                        )}
                        {payment.status !== 'void' && (
                            <IconButton label="Void this payment" onClick={() => setOpen({ kind: 'void', payment })}>
                                <Ban className="size-4" />
                            </IconButton>
                        )}
                    </>
                )}
            />

            <ConfirmDialog
                open={open?.kind === 'void'}
                onClose={() => setOpen(null)}
                title="Void this payment?"
                description="It stays in the history but no longer counts, so the company may become read-only. This can't be undone."
                confirmLabel="Void payment"
                danger
                processing={processing}
                onConfirm={() => router.delete(`${path}/payments/${open?.payment.id}`, visit)}
            />
            <ConfirmDialog
                open={open?.kind === 'token'}
                onClose={() => setOpen(null)}
                title="Issue a new token?"
                description="The old token stops working right away."
                confirmLabel="Issue new token"
                processing={processing}
                onConfirm={() => router.post(`${path}/payments/${open?.payment.id}/token`, {}, visit)}
            />
            <TokenDialog company={company} />
        </>
    );
}

function BillingPanel({
    path,
    billing,
    state,
}: {
    path: string;
    billing: EditSubscriptionProps['billing'];
    state: SubscriptionState;
}) {
    const form = useForm({ enabled: billing.enabled, trial_ends_on: billing.trial_ends_on ?? '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put(path, { preserveScroll: true });
    };

    return (
        <Panel title="Billing" actions={<SubscriptionBadge state={state} />}>
            <form onSubmit={submit} className="flex flex-col gap-4" noValidate>
                <Checkbox
                    label="Bill this company"
                    hint="Without billing it's never limited. With billing it needs a trial or a payment, or it's read-only."
                    checked={form.data.enabled}
                    onChange={(event) => form.setData('enabled', event.target.checked)}
                />
                <InputField
                    label="Last day of the trial"
                    type="date"
                    className="max-w-56"
                    hint="Leave empty for no trial."
                    value={form.data.trial_ends_on}
                    onChange={(event) => form.setData('trial_ends_on', event.target.value)}
                    error={form.errors.trial_ends_on}
                />
                <div>
                    <Button type="submit" loading={form.processing}>
                        Save billing
                    </Button>
                </div>
            </form>
        </Panel>
    );
}

function PaymentPanel({ path, next, plan }: { path: string; next: EditSubscriptionProps['next']; plan?: Payment }) {
    const form = useForm({
        plan: plan?.plan ?? '',
        amount: plan ? String(plan.amount) : '',
        starts_on: next.starts_on,
        ends_on: next.ends_on,
        note: '',
        with_token: false,
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post(`${path}/payments`, { preserveScroll: true });
    };

    return (
        <Panel title="Record a payment">
            <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2" noValidate>
                <InputField
                    label="Plan"
                    required
                    hint="Any name, such as Standard."
                    value={form.data.plan}
                    onChange={(event) => form.setData('plan', event.target.value)}
                    error={form.errors.plan}
                />
                <InputField
                    label="Amount (BDT)"
                    required
                    inputMode="decimal"
                    value={form.data.amount}
                    onChange={(event) => form.setData('amount', event.target.value)}
                    error={form.errors.amount}
                />
                <InputField
                    label="First day"
                    required
                    type="date"
                    value={form.data.starts_on}
                    onChange={(event) => form.setData('starts_on', event.target.value)}
                    error={form.errors.starts_on}
                />
                <InputField
                    label="Last day"
                    required
                    type="date"
                    value={form.data.ends_on}
                    onChange={(event) => form.setData('ends_on', event.target.value)}
                    error={form.errors.ends_on}
                />
                <TextareaField
                    label="Note"
                    className="sm:col-span-2"
                    hint="The company sees this too."
                    rows={2}
                    value={form.data.note}
                    onChange={(event) => form.setData('note', event.target.value)}
                    error={form.errors.note}
                />
                <Checkbox
                    className="sm:col-span-2"
                    label="Hold it back until the company enters a token"
                    hint="You get a one-time token to pass on. The payment counts once their admin enters it."
                    checked={form.data.with_token}
                    onChange={(event) => form.setData('with_token', event.target.checked)}
                />
                <div className="sm:col-span-2">
                    <Button type="submit" loading={form.processing}>
                        {form.data.with_token ? 'Record and issue token' : 'Record payment'}
                    </Button>
                </div>
            </form>
        </Panel>
    );
}

function TokenDialog({ company }: { company: Option }) {
    const { token } = usePage().flash;
    const [closed, setClosed] = useState<string>();
    const [copied, setCopied] = useState<string>();
    const open = Boolean(token) && token !== closed;

    return (
        <Dialog
            open={open}
            onClose={() => setClosed(token)}
            title="Access token"
            description={`Pass this on to the admin of ${company.name}, who enters it on the Subscription page. It works once, and you can't see it again after closing this.`}
            footer={<Button onClick={() => setClosed(token)}>Done</Button>}
        >
            <div className="flex flex-wrap items-center gap-3">
                <code className="min-w-0 flex-1 rounded-md border border-line bg-raised px-3 py-2 font-mono text-[15px] break-all">
                    {token}
                </code>
                <Button
                    variant="secondary"
                    onClick={() => {
                        if (token) void navigator.clipboard.writeText(token).then(() => setCopied(token));
                    }}
                >
                    {copied === token ? (
                        <Check className="size-4" aria-hidden />
                    ) : (
                        <Copy className="size-4" aria-hidden />
                    )}
                    {copied === token ? 'Copied' : 'Copy'}
                </Button>
            </div>
        </Dialog>
    );
}
