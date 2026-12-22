import { TestBed } from '@angular/core/testing';
import {
    DEFAULT_NOTIFICATION_DURATION,
    formatErrorMessages,
    MAX_NOTIFICATIONS,
} from './notification.model';
import { NotificationService } from './notification.service';

describe('NotificationService', () => {
    let service: NotificationService;

    beforeEach(() => {
        vi.useFakeTimers();
        TestBed.configureTestingModule({});
        service = TestBed.inject(NotificationService);
    });

    afterEach(() => {
        service.clear();
        vi.useRealTimers();
    });

    it('adds notifications via typed helper methods and auto-dismisses after duration', () => {
        service.success('Saved');
        service.error('Failed');
        service.warning('Careful');
        service.info('Heads up');

        expect(service.notifications().map((n) => [n.type, n.message])).toEqual([
            ['success', 'Saved'],
            ['error', 'Failed'],
            ['warning', 'Careful'],
            ['info', 'Heads up'],
        ]);

        vi.advanceTimersByTime(DEFAULT_NOTIFICATION_DURATION);
        expect(service.notifications()).toEqual([]);
    });

    it('ignores blank messages', () => {
        const id = service.info('   ');
        expect(id).toBe(-1);
        expect(service.notifications()).toEqual([]);
    });

    it('keeps notifications with duration 0 until manually dismissed', () => {
        const id = service.error('Persistent error', { duration: 0 });
        vi.advanceTimersByTime(60_000);
        expect(service.notifications()).toHaveLength(1);

        service.dismiss(id);
        expect(service.notifications()).toEqual([]);
    });

    it('formats API errors and falls back when messages are empty', () => {
        service.showErrors([
            { code: 'E1', message: 'First error' },
            { code: 'E2', message: '' },
            { code: 'E3', message: 'Second error' },
        ]);
        service.showErrors([], 'Custom fallback');

        expect(service.notifications().map((n) => n.message)).toEqual([
            'First error. Second error',
            'Custom fallback',
        ]);
        expect(service.notifications().every((n) => n.type === 'error')).toBe(true);
    });

    it('caps active notifications to MAX_NOTIFICATIONS by evicting the oldest', () => {
        for (let i = 1; i <= MAX_NOTIFICATIONS + 2; i++) {
            service.info(`Message ${i}`);
        }

        expect(service.notifications()).toHaveLength(MAX_NOTIFICATIONS);
        expect(service.notifications().map((n) => n.message)).toEqual([
            'Message 3',
            'Message 4',
            'Message 5',
            'Message 6',
            'Message 7',
        ]);
    });

    it('formats error messages with default fallback', () => {
        expect(formatErrorMessages([])).toBe('An unexpected error occurred.');
        expect(formatErrorMessages([{ code: 'ERR', message: '  Bad request  ' }])).toBe(
            'Bad request',
        );
    });
});
