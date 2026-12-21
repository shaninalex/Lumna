import { actionTask } from './task.actions';
import type { TaskModel } from './task.model';
import { taskAdapter, taskReducer } from './task.store';

function makeTask(overrides: Partial<TaskModel> = {}): TaskModel {
    return {
        id: 1,
        title: 'Task 1',
        body: '',
        completed: false,
        meta: '',
        projectId: 10,
        boardId: 1,
        columnId: 100,
        position: 'a0',
        ownerId: 1,
        assignees: [],
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('taskReducer', () => {
    const selectors = taskAdapter.getSelectors();

    it('removes all specified tasks on deleteTaskBatch', () => {
        const t1 = makeTask({ id: 1, columnId: 100 });
        const t2 = makeTask({ id: 2, columnId: 100 });
        const t3 = makeTask({ id: 3, columnId: 101 });

        let state = taskReducer(undefined, actionTask.getListSuccess({ tasks: [t1, t2, t3] }));
        state = taskReducer(state, actionTask.deleteTaskBatch({ tasks: [1, 2] }));

        expect(selectors.selectAll(state)).toEqual([t3]);
    });

    it('adds an assignee idempotently on assignTaskSuccess', () => {
        const t1 = makeTask({ id: 1, assignees: [10] });
        let state = taskReducer(undefined, actionTask.getListSuccess({ tasks: [t1] }));

        state = taskReducer(
            state,
            actionTask.assignTaskSuccess({ action: { taskId: 1, identityId: 10 } }),
        );
        expect(state.entities[1]?.assignees).toEqual([10]);

        state = taskReducer(
            state,
            actionTask.assignTaskSuccess({ action: { taskId: 1, identityId: 20 } }),
        );
        expect(state.entities[1]?.assignees).toEqual([10, 20]);
    });

    it('removes an assignee idempotently on unassignTaskSuccess', () => {
        const t1 = makeTask({ id: 1, assignees: [10, 20] });
        let state = taskReducer(undefined, actionTask.getListSuccess({ tasks: [t1] }));

        state = taskReducer(
            state,
            actionTask.unassignTaskSuccess({ action: { taskId: 1, identityId: 10 } }),
        );
        expect(state.entities[1]?.assignees).toEqual([20]);

        state = taskReducer(
            state,
            actionTask.unassignTaskSuccess({ action: { taskId: 1, identityId: 10 } }),
        );
        expect(state.entities[1]?.assignees).toEqual([20]);
    });
});
