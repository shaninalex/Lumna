import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, mergeMap, of, switchMap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { InvitationApi } from '../api';
import { actionInvitation } from './invitation.actions';

@Injectable()
export class InvitationEffects {
    private actions$ = inject(Actions);
    private api = inject(InvitationApi);

    list$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionInvitation.getList),
            switchMap((action) =>
                this.api.list(action.workspaceId).pipe(
                    map((invitations) => actionInvitation.setList({ invitations })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionInvitation.getListFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    create$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionInvitation.create),
            concatMap((action) =>
                this.api.create(action.workspaceId, action.data).pipe(
                    map((invitation) => actionInvitation.set({ invitation })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionInvitation.createFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    delete$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionInvitation.delete),
            mergeMap((action) =>
                this.api.delete(action.invitationId).pipe(
                    map(() => actionInvitation.deleteSuccess({ invitationId: action.invitationId })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionInvitation.deleteFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    revoke$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionInvitation.revoke),
            mergeMap((action) =>
                this.api.revoke(action.invitationId).pipe(
                    map((invitation) => actionInvitation.revokeSuccess({ invitation })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionInvitation.revokeFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });
}
