import { Actions, createEffect, ofType } from '@ngrx/effects';
import { inject, Injectable } from '@angular/core';
import { filter, map, tap } from 'rxjs';
import { ROUTER_NAVIGATED } from '@ngrx/router-store';
import { LocalStorageService } from '@shared/services';
import { actionBoard } from '@entities/board';
import { actionSession } from '@core/store';
import { actionWorkspace } from '@entities/workspace';
import { actionProject } from '@entities/project';
import { actionMember } from '@entities/member';
import { actionsColumns } from '@entities/column';
import { actionTask } from '@entities/task';

@Injectable()
export class MainEffects {
    private actions$ = inject(Actions);
    private localStorageService = inject(LocalStorageService);

    routeChanged$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(ROUTER_NAVIGATED),
                map((action) => action.payload.event.url),
                filter((url: string) => url.startsWith('/app')),
                tap((url) => this.localStorageService.set('last_url', url)),
            );
        },
        { dispatch: false },
    );

    authenticated_successfull$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionSession.authenticated),
            map(() => actionWorkspace.getList()),
        );
    });

    setCurrentWorkspace$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionWorkspace.setCurrent),
            map((action) => action.id),
            filter((id) => id !== null),
            map((id) => actionProject.getList({ workspaceId: id })),
        );
    });

    onSetCurrentProject$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionProject.setCurrent),
            map((action) => action.id),
            filter((id) => id !== null),
            map((id) => actionBoard.getList({ projectId: id })),
        );
    });

    onSetCurrentWorkspace$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionWorkspace.setCurrent),
            map((action) => action.id),
            filter((id) => id !== null),
            map((id) => actionMember.getList({ workspaceId: id })),
        );
    });

    deleteTasksAfterColumnDelete$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(actionsColumns.deleteStageSuccess),
            map((action) => action.data.tasks),
            filter((tasks): tasks is number[] => Array.isArray(tasks) && tasks.length > 0),
            map((tasks) => actionTask.deleteTaskBatch({ tasks })),
        );
    });
}
