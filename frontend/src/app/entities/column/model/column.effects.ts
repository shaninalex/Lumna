import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, of, switchMap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { ColumnApi } from '../api';
import { actionsColumns } from './column.actions';

@Injectable()
export class ColumnEffects {
    private actions$ = inject(Actions);
    private api = inject(ColumnApi);

    list_columns$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionsColumns.loadByBoardId),
            switchMap((action) =>
                this.api.list(action.boardId).pipe(
                    map((statuses) => actionsColumns.loadByBoardIdSuccess({ columns: statuses })),
                    catchError((err: HttpErrorResponse) =>
                        of(
                            actionsColumns.loadByBoardIdFailed({
                                errors: fromErrorResponse(err),
                            }),
                        ),
                    ),
                ),
            ),
        );
    });

    column_create$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionsColumns.create),
            concatMap((action) =>
                this.api.create(action.payload).pipe(
                    map((column) => actionsColumns.createSuccess({ column })),
                    catchError((err: HttpErrorResponse) =>
                        of(
                            actionsColumns.createFailed({
                                errors: fromErrorResponse(err),
                            }),
                        ),
                    ),
                ),
            ),
        );
    });

    column_delete$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionsColumns.deleteStage),
            concatMap((action) =>
                this.api.delete(action.data).pipe(
                    map((data) => actionsColumns.deleteStageSuccess({ data })),
                    catchError((err: HttpErrorResponse) =>
                        of(
                            actionsColumns.deleteStageFailed({
                                errors: fromErrorResponse(err),
                            }),
                        ),
                    ),
                ),
            ),
        );
    });
}
