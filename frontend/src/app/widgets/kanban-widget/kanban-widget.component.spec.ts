import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import type { CdkDragDrop } from '@angular/cdk/drag-drop';
import { MatSnackBar } from '@angular/material/snack-bar';
import { Action, provideStore, Store } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { firstValueFrom, Subject } from 'rxjs';
import { AppRoutes } from '@core';
import { actionBoard, BoardModel, boardReducer } from '@entities/board';
import { actionsColumns, ColumnModel, statusReducer } from '@entities/column';
import { memberReducer } from '@entities/member';
import { projectReducer } from '@entities/project';
import { actionTask, TaskModel, taskReducer } from '@entities/task';
import { workspaceReducer } from '@entities/workspace';
import { actionKanban } from './model/kanban.actions';
import type { KanbanCard, KanbanColumn } from './model/kanban.models';
import { KanbanBoardWidget } from './kanban-widget.component';

function makeBoard(overrides: Partial<BoardModel> = {}): BoardModel {
    return {
        id: 1,
        title: 'Board Alpha',
        description: '',
        projectId: 10,
        stageCount: 2,
        issueCount: 3,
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

function makeDropEvent<T>(
    prevData: T[],
    nextData: T[],
    previousIndex: number,
    currentIndex: number,
    itemData: T,
    sameContainer: boolean,
): CdkDragDrop<T[]> {
    const prevContainer = { data: prevData };
    const container = sameContainer ? prevContainer : { data: nextData };
    return {
        previousIndex,
        currentIndex,
        previousContainer: prevContainer,
        container,
        item: { data: itemData },
    } as unknown as CdkDragDrop<T[]>;
}

describe('KanbanBoardWidget', () => {
    let store: Store;
    let actions$: Subject<Action>;
    let snackBarOpenSpy: ReturnType<typeof vi.fn>;

    beforeEach(async () => {
        actions$ = new Subject<Action>();
        snackBarOpenSpy = vi.fn();

        await TestBed.configureTestingModule({
            imports: [KanbanBoardWidget],
            providers: [
                provideRouter([]),
                provideStore({
                    board: boardReducer,
                    column: statusReducer,
                    task: taskReducer,
                    project: projectReducer,
                    member: memberReducer,
                    workspace: workspaceReducer,
                }),
                { provide: Actions, useValue: new Actions(actions$) },
                { provide: MatSnackBar, useValue: { open: snackBarOpenSpy } },
                {
                    provide: AppRoutes,
                    useValue: {
                        task: (boardId: number, taskId: number) => ['/board', boardId, 'task', taskId],
                    },
                },
            ],
        }).compileComponents();

        store = TestBed.inject(Store);
    });

    function seedBoard1() {
        store.dispatch(actionBoard.setList({ boards: [makeBoard({ id: 1, title: 'Board Alpha' })] }));
        store.dispatch(
            actionsColumns.loadByBoardIdSuccess({
                columns: [
                    makeColumn({ id: 100, boardId: 1, title: 'Todo', position: 'a0' }),
                    makeColumn({ id: 101, boardId: 1, title: 'Doing', position: 'a1' }),
                ],
            }),
        );
        store.dispatch(
            actionTask.getListSuccess({
                tasks: [
                    makeTask({ id: 1, boardId: 1, columnId: 100, title: 'Task 1', position: 'a0' }),
                    makeTask({ id: 2, boardId: 1, columnId: 100, title: 'Task 2', position: 'a1' }),
                    makeTask({ id: 3, boardId: 1, columnId: 101, title: 'Task 3', position: 'a0' }),
                ],
            }),
        );
    }

    function getColumnTasks(el: HTMLElement): string[][] {
        return Array.from(el.querySelectorAll('.board-column')).map((col) =>
            Array.from(col.querySelectorAll('.task-card-link')).map((a) => a.textContent?.trim() ?? ''),
        );
    }

    it('rolls back a failed same-column move and shows an error toast', async () => {
        seedBoard1();
        const dispatchSpy = vi.spyOn(store, 'dispatch');

        const fixture = TestBed.createComponent(KanbanBoardWidget);
        fixture.componentRef.setInput('boardId', 1);
        await fixture.whenStable();

        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Task 1', 'Task 2'], ['Task 3']]);

        const columns = await firstValueFrom(fixture.componentInstance.kolumns$);
        const todoCol = columns[0];
        const dropEvent = makeDropEvent<KanbanCard>(
            todoCol.tasks,
            todoCol.tasks,
            1,
            0,
            todoCol.tasks[1],
            true,
        );
        fixture.componentInstance.dropTask(dropEvent, todoCol);
        await fixture.whenStable();

        // Optimistically reordered.
        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Task 2', 'Task 1'], ['Task 3']]);

        const moveAction = dispatchSpy.mock.calls
            .map(([a]) => a as unknown as Action)
            .find((a) => a.type === actionKanban.moveTask.type) as ReturnType<typeof actionKanban.moveTask>;
        expect(moveAction).toBeDefined();

        // Simulate server failure.
        actions$.next(
            actionKanban.moveTaskFailed({
                event: moveAction.event,
                errors: [{ code: 'ERR', message: 'Could not move card' }],
            }),
        );
        await fixture.whenStable();

        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Task 1', 'Task 2'], ['Task 3']]);
        expect(snackBarOpenSpy).toHaveBeenCalledWith('Could not move card', 'Dismiss', { duration: 5000 });
    });

    it('rolls back a failed cross-column transfer and shows an error toast', async () => {
        seedBoard1();
        const dispatchSpy = vi.spyOn(store, 'dispatch');

        const fixture = TestBed.createComponent(KanbanBoardWidget);
        fixture.componentRef.setInput('boardId', 1);
        await fixture.whenStable();

        const columns = await firstValueFrom(fixture.componentInstance.kolumns$);
        const todoCol = columns[0];
        const doingCol = columns[1];

        const dropEvent = makeDropEvent<KanbanCard>(
            todoCol.tasks,
            doingCol.tasks,
            0,
            0,
            todoCol.tasks[0],
            false,
        );
        fixture.componentInstance.dropTask(dropEvent, doingCol);
        await fixture.whenStable();

        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Task 2'], ['Task 1', 'Task 3']]);

        const transferAction = dispatchSpy.mock.calls
            .map(([a]) => a as unknown as Action)
            .find((a) => a.type === actionKanban.transferTask.type) as ReturnType<
            typeof actionKanban.transferTask
        >;
        expect(transferAction).toBeDefined();

        actions$.next(
            actionKanban.transferTaskFailed({
                event: transferAction.event,
                errors: [{ code: 'ERR', message: 'Transfer rejected' }],
            }),
        );
        await fixture.whenStable();

        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Task 1', 'Task 2'], ['Task 3']]);
        expect(snackBarOpenSpy).toHaveBeenCalledWith('Transfer rejected', 'Dismiss', { duration: 5000 });
    });

    it('rolls back a failed column reorder and shows an error toast', async () => {
        seedBoard1();

        const fixture = TestBed.createComponent(KanbanBoardWidget);
        fixture.componentRef.setInput('boardId', 1);
        await fixture.whenStable();

        const getColumnTitles = () =>
            Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.column-title')).map((el) =>
                el.textContent?.trim(),
            );
        expect(getColumnTitles()).toEqual(['Todo', 'Doing']);

        const columns = await firstValueFrom(fixture.componentInstance.kolumns$);
        const dropEvent = makeDropEvent<KanbanColumn>(columns, columns, 1, 0, columns[1], true);
        fixture.componentInstance.dropColumn(dropEvent);
        await fixture.whenStable();

        expect(getColumnTitles()).toEqual(['Doing', 'Todo']);

        actions$.next(
            actionsColumns.reorderFailed({
                errors: [{ code: 'ERR', message: 'Column move failed' }],
            }),
        );
        await fixture.whenStable();

        expect(getColumnTitles()).toEqual(['Todo', 'Doing']);
        expect(snackBarOpenSpy).toHaveBeenCalledWith('Column move failed', 'Dismiss', { duration: 5000 });
    });

    it('handles five fast drags in a row without rank errors while requests are in flight', async () => {
        seedBoard1();
        const dispatchSpy = vi.spyOn(store, 'dispatch');

        const fixture = TestBed.createComponent(KanbanBoardWidget);
        fixture.componentRef.setInput('boardId', 1);
        await fixture.whenStable();

        // Perform 5 consecutive drags without resolving any store updates in between.
        for (let i = 0; i < 5; i++) {
            const cols = await firstValueFrom(fixture.componentInstance.kolumns$);
            if (i % 2 === 0) {
                const col = cols[0];
                fixture.componentInstance.dropTask(
                    makeDropEvent<KanbanCard>(col.tasks, col.tasks, col.tasks.length - 1, 0, col.tasks[col.tasks.length - 1], true),
                    col,
                );
            } else {
                const from = cols[0];
                const to = cols[1];
                fixture.componentInstance.dropTask(
                    makeDropEvent<KanbanCard>(from.tasks, to.tasks, 0, 0, from.tasks[0], false),
                    to,
                );
                // Move one back so col 0 still has 2 items for next iteration
                const after = await firstValueFrom(fixture.componentInstance.kolumns$);
                if (after[0].tasks.length < 2) {
                    fixture.componentInstance.dropTask(
                        makeDropEvent<KanbanCard>(after[1].tasks, after[0].tasks, 0, 0, after[1].tasks[0], false),
                        after[0],
                    );
                }
            }
        }

        const dragActions = dispatchSpy.mock.calls
            .map(([a]) => a as unknown as Action)
            .filter(
                (a) => a.type === actionKanban.moveTask.type || a.type === actionKanban.transferTask.type,
            );
        expect(dragActions.length).toBeGreaterThanOrEqual(5);
    });

    it('reloads board title, columns, and tasks when switching boardId on the same instance', async () => {
        seedBoard1();
        store.dispatch(
            actionBoard.setList({
                boards: [
                    makeBoard({ id: 1, title: 'Board Alpha' }),
                    makeBoard({ id: 2, title: 'Board Beta' }),
                ],
            }),
        );
        store.dispatch(
            actionsColumns.loadByBoardIdSuccess({
                columns: [makeColumn({ id: 200, boardId: 2, title: 'Backlog', position: 'a0' })],
            }),
        );
        store.dispatch(
            actionTask.getListSuccess({
                tasks: [makeTask({ id: 20, boardId: 2, columnId: 200, title: 'Beta Task', position: 'a0' })],
            }),
        );

        const dispatchSpy = vi.spyOn(store, 'dispatch');

        const fixture = TestBed.createComponent(KanbanBoardWidget);
        fixture.componentRef.setInput('boardId', 1);
        await fixture.whenStable();

        expect(fixture.nativeElement.querySelector('h2')?.textContent?.trim()).toBe('Board Alpha');
        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Task 1', 'Task 2'], ['Task 3']]);

        dispatchSpy.mockClear();

        // Switch boardId on the reused component instance.
        fixture.componentRef.setInput('boardId', 2);
        await fixture.whenStable();

        expect(dispatchSpy).toHaveBeenCalledWith(actionTask.getList({ query: { boardId: 2 } }));
        expect(dispatchSpy).toHaveBeenCalledWith(actionsColumns.loadByBoardId({ boardId: 2 }));
        expect(fixture.nativeElement.querySelector('h2')?.textContent?.trim()).toBe('Board Beta');
        expect(
            Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.column-title')).map((el) =>
                el.textContent?.trim(),
            ),
        ).toEqual(['Backlog']);
        expect(getColumnTasks(fixture.nativeElement)).toEqual([['Beta Task']]);
    });
});
