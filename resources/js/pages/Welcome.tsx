
import { useMemo, useState, type FormEvent } from 'react';

type Props = {
    laravelVersion: string;
};

type Product = {
    id: number;
    name: string;
    sku: string;
    category: string;
    price: number;
    stock: number;
    status: 'Active' | 'Inactive';
};

type Transaction = {
    invoice: string;
    customer: string;
    amount: number;
    status: 'Paid' | 'Pending';
};

const initialProducts: Product[] = [
    { id: 1, name: 'Miniket Rice', sku: 'GR-001', category: 'Rice & Grains', price: 72, stock: 8, status: 'Active' },
    { id: 2, name: 'Soybean Oil', sku: 'GR-014', category: 'Cooking Oil', price: 172, stock: 42, status: 'Active' },
    { id: 3, name: 'White Sugar', sku: 'GR-006', category: 'Essentials', price: 125, stock: 18, status: 'Active' },
    { id: 4, name: 'Fresh Milk', sku: 'DR-008', category: 'Dairy', price: 90, stock: 26, status: 'Active' },
];

const transactions: Transaction[] = [
    { invoice: 'INV-1048', customer: 'Rahim Ahmed', amount: 4850, status: 'Paid' },
    { invoice: 'INV-1047', customer: 'Nusrat Jahan', amount: 2350, status: 'Paid' },
    { invoice: 'INV-1046', customer: 'Karim Store', amount: 8200, status: 'Pending' },
];

const menuItems = [
    { name: 'Dashboard', icon: '⌂' },
    { name: 'Point of Sale', icon: '▣' },
    { name: 'Sales & Invoices', icon: '↗' },
    { name: 'Products', icon: '▤' },
    { name: 'Categories', icon: '▧' },
    { name: 'Inventory', icon: '▦' },
    { name: 'Purchases', icon: '⇄' },
    { name: 'Suppliers', icon: '♙' },
    { name: 'Customers', icon: '♧' },
    { name: 'Returns', icon: '↩' },
];

const formatCurrency = (amount: number) =>
    `৳${amount.toLocaleString('en-BD')}`;

export default function Welcome({ laravelVersion }: Props) {
    const [activePage, setActivePage] = useState('Dashboard');
    const [sidebarOpen, setSidebarOpen] = useState(false);
    const [desktopSidebarOpen, setDesktopSidebarOpen] = useState(true);
    const [products, setProducts] = useState<Product[]>(initialProducts);
    const [search, setSearch] = useState('');
    const [showAddForm, setShowAddForm] = useState(false);

    const [form, setForm] = useState({
        name: '',
        sku: '',
        category: '',
        price: '',
        stock: '',
    });

    const filteredProducts = useMemo(() => {
        const term = search.toLowerCase().trim();

        if (!term) return products;

        return products.filter((product) =>
            [product.name, product.sku, product.category].some(
                (value) => value.toLowerCase().includes(term)
            )
        );
    }, [products, search]);

    const activeProducts = products.filter(
        (product) => product.status === 'Active'
    ).length;

    const lowStockProducts = products.filter(
        (product) => product.stock <= 20
    ).length;

    const navigate = (page: string) => {
        setActivePage(page);
        setSidebarOpen(false);
        setShowAddForm(false);
        setSearch('');
    };

    const addProduct = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();

        if (
            !form.name.trim() ||
            !form.sku.trim() ||
            !form.category.trim() ||
            form.price === '' ||
            form.stock === ''
        ) {
            return;
        }

        const newProduct: Product = {
            id: Date.now(),
            name: form.name.trim(),
            sku: form.sku.trim(),
            category: form.category.trim(),
            price: Number(form.price),
            stock: Number(form.stock),
            status: 'Active',
        };

        setProducts((current) => [newProduct, ...current]);

        setForm({
            name: '',
            sku: '',
            category: '',
            price: '',
            stock: '',
        });

        setShowAddForm(false);
    };

    const dashboardCards = [
        {
            title: "Today's Sales",
            value: '৳48,250',
            subtitle: '+12.8% compared to previous period',
        },
        {
            title: 'Total Orders',
            value: '128',
            subtitle: '+8.2% compared to previous period',
        },
        {
            title: 'Gross Profit',
            value: '৳12,680',
            subtitle: '+6.4% compared to previous period',
        },
        {
            title: 'Inventory Value',
            value: '৳8,42,500',
            subtitle: 'Current stock valuation',
        },
        {
            title: 'Total Customers',
            value: '1,284',
            subtitle: 'Registered customers',
        },
        {
            title: 'Pending Purchases',
            value: '৳32,400',
            subtitle: 'Purchase payments pending',
        },
    ];

    return (
        <div className="min-h-screen bg-[#f5f7f5] text-[#26332c]">
            <div className="flex min-h-screen">

                {/* Sidebar */}
                <aside
                    className={`
                        fixed inset-y-0 left-0 z-40 flex w-[220px]
                        flex-col bg-[#101d17] text-white
                        transition-transform duration-200
                        lg:static lg:translate-x-0
                        ${sidebarOpen ? 'translate-x-0' : '-translate-x-full'}
                        ${desktopSidebarOpen ? 'lg:flex' : 'lg:hidden'}
                    `}
                >
                    <div className="flex h-[65px] items-center border-b border-white/10 px-5">
                        <span className="text-[25px] font-bold tracking-[3px]">
                            SAS
                        </span>
                    </div>

                    <div className="px-3 pt-5">
                        <p className="mb-3 px-3 text-[10px] font-semibold tracking-[1.5px] text-[#7d8c83]">
                            OPERATIONS
                        </p>

                        <nav className="space-y-1">
                            {menuItems.map((item) => (
                                <button
                                    key={item.name}
                                    type="button"
                                    onClick={() => navigate(item.name)}
                                    className={`
                                        flex w-full items-center gap-4
                                        rounded-md px-4 py-3 text-left
                                        text-[13px] transition-colors
                                        ${
                                            activePage === item.name
                                                ? 'bg-[#19783f] font-semibold text-white'
                                                : 'text-[#d0d8d2] hover:bg-white/10'
                                        }
                                    `}
                                >
                                    <span className="w-3 text-center text-[16px]">
                                        {item.icon}
                                    </span>
                                    <span>{item.name}</span>
                                </button>
                            ))}
                        </nav>
                    </div>
                </aside>

                {/* Mobile overlay */}
                {sidebarOpen && (
                    <button
                        type="button"
                        aria-label="Close sidebar"
                        onClick={() => setSidebarOpen(false)}
                        className="fixed inset-0 z-30 bg-black/40 lg:hidden"
                    />
                )}

                {/* Main content */}
                <main className="min-w-0 flex-1">

                    {/* Topbar */}
                    <header className="flex h-[64px] items-center justify-between border-b border-[#e7ebe7] bg-white px-5">
                        <div className="flex items-center gap-4">
                            <button
                                type="button"
                                onClick={() => {
                                    if (window.innerWidth >= 1024) {
                                        setDesktopSidebarOpen((value) => !value);
                                    } else {
                                        setSidebarOpen((value) => !value);
                                    }
                                }}
                                className="text-[24px] text-[#64736a] hover:text-[#168344]"
                                aria-label="Toggle sidebar"
                            >
                                ☰
                            </button>

                            <div className="text-[12px] text-[#7b877f]">
                                SAS <span className="mx-1">/</span>
                                <span className="font-medium text-[#344239]">
                                    {activePage}
                                </span>
                            </div>
                        </div>

                        <span className="rounded-full bg-[#218447] px-4 py-2 text-[11px] font-medium text-white">
                            POS System
                        </span>
                    </header>

                    <div className="mx-auto max-w-[1600px] p-5 md:p-7">

                        {/* Breadcrumb */}
                        <div className="mb-7 flex items-center gap-2 text-[11px] text-[#929b95]">
                            <span className="text-[#328452]">Home</span>
                            <span>/</span>
                            <span>{activePage}</span>
                        </div>

                        {/* Dashboard */}
                        {activePage === 'Dashboard' && (
                            <div>
                                {/* Dashboard heading */}
                                <div className="mb-7 flex flex-wrap items-center justify-between gap-4">
                                    <h1 className="text-[22px] font-bold text-[#26332c]">
                                        Good morning, Administrator
                                    </h1>

                                    <button
                                        type="button"
                                        onClick={() => navigate('Products')}
                                        className="rounded-md bg-[#159b50] px-5 py-3 text-[12px] font-semibold text-white transition hover:bg-[#117d40]"
                                    >
                                        Manage Products →
                                    </button>
                                </div>

                                {/* Four-column rectangle information boxes */}
                                <section>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
                                        {dashboardCards.map((card) => (
                                            <div
                                                key={card.title}
                                                className="flex min-h-[145px] flex-col items-center justify-center rounded-lg border border-[#e2e8e3] bg-white px-4 py-6 text-center"
                                            >
                                                <p className="text-[12px] font-medium text-[#818c84]">
                                                    {card.title}
                                                </p>

                                                <h3 className="mt-3 text-[27px] font-bold tracking-tight text-[#26332c]">
                                                    {card.value}
                                                </h3>

                                                <p className="mt-2 text-[10px] text-[#168348]">
                                                    {card.subtitle}
                                                </p>
                                            </div>
                                        ))}
                                    </div>
                                </section>

                                {/* Secondary information boxes */}
                                <div className="mt-5 grid grid-cols-1 gap-4 xl:grid-cols-2">

                                    {/* Product and stock */}
                                    <section className="rounded-lg border border-[#e2e8e3] bg-white p-6">
                                        <div className="mb-5 text-center">
                                            <h2 className="text-[15px] font-bold">
                                                Product & Stock
                                            </h2>
                                            <p className="mt-1 text-[11px] text-[#929b95]">
                                                Current product catalogue
                                            </p>
                                        </div>

                                        <div className="grid grid-cols-2 gap-3">
                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[26px] font-bold">
                                                    {products.length}
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Total Products
                                                </p>
                                            </div>

                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[26px] font-bold text-[#168348]">
                                                    {activeProducts}
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Active Products
                                                </p>
                                            </div>

                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[26px] font-bold text-[#c58a26]">
                                                    {lowStockProducts}
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Low Stock Items
                                                </p>
                                            </div>

                                            <div className="flex items-center justify-center rounded-md border border-[#e8eee9] bg-[#f8faf8] p-4">
                                                <button
                                                    type="button"
                                                    onClick={() => navigate('Products')}
                                                    className="text-[12px] font-semibold text-[#168348] hover:underline"
                                                >
                                                    View Products →
                                                </button>
                                            </div>
                                        </div>
                                    </section>

                                    {/* Sales summary - replaces side transaction box */}
                                    <section className="rounded-lg border border-[#e2e8e3] bg-white p-6">
                                        <div className="mb-5 text-center">
                                            <h2 className="text-[15px] font-bold">
                                                Sales Summary
                                            </h2>
                                            <p className="mt-1 text-[11px] text-[#929b95]">
                                                Today's business performance
                                            </p>
                                        </div>

                                        <div className="grid grid-cols-2 gap-3">
                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[23px] font-bold">
                                                    ৳48,250
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Today's Revenue
                                                </p>
                                            </div>

                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[23px] font-bold">
                                                    128
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Total Orders
                                                </p>
                                            </div>

                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[23px] font-bold text-[#168348]">
                                                    ৳12,680
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Gross Profit
                                                </p>
                                            </div>

                                            <div className="rounded-md border border-[#e8eee9] bg-[#f8faf8] p-5 text-center">
                                                <h3 className="text-[23px] font-bold">
                                                    ৳32,400
                                                </h3>
                                                <p className="mt-1 text-[11px] text-[#818c84]">
                                                    Pending Purchases
                                                </p>
                                            </div>
                                        </div>
                                    </section>
                                </div>

                                {/* Full-width Recent Transactions */}
                                <section className="mt-5 w-full rounded-lg border border-[#e2e8e3] bg-white p-5">
                                    <div className="mb-5 text-center">
                                        <h2 className="text-[15px] font-bold">
                                            Recent Transactions
                                        </h2>
                                        <p className="mt-1 text-[11px] text-[#929b95]">
                                            Latest customer orders
                                        </p>
                                    </div>

                                    <div className="overflow-x-auto">
                                        <table className="w-full min-w-[550px] text-left text-[12px]">
                                            <thead>
                                                <tr className="border-y border-[#edf0ed] bg-[#f8faf8] text-[#87928a]">
                                                    <th className="px-4 py-4 font-medium">Invoice</th>
                                                    <th className="px-4 py-4 font-medium">Customer</th>
                                                    <th className="px-4 py-4 font-medium">Amount</th>
                                                    <th className="px-4 py-4 font-medium">Status</th>
                                                </tr>
                                            </thead>

                                            <tbody>
                                                {transactions.map((transaction) => (
                                                    <tr
                                                        key={transaction.invoice}
                                                        className="border-b border-[#edf0ed] last:border-0 hover:bg-[#fafcfa]"
                                                    >
                                                        <td className="px-4 py-5 font-medium">
                                                            {transaction.invoice}
                                                        </td>
                                                        <td className="px-4 py-5">
                                                            {transaction.customer}
                                                        </td>
                                                        <td className="px-4 py-5 font-semibold">
                                                            {formatCurrency(transaction.amount)}
                                                        </td>
                                                        <td className="px-4 py-5">
                                                            <span
                                                                className={
                                                                    transaction.status === 'Paid'
                                                                        ? 'text-[#168348]'
                                                                        : 'text-[#c58a26]'
                                                                }
                                                            >
                                                                {transaction.status}
                                                            </span>
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                </section>
                            </div>
                        )}

                        {/* Products page */}
                        {activePage === 'Products' && (
                            <div>
                                <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
                                    <div>
                                        <h1 className="text-[22px] font-bold">
                                            Product Management
                                        </h1>
                                        <p className="mt-1 text-[12px] text-[#89938c]">
                                            Manage your grocery products and stock.
                                        </p>
                                    </div>

                                    <button
                                        type="button"
                                        onClick={() => setShowAddForm((value) => !value)}
                                        className="rounded-md bg-[#159b50] px-5 py-3 text-[12px] font-semibold text-white hover:bg-[#117d40]"
                                    >
                                        {showAddForm ? 'Close Form' : '+ Add Product'}
                                    </button>
                                </div>

                                {/* Product summary */}
                                <div className="mb-5 grid grid-cols-1 gap-4 sm:grid-cols-3">
                                    {[
                                        {
                                            title: 'Total Products',
                                            value: products.length,
                                            subtitle: 'Products in catalogue',
                                        },
                                        {
                                            title: 'Active Products',
                                            value: activeProducts,
                                            subtitle: 'Currently active',
                                        },
                                        {
                                            title: 'Low Stock',
                                            value: lowStockProducts,
                                            subtitle: 'Stock at or below 20',
                                        },
                                    ].map((item) => (
                                        <div
                                            key={item.title}
                                            className="rounded-lg border border-[#e2e8e3] bg-white p-5 text-center"
                                        >
                                            <p className="text-[12px] text-[#818c84]">
                                                {item.title}
                                            </p>
                                            <h3 className="my-2 text-[27px] font-bold">
                                                {item.value}
                                            </h3>
                                            <p className="text-[10px] text-[#929b95]">
                                                {item.subtitle}
                                            </p>
                                        </div>
                                    ))}
                                </div>

                                {/* Add product form */}
                                {showAddForm && (
                                    <form
                                        onSubmit={addProduct}
                                        className="mb-5 rounded-lg border border-[#e2e8e3] bg-white p-5"
                                    >
                                        <h2 className="mb-4 text-[15px] font-bold">
                                            Add New Product
                                        </h2>

                                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                                            <div>
                                                <label className="mb-2 block text-[11px] font-medium">
                                                    Product Name
                                                </label>
                                                <input
                                                    required
                                                    value={form.name}
                                                    onChange={(event) =>
                                                        setForm({ ...form, name: event.target.value })
                                                    }
                                                    placeholder="Enter product name"
                                                    className="w-full rounded-md border border-[#dfe5e0] px-3 py-3 text-[12px] outline-none focus:border-[#159b50]"
                                                />
                                            </div>

                                            <div>
                                                <label className="mb-2 block text-[11px] font-medium">
                                                    SKU / Product Code
                                                </label>
                                                <input
                                                    required
                                                    value={form.sku}
                                                    onChange={(event) =>
                                                        setForm({ ...form, sku: event.target.value })
                                                    }
                                                    placeholder="e.g. GR-010"
                                                    className="w-full rounded-md border border-[#dfe5e0] px-3 py-3 text-[12px] outline-none focus:border-[#159b50]"
                                                />
                                            </div>

                                            <div>
                                                <label className="mb-2 block text-[11px] font-medium">
                                                    Category
                                                </label>
                                                <input
                                                    required
                                                    value={form.category}
                                                    onChange={(event) =>
                                                        setForm({ ...form, category: event.target.value })
                                                    }
                                                    placeholder="Enter category"
                                                    className="w-full rounded-md border border-[#dfe5e0] px-3 py-3 text-[12px] outline-none focus:border-[#159b50]"
                                                />
                                            </div>

                                            <div>
                                                <label className="mb-2 block text-[11px] font-medium">
                                                    Selling Price (৳)
                                                </label>
                                                <input
                                                    required
                                                    type="number"
                                                    min="0"
                                                    step="0.01"
                                                    value={form.price}
                                                    onChange={(event) =>
                                                        setForm({ ...form, price: event.target.value })
                                                    }
                                                    placeholder="0.00"
                                                    className="w-full rounded-md border border-[#dfe5e0] px-3 py-3 text-[12px] outline-none focus:border-[#159b50]"
                                                />
                                            </div>

                                            <div>
                                                <label className="mb-2 block text-[11px] font-medium">
                                                    Opening Stock
                                                </label>
                                                <input
                                                    required
                                                    type="number"
                                                    min="0"
                                                    value={form.stock}
                                                    onChange={(event) =>
                                                        setForm({ ...form, stock: event.target.value })
                                                    }
                                                    placeholder="0"
                                                    className="w-full rounded-md border border-[#dfe5e0] px-3 py-3 text-[12px] outline-none focus:border-[#159b50]"
                                                />
                                            </div>
                                        </div>

                                        <div className="mt-5 flex justify-end">
                                            <button
                                                type="submit"
                                                className="rounded-md bg-[#159b50] px-6 py-3 text-[12px] font-semibold text-white hover:bg-[#117d40]"
                                            >
                                                Save Product
                                            </button>
                                        </div>
                                    </form>
                                )}

                                {/* Product table */}
                                <section className="rounded-lg border border-[#e2e8e3] bg-white p-5">
                                    <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
                                        <div>
                                            <h2 className="text-[15px] font-bold">
                                                All Products
                                            </h2>
                                            <p className="mt-1 text-[11px] text-[#929b95]">
                                                Manage your product catalogue
                                            </p>
                                        </div>

                                        <input
                                            type="search"
                                            value={search}
                                            onChange={(event) => setSearch(event.target.value)}
                                            placeholder="Search products..."
                                            className="w-full rounded-md border border-[#dfe5e0] px-3 py-2.5 text-[12px] outline-none focus:border-[#159b50] sm:w-[230px]"
                                        />
                                    </div>

                                    <div className="overflow-x-auto">
                                        <table className="w-full min-w-[650px] text-left text-[12px]">
                                            <thead>
                                                <tr className="border-y border-[#edf0ed] bg-[#f8faf8] text-[#87928a]">
                                                    <th className="px-4 py-4 font-medium">Product</th>
                                                    <th className="px-4 py-4 font-medium">SKU</th>
                                                    <th className="px-4 py-4 font-medium">Category</th>
                                                    <th className="px-4 py-4 font-medium">Price</th>
                                                    <th className="px-4 py-4 font-medium">Stock</th>
                                                    <th className="px-4 py-4 font-medium">Status</th>
                                                </tr>
                                            </thead>

                                            <tbody>
                                                {filteredProducts.map((product) => (
                                                    <tr
                                                        key={product.id}
                                                        className="border-b border-[#edf0ed] last:border-0 hover:bg-[#fafcfa]"
                                                    >
                                                        <td className="px-4 py-4 font-semibold">
                                                            {product.name}
                                                        </td>
                                                        <td className="px-4 py-4 text-[#78847b]">
                                                            {product.sku}
                                                        </td>
                                                        <td className="px-4 py-4">
                                                            {product.category}
                                                        </td>
                                                        <td className="px-4 py-4 font-medium">
                                                            {formatCurrency(product.price)}
                                                        </td>
                                                        <td className="px-4 py-4">
                                                            <span
                                                                className={
                                                                    product.stock <= 20
                                                                        ? 'font-semibold text-[#c58a26]'
                                                                        : 'text-[#344239]'
                                                                }
                                                            >
                                                                {product.stock}
                                                            </span>
                                                        </td>
                                                        <td className="px-4 py-4">
                                                            <span className="rounded-full bg-[#e8f6ed] px-3 py-1 text-[10px] font-medium text-[#168348]">
                                                                {product.status}
                                                            </span>
                                                        </td>
                                                    </tr>
                                                ))}

                                                {filteredProducts.length === 0 && (
                                                    <tr>
                                                        <td colSpan={6} className="px-4 py-10 text-center text-[#929b95]">
                                                            No products found.
                                                        </td>
                                                    </tr>
                                                )}
                                            </tbody>
                                        </table>
                                    </div>
                                </section>
                            </div>
                        )}

                        {/* Other operational pages */}
                        {activePage !== 'Dashboard' && activePage !== 'Products' && (
                            <section className="rounded-lg border border-[#e2e8e3] bg-white px-6 py-16 text-center">
                                <h1 className="text-[22px] font-bold">
                                    {activePage}
                                </h1>
                                <p className="mt-2 text-[12px] text-[#89938c]">
                                    Manage your {activePage.toLowerCase()} information here.
                                </p>

                                <button
                                    type="button"
                                    onClick={() => navigate('Dashboard')}
                                    className="mt-6 rounded-md bg-[#159b50] px-5 py-3 text-[12px] font-semibold text-white hover:bg-[#117d40]"
                                >
                                    Back to Dashboard
                                </button>
                            </section>
                        )}
                    </div>

                    <footer className="border-t border-[#e7ebe7] px-6 py-4 text-center text-[10px] text-[#929b95]">
                        SAS Business Management System
                    </footer>
                </main>
            </div>
        </div>
    );
}
