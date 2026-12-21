import { TestBed } from '@angular/core/testing';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { actionsColumns } from '@entities/column';
import { actionTask } from '@entities/task';
import { LocalStorageService } from '@shared/services';
import { MainEffects } from './main.effects';

describe('MainEffects', () => {
    let actions$: Subject<Action>;
    let effects: MainEffects;

    beforeEach(() => {
        actions$ = new Subject<Action>();

        TestBed.configureTestingModule({
            providers: [
                MainEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                { provide: LocalStorageService, useValue: { set: vi.fn() } },
            ],
        });

        effects = TestBed.inject(MainEffects);
    });

    it('dispatches deleteTaskBatch when deleted column has tasks', () => {
        const emitted: Action[] = [];
        const sub = effects.deleteTasksAfterColumnDelete$.subscribe((a) => emitted.push(a));

        actions$.next(actionsColumns.deleteStageSuccess({ data: { id: 5, tasks: [11, 12] } }));

        expect(emitted).toEqual([actionTask.deleteTaskBatch({ tasks: [11, 12] })]);
        sub.unsubscribe();
    });

    it('ignores empty or null tasks when column is deleted without tasks', () => {
        const emitted: Action[] = [];
        const sub = effects.deleteTasksAfterColumnDelete$.subscribe((a) => emitted.push(a));

        actions$.next(actionsColumns.deleteStageSuccess({ data: { id: 5, tasks: [] } }));
        actions$.next(
            actionsColumns.deleteStageSuccess({
                data: { id: 6, tasks: null as unknown as number[] },
            }),
        );
        // Verify stream is still alive after null tasks
        actions$.next(actionsColumns.deleteStageSuccess({ data: { id: 7, tasks: [99] } }));

        expect(emitted).toEqual([actionTask.deleteTaskBatch({ tasks: [99] })]);
        sub.unsubscribe();
    });
});
