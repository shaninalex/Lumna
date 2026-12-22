import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, mergeMap, of, switchMap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { TaskApi } from '../api';
import { actionTask } from './task.actions';

@Injectable()
export class TaskEffects {
    private actions$ = inject(Actions);
    private api = inject(TaskApi);

    task_list$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionTask.getList),
            switchMap((action) =>
                this.api.list(action.query).pipe(
                    map((tasks) => actionTask.getListSuccess({ tasks })),
                    catchError((err: HttpErrorResponse) =>
                        of(
                            actionTask.getListFailed({
                                errors: fromErrorResponse(err),
                            }),
                        ),
                    ),
                ),
            ),
        );
    });

    task_create$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionTask.create),
            concatMap((action) =>
                this.api.create(action.data).pipe(
                    map((task) => actionTask.createSuccess({ task })),
                    catchError((err: HttpErrorResponse) =>
                        of(
                            actionTask.createFailed({
                                errors: fromErrorResponse(err),
                            }),
                        ),
                    ),
                ),
            ),
        );
    });

    task_update$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionTask.updateTask),
            concatMap((action) =>
                this.api.update(action.data).pipe(
                    map((task) => actionTask.setTask({ task })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionTask.updateFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    task_assign$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionTask.assignTask),
            mergeMap((action) =>
                this.api.assign(action.action).pipe(
                    map(() =>
                        actionTask.assignTaskSuccess({
                            action: {
                                taskId: action.action.taskId,
                                identityId: action.action.identityId,
                            },
                        }),
                    ),
                    catchError((err: HttpErrorResponse) =>
                        of(actionTask.assignTaskFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    task_unassign$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionTask.unassignTask),
            mergeMap((action) =>
                this.api.unassign(action.action).pipe(
                    map(() =>
                        actionTask.unassignTaskSuccess({
                            action: {
                                taskId: action.action.taskId,
                                identityId: action.action.identityId,
                            },
                        }),
                    ),
                    catchError((err: HttpErrorResponse) =>
                        of(actionTask.unassignTaskFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    task_delete$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionTask.deleteTask),
            mergeMap((action) =>
                this.api.delete(action.taskId).pipe(
                    map(() => actionTask.deleteTaskSuccess({ taskId: action.taskId })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionTask.deleteTaskFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });
}
