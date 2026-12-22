import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { InvitationApi } from '../api';
import { actionInvitation } from './invitation.actions';
import { InvitationEffects } from './invitation.effects';
import type { Invitation } from './invitation.model';

function makeInvitation(overrides: Partial<Invitation> = {}): Invitation {
    return {
        id: 1,
        workspaceId: 10,
        email: 'user@example.com',
        role: 'member',
        expiresAt: new Date('2026-02-01T00:00:00Z'),
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('InvitationEffects', () => {
    let actions$: Subject<Action>;
    let effects: InvitationEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let createSpy: ReturnType<typeof vi.fn>;
    let deleteSpy: ReturnType<typeof vi.fn>;
    let revokeSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        createSpy = vi.fn();
        deleteSpy = vi.fn();
        revokeSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                InvitationEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: InvitationApi,
                    useValue: {
                        list: listSpy,
                        create: createSpy,
                        delete: deleteSpy,
                        revoke: revokeSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(InvitationEffects);
    });

    it('switches to latest workspace on getList and recovers from HTTP errors', () => {
        const first = new Subject<Invitation[]>();
        const second = new Subject<Invitation[]>();
        const emitted: Action[] = [];

        listSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.list$.subscribe((a) => emitted.push(a));

        actions$.next(actionInvitation.getList({ workspaceId: 1 }));
        actions$.next(actionInvitation.getList({ workspaceId: 2 }));

        first.next([makeInvitation({ id: 1, workspaceId: 1 })]);
        first.complete();
        second.next([makeInvitation({ id: 2, workspaceId: 2 })]);
        second.complete();

        expect(emitted).toEqual([
            actionInvitation.setList({ invitations: [makeInvitation({ id: 2, workspaceId: 2 })] }),
        ]);

        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'INVITE_LIST_ERR', message: 'Failed to fetch invitations' }] },
        });
        const inv = makeInvitation({ id: 3, workspaceId: 3 });
        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([inv]));

        actions$.next(actionInvitation.getList({ workspaceId: 3 }));
        actions$.next(actionInvitation.getList({ workspaceId: 3 }));

        expect(emitted.slice(1)).toEqual([
            actionInvitation.getListFailed({
                errors: [{ code: 'INVITE_LIST_ERR', message: 'Failed to fetch invitations' }],
            }),
            actionInvitation.setList({ invitations: [inv] }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches createFailed on duplicate invitation error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const created = makeInvitation({ id: 2, email: 'new@example.com' });
        const httpError = new HttpErrorResponse({
            status: 409,
            error: { errors: [{ code: 'INVITATION_EXISTS', message: 'Invitation already exists' }] },
        });

        createSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(created));

        const sub = effects.create$.subscribe((a) => emitted.push(a));

        actions$.next(
            actionInvitation.create({
                workspaceId: 10,
                data: { email: 'dup@example.com', role: 'member' },
            }),
        );
        actions$.next(
            actionInvitation.create({
                workspaceId: 10,
                data: { email: 'new@example.com', role: 'member' },
            }),
        );

        expect(emitted).toEqual([
            actionInvitation.createFailed({
                errors: [{ code: 'INVITATION_EXISTS', message: 'Invitation already exists' }],
            }),
            actionInvitation.set({ invitation: created }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches deleteFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'DELETE_ERR', message: 'Delete failed' }] },
        });

        deleteSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.delete$.subscribe((a) => emitted.push(a));

        actions$.next(actionInvitation.delete({ invitationId: 1 }));
        actions$.next(actionInvitation.delete({ invitationId: 2 }));

        expect(emitted).toEqual([
            actionInvitation.deleteFailed({
                errors: [{ code: 'DELETE_ERR', message: 'Delete failed' }],
            }),
            actionInvitation.deleteSuccess({ invitationId: 2 }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches revokeFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const revoked = makeInvitation({ id: 2, revokedAt: new Date('2026-01-02T00:00:00Z') });
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'REVOKE_ERR', message: 'Already accepted' }] },
        });

        revokeSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(revoked));

        const sub = effects.revoke$.subscribe((a) => emitted.push(a));

        actions$.next(actionInvitation.revoke({ invitationId: 1 }));
        actions$.next(actionInvitation.revoke({ invitationId: 2 }));

        expect(emitted).toEqual([
            actionInvitation.revokeFailed({
                errors: [{ code: 'REVOKE_ERR', message: 'Already accepted' }],
            }),
            actionInvitation.revokeSuccess({ invitation: revoked }),
        ]);

        sub.unsubscribe();
    });
});
