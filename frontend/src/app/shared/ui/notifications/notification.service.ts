import { Injectable, OnDestroy, signal } from '@angular/core';
import type { Error } from '@shared/models';
import {
    DEFAULT_NOTIFICATION_DURATION,
    formatErrorMessages,
    MAX_NOTIFICATIONS,
    type NotificationItem,
    type NotificationOptions,
    type NotificationType,
} from './notification.model';

@Injectable({
    providedIn: 'root',
})
export class NotificationService implements OnDestroy {
    private nextId = 1;
    private readonly timers = new Map<number, ReturnType<typeof setTimeout>>();
    private readonly _notifications = signal<NotificationItem[]>([]);

    readonly notifications = this._notifications.asReadonly();

    show(
        message: string,
        type: NotificationType = 'info',
        options?: NotificationOptions,
    ): number {
        const trimmed = message.trim();
        if (!trimmed) {
            return -1;
        }

        const id = this.nextId++;
        const duration = options?.duration ?? DEFAULT_NOTIFICATION_DURATION;
        const item: NotificationItem = { id, type, message: trimmed, duration };

        this._notifications.update((current) => {
            const next = [...current, item];
            if (next.length > MAX_NOTIFICATIONS) {
                const evicted = next.splice(0, next.length - MAX_NOTIFICATIONS);
                for (const removed of evicted) {
                    this.clearTimer(removed.id);
                }
            }
            return next;
        });

        if (duration > 0) {
            const timer = setTimeout(() => this.dismiss(id), duration);
            this.timers.set(id, timer);
        }

        return id;
    }

    info(message: string, options?: NotificationOptions): number {
        return this.show(message, 'info', options);
    }

    success(message: string, options?: NotificationOptions): number {
        return this.show(message, 'success', options);
    }

    warning(message: string, options?: NotificationOptions): number {
        return this.show(message, 'warning', options);
    }

    error(message: string, options?: NotificationOptions): number {
        return this.show(message, 'error', options);
    }

    showErrors(errors: Error[], fallback?: string, options?: NotificationOptions): number {
        return this.error(formatErrorMessages(errors, fallback), options);
    }

    dismiss(id: number): void {
        this.clearTimer(id);
        this._notifications.update((current) => current.filter((item) => item.id !== id));
    }

    clear(): void {
        for (const timer of this.timers.values()) {
            clearTimeout(timer);
        }
        this.timers.clear();
        this._notifications.set([]);
    }

    ngOnDestroy(): void {
        this.clear();
    }

    private clearTimer(id: number): void {
        const timer = this.timers.get(id);
        if (timer !== undefined) {
            clearTimeout(timer);
            this.timers.delete(id);
        }
    }
}
