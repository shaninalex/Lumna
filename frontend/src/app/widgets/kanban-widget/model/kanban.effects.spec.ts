import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject, throwError } from 'rxjs';
import type { ColumnModel } from '@entities/column';
import { actionsColumns } from '@entities/column';
import type { TaskModel } from '@entities/task';
import { actionTask } from '@entities/task';
import { KanbanApi } from '../api';
import { actionKanban } from './kanban.actions';
import { KanbanEffects } from './kanban.effects';

function makeTask(overrides: Partial<TaskModel> = {}): TaskModel {
    return {
        id: 1,
        title: 'Task',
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

function makeColumn(overrides: Partial<ColumnModel> = {}): ColumnModel {
    return {
        id: 100,
        title: 'Todo',
        meta: { color: '', icon: '', expanded: false },
        boardId: 1,
        position: 'a0',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        updateAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('KanbanEffects', () => {
    let actions$: Subject<Action>;
    let effects: KanbanEffects;
    let taskActionSpy: ReturnType<typeof vi.fn>;
    let setColumnsSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        taskActionSpy = vi.fn();
        setColumnsSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                KanbanEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: KanbanApi,
                    useValue: {
                        TaskAction: taskActionSpy,
                        SetColumns: setColumnsSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(KanbanEffects);
    });

    it('persists five fast task drags in sequence without dropping any', () => {
        const responses = Array.from({ length: 5 }, () => new Subject<TaskModel>());
        const calls: string[] = [];
        const emitted: Action[] = [];

        taskActionSpy.mockImplementation((action: string, data: { taskId: number; position: string }) => {
            const idx = calls.length;
            calls.push(`${action}:${data.taskId}:${data.position}`);
            return responses[idx].asObservable();
        });

        const sub = effects.onTaskMoveEffect$.subscribe((a) => emitted.push(a));

        // Dispatch 5 rapid drags (mixed moves and transfers) before any response arrives.
        actions$.next(actionKanban.moveTask({ event: { boardId: 1, taskId: 1, position: 'a0' } }));
        actions$.next(actionKanban.transferTask({ event: { boardId: 1, taskId: 2, columnId: 101, position: 'a1' } }));
        actions$.next(actionKanban.moveTask({ event: { boardId: 1, taskId: 3, position: 'a2' } }));
        actions$.next(actionKanban.transferTask({ event: { boardId: 1, taskId: 4, columnId: 102, position: 'a3' } }));
        actions$.next(actionKanban.moveTask({ event: { boardId: 1, taskId: 5, position: 'a4' } }));

        // Only the first request should be in flight initially (concatMap serializes them).
        expect(calls).toEqual(['move_task:1:a0']);

        const expectedPositions = ['a0', 'a1', 'a2', 'a3', 'a4'];
        responses.forEach((subject, idx) => {
            subject.next(makeTask({ id: idx + 1, position: expectedPositions[idx] }));
            subject.complete();
        });

        expect(calls).toEqual([
            'move_task:1:a0',
            'change_stage:2:a1',
            'move_task:3:a2',
            'change_stage:4:a3',
            'move_task:5:a4',
        ]);
        expect(emitted).toHaveLength(5);
        expect(emitted.map((a) => a.type)).toEqual(Array(5).fill(actionTask.setTask.type));

        sub.unsubscribe();
    });

    it('persists five fast column reorders in sequence without dropping any', () => {
        const responses = Array.from({ length: 5 }, () => new Subject<ColumnModel>());
        const calls: string[] = [];
        const emitted: Action[] = [];

        setColumnsSpy.mockImplementation((data: { columnId: number; position: string }) => {
            const idx = calls.length;
            calls.push(`${data.columnId}:${data.position}`);
            return responses[idx].asObservable();
        });

        const sub = effects.onDropColumnEffect$.subscribe((a) => emitted.push(a));

        for (let i = 0; i < 5; i++) {
            actions$.next(actionKanban.dropColumn({ event: { boardId: 1, columnId: 100 + i, position: `a${i}` } }));
        }

        expect(calls).toEqual(['100:a0']);

        responses.forEach((subject, idx) => {
            subject.next(makeColumn({ id: 100 + idx, position: `a${idx}` }));
            subject.complete();
        });

        expect(calls).toEqual(['100:a0', '101:a1', '102:a2', '103:a3', '104:a4']);
        expect(emitted).toHaveLength(5);
        expect(emitted.map((a) => a.type)).toEqual(Array(5).fill(actionsColumns.loadByBoardIdSuccess.type));

        sub.unsubscribe();
    });

    it('dispatches moveTaskFailed on error and continues processing queued moves', () => {
        const secondResponse = new Subject<TaskModel>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'SERVER_ERROR', message: 'Move failed' }] },
        });

        taskActionSpy
            .mockReturnValueOnce(throwError(() => httpError))
            .mockReturnValueOnce(secondResponse.asObservable());

        const sub = effects.onTaskMoveEffect$.subscribe((a) => emitted.push(a));

        const firstEvent = { boardId: 1, taskId: 1, position: 'Zz' };
        const secondEvent = { boardId: 1, taskId: 2, position: 'a5' };

        actions$.next(actionKanban.moveTask({ event: firstEvent }));
        actions$.next(actionKanban.moveTask({ event: secondEvent }));

        secondResponse.next(makeTask({ id: 2, position: 'a5' }));
        secondResponse.complete();

        expect(emitted).toEqual([
            actionKanban.moveTaskFailed({
                event: firstEvent,
                errors: [{ code: 'SERVER_ERROR', message: 'Move failed' }],
            }),
            actionTask.setTask({ task: makeTask({ id: 2, position: 'a5' }) }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches transferTaskFailed on change_stage error', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'INVALID_STAGE', message: 'Transfer failed' }] },
        });

        taskActionSpy.mockReturnValueOnce(throwError(() => httpError));

        const sub = effects.onTaskMoveEffect$.subscribe((a) => emitted.push(a));

        const transferEvent = { boardId: 1, taskId: 7, columnId: 102, position: 'a1' };
        actions$.next(actionKanban.transferTask({ event: transferEvent }));

        expect(emitted).toEqual([
            actionKanban.transferTaskFailed({
                event: transferEvent,
                errors: [{ code: 'INVALID_STAGE', message: 'Transfer failed' }],
            }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches reorderFailed on column move error', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'REORDER_FAILED', message: 'Column reorder failed' }] },
        });

        setColumnsSpy.mockReturnValueOnce(throwError(() => httpError));

        const sub = effects.onDropColumnEffect$.subscribe((a) => emitted.push(a));

        actions$.next(actionKanban.dropColumn({ event: { boardId: 1, columnId: 100, position: 'Zz' } }));

        expect(emitted).toEqual([
            actionsColumns.reorderFailed({
                errors: [{ code: 'REORDER_FAILED', message: 'Column reorder failed' }],
            }),
        ]);

        sub.unsubscribe();
    });
});
