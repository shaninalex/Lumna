import { TestBed } from '@angular/core/testing';
import { Action, provideStore, Store } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { actionUI } from '@core/store/ui';
import { actionTask, taskCreateModelDefault } from '@entities/task';
import { TaskColumnForm } from './task-column-form';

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
});
