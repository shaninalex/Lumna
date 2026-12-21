import { inject, Injectable } from '@angular/core';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, exhaustMap, of, switchMap } from 'rxjs';
import { MemberApi } from '../api/member.api';
import { actionMember } from './member.actions';
import type { HttpErrorResponse } from '@angular/common/http';
import { fromErrorResponse } from '@shared/models';

@Injectable()
export class MemberEffects {
    private actions$ = inject(Actions);
    private listApi = inject(MemberApi);

    list$ = createEffect(() =>
        this.actions$.pipe(
            ofType(actionMember.getList),
            exhaustMap((action) =>
                this.listApi
                    .list(action.workspaceId)
                    .pipe(switchMap((members) => of(actionMember.setList({ workspaceId: action.workspaceId, members })))),
            ),
        ),
    );

    remove$ = createEffect(() =>
        this.actions$.pipe(
            ofType(actionMember.removeMember),
            exhaustMap((action) =>
                this.listApi.removeMember(action.workspaceId, action.memberId).pipe(
                    switchMap(() => of(actionMember.removeMemberSuccess({ workspaceId: action.workspaceId, memberId: action.memberId }))),
                    catchError((err: HttpErrorResponse) =>
                        of(actionMember.removeMemberFailed({errors: fromErrorResponse(err)}))
                    )
                ),
            ),
        ),
    );
}
