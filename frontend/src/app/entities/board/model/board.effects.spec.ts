import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { BoardApi } from '../api/board.api';
import { actionBoard } from './board.actions';
import { BoardEffects } from './board.effects';
import type { BoardModel } from './board.model';

function makeBoard(overrides: Partial<BoardModel> = {}): BoardModel {
    return {
        id: 1,
        title: 'Sprint 1',
        description: '',
        projectId: 10,
        stageCount: 3,
        issueCount: 5,
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('BoardEffects', () => {
    let actions$: Subject<Action>;
    let effects: BoardEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let createSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        createSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                BoardEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: BoardApi,
                    useValue: {
                        list: listSpy,
                        create: createSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(BoardEffects);
    });

    it('switches to the latest project when getList is dispatched mid-flight', () => {
        const first = new Subject<BoardModel[]>();
        const second = new Subject<BoardModel[]>();
        const emitted: Action[] = [];

        listSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.list$.subscribe((a) => emitted.push(a));

        actions$.next(actionBoard.getList({ projectId: 1 }));
        actions$.next(actionBoard.getList({ projectId: 2 }));

        first.next([makeBoard({ id: 1, projectId: 1 })]);
        first.complete();
        second.next([makeBoard({ id: 2, projectId: 2 })]);
        second.complete();

        expect(listSpy).toHaveBeenNthCalledWith(1, 1);
        expect(listSpy).toHaveBeenNthCalledWith(2, 2);
        expect(emitted).toEqual([actionBoard.setList({ boards: [makeBoard({ id: 2, projectId: 2 })] })]);

        sub.unsubscribe();
    });

    it('dispatches getListFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const board = makeBoard({ id: 3, projectId: 20 });
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'BOARD_LIST_ERR', message: 'Failed to load boards' }] },
        });

        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([board]));

        const sub = effects.list$.subscribe((a) => emitted.push(a));

        actions$.next(actionBoard.getList({ projectId: 20 }));
        actions$.next(actionBoard.getList({ projectId: 20 }));

        expect(emitted).toEqual([
            actionBoard.getListFailed({
                errors: [{ code: 'BOARD_LIST_ERR', message: 'Failed to load boards' }],
            }),
            actionBoard.setList({ boards: [board] }),
        ]);

        sub.unsubscribe();
    });

    it('queues rapid create commands and recovers from HTTP errors', () => {
        const first = new Subject<BoardModel>();
        const second = new Subject<BoardModel>();
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'BOARD_CREATE_ERR', message: 'Invalid board' }] },
        });

        createSpy.mockReturnValueOnce(first.asObservable()).mockReturnValueOnce(second.asObservable());

        const sub = effects.create$.subscribe((a) => emitted.push(a));

        actions$.next(actionBoard.create({ data: { title: 'Board A', projectId: 10 } }));
        actions$.next(actionBoard.create({ data: { title: 'Board B', projectId: 10 } }));

        expect(createSpy).toHaveBeenCalledTimes(1);

        first.error(httpError);
        expect(createSpy).toHaveBeenCalledTimes(2);

        const created = makeBoard({ id: 2, title: 'Board B' });
        second.next(created);
        second.complete();

        expect(emitted).toEqual([
            actionBoard.createFailed({
                errors: [{ code: 'BOARD_CREATE_ERR', message: 'Invalid board' }],
            }),
            actionBoard.createSuccess({ board: created }),
        ]);

        sub.unsubscribe();
    });
});
