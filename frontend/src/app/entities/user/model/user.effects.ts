import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, of } from 'rxjs';
import { actionSession } from '@core/store/session/session.actions';
import { fromErrorResponse } from '@shared/models';
import { UserApi } from '../api/user.service';
import { actionUser } from './user.actions';

@Injectable()
export class UserEffects {
    private actions$ = inject(Actions);
    private api = inject(UserApi);

    changePassword$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionUser.changePassword),
            concatMap((action) =>
                this.api
                    .changePassword({
                        current_password: action.currentPassword,
                        password: action.password,
                        password_confirm: action.passwordConfirm,
                    })
                    .pipe(
                        map(() => actionUser.changePasswordSuccess()),
                        catchError((err: HttpErrorResponse) =>
                            of(actionUser.changePasswordFailed({ errors: fromErrorResponse(err) })),
                        ),
                    ),
            ),
        );
    });

    update$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionUser.update),
            concatMap((action) =>
                this.api.update({ email: action.email, full_name: action.fullName }).pipe(
                    map((user) => actionUser.updateSuccess({ user })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionUser.updateFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    delete$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionUser.delete),
            concatMap((action) =>
                this.api
                    .delete(action.currentPassword ? { current_password: action.currentPassword } : undefined)
                    .pipe(
                        map(() => actionSession.loggedOut()),
                        catchError((err: HttpErrorResponse) =>
                            of(actionUser.deleteFailed({ errors: fromErrorResponse(err) })),
                        ),
                    ),
            ),
        );
    });
}
