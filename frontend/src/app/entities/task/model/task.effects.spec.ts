import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { TaskApi } from '../api';
import { actionTask } from './task.actions';
import { TaskEffects } from './task.effects';
import type { TaskCreateModel, TaskModel } from './task.model';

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

function makeCreatePayload(overrides: Partial<TaskCreateModel> = {}): TaskCreateModel {
    return {
        title: 'New task',
        body: '',
        projectId: 10,
        boardId: 1,
        columnId: 100,
        position: 'a0',
        ...overrides,
    };
}

describe('TaskEffects', () => {
    let actions$: Subject<Action>;
    let effects: TaskEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let createSpy: ReturnType<typeof vi.fn>;
    let updateSpy: ReturnType<typeof vi.fn>;
    let assignSpy: ReturnType<typeof vi.fn>;
    let unassignSpy: ReturnType<typeof vi.fn>;
    let deleteSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        createSpy = vi.fn();
        updateSpy = vi.fn();
        assignSpy = vi.fn();
        unassignSpy = vi.fn();
        deleteSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                TaskEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: TaskApi,
                    useValue: {
                        list: listSpy,
                        create: createSpy,
                        update: updateSpy,
                        assign: assignSpy,
                        unassign: unassignSpy,
                        delete: deleteSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(TaskEffects);
    });

    it('dispatches getListFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const task = makeTask();
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'TASK_LIST_ERR', message: 'Could not fetch tasks' }] },
        });

        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([task]));

        const sub = effects.task_list$.subscribe((a) => emitted.push(a));

        actions$.next(actionTask.getList({ query: { boardId: 1 } }));
        actions$.next(actionTask.getList({ query: { boardId: 1 } }));

        expect(emitted).toEqual([
            actionTask.getListFailed({
                errors: [{ code: 'TASK_LIST_ERR', message: 'Could not fetch tasks' }],
            }),
            actionTask.getListSuccess({ tasks: [task] }),
        ]);

        sub.unsubscribe();
    });

    it('queues rapid task creates without cancelling the first and recovers from errors', () => {
        const first = new Subject<TaskModel>();
        const second = new Subject<TaskModel>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'TASK_CREATE_ERR', message: 'Invalid task' }] },
        });

        createSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.task_create$.subscribe((a) => emitted.push(a));

        actions$.next(actionTask.create({ data: makeCreatePayload({ title: 'First' }) }));
        actions$.next(actionTask.create({ data: makeCreatePayload({ title: 'Second', position: 'a1' }) }));

        expect(createSpy).toHaveBeenCalledTimes(1);

        first.error(httpError);
        expect(createSpy).toHaveBeenCalledTimes(2);

        const created = makeTask({ id: 2, title: 'Second', position: 'a1' });
        second.next(created);
        second.complete();

        expect(emitted).toEqual([
            actionTask.createFailed({
                errors: [{ code: 'TASK_CREATE_ERR', message: 'Invalid task' }],
            }),
            actionTask.createSuccess({ task: created }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches updateFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const updated = makeTask({ id: 1, title: 'Updated' });
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'TASK_UPDATE_ERR', message: 'Update failed' }] },
        });

        updateSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(updated));

        const sub = effects.task_update$.subscribe((a) => emitted.push(a));

        actions$.next(actionTask.updateTask({ data: { taskId: 1, title: '', body: '' } }));
        actions$.next(actionTask.updateTask({ data: { taskId: 1, title: 'Updated', body: '' } }));

        expect(emitted).toEqual([
            actionTask.updateFailed({
                errors: [{ code: 'TASK_UPDATE_ERR', message: 'Update failed' }],
            }),
            actionTask.setTask({ task: updated }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches assignTaskFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'ASSIGN_ERR', message: 'Assign failed' }] },
        });

        assignSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.task_assign$.subscribe((a) => emitted.push(a));

        actions$.next(actionTask.assignTask({ action: { taskId: 1, identityId: 2 } }));
        actions$.next(actionTask.assignTask({ action: { taskId: 1, identityId: 3 } }));

        expect(emitted).toEqual([
            actionTask.assignTaskFailed({
                errors: [{ code: 'ASSIGN_ERR', message: 'Assign failed' }],
            }),
            actionTask.assignTaskSuccess({ action: { taskId: 1, identityId: 3 } }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches unassignTaskFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'UNASSIGN_ERR', message: 'Unassign failed' }] },
        });

        unassignSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.task_unassign$.subscribe((a) => emitted.push(a));

        actions$.next(actionTask.unassignTask({ action: { taskId: 1, identityId: 2 } }));
        actions$.next(actionTask.unassignTask({ action: { taskId: 1, identityId: 3 } }));

        expect(emitted).toEqual([
            actionTask.unassignTaskFailed({
                errors: [{ code: 'UNASSIGN_ERR', message: 'Unassign failed' }],
            }),
            actionTask.unassignTaskSuccess({ action: { taskId: 1, identityId: 3 } }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches deleteTaskFailed (not assignTaskFailed) on delete error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'TASK_DELETE_ERR', message: 'Delete failed' }] },
        });

        deleteSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.task_delete$.subscribe((a) => emitted.push(a));

        actions$.next(actionTask.deleteTask({ taskId: 1 }));
        actions$.next(actionTask.deleteTask({ taskId: 2 }));

        expect(emitted).toEqual([
            actionTask.deleteTaskFailed({
                errors: [{ code: 'TASK_DELETE_ERR', message: 'Delete failed' }],
            }),
            actionTask.deleteTaskSuccess({ taskId: 2 }),
        ]);

        sub.unsubscribe();
    });
});
