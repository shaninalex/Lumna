import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { ColumnApi } from '../api';
import { actionsColumns } from './column.actions';
import { ColumnEffects } from './column.effects';
import type { ColumnModel } from './column.model';

function makeColumn(overrides: Partial<ColumnModel> = {}): ColumnModel {
    return {
        id: 1,
        title: 'Todo',
        meta: { color: '', icon: '', expanded: false },
        boardId: 10,
        position: 'a0',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        updateAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('ColumnEffects', () => {
    let actions$: Subject<Action>;
    let effects: ColumnEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let createSpy: ReturnType<typeof vi.fn>;
    let deleteSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        createSpy = vi.fn();
        deleteSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                ColumnEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: ColumnApi,
                    useValue: {
                        list: listSpy,
                        create: createSpy,
                        delete: deleteSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(ColumnEffects);
    });

    it('dispatches loadByBoardIdFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const col = makeColumn();
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'COLUMN_LIST_ERR', message: 'Could not load columns' }] },
        });

        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([col]));

        const sub = effects.list_columns$.subscribe((a) => emitted.push(a));

        actions$.next(actionsColumns.loadByBoardId({ boardId: 10 }));
        actions$.next(actionsColumns.loadByBoardId({ boardId: 10 }));

        expect(emitted).toEqual([
            actionsColumns.loadByBoardIdFailed({
                errors: [{ code: 'COLUMN_LIST_ERR', message: 'Could not load columns' }],
            }),
            actionsColumns.loadByBoardIdSuccess({ columns: [col] }),
        ]);

        sub.unsubscribe();
    });

    it('serializes rapid column creates without cancelling the first and recovers from errors', () => {
        const first = new Subject<ColumnModel>();
        const second = new Subject<ColumnModel>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'COLUMN_CREATE_ERR', message: 'Invalid column' }] },
        });

        createSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.column_create$.subscribe((a) => emitted.push(a));

        actions$.next(actionsColumns.create({ payload: { title: 'A', order: 'a0', boardId: 10 } }));
        actions$.next(actionsColumns.create({ payload: { title: 'B', order: 'a1', boardId: 10 } }));

        expect(createSpy).toHaveBeenCalledTimes(1);

        first.error(httpError);
        expect(createSpy).toHaveBeenCalledTimes(2);

        const created = makeColumn({ id: 2, title: 'B', position: 'a1' });
        second.next(created);
        second.complete();

        expect(emitted).toEqual([
            actionsColumns.createFailed({
                errors: [{ code: 'COLUMN_CREATE_ERR', message: 'Invalid column' }],
            }),
            actionsColumns.createSuccess({ column: created }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches deleteStageFailed (not createFailed) on delete error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'COLUMN_DELETE_ERR', message: 'Cannot delete column' }] },
        });

        deleteSpy
            .mockReturnValueOnce(throwError(() => httpError))
            .mockReturnValueOnce(of({ id: 2, tasks: [101] }));

        const sub = effects.column_delete$.subscribe((a) => emitted.push(a));

        actions$.next(actionsColumns.deleteStage({ data: { id: 1, withTasks: false } }));
        actions$.next(actionsColumns.deleteStage({ data: { id: 2, withTasks: true } }));

        expect(emitted).toEqual([
            actionsColumns.deleteStageFailed({
                errors: [{ code: 'COLUMN_DELETE_ERR', message: 'Cannot delete column' }],
            }),
            actionsColumns.deleteStageSuccess({ data: { id: 2, tasks: [101] } }),
        ]);

        sub.unsubscribe();
    });
});
