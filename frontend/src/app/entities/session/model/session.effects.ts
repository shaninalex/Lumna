import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, mergeMap, of, switchMap } from 'rxjs';
import { actionSession } from '@core/store/session/session.actions';
import { fromErrorResponse } from '@shared/models';
import { ActiveSessionService } from '../api';
import { actionActiveSession } from './session.actions';

@Injectable()
export class ActiveSessionEffects {
    private actions$ = inject(Actions);
    private api = inject(ActiveSessionService);

    load$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionActiveSession.load),
            switchMap(() =>
                this.api.list().pipe(
                    map((list) => actionActiveSession.setList({ list })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionActiveSession.loadFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    revoke$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionActiveSession.revoke),
            mergeMap(({ sessionId }) =>
                this.api.revoke(sessionId).pipe(
                    map((session) =>
                        session.isCurrent
                            ? actionSession.loggedOut()
                            : actionActiveSession.revokeSuccess({
                                  sessionId: session.id,
                                  isCurrent: session.isCurrent,
                              }),
                    ),
                    catchError((err: HttpErrorResponse) =>
                        of(actionActiveSession.revokeFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    revokeOthers$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionActiveSession.revokeOthers),
            concatMap(() =>
                this.api.revokeOthers().pipe(
                    map(() => actionActiveSession.revokeOthersSuccess()),
                    catchError((err: HttpErrorResponse) =>
                        of(actionActiveSession.revokeOthersFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });
}
