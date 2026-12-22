import type { Error } from '@shared/models';

export type NotificationType = 'error' | 'success' | 'warning' | 'info';

export interface NotificationOptions {
    /** Auto-dismiss delay in milliseconds. Set to 0 to keep until manually dismissed. */
    duration?: number;
}

export interface NotificationItem {
    id: number;
    type: NotificationType;
    message: string;
    duration: number;
}

export const DEFAULT_NOTIFICATION_DURATION = 5000;
export const MAX_NOTIFICATIONS = 5;

export function formatErrorMessages(
    errors: Error[],
    fallback = 'An unexpected error occurred.',
): string {
    const message = errors
        .map((error) => error.message?.trim())
        .filter((msg): msg is string => Boolean(msg))
        .join('. ');

    return message || fallback;
}
