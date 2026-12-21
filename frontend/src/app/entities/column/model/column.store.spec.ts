import { actionsColumns } from './column.actions';
import type { ColumnModel } from './column.model';
import { stageAdapter, statusReducer } from './column.store';

function makeColumn(overrides: Partial<ColumnModel> = {}): ColumnModel {
    return {
        id: 1,
        title: 'Todo',
        meta: { color: '', icon: '', expanded: true },
        boardId: 10,
        position: 'a0',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        updateAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('statusReducer (column store)', () => {
    const selectors = stageAdapter.getSelectors();
    const sampleError = [{ code: 'ERR', message: 'Something went wrong' }];

    it('sets loading to true and clears errors on request actions', () => {
        let state = statusReducer(undefined, actionsColumns.loadByBoardIdFailed({ errors: sampleError }));
        expect(state.loading).toBe(false);
        expect(state.errors).toEqual(sampleError);

        state = statusReducer(state, actionsColumns.loadByBoardId({ boardId: 10 }));
        expect(state.loading).toBe(true);
        expect(state.errors).toEqual([]);

        state = statusReducer(state, actionsColumns.createFailed({ errors: sampleError }));
        expect(state.loading).toBe(false);
        expect(state.errors).toEqual(sampleError);

        state = statusReducer(
            state,
            actionsColumns.create({ payload: { title: 'Doing', order: 'a1', boardId: 10 } }),
        );
        expect(state.loading).toBe(true);
        expect(state.errors).toEqual([]);

        state = statusReducer(state, actionsColumns.deleteStageFailed({ errors: sampleError }));
        expect(state.loading).toBe(false);
        expect(state.errors).toEqual(sampleError);

        state = statusReducer(state, actionsColumns.deleteStage({ data: { id: 1, withTasks: true } }));
        expect(state.loading).toBe(true);
        expect(state.errors).toEqual([]);
    });

    it('sets loading to false and clears errors on success actions', () => {
        const col1 = makeColumn({ id: 1, position: 'a0' });
        const col2 = makeColumn({ id: 2, title: 'Doing', position: 'a1' });

        let state = statusReducer(undefined, actionsColumns.loadByBoardId({ boardId: 10 }));
        state = statusReducer(state, actionsColumns.loadByBoardIdSuccess({ columns: [col1] }));
        expect(state.loading).toBe(false);
        expect(state.errors).toEqual([]);
        expect(selectors.selectAll(state)).toEqual([col1]);

        state = statusReducer(state, actionsColumns.reorderFailed({ errors: sampleError }));
        expect(state.errors).toEqual(sampleError);

        state = statusReducer(state, actionsColumns.createSuccess({ column: col2 }));
        expect(state.loading).toBe(false);
        expect(state.errors).toEqual([]);
        expect(selectors.selectAll(state)).toEqual([col1, col2]);

        state = statusReducer(state, actionsColumns.deleteStage({ data: { id: 1, withTasks: false } }));
        state = statusReducer(state, actionsColumns.deleteStageSuccess({ data: { id: 1, tasks: [] } }));
        expect(state.loading).toBe(false);
        expect(state.errors).toEqual([]);
        expect(selectors.selectAll(state)).toEqual([col2]);
    });
});
