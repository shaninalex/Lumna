import { createFeatureSelector, createSelector } from '@ngrx/store';
import type { ActiveSessionState } from './session.store';
import { activeSessionAdapter } from './session.store';

const feature = createFeatureSelector<ActiveSessionState>('active_session');
const entitySelectors = activeSessionAdapter.getSelectors();

const all = createSelector(feature, entitySelectors.selectAll);

export const selectActiveSession = {
    all,
    otherCount: createSelector(all, (sessions) => sessions.filter((s) => !s.isCurrent).length),
};
