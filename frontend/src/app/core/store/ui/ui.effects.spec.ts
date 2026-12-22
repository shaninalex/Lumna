import { TestBed } from '@angular/core/testing';
import { Actions } from '@ngrx/effects';
import type { Action } from '@ngrx/store';
import { Subject } from 'rxjs';
import { NotificationService } from '@shared/ui';
import { actionUI } from './ui.actions';
import { UiEffects } from './ui.effects';

describe('UiEffects', () => {
    let actions$: Subject<Action>;
    let effects: UiEffects;
    let showSpy: ReturnType<typeof vi.fn>;
    let showErrorsSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        showSpy = vi.fn();
        showErrorsSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                UiEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: NotificationService,
                    useValue: { show: showSpy, showErrors: showErrorsSpy },
                },
            ],
        });

        effects = TestBed.inject(UiEffects);
    });

    it('forwards actionUI.notify to NotificationService.show', () => {
        const sub = effects.notify$.subscribe();

        actions$.next(actionUI.notify({ message: 'Saved', notificationType: 'success', duration: 3000 }));
        actions$.next(actionUI.notify({ message: 'Default info' }));

        expect(showSpy).toHaveBeenNthCalledWith(1, 'Saved', 'success', { duration: 3000 });
        expect(showSpy).toHaveBeenNthCalledWith(2, 'Default info', 'info', { duration: undefined });
        sub.unsubscribe();
    });

    it('forwards actionUI.notifyErrors to NotificationService.showErrors', () => {
        const sub = effects.notifyErrors$.subscribe();
        const errors = [{ code: 'ERR', message: 'Boom' }];

        actions$.next(actionUI.notifyErrors({ errors, fallback: 'Fallback', duration: 7000 }));

        expect(showErrorsSpy).toHaveBeenCalledWith(errors, 'Fallback', { duration: 7000 });
        sub.unsubscribe();
    });
});
