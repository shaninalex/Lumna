import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { MemberApi } from '../api/member.api';
import { actionMember } from './member.actions';
import { MemberEffects } from './member.effects';
import type { Member } from './member.model';

function makeMember(overrides: Partial<Member> = {}): Member {
    return {
        id: 1,
        identityId: 100,
        workspaceId: 10,
        email: 'alice@example.com',
        fullName: 'Alice',
        role: 'member',
        dateJoined: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('MemberEffects', () => {
    let actions$: Subject<Action>;
    let effects: MemberEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let removeSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        removeSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                MemberEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: MemberApi,
                    useValue: {
                        list: listSpy,
                        removeMember: removeSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(MemberEffects);
    });

    it('switches to latest workspace on getList', () => {
        const first = new Subject<Member[]>();
        const second = new Subject<Member[]>();
        const emitted: Action[] = [];

        listSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.list$.subscribe((a) => emitted.push(a));

        actions$.next(actionMember.getList({ workspaceId: 1 }));
        actions$.next(actionMember.getList({ workspaceId: 2 }));

        first.next([makeMember({ id: 1, workspaceId: 1 })]);
        first.complete();
        second.next([makeMember({ id: 2, workspaceId: 2 })]);
        second.complete();

        expect(emitted).toEqual([
            actionMember.setList({ members: [makeMember({ id: 2, workspaceId: 2 })] }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches getListFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const member = makeMember({ id: 5, workspaceId: 2 });
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'MEMBER_LIST_ERR', message: 'Failed to load members' }] },
        });

        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([member]));

        const sub = effects.list$.subscribe((a) => emitted.push(a));

        actions$.next(actionMember.getList({ workspaceId: 2 }));
        actions$.next(actionMember.getList({ workspaceId: 2 }));

        expect(emitted).toEqual([
            actionMember.getListFailed({
                errors: [{ code: 'MEMBER_LIST_ERR', message: 'Failed to load members' }],
            }),
            actionMember.setList({ members: [member] }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches removeMemberFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 403,
            error: { errors: [{ code: 'FORBIDDEN', message: 'Cannot remove owner' }] },
        });

        removeSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.remove$.subscribe((a) => emitted.push(a));

        actions$.next(actionMember.removeMember({ workspaceId: 10, memberId: 1 }));
        actions$.next(actionMember.removeMember({ workspaceId: 10, memberId: 2 }));

        expect(emitted).toEqual([
            actionMember.removeMemberFailed({
                errors: [{ code: 'FORBIDDEN', message: 'Cannot remove owner' }],
            }),
            actionMember.removeMemberSuccess({ workspaceId: 10, memberId: 2 }),
        ]);

        sub.unsubscribe();
    });
});
