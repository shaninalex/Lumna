import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Router } from '@angular/router';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, of, switchMap, tap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { WorkspaceApi } from '../api';
import { actionWorkspace } from './workspace.actions';

@Injectable()
export class WorkspaceEffects {
    private actions$ = inject(Actions);
    private api = inject(WorkspaceApi);
    private router = inject(Router);

    workspace_list$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionWorkspace.getList),
            switchMap(() =>
                this.api.List().pipe(
                    map((list) => actionWorkspace.setList({ list })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionWorkspace.getListFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    workspace_create$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionWorkspace.create),
            concatMap((action) =>
                this.api.Create(action.data).pipe(
                    map((workspace) => actionWorkspace.created({ data: workspace })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionWorkspace.createFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    workspace_created$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(actionWorkspace.created),
                map((action) => action.data.id),
                tap((id) => {
                    void this.router.navigate(['/app/w', id]);
                }),
            );
        },
        { dispatch: false },
    );

    remove$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionWorkspace.remove),
            concatMap((action) =>
                this.api.remove(action.id).pipe(
                    map(() => actionWorkspace.removeSuccess({ id: action.id })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionWorkspace.removeFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    __workspace_remove_success$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(actionWorkspace.removeSuccess),
                tap(() => {
                    void this.router.navigate(['/app/workspaces']);
                }),
            );
        },
        { dispatch: false },
    );
}
