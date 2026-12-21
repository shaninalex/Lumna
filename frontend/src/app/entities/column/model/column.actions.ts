import { createActionGroup, props } from '@ngrx/store';
import { ColumnPayloadModel, ColumnModel, ColumnDeleteModel, ColumnDeleteResponseModel } from './column.model';
import type { Error } from '@shared/models';

export const actionsColumns = createActionGroup({
    source: 'Column',
    events: {
        loadByBoardId: props<{ boardId: number }>(),
        loadByBoardIdSuccess: props<{ columns: ColumnModel[] }>(),
        loadByBoardIdFailed: props<{ errors: Error[] }>(),
        create: props<{ payload: ColumnPayloadModel }>(),
        createSuccess: props<{ column: ColumnModel }>(),
        createFailed: props<{ errors: Error[] }>(),
        reorderFailed: props<{ errors: Error[] }>(),
        deleteStage: props<{ data: ColumnDeleteModel }>(),
        deleteStageSuccess: props<{ data: ColumnDeleteResponseModel }>(),
        deleteStageFailed: props<{ errors: Error[] }>(),
    },
});
