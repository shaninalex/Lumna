import { inject, Injectable } from '@angular/core';
import type { HttpErrorResponse } from '@angular/common/http';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { catchError, concatMap, map, of, switchMap } from 'rxjs';
import { fromErrorResponse } from '@shared/models';
import { BoardApi } from '../api/board.api';
import { actionBoard } from './board.actions';

@Injectable()
export class BoardEffects {
    private actions$ = inject(Actions);
    private listApi = inject(BoardApi);

    list$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionBoard.getList),
            switchMap((action) =>
                this.listApi.list(action.projectId).pipe(
                    map((boards) => actionBoard.setList({ boards })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionBoard.getListFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });

    create$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionBoard.create),
            concatMap((action) =>
                this.listApi.create(action.data).pipe(
                    map((board) => actionBoard.createSuccess({ board })),
                    catchError((err: HttpErrorResponse) =>
                        of(actionBoard.createFailed({ errors: fromErrorResponse(err) })),
                    ),
                ),
            ),
        );
    });
}
