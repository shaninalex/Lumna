import { TestBed } from '@angular/core/testing';
import { Actions } from '@ngrx/effects';
import type { Action } from '@ngrx/store';
import { Subject } from 'rxjs';
import { actionSession } from '@core/store/session';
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
import { NotificationEffects } from './notification.effects';

describe('NotificationEffects', () => {
    let actions$: Subject<Action>;
    let effects: NotificationEffects;

    beforeEach(() => {
        actions$ = new Subject<Action>();

        TestBed.configureTestingModule({
            providers: [
                NotificationEffects,
                { provide: Actions, useValue: new Actions(actions$) },
            ],
        });

        effects = TestBed.inject(NotificationEffects);
    });

    it('maps domain failure actions to actionUI.notifyErrors', () => {
        const emitted: Action[] = [];
        const sub = effects.showActionErrors$.subscribe((action) => emitted.push(action));

        const samples: Action[] = [
            actionKanban.moveTaskFailed({
                event: {
                    boardId: 1,
                    taskId: 100,
                    position: 'a1',
                },
                errors: [{ code: 'E_MOVE', message: 'Could not move card' }],
            }),
            actionsColumns.reorderFailed({
                errors: [{ code: 'E_COL', message: 'Column move failed' }],
            }),
            actionInvitation.revokeFailed({
                errors: [{ code: 'E_INV', message: 'Revoke failed' }],
            }),
            actionTask.deleteTaskFailed({
                errors: [{ code: 'E_TASK', message: 'Delete task failed' }],
            }),
            actionProject.createFailed({
                errors: [{ code: 'E_PROJ', message: 'Create project failed' }],
            }),
            actionBoard.getListFailed({
                errors: [{ code: 'E_BOARD', message: 'Load boards failed' }],
            }),
            actionWorkspace.removeFailed({
                errors: [{ code: 'E_WS', message: 'Remove workspace failed' }],
            }),
            actionMember.removeMemberFailed({
                errors: [{ code: 'E_MEM', message: 'Remove member failed' }],
            }),
            actionActiveSession.revokeFailed({
                errors: [{ code: 'E_SESS', message: 'Revoke session failed' }],
            }),
            actionUser.updateFailed({
                errors: [{ code: 'E_USER', message: 'Update profile failed' }],
            }),
        ];

        for (const action of samples) {
            actions$.next(action);
        }

        expect(emitted).toEqual([
            actionUI.notifyErrors({ errors: [{ code: 'E_MOVE', message: 'Could not move card' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_COL', message: 'Column move failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_INV', message: 'Revoke failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_TASK', message: 'Delete task failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_PROJ', message: 'Create project failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_BOARD', message: 'Load boards failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_WS', message: 'Remove workspace failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_MEM', message: 'Remove member failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_SESS', message: 'Revoke session failed' }] }),
            actionUI.notifyErrors({ errors: [{ code: 'E_USER', message: 'Update profile failed' }] }),
        ]);

        sub.unsubscribe();
    });

    it('does not emit global notifications for inline-handled form failures', () => {
        const emitted: Action[] = [];
        const sub = effects.showActionErrors$.subscribe((action) => emitted.push(action));

        actions$.next(
            actionSession.authenticateFailed({
                errors: [{ code: 'AUTH', message: 'Invalid credentials' }],
            }),
        );
        actions$.next(
            actionUser.changePasswordFailed({
                errors: [{ code: 'PASS', message: 'Wrong password' }],
            }),
        );

        expect(emitted).toEqual([]);
        sub.unsubscribe();
    });
});
