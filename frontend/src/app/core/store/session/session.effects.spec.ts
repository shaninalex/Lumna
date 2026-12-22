import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Router } from '@angular/router';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { LocalStorageService } from '@shared/services';
import { SessionApi } from './session.api';
import { actionSession } from './session.actions';
import { SessionEffects } from './session.effects';

describe('SessionEffects', () => {
    let actions$: Subject<Action>;
    let effects: SessionEffects;
    let loginSpy: ReturnType<typeof vi.fn>;
    let logoutSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        loginSpy = vi.fn();
        logoutSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                SessionEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: SessionApi,
                    useValue: {
                        login: loginSpy,
                        logout: logoutSpy,
                    },
                },
                { provide: LocalStorageService, useValue: { remove: vi.fn() } },
                { provide: Router, useValue: { navigateByUrl: vi.fn().mockResolvedValue(true) } },
            ],
        });

        effects = TestBed.inject(SessionEffects);
    });

    it('ignores duplicate login while busy, dispatches authenticateFailed on error, and keeps working', () => {
        const first = new Subject<void>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 401,
            error: { errors: [{ code: 'INVALID_CREDENTIALS', message: 'Invalid credentials' }] },
        });

        loginSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(of(undefined));

        const sub = effects.authenticate_start$.subscribe((a) => emitted.push(a));

        actions$.next(actionSession.startAuthenticate({ email: 'a@b.com', password: 'wrong' }));
        actions$.next(actionSession.startAuthenticate({ email: 'a@b.com', password: 'ignored' }));

        expect(loginSpy).toHaveBeenCalledTimes(1);

        first.error(httpError);

        actions$.next(actionSession.startAuthenticate({ email: 'a@b.com', password: 'correct' }));

        expect(loginSpy).toHaveBeenCalledTimes(2);
        expect(emitted).toEqual([
            actionSession.authenticateFailed({
                errors: [{ code: 'INVALID_CREDENTIALS', message: 'Invalid credentials' }],
            }),
            actionSession.authenticatedSuccessful(),
        ]);

        sub.unsubscribe();
    });

    it('dispatches loggedOut on logout error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        logoutSpy
            .mockReturnValueOnce(throwError(() => new HttpErrorResponse({ status: 500 })))
            .mockReturnValueOnce(of(undefined));

        const sub = effects.logging_out_init$.subscribe((a) => emitted.push(a));

        actions$.next(actionSession.loggingOut());
        actions$.next(actionSession.loggingOut());

        expect(emitted).toEqual([actionSession.loggedOut(), actionSession.loggedOut()]);

        sub.unsubscribe();
    });
});
