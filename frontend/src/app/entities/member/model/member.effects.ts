import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, map, mergeMap, of, switchMap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { MemberApi } from '../api/member.api';
import { actionMember } from './member.actions';

@Injectable()
export class MemberEffects {
    private actions$ = inject(Actions);
    private listApi = inject(MemberApi);

    list$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionMember.getList),
            switchMap((action) =>
                this.listApi.list(action.workspaceId).pipe(
                    map((members) => actionMember.setList({ members })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionMember.getListFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    remove$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionMember.removeMember),
            mergeMap((action) =>
                this.listApi.removeMember(action.workspaceId, action.memberId).pipe(
                    map(() =>
                        actionMember.removeMemberSuccess({
                            workspaceId: action.workspaceId,
                            memberId: action.memberId,
                        }),
                    ),
                    catchError((err: HttpErrorResponse) =>
                        of(actionMember.removeMemberFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });
}
