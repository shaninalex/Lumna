import { TestBed } from '@angular/core/testing';
import { Action, provideStore, Store } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { actionUI } from '@core/store/ui';
import { actionTask, taskCreateModelDefault, type TaskModel } from '@entities/task';
import { TaskColumnForm } from './task-column-form';

function makeTask(overrides: Partial<TaskModel> = {}): TaskModel {
    return {
        id: 1,
        title: 'First task',
        body: '',
        completed: false,
        meta: '',
        projectId: 5,
        boardId: 2,
        columnId: 10,
        position: 'a0',
        ownerId: 1,
        assignees: [],
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('TaskColumnForm', () => {
    let store: Store;
    let actions$: Subject<Action>;

    beforeEach(async () => {
        actions$ = new Subject<Action>();

        await TestBed.configureTestingModule({
            imports: [TaskColumnForm],
            providers: [
                provideStore({}, { runtimeChecks: { strictActionImmutability: true } }),
                { provide: Actions, useValue: new Actions(actions$) },
            ],
        }).compileComponents();

        store = TestBed.inject(Store);
    });

    it('does not mutate taskCreateModelDefault and supports repeated frozen dispatches', async () => {
        const dispatchSpy = vi.spyOn(store, 'dispatch');

        const fixture = TestBed.createComponent(TaskColumnForm);
        fixture.componentRef.setInput('position', 'bottom');
        fixture.componentRef.setInput('columnId', 10);
        fixture.componentRef.setInput('boardId', 2);
        fixture.componentRef.setInput('taskCount', 0);
        fixture.componentRef.setInput('projectId', 5);
        fixture.componentRef.setInput('nextPosition', 'a0');
        await fixture.whenStable();

        const component = fixture.componentInstance;
        component.taskEditFormModel.update((m) => ({ ...m, title: 'First task' }));
        component.submit(new Event('submit'));

        expect(taskCreateModelDefault).toEqual({
            title: '',
            body: '',
            projectId: 0,
            position: '',
            columnId: 0,
            boardId: 0,
        });
        expect(dispatchSpy).toHaveBeenNthCalledWith(
            1,
            actionTask.create({
                data: {
                    title: 'First task',
                    body: '',
                    projectId: 5,
                    position: 'a0',
                    columnId: 10,
                    boardId: 2,
                },
            }),
        );

        // Complete first creation so form resets and re-enables for the second dispatch
        actions$.next(actionTask.createSuccess({ task: makeTask() }));
        await fixture.whenStable();

        // Second submission after reset still works without hitting frozen objects
        fixture.componentRef.setInput('nextPosition', 'a1');
        component.taskEditFormModel.update((m) => ({ ...m, title: 'Second task' }));
        component.submit(new Event('submit'));

        expect(dispatchSpy).toHaveBeenNthCalledWith(
            2,
            actionTask.create({
                data: {
                    title: 'Second task',
                    body: '',
                    projectId: 5,
                    position: 'a1',
                    columnId: 10,
                    boardId: 2,
                },
            }),
        );

        // Reset via UI action produces a distinct mutable object
        actions$.next(actionUI.taskColumnForm({ position: 'bottom', columnId: 10 }));
        expect(component.visible()).toBe(true);
        expect(component.taskEditFormModel()).not.toBe(taskCreateModelDefault);
    });

    it('disables input and ignores duplicate submit while request is in flight', async () => {
        const dispatchSpy = vi.spyOn(store, 'dispatch');

        const fixture = TestBed.createComponent(TaskColumnForm);
        fixture.componentRef.setInput('position', 'bottom');
        fixture.componentRef.setInput('columnId', 10);
        fixture.componentRef.setInput('boardId', 2);
        fixture.componentRef.setInput('taskCount', 0);
        fixture.componentRef.setInput('projectId', 5);
        fixture.componentRef.setInput('nextPosition', 'a0');
        await fixture.whenStable();

        const component = fixture.componentInstance;
        actions$.next(actionUI.taskColumnForm({ position: 'bottom', columnId: 10 }));
        component.taskEditFormModel.update((m) => ({ ...m, title: 'Press enter twice' }));
        await fixture.whenStable();

        component.submit(new Event('submit'));
        await fixture.whenStable();

        expect(component.submitting()).toBe(true);
        expect(component.taskEditForm.title().disabled()).toBe(true);

        // Rapid second Enter press while submitting is ignored
        component.submit(new Event('submit'));
        expect(dispatchSpy).toHaveBeenCalledTimes(1);

        // On failure, re-enables input without losing the typed title
        actions$.next(actionTask.createFailed({ errors: [{ code: 'ERR', message: 'Failed' }] }));
        await fixture.whenStable();

        expect(component.submitting()).toBe(false);
        expect(component.taskEditForm.title().disabled()).toBe(false);
        expect(component.taskEditFormModel().title).toBe('Press enter twice');
    });

    it('does not wipe another column form when an earlier create succeeds', async () => {
        const fixtureA = TestBed.createComponent(TaskColumnForm);
        fixtureA.componentRef.setInput('position', 'bottom');
        fixtureA.componentRef.setInput('columnId', 10);
        fixtureA.componentRef.setInput('boardId', 2);
        fixtureA.componentRef.setInput('taskCount', 0);
        fixtureA.componentRef.setInput('projectId', 5);
        fixtureA.componentRef.setInput('nextPosition', 'a0');

        const fixtureB = TestBed.createComponent(TaskColumnForm);
        fixtureB.componentRef.setInput('position', 'bottom');
        fixtureB.componentRef.setInput('columnId', 20);
        fixtureB.componentRef.setInput('boardId', 2);
        fixtureB.componentRef.setInput('taskCount', 0);
        fixtureB.componentRef.setInput('projectId', 5);
        fixtureB.componentRef.setInput('nextPosition', 'a0');
        await Promise.all([fixtureA.whenStable(), fixtureB.whenStable()]);

        // Submit in column 10
        actions$.next(actionUI.taskColumnForm({ position: 'bottom', columnId: 10 }));
        fixtureA.componentInstance.taskEditFormModel.update((m) => ({ ...m, title: 'Task A' }));
        fixtureA.componentInstance.submit(new Event('submit'));

        // Switch to column 20 and start typing before column 10 finishes
        actions$.next(actionUI.taskColumnForm({ position: 'bottom', columnId: 20 }));
        fixtureB.componentInstance.taskEditFormModel.update((m) => ({ ...m, title: 'Draft B' }));

        // Column 10's creation succeeds
        actions$.next(actionTask.createSuccess({ task: makeTask({ columnId: 10, title: 'Task A' }) }));
        await Promise.all([fixtureA.whenStable(), fixtureB.whenStable()]);

        expect(fixtureA.componentInstance.submitting()).toBe(false);
        expect(fixtureA.componentInstance.taskEditFormModel().title).toBe('');
        expect(fixtureB.componentInstance.taskEditFormModel().title).toBe('Draft B');
    });
});
