import { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { inject, Injectable } from '@angular/core';
import { catchError, exhaustMap, map, of, tap } from 'rxjs';
import { SessionApi } from './session.api';
import { Router } from '@angular/router';
import { actionSession } from './session.actions';
import { actionUser } from '@entities/user';
import { fromErrorResponse } from '@shared/models';
import { LocalStorageService } from '@shared/services';

@Injectable()
export class SessionEffects {
    private actions$ = inject(Actions);
    private localStorageService = inject(LocalStorageService);
    private sessionApi = inject(SessionApi);
    private router = inject(Router);

    logging_out_completed$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionSession.loggedOut),
            map(() => actionUser.clear()),
        );
    });

    logging_out_completed_redirect$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(actionSession.loggedOut),
                tap(() => {
                    this.localStorageService.remove('last_url');
                    window.location.href = '/auth/login';
                }),
            );
        },
        { dispatch: false },
    );

    authenticate_start$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionSession.startAuthenticate),
            exhaustMap((action) =>
                this.sessionApi.login(action.email, action.password).pipe(
                    map(() => actionSession.authenticatedSuccessful()),
                    catchError((err: HttpErrorResponse) =>
                        of(actionSession.authenticateFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    logging_out_init$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionSession.loggingOut),
            exhaustMap(() =>
                this.sessionApi.logout().pipe(
                    map(() => actionSession.loggedOut()),
                    catchError(() => of(actionSession.loggedOut())),
                ),
            ),
        );
    });

    authenticated_successfull_redirect$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(actionSession.authenticatedSuccessful),
                tap(() => {
                    void this.router.navigateByUrl('/app');
                }),
            );
        },
        { dispatch: false },
    );
}
