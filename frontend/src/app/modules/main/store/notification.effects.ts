import { Injectable, inject } from '@angular/core';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { map } from 'rxjs';
import { actionUI } from '@core/store/ui';
import { actionBoard } from '@entities/board';
import { actionsColumns } from '@entities/column';
import { actionInvitation } from '@entities/invitation';
import { actionMember } from '@entities/member';
import { actionProject } from '@entities/project';
import { actionActiveSession } from '@entities/session';
import { actionTask } from '@entities/task';
import { actionUser } from '@entities/user';
import { actionWorkspace } from '@entities/workspace';
import { actionKanban } from '@widgets/kanban-widget';

@Injectable()
export class NotificationEffects {
    private actions$ = inject(Actions);

    /**
     * Routes domain failure actions to the global notification UI.
     * Actions handled inline by forms (e.g. login, change password) are intentionally omitted.
     */
    showActionErrors$ = createEffect(() => {
        return this.actions$.pipe(
            ofType(
                actionWorkspace.getListFailed,
                actionWorkspace.createFailed,
                actionWorkspace.removeFailed,
                actionProject.getListFailed,
                actionProject.createFailed,
                actionProject.patchFailed,
                actionProject.deleteFailed,
                actionBoard.getListFailed,
                actionBoard.createFailed,
                actionsColumns.loadByBoardIdFailed,
                actionsColumns.createFailed,
                actionsColumns.reorderFailed,
                actionsColumns.deleteStageFailed,
                actionTask.getListFailed,
                actionTask.createFailed,
                actionTask.updateFailed,
                actionTask.assignTaskFailed,
                actionTask.unassignTaskFailed,
                actionTask.deleteTaskFailed,
                actionInvitation.getListFailed,
                actionInvitation.createFailed,
                actionInvitation.deleteFailed,
                actionInvitation.revokeFailed,
                actionMember.getListFailed,
                actionMember.removeMemberFailed,
                actionActiveSession.loadFailed,
                actionActiveSession.revokeFailed,
                actionActiveSession.revokeOthersFailed,
                actionUser.updateFailed,
                actionUser.deleteFailed,
                actionKanban.moveTaskFailed,
                actionKanban.transferTaskFailed,
            ),
            map(({ errors }) => actionUI.notifyErrors({ errors })),
        );
    });
}
