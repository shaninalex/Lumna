import { TestBed } from '@angular/core/testing';
import { NotificationService } from './notification.service';
import { NotificationsComponent } from './notifications.component';

describe('NotificationsComponent', () => {
    let service: NotificationService;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [NotificationsComponent],
        }).compileComponents();

        service = TestBed.inject(NotificationService);
    });

    afterEach(() => {
        service.clear();
    });

    it('renders active notifications with semantic roles and classes', () => {
        const fixture = TestBed.createComponent(NotificationsComponent);
        service.error('Could not save', { duration: 0 });
        service.success('Changes saved', { duration: 0 });
        fixture.detectChanges();

        const items = Array.from<HTMLElement>(
            fixture.nativeElement.querySelectorAll('.lu-notification'),
        );
        expect(items).toHaveLength(2);

        expect(items[0].classList.contains('lu-notification--error')).toBe(true);
        expect(items[0].getAttribute('role')).toBe('alert');
        expect(items[0].querySelector('.lu-notification__message')?.textContent?.trim()).toBe(
            'Could not save',
        );

        expect(items[1].classList.contains('lu-notification--success')).toBe(true);
        expect(items[1].getAttribute('role')).toBe('status');
        expect(items[1].querySelector('.lu-notification__message')?.textContent?.trim()).toBe(
            'Changes saved',
        );
    });

    it('dismisses a notification when its close button is clicked', () => {
        const fixture = TestBed.createComponent(NotificationsComponent);
        service.warning('Disk almost full', { duration: 0 });
        fixture.detectChanges();

        const dismissBtn = fixture.nativeElement.querySelector(
            '.lu-notification__dismiss',
        ) as HTMLButtonElement | null;
        expect(dismissBtn).not.toBeNull();
        dismissBtn?.click();
        fixture.detectChanges();

        expect(fixture.nativeElement.querySelectorAll('.lu-notification')).toHaveLength(0);
    });
});
