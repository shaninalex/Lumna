import { createFeatureSelector, createSelector } from '@ngrx/store';
import { UserState } from './user.store';

const feature = createFeatureSelector<UserState>('user');

export const selectUser = {
    user: createSelector(feature, (state: UserState | undefined) => state?.user ?? null),
    userState: createSelector(feature, (state: UserState) => state),
};
