import { router, usePage } from '@inertiajs/react';
import { Bell } from 'lucide-react';
import { Badge } from '@/components/badge';
import { Button } from '@/components/button';
import { Dropdown } from '@/components/dropdown';
import { Notice } from '@/components/states';
import { formatDate } from '@/lib/format';
import type { Announcement } from '@/types';

function markRead(announcements: Announcement[]) {
    router.post(
        '/profile/announcements',
        { ids: announcements.map((announcement) => announcement.id) },
        { preserveScroll: true, preserveState: true },
    );
}

export function AnnouncementBell() {
    const announcements = usePage().props.currentAnnouncements ?? [];
    const unread = announcements.filter((announcement) => !announcement.isRead);

    return (
        <Dropdown
            label={unread.length ? `Announcements, ${unread.length} unread` : 'Announcements'}
            className="w-80 max-w-[calc(100vw-1.5rem)] max-sm:fixed max-sm:inset-x-3 max-sm:top-13 max-sm:w-auto"
            trigger={
                <span className="relative">
                    <Bell className="size-4 text-muted" aria-hidden />
                    {unread.length > 0 && (
                        <span
                            aria-hidden
                            className="absolute -top-2 -right-2 flex h-4 min-w-4 items-center justify-center rounded-full bg-danger px-1 text-[10px] font-semibold text-white dark:text-[#2a0906]"
                        >
                            {unread.length}
                        </span>
                    )}
                </span>
            }
        >
            {() => (
                <>
                    <div className="flex h-9 items-center justify-between gap-2 border-b border-line px-2">
                        <p className="text-[13px] font-semibold">Announcements</p>
                        {unread.length > 0 && (
                            <Button variant="ghost" className="h-7 px-2" onClick={() => markRead(unread)}>
                                Mark all as read
                            </Button>
                        )}
                    </div>
                    {announcements.length === 0 ? (
                        <p className="px-2 py-6 text-center text-[13px] text-muted">Nothing to announce right now.</p>
                    ) : (
                        <ul className="max-h-[60vh] divide-y divide-line overflow-y-auto">
                            {announcements.map((announcement) => (
                                <li key={announcement.id} className="px-2 py-2.5 text-[13px]">
                                    <div className="flex items-start justify-between gap-2">
                                        <p className={announcement.isRead ? undefined : 'font-semibold'}>
                                            {announcement.title}
                                        </p>
                                        {!announcement.isRead && <Badge tone="info">New</Badge>}
                                    </div>
                                    {announcement.body && (
                                        <p className="mt-0.5 whitespace-pre-line text-muted">{announcement.body}</p>
                                    )}
                                    <p className="mt-1 text-[12px] text-muted">
                                        {announcement.level === 'warning' && 'Warning, '}
                                        {formatDate(announcement.startsOn)}
                                    </p>
                                </li>
                            ))}
                        </ul>
                    )}
                </>
            )}
        </Dropdown>
    );
}

export function AnnouncementBanners() {
    const warnings = (usePage().props.currentAnnouncements ?? []).filter(
        (announcement) => announcement.level === 'warning' && !announcement.isRead,
    );

    return warnings.map((warning) => (
        <Notice
            key={warning.id}
            tone="warning"
            title={warning.title}
            action={
                <Button
                    variant="secondary"
                    aria-label={`Dismiss: ${warning.title}`}
                    onClick={() => markRead([warning])}
                >
                    Dismiss
                </Button>
            }
        >
            {warning.body && <p className="whitespace-pre-line">{warning.body}</p>}
        </Notice>
    ));
}
