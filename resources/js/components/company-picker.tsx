import { router, usePage } from '@inertiajs/react';
import { Building2, ChevronDown } from 'lucide-react';
import { useState } from 'react';
import { Dropdown, dropdownItem } from '@/components/dropdown';
import { control } from '@/components/field';
import { Skeleton } from '@/components/states';
import { cn } from '@/lib/utils';
import type { Auth, Option } from '@/types';

/** Lets a Super Admin work in one company, or see all of them. The choice lives in the URL. */
export function CompanyPicker({ auth }: { auth: Auth }) {
    return (
        <Dropdown
            label={auth.chosenCompany ? `Company: ${auth.company.name}. Choose another` : 'Choose a company'}
            className="left-0 w-72 max-w-[calc(100vw-1.5rem)]"
            triggerClassName="font-medium min-w-0"
            onOpen={() => router.reload({ only: ['allCompanies'] })}
            trigger={
                <>
                    <Building2 className="size-4 shrink-0 text-muted" aria-hidden />
                    <span className="truncate">{auth.chosenCompany ? auth.company.name : 'All companies'}</span>
                    <ChevronDown className="size-3.5 shrink-0 text-muted" aria-hidden />
                </>
            }
        >
            {(close) => <Companies chosen={auth.chosenCompany} close={close} />}
        </Dropdown>
    );
}

function Companies({ chosen, close }: { chosen: string; close: () => void }) {
    const companies = usePage().props.allCompanies;
    const [search, setSearch] = useState('');

    if (!companies) return <Skeleton rows={3} />;

    const found = companies.filter((company) => company.name.toLowerCase().includes(search.trim().toLowerCase()));
    const choose = (company: Option | null) => {
        close();
        const root = `/${window.location.pathname.split('/')[1]}`;
        router.get(root, company ? { company: company.id } : {});
    };

    return (
        <>
            <input
                type="search"
                aria-label="Find a company"
                placeholder="Find a company"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                className={cn(control, 'mb-1 h-8 max-sm:h-10')}
                autoFocus
            />
            <div className="max-h-72 overflow-y-auto">
                {!search && (
                    <button type="button" className={dropdownItem} aria-current={!chosen} onClick={() => choose(null)}>
                        All companies
                    </button>
                )}
                {found.map((company) => (
                    <button
                        key={company.id}
                        type="button"
                        className={dropdownItem}
                        aria-current={String(company.id) === chosen}
                        onClick={() => choose(company)}
                    >
                        <span className="truncate">{company.name}</span>
                    </button>
                ))}
                {found.length === 0 && <p className="px-2 py-3 text-[13px] text-muted">No company has that name.</p>}
            </div>
        </>
    );
}
