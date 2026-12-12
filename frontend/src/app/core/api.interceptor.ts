import type {
    HttpErrorResponse,
    HttpEvent,
    HttpHandlerFn,
    HttpRequest,
} from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { Store } from '@ngrx/store';
import type { Observable } from 'rxjs';
import { catchError, throwError } from 'rxjs';
import { actionUser } from '@entities/user';

export function apiInterceptor(
    req: HttpRequest<unknown>,
    next: HttpHandlerFn,
): Observable<HttpEvent<unknown>> {
    const router = inject(Router);
    const store = inject(Store);
    const authReq = req.clone({
        withCredentials: true,
    });

    return next(authReq).pipe(
        catchError((error: HttpErrorResponse) => {
            if (error.status === 401 && !authReq.url.includes('/api/v1/auth/')) {
                store.dispatch(actionUser.clear());
                if (!router.url.startsWith('/auth/')) {
                    void router.navigateByUrl('/auth/login');
                }
            }
            return throwError(() => error);
        }),
    );
}
