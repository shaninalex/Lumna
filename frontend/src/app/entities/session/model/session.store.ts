import type { EntityState } from '@ngrx/entity';
import { createEntityAdapter } from '@ngrx/entity';
import { createReducer, on } from '@ngrx/store';
import type { ActiveSession } from './session.model';
import { actionActiveSession } from './session.actions';

export type ActiveSessionState = EntityState<ActiveSession>;

export const activeSessionAdapter = createEntityAdapter<ActiveSession>({
    selectId: (s) => s.id,
});

const initialState = activeSessionAdapter.getInitialState();

export const activeSessionReducer = createReducer(
    initialState,
    on(actionActiveSession.setList, (state, { list }) => activeSessionAdapter.setAll(list, state)),
    on(actionActiveSession.revokeSuccess, (state, { sessionId }) =>
        activeSessionAdapter.removeOne(sessionId, state),
    ),
    on(actionActiveSession.revokeOthersSuccess, (state) => {
        const otherIds = Object.values(state.entities)
            .filter((s): s is ActiveSession => s !== undefined && !s.isCurrent)
            .map((s) => s.id);
        return activeSessionAdapter.removeMany(otherIds, state);
    }),
);
