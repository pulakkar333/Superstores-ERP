import { router, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import { Button } from '@/components/button';
import { Dialog } from '@/components/dialog';
import { SelectField } from '@/components/field';
import { Skeleton } from '@/components/states';

interface CompanyDialogProps {
    open: boolean;
    onClose: () => void;
    title: string;
    description: ReactNode;
    label: string;
    confirmLabel: string;
    /** The company that can't be chosen. */
    except: number;
    /** Receives a POST with the chosen company_id. */
    url: string;
}

/** Asks a Super Admin for another company, to copy something from it or to it. */
export function CompanyDialog({ open, onClose, except, url, label, confirmLabel, ...dialog }: CompanyDialogProps) {
    const { allCompanies: companies, errors } = usePage().props;
    const [chosen, setChosen] = useState('');
    const [processing, setProcessing] = useState(false);

    useEffect(() => {
        if (open) router.reload({ only: ['allCompanies'] });
    }, [open]);

    const confirm = () =>
        router.post(
            url,
            { company_id: Number(chosen) },
            {
                preserveScroll: true,
                onStart: () => setProcessing(true),
                onFinish: () => setProcessing(false),
                onSuccess: () => {
                    setChosen('');
                    onClose();
                },
            },
        );

    return (
        <Dialog
            {...dialog}
            open={open}
            onClose={onClose}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button onClick={confirm} loading={processing} disabled={!chosen}>
                        {confirmLabel}
                    </Button>
                </>
            }
        >
            {companies ? (
                <SelectField
                    label={label}
                    required
                    value={chosen}
                    onChange={(event) => setChosen(event.target.value)}
                    error={errors.company_id}
                >
                    <option value="">Choose a company</option>
                    {companies
                        .filter((company) => company.id !== except)
                        .map((company) => (
                            <option key={company.id} value={company.id}>
                                {company.name}
                            </option>
                        ))}
                </SelectField>
            ) : (
                <Skeleton rows={1} />
            )}
        </Dialog>
    );
}
