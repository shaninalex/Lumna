import type { HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import type { CanMatchFn } from '@angular/router';
import { Router } from '@angular/router';
import { actionSession } from '@core';
import { UserApi, actionUser, selectUser } from '@entities/user';
import { Store } from '@ngrx/store';
import { catchError, map, of, switchMap, take } from 'rxjs';

export const authGuard: CanMatchFn = () => {
    const userApi = inject(UserApi);
    const router = inject(Router);
    const store = inject(Store);

    return store.select(selectUser.user).pipe(
        take(1),
        switchMap((user) => {
            if (user) {
                return of(true);
            }

            return userApi.me().pipe(
                map((fetchedUser) => {
                    store.dispatch(actionUser.set({ user: fetchedUser }));
                    store.dispatch(actionSession.authenticated());
                    return true;
                }),
                catchError((err: HttpErrorResponse) => {
                    if (err.status === 401) {
                        return of(router.createUrlTree(['/auth/login']));
                    }
                    return of(false);
                }),
            );
        }),
    );
};
