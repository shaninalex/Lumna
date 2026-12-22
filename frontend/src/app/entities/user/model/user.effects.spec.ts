import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { actionSession } from '@core/store/session/session.actions';
import { UserApi } from '../api/user.service';
import { actionUser } from './user.actions';
import { UserEffects } from './user.effects';
import type { UserModel } from './user.model';

function makeUser(overrides: Partial<UserModel> = {}): UserModel {
    return {
        id: 1,
        fullName: 'Alice',
        email: 'alice@example.com',
        active: true,
        ...overrides,
    };
}

describe('UserEffects', () => {
    let actions$: Subject<Action>;
    let effects: UserEffects;
    let changePasswordSpy: ReturnType<typeof vi.fn>;
    let updateSpy: ReturnType<typeof vi.fn>;
    let deleteSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        changePasswordSpy = vi.fn();
        updateSpy = vi.fn();
        deleteSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                UserEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: UserApi,
                    useValue: {
                        changePassword: changePasswordSpy,
                        update: updateSpy,
                        delete: deleteSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(UserEffects);
    });

    it('queues changePassword commands, dispatches changePasswordFailed on error, and keeps working', () => {
        const first = new Subject<void>();
        const second = new Subject<void>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'WRONG_PASSWORD', message: 'Wrong password' }] },
        });

        changePasswordSpy
            .mockReturnValueOnce(first.asObservable())
            .mockReturnValueOnce(second.asObservable());

        const sub = effects.changePassword$.subscribe((a) => emitted.push(a));

        actions$.next(
            actionUser.changePassword({
                currentPassword: 'bad',
                password: 'new-password-1',
                passwordConfirm: 'new-password-1',
            }),
        );
        actions$.next(
            actionUser.changePassword({
                currentPassword: 'good',
                password: 'new-password-2',
                passwordConfirm: 'new-password-2',
            }),
        );

        expect(changePasswordSpy).toHaveBeenCalledTimes(1);

        first.error(httpError);
        expect(changePasswordSpy).toHaveBeenCalledTimes(2);

        second.next(undefined);
        second.complete();

        expect(emitted).toEqual([
            actionUser.changePasswordFailed({
                errors: [{ code: 'WRONG_PASSWORD', message: 'Wrong password' }],
            }),
            actionUser.changePasswordSuccess(),
        ]);

        sub.unsubscribe();
    });

    it('queues update commands, dispatches updateFailed on error, and keeps working', () => {
        const first = new Subject<UserModel>();
        const second = new Subject<UserModel>();
        const emitted: Action[] = [];
        const updated = makeUser({ fullName: 'Alice Updated' });
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'INVALID_EMAIL', message: 'Invalid email' }] },
        });

        updateSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.update$.subscribe((a) => emitted.push(a));

        actions$.next(actionUser.update({ email: 'bad', fullName: 'Alice' }));
        actions$.next(actionUser.update({ email: 'alice@example.com', fullName: 'Alice Updated' }));

        expect(updateSpy).toHaveBeenCalledTimes(1);

        first.error(httpError);
        expect(updateSpy).toHaveBeenCalledTimes(2);

        second.next(updated);
        second.complete();

        expect(emitted).toEqual([
            actionUser.updateFailed({
                errors: [{ code: 'INVALID_EMAIL', message: 'Invalid email' }],
            }),
            actionUser.updateSuccess({ user: updated }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches deleteFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 403,
            error: { errors: [{ code: 'INVALID_PASSWORD', message: 'Wrong password' }] },
        });

        deleteSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.delete$.subscribe((a) => emitted.push(a));

        actions$.next(actionUser.delete({ currentPassword: 'wrong' }));
        actions$.next(actionUser.delete({ currentPassword: 'right' }));

        expect(emitted).toEqual([
            actionUser.deleteFailed({
                errors: [{ code: 'INVALID_PASSWORD', message: 'Wrong password' }],
            }),
            actionSession.loggedOut(),
        ]);

        sub.unsubscribe();
    });
});
