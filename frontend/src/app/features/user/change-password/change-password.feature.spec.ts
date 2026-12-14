import { TestBed } from '@angular/core/testing';
import { Action, provideStore } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { actionUser } from '@entities/user';
import { ChangePasswordFeature } from './change-password.feature';

describe('ChangePasswordFeature', () => {
    let actions$: Subject<Action>;

    beforeEach(async () => {
        actions$ = new Subject<Action>();

        await TestBed.configureTestingModule({
            imports: [ChangePasswordFeature],
            providers: [
                provideStore({}),
                { provide: Actions, useValue: new Actions(actions$) },
            ],
        }).compileComponents();
    });

    it('preserves input values and displays errors when changePasswordFailed is emitted', async () => {
        const fixture = TestBed.createComponent(ChangePasswordFeature);
        await fixture.whenStable();

        const component = fixture.componentInstance;
        component.changePassword.set({
            currentPassword: 'wrong-password',
            password: 'new-password-123',
            passwordConfirm: 'new-password-123',
        });
        await fixture.whenStable();

        actions$.next(
            actionUser.changePassword({
                currentPassword: 'wrong-password',
                password: 'new-password-123',
                passwordConfirm: 'new-password-123',
            }),
        );
        await fixture.whenStable();
        expect(component.loading()).toBe(true);

        actions$.next(
            actionUser.changePasswordFailed({
                errors: [{ code: 'INVALID_PASSWORD', message: 'Current password is incorrect' }],
            }),
        );
        await fixture.whenStable();

        expect(component.loading()).toBe(false);
        expect(component.changePassword()).toEqual({
            currentPassword: 'wrong-password',
            password: 'new-password-123',
            passwordConfirm: 'new-password-123',
        });

        const alert: HTMLElement | null = fixture.nativeElement.querySelector('[role="alert"]');
        expect(alert?.textContent).toContain('Current password is incorrect');
    });

    it('clears previous errors on a new submission and resets the form on success', async () => {
        const fixture = TestBed.createComponent(ChangePasswordFeature);
        await fixture.whenStable();

        const component = fixture.componentInstance;
        component.changePassword.set({
            currentPassword: 'old-password',
            password: 'new-password-123',
            passwordConfirm: 'new-password-123',
        });

        actions$.next(
            actionUser.changePasswordFailed({
                errors: [{ code: 'INVALID_PASSWORD', message: 'Current password is incorrect' }],
            }),
        );
        await fixture.whenStable();
        expect(fixture.nativeElement.querySelector('[role="alert"]')).not.toBeNull();

        actions$.next(
            actionUser.changePassword({
                currentPassword: 'old-password',
                password: 'new-password-123',
                passwordConfirm: 'new-password-123',
            }),
        );
        await fixture.whenStable();
        expect(fixture.nativeElement.querySelector('[role="alert"]')).toBeNull();

        actions$.next(actionUser.changePasswordSuccess());
        await fixture.whenStable();

        expect(component.loading()).toBe(false);
        expect(component.errors()).toEqual([]);
        expect(component.changePassword()).toEqual({
            currentPassword: '',
            password: '',
            passwordConfirm: '',
        });
    });
});
