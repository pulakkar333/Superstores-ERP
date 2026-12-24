import { router, usePage } from '@inertiajs/react';
import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/badge';
import { Button, IconButton, LinkButton } from '@/components/button';
import { CompanyDialog } from '@/components/company-dialog';
import { ConfirmDialog } from '@/components/dialog';
import { control } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { EmptyState, Notice } from '@/components/states';
import { iconFor, icons } from '@/lib/icons';
import {
    move,
    moves,
    newNode,
    pagesIn,
    remove,
    toEntries,
    update,
    type Direction,
    type Entry,
    type Node,
} from '@/lib/menu-tree';
import { cn } from '@/lib/utils';
import type { Option } from '@/types';

interface PageOption {
    route: string;
    title: string;
    section: string;
    icon: string;
    usable: boolean;
}

interface NavigationFormProps {
    company: Option;
    entries: Entry[];
    isCustom: boolean;
    pages: PageOption[];
}

export default function NavigationForm({ company, entries, isCustom, pages }: NavigationFormProps) {
    const { errors } = usePage().props;
    const [saved, setSaved] = useState(entries);
    const [nodes, setNodes] = useState(() => entries.map(newNode));
    const [dialog, setDialog] = useState<'copy' | 'reset' | null>(null);
    const [processing, setProcessing] = useState(false);

    if (saved !== entries) {
        setSaved(entries);
        setNodes(entries.map(newNode));
    }

    const path = `/navigation/${company.id}`;
    const used = pagesIn(nodes);
    const unused = pages.filter((page) => !used.includes(page.route));
    const options = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            setDialog(null);
        },
    };
    const add = (entry: Entry) => setNodes([...nodes, newNode(entry)]);
    const save = () => router.put(path, { entries: toEntries(nodes) as never }, options);

    return (
        <>
            <PageHeader
                title="Navigation"
                description={company.name}
                actions={
                    <>
                        <Button variant="secondary" onClick={() => setDialog('copy')}>
                            Copy from a company
                        </Button>
                        {isCustom && (
                            <Button variant="secondary" onClick={() => setDialog('reset')}>
                                Use the default menu
                            </Button>
                        )}
                    </>
                }
            />
            {!isCustom && (
                <p className="text-[13px] text-muted">
                    This company has the default menu, which gains new pages by itself. Once you save changes here, you
                    add new pages yourself.
                </p>
            )}
            {errors.entries && <Notice tone="danger">{errors.entries}</Notice>}

            <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
                <Panel
                    title="Menu"
                    description="A heading groups the entries under it. It's hidden while someone can't open any of them."
                    flush
                >
                    {nodes.length === 0 ? (
                        <EmptyState title="The menu is empty">Add a heading or a page.</EmptyState>
                    ) : (
                        <Entries
                            nodes={nodes}
                            depth={1}
                            pages={pages}
                            onChange={(key, values) => setNodes(update(nodes, key, values))}
                            onMove={(key, direction) => setNodes(move(nodes, key, direction))}
                            onRemove={(key) => setNodes(remove(nodes, key))}
                        />
                    )}
                    <div className="flex flex-wrap items-center gap-2 border-t border-line px-4 py-3">
                        <Button onClick={save} loading={processing && dialog === null}>
                            Save menu
                        </Button>
                        <LinkButton variant="secondary" href="/navigation">
                            Back to companies
                        </LinkButton>
                    </div>
                </Panel>

                <Panel title="Add to the menu">
                    <Button
                        variant="secondary"
                        className="w-full"
                        onClick={() => add({ label: 'New heading', icon: '', page: '', children: [] })}
                    >
                        <Plus className="size-4" aria-hidden />
                        Heading
                    </Button>
                    <h3 className="mt-4 mb-1 text-[12px] font-medium text-muted">Pages not in the menu</h3>
                    {unused.length === 0 && <p className="text-[13px] text-muted">Every page is in the menu.</p>}
                    <ul>
                        {unused.map((page) => (
                            <li key={page.route}>
                                <button
                                    type="button"
                                    className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[13px] hover:bg-raised max-sm:py-2.5"
                                    onClick={() =>
                                        add({ label: page.title, icon: page.icon, page: page.route, children: [] })
                                    }
                                >
                                    <Plus className="size-3.5 shrink-0 text-muted" aria-hidden />
                                    <span className="min-w-0 flex-1 truncate">{page.title}</span>
                                    {!page.usable && <Badge>Not enabled</Badge>}
                                </button>
                            </li>
                        ))}
                    </ul>
                </Panel>
            </div>

            <CompanyDialog
                open={dialog === 'copy'}
                onClose={() => setDialog(null)}
                title="Copy another company's menu"
                description={`It replaces the menu of ${company.name}.`}
                label="Copy from"
                confirmLabel="Copy menu"
                except={company.id}
                url={`${path}/copies`}
            />
            <ConfirmDialog
                open={dialog === 'reset'}
                onClose={() => setDialog(null)}
                title="Go back to the default menu?"
                description={`The menu you made for ${company.name} is deleted.`}
                confirmLabel="Use the default menu"
                danger
                processing={processing}
                onConfirm={() => router.delete(path, options)}
            />
        </>
    );
}

interface EntriesProps {
    nodes: Node[];
    depth: number;
    pages: PageOption[];
    onChange: (key: string, values: Partial<Node>) => void;
    onMove: (key: string, direction: Direction) => void;
    onRemove: (key: string) => void;
}

const directions: { direction: Direction; label: string; icon: typeof ArrowUp }[] = [
    { direction: 'up', label: 'Move up', icon: ArrowUp },
    { direction: 'down', label: 'Move down', icon: ArrowDown },
    { direction: 'out', label: 'Move out of its heading', icon: ArrowLeft },
    { direction: 'in', label: 'Move under the heading above', icon: ArrowRight },
];

const indents = ['pl-4', 'pl-8 sm:pl-10', 'pl-12 sm:pl-16'];

function Entries({ nodes, depth, ...rest }: EntriesProps) {
    return (
        <ul>
            {nodes.map((node, index) => {
                const possible = moves(nodes, index, depth);
                const page = rest.pages.find((option) => option.route === node.page);
                const Icon = iconFor(node.icon);

                return (
                    <li key={node.key}>
                        <div
                            className={cn(
                                'flex flex-wrap items-center gap-2 border-b border-line py-1.5 pr-3',
                                indents[depth - 1],
                                !node.page && 'bg-raised',
                            )}
                        >
                            {node.page && <Icon className="size-4 shrink-0 text-muted" aria-hidden />}
                            <input
                                aria-label={node.page ? `Name of the entry for ${page?.title ?? node.page}` : 'Heading'}
                                value={node.label}
                                maxLength={60}
                                aria-invalid={node.label.trim() ? undefined : true}
                                onChange={(event) => rest.onChange(node.key, { label: event.target.value })}
                                className={cn(
                                    control,
                                    'h-8 min-w-36 flex-1 max-sm:h-10',
                                    !node.page && 'font-semibold',
                                )}
                            />
                            {node.page && (
                                <select
                                    aria-label={`Icon of ${node.label}`}
                                    value={node.icon}
                                    onChange={(event) => rest.onChange(node.key, { icon: event.target.value })}
                                    className={cn(control, 'h-8 w-36 max-sm:h-10')}
                                >
                                    <option value="">No icon</option>
                                    {Object.keys(icons).map((name) => (
                                        <option key={name} value={name}>
                                            {name.replaceAll('-', ' ')}
                                        </option>
                                    ))}
                                </select>
                            )}
                            {page && !page.usable && <Badge>Not enabled</Badge>}
                            <div className="ml-auto flex">
                                {directions.map(({ direction, label, icon: Arrow }) => (
                                    <IconButton
                                        key={direction}
                                        label={`${label}: ${node.label}`}
                                        disabled={!possible[direction]}
                                        onClick={() => rest.onMove(node.key, direction)}
                                    >
                                        <Arrow className="size-4" />
                                    </IconButton>
                                ))}
                                <IconButton label={`Remove ${node.label}`} onClick={() => rest.onRemove(node.key)}>
                                    <Trash2 className="size-4" />
                                </IconButton>
                            </div>
                        </div>
                        {node.children.length > 0 && <Entries nodes={node.children} depth={depth + 1} {...rest} />}
                    </li>
                );
            })}
        </ul>
    );
}
