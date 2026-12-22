import { Injectable, inject } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, of } from 'rxjs';
import { actionsColumns } from '@entities/column';
import { actionTask } from '@entities/task';
import { fromErrorResponse } from '@shared/models';
import { KanbanApi } from '../api';
import { actionKanban } from './kanban.actions';

@Injectable()
export class KanbanEffects {
    private actions$ = inject(Actions);
    private kanbanApi = inject(KanbanApi);

    onDropColumnEffect$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionKanban.dropColumn),
            concatMap((action) =>
                this.kanbanApi.SetColumns(action.event).pipe(
                    map((column) => actionsColumns.loadByBoardIdSuccess({ columns: [column] })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionsColumns.reorderFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    onTaskMoveEffect$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionKanban.moveTask, actionKanban.transferTask),
            concatMap((action) => {
                if (action.type === actionKanban.moveTask.type) {
                    return this.kanbanApi.TaskAction('move_task', action.event).pipe(
                        map((task) => actionTask.setTask({ task })),
                        catchError((err: HttpErrorResponse) =>
                            of(
                                actionKanban.moveTaskFailed({
                                    event: action.event,
                                    errors: fromErrorResponse(err),
                                }),
                            ),
                        ),
                    );
                }

                return this.kanbanApi.TaskAction('change_stage', action.event).pipe(
                    map((task) => actionTask.setTask({ task })),
                    catchError((err: HttpErrorResponse) =>
                        of(
                            actionKanban.transferTaskFailed({
                                event: action.event,
                                errors: fromErrorResponse(err),
                            }),
                        ),
                    ),
                );
            }),
        );
    });
}
