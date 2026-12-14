import type { HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import type { CanActivateFn } from '@angular/router';
import { Router } from '@angular/router';
import { Store } from '@ngrx/store';
import { catchError, map, switchMap, take } from 'rxjs/operators';
import { of } from 'rxjs';
import type { WorkspaceModel } from '@entities/workspace';
import { actionWorkspace, selectWorkspaces, WorkspaceApi } from '@entities/workspace';
import { parseRouteId } from '@shared/utils';

function getOrFetchWorkspaces(store: Store, workspaceApi: WorkspaceApi, workspaceId: number) {
    return store.select(selectWorkspaces.all).pipe(
        take(1),
        switchMap((workspaces) => {
            if (workspaces?.some((w) => w.id === workspaceId)) {
                return of(workspaces);
            }
            return workspaceApi.List().pipe(
                map((list: WorkspaceModel[]) => {
                    store.dispatch(actionWorkspace.setList({ list }));
                    return list;
                }),
            );
        }),
    );
}

export const activeWorkspaceGuard: CanActivateFn = (route) => {
    const store = inject(Store);
    const router = inject(Router);
    const workspaceApi = inject(WorkspaceApi);
    const workspaceId = parseRouteId(route.paramMap.get('workspaceId'));

    if (workspaceId === null) {
        return router.createUrlTree(['/app/workspaces']);
    }

    return getOrFetchWorkspaces(store, workspaceApi, workspaceId).pipe(
        map((workspaces: WorkspaceModel[]) => {
            if (!workspaces || workspaces.length === 0) {
                return router.createUrlTree(['/app/workspaces/create']);
            }

            const targetWorkspace = workspaces.find((w: WorkspaceModel) => w.id === workspaceId);

            if (!targetWorkspace) {
                // Unknown workspace ID in URL
                return router.createUrlTree(['/app/workspaces']);
            }

            store.dispatch(actionWorkspace.setCurrent({ id: targetWorkspace.id }));
            return true;
        }),
        catchError((err: HttpErrorResponse) => {
            if (err?.status === 401) {
                return of(router.createUrlTree(['/auth/login']));
            }
            return of(router.createUrlTree(['/app/workspaces']));
        }),
    );
};
