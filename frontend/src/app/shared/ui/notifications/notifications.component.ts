import { Component, inject } from '@angular/core';
import { MatIconButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import type { NotificationType } from './notification.model';
import { NotificationService } from './notification.service';

const NOTIFICATION_ICONS: Record<NotificationType, string> = {
    error: 'error',
    success: 'check_circle',
    warning: 'warning',
    info: 'info',
};

@Component({
    selector: 'lu-notifications',
    imports: [MatIcon, MatIconButton],
    styleUrl: './notifications.component.scss',
    template: `
        <div class="lu-notifications" aria-live="polite" aria-atomic="false">
            @for (item of notifications(); track item.id) {
                <div
                    class="lu-notification lu-notification--{{ item.type }}"
                    [attr.role]="item.type === 'error' || item.type === 'warning' ? 'alert' : 'status'"
                >
                    <mat-icon class="lu-notification__icon" aria-hidden="true">{{
                        iconFor(item.type)
                    }}</mat-icon>
                    <span class="lu-notification__message">{{ item.message }}</span>
                    <button
                        type="button"
                        mat-icon-button
                        class="lu-notification__dismiss"
                        aria-label="Dismiss notification"
                        (click)="dismiss(item.id)"
                    >
                        <mat-icon>close</mat-icon>
                    </button>
                </div>
            }
        </div>
    `,
})
export class NotificationsComponent {
    private readonly notificationService = inject(NotificationService);
    readonly notifications = this.notificationService.notifications;

    iconFor(type: NotificationType): string {
        return NOTIFICATION_ICONS[type];
    }

    dismiss(id: number): void {
        this.notificationService.dismiss(id);
    }
}
