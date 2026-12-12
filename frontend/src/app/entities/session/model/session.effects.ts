import { inject, Injectable } from '@angular/core';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, EMPTY, map, switchMap } from 'rxjs';
import { actionSession } from '@core/store/session/session.actions';
import { actionActiveSession } from './session.actions';
import { ActiveSessionService } from '../api';

@Injectable()
export class ActiveSessionEffects {
    private actions$ = inject(Actions);
    private api = inject(ActiveSessionService);

    load$ = createEffect(() =>
        this.actions$.pipe(
            ofType(actionActiveSession.load),
            switchMap(() =>
                this.api.list().pipe(
                    map((list) => actionActiveSession.setList({ list })),
                    catchError(() => EMPTY),
                ),
            ),
        ),
    );

    revoke$ = createEffect(() =>
        this.actions$.pipe(
            ofType(actionActiveSession.revoke),
            switchMap(({ sessionId }) =>
                this.api.revoke(sessionId).pipe(
                    map((session) =>
                        session.isCurrent
                            ? actionSession.loggedOut()
                            : actionActiveSession.revokeSuccess({
                                  sessionId: session.id,
                                  isCurrent: session.isCurrent,
                              }),
                    ),
                    catchError(() => EMPTY),
                ),
            ),
        ),
    );

    revokeOthers$ = createEffect(() =>
        this.actions$.pipe(
            ofType(actionActiveSession.revokeOthers),
            switchMap(() =>
                this.api.revokeOthers().pipe(
                    map(() => actionActiveSession.revokeOthersSuccess()),
                    catchError(() => EMPTY),
                ),
            ),
        ),
    );
}
