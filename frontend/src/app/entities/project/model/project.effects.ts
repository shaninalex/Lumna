import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, of, switchMap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { ProjectApi } from '../api/project.service';
import { actionProject } from './project.actions';

@Injectable()
export class ProjectEffects {
    private actions$ = inject(Actions);
    private projectsApi = inject(ProjectApi);

    get_projects_list$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionProject.getList),
            switchMap((action) =>
                this.projectsApi.GetProjects(action.workspaceId).pipe(
                    map((data) => actionProject.setList({ projects: data })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionProject.getListFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    create_project$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionProject.create),
            concatMap((action) =>
                this.projectsApi.CreateProject(action.payload).pipe(
                    map((data) => actionProject.createSuccessful({ project: data })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionProject.createFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    update_project$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionProject.patch),
            concatMap((action) =>
                this.projectsApi.Patch(action.id, action.data).pipe(
                    map((data) => actionProject.patchSuccessful({ data })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionProject.patchFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    remove_project$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionProject.delete),
            concatMap((action) =>
                this.projectsApi.DeleteProject(action.projectId).pipe(
                    map(() => actionProject.deleteSuccessful({ projectId: action.projectId })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionProject.deleteFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });
}
