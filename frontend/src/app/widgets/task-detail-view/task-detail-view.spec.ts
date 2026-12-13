import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Action, provideStore, Store } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { AppRoutes } from '@core';
import { actionBoard, BoardModel, boardReducer } from '@entities/board';
import { actionTask, TaskModel, taskReducer } from '@entities/task';
import { TaskDetailView } from './task-detail-view';

function makeTask(overrides: Partial<TaskModel> = {}): TaskModel {
    return {
        id: 1,
        title: 'Initial title',
        body: '<p>Initial body</p>',
        completed: false,
        meta: '',
        projectId: 10,
        boardId: 20,
        columnId: 30,
        position: 'a0',
        ownerId: 100,
        assignees: [],
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

function makeBoard(overrides: Partial<BoardModel> = {}): BoardModel {
    return {
        id: 20,
        title: 'Sprint 42',
        description: '',
        projectId: 10,
        stageCount: 3,
        issueCount: 1,
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('TaskDetailView', () => {
    let store: Store;
    let actions$: Subject<Action>;

    beforeEach(async () => {
        actions$ = new Subject<Action>();

        await TestBed.configureTestingModule({
            imports: [TaskDetailView],
            providers: [
                provideRouter([]),
                provideStore({
                    task: taskReducer,
                    board: boardReducer,
                }),
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: AppRoutes,
                    useValue: {
                        board: (id: number) => ['/app', 'w', 1, 'p', 10, 'board', id],
                    },
                },
            ],
        }).compileComponents();

        store = TestBed.inject(Store);
    });

    it('preserves edits in progress when the store re-emits the same task', async () => {
        store.dispatch(actionBoard.setList({ boards: [makeBoard()] }));
        store.dispatch(actionTask.setTask({ task: makeTask() }));

        const fixture = TestBed.createComponent(TaskDetailView);
        fixture.componentRef.setInput('taskId', 1);
        await fixture.whenStable();

        const component = fixture.componentInstance;
        expect(component.taskEditFormModel()).toEqual({
            taskId: 1,
            title: 'Initial title',
            body: '<p>Initial body</p>',
        });

        // Simulate user editing title and body in progress.
        component.taskEditForm.title().value.set('Edited title');
        component.onBodyChange('<p>Edited body</p>');
        await fixture.whenStable();

        // Toggling an assignee or refetching the task list updates the store entity.
        store.dispatch(
            actionTask.assignTaskSuccess({
                action: { taskId: 1, identityId: 200 },
            }),
        );
        store.dispatch(
            actionTask.getListSuccess({
                tasks: [makeTask({ assignees: [200] })],
            }),
        );
        await fixture.whenStable();

        expect(component.taskEditFormModel()).toEqual({
            taskId: 1,
            title: 'Edited title',
            body: '<p>Edited body</p>',
        });
    });

    it('re-initializes the form and clears body when switching to another task', async () => {
        store.dispatch(actionBoard.setList({ boards: [makeBoard()] }));
        store.dispatch(
            actionTask.getListSuccess({
                tasks: [
                    makeTask({ id: 1, title: 'Task 1', body: '<p>Body 1</p>' }),
                    makeTask({ id: 2, title: 'Task 2', body: undefined }),
                ],
            }),
        );

        const fixture = TestBed.createComponent(TaskDetailView);
        fixture.componentRef.setInput('taskId', 1);
        await fixture.whenStable();

        const component = fixture.componentInstance;
        expect(component.taskEditFormModel().body).toBe('<p>Body 1</p>');

        fixture.componentRef.setInput('taskId', 2);
        await fixture.whenStable();

        expect(component.taskEditFormModel()).toEqual({
            taskId: 2,
            title: 'Task 2',
            body: '',
        });
    });

    it('shows and clears the spinner reactively on updateTask and updateFailed in zoneless mode', async () => {
        store.dispatch(actionBoard.setList({ boards: [makeBoard()] }));
        store.dispatch(actionTask.setTask({ task: makeTask() }));

        const fixture = TestBed.createComponent(TaskDetailView);
        fixture.componentRef.setInput('taskId', 1);
        await fixture.whenStable();

        const getSpinner = () => fixture.nativeElement.querySelector('mat-progress-spinner');
        expect(getSpinner()).toBeNull();

        actions$.next(
            actionTask.updateTask({
                data: { taskId: 1, title: 'Updated', body: '' },
            }),
        );
        await fixture.whenStable();
        expect(getSpinner()).not.toBeNull();

        actions$.next(actionTask.updateFailed({ errors: [{ code: 'err', message: 'failed' }] }));
        await fixture.whenStable();
        expect(getSpinner()).toBeNull();
    });

    it('renders the actual board title in the breadcrumb instead of a hard-coded label', async () => {
        store.dispatch(actionBoard.setList({ boards: [makeBoard({ id: 20, title: 'Release Board' })] }));
        store.dispatch(actionTask.setTask({ task: makeTask({ boardId: 20 }) }));

        const fixture = TestBed.createComponent(TaskDetailView);
        fixture.componentRef.setInput('taskId', 1);
        await fixture.whenStable();

        const link: HTMLAnchorElement | null = fixture.nativeElement.querySelector('.lu-breadcrumb a');
        expect(link?.textContent?.trim()).toBe('Release Board');
    });
});
