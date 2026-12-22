import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { actionSession } from '@core/store/session/session.actions';
import { ActiveSessionService } from '../api';
import { actionActiveSession } from './session.actions';
import { ActiveSessionEffects } from './session.effects';
import type { ActiveSession } from './session.model';

function makeSession(overrides: Partial<ActiveSession> = {}): ActiveSession {
    return {
        id: 1,
        ip: '127.0.0.1',
        userAgent: 'Firefox',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        lastSeenAt: new Date('2026-01-01T01:00:00Z'),
        idleExpiresAt: new Date('2026-01-02T00:00:00Z'),
        absoluteExpiresAt: new Date('2026-01-08T00:00:00Z'),
        isCurrent: false,
        ...overrides,
    };
}

describe('ActiveSessionEffects', () => {
    let actions$: Subject<Action>;
    let effects: ActiveSessionEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let revokeSpy: ReturnType<typeof vi.fn>;
    let revokeOthersSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        revokeSpy = vi.fn();
        revokeOthersSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                ActiveSessionEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: ActiveSessionService,
                    useValue: {
                        list: listSpy,
                        revoke: revokeSpy,
                        revokeOthers: revokeOthersSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(ActiveSessionEffects);
    });

    it('dispatches loadFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const session = makeSession({ id: 1, isCurrent: true });
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'SESSION_LIST_ERR', message: 'Failed to load sessions' }] },
        });

        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([session]));

        const sub = effects.load$.subscribe((a) => emitted.push(a));

        actions$.next(actionActiveSession.load());
        actions$.next(actionActiveSession.load());

        expect(emitted).toEqual([
            actionActiveSession.loadFailed({
                errors: [{ code: 'SESSION_LIST_ERR', message: 'Failed to load sessions' }],
            }),
            actionActiveSession.setList({ list: [session] }),
        ]);

        sub.unsubscribe();
    });

    it('handles concurrent revokes, dispatches revokeFailed on error, and keeps working afterwards', () => {
        const first = new Subject<ActiveSession>();
        const second = new Subject<ActiveSession>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 404,
            error: { errors: [{ code: 'NOT_FOUND', message: 'Session not found' }] },
        });

        revokeSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.revoke$.subscribe((a) => emitted.push(a));

        actions$.next(actionActiveSession.revoke({ sessionId: 1 }));
        actions$.next(actionActiveSession.revoke({ sessionId: 2 }));

        // mergeMap allows both independent revokes in flight
        expect(revokeSpy).toHaveBeenCalledTimes(2);

        first.error(httpError);
        second.next(makeSession({ id: 2, isCurrent: false }));
        second.complete();

        // Also verify current session revoke dispatches loggedOut
        revokeSpy.mockReturnValueOnce(of(makeSession({ id: 3, isCurrent: true })));
        actions$.next(actionActiveSession.revoke({ sessionId: 3 }));

        expect(emitted).toEqual([
            actionActiveSession.revokeFailed({
                errors: [{ code: 'NOT_FOUND', message: 'Session not found' }],
            }),
            actionActiveSession.revokeSuccess({ sessionId: 2, isCurrent: false }),
            actionSession.loggedOut(),
        ]);

        sub.unsubscribe();
    });

    it('dispatches revokeOthersFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'REVOKE_OTHERS_ERR', message: 'Failed to revoke sessions' }] },
        });

        revokeOthersSpy
            .mockReturnValueOnce(throwError(() => httpError))
            .mockReturnValueOnce(of(undefined));

        const sub = effects.revokeOthers$.subscribe((a) => emitted.push(a));

        actions$.next(actionActiveSession.revokeOthers());
        actions$.next(actionActiveSession.revokeOthers());

        expect(emitted).toEqual([
            actionActiveSession.revokeOthersFailed({
                errors: [{ code: 'REVOKE_OTHERS_ERR', message: 'Failed to revoke sessions' }],
            }),
            actionActiveSession.revokeOthersSuccess(),
        ]);

        sub.unsubscribe();
    });
});
