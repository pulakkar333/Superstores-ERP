export interface Entry {
    label: string;
    icon: string;
    /** The route of the page it opens, or "" for a heading. */
    page: string;
    children: Entry[] | null;
}

/** An entry with a key, so its row keeps its identity while it moves. */
export interface Node extends Omit<Entry, 'children'> {
    key: string;
    children: Node[];
}

export type Direction = 'up' | 'down' | 'in' | 'out';

export const maxDepth = 3;

let lastKey = 0;

export function newNode(entry: Entry): Node {
    return { ...entry, key: `entry-${++lastKey}`, children: (entry.children ?? []).map(newNode) };
}

export function toEntries(nodes: Node[]): Entry[] {
    return nodes.map(({ label, icon, page, children }) => ({ label, icon, page, children: toEntries(children) }));
}

export function pagesIn(nodes: Node[]): string[] {
    return nodes.flatMap((node) => [node.page, ...pagesIn(node.children)]).filter(Boolean);
}

/** Changes the list that holds the entry, wherever it is in the tree. */
function changeList(nodes: Node[], key: string, change: (list: Node[], index: number) => Node[]): Node[] {
    const index = nodes.findIndex((node) => node.key === key);
    if (index >= 0) return change(nodes, index);

    return nodes.map((node) => ({ ...node, children: changeList(node.children, key, change) }));
}

export function update(nodes: Node[], key: string, values: Partial<Node>) {
    return changeList(nodes, key, (list, index) =>
        list.map((node, at) => (at === index ? { ...node, ...values } : node)),
    );
}

export function remove(nodes: Node[], key: string) {
    return changeList(nodes, key, (list, index) => list.filter((_, at) => at !== index));
}

function height(node: Node): number {
    return 1 + Math.max(0, ...node.children.map(height));
}

/** Says which moves are possible for the entry at an index of a list. */
export function moves(list: Node[], index: number, depth: number): Record<Direction, boolean> {
    const above = list[index - 1];

    return {
        up: index > 0,
        down: index < list.length - 1,
        in: above !== undefined && above.page === '' && depth + height(list[index]) <= maxDepth,
        out: depth > 1,
    };
}

export function move(nodes: Node[], key: string, direction: Direction): Node[] {
    if (direction === 'out') return moveOut(nodes, key);

    return changeList(nodes, key, (list, index) => {
        const node = list[index];
        const rest = list.filter((_, at) => at !== index);
        if (direction === 'in') {
            return rest.map((other, at) =>
                at === index - 1 ? { ...other, children: [...other.children, node] } : other,
            );
        }

        return rest.toSpliced(direction === 'up' ? index - 1 : index + 1, 0, node);
    });
}

function moveOut(nodes: Node[], key: string): Node[] {
    return nodes.flatMap((node) => {
        const child = node.children.find((entry) => entry.key === key);
        if (!child) return [{ ...node, children: moveOut(node.children, key) }];

        return [{ ...node, children: node.children.filter((entry) => entry !== child) }, child];
    });
}
