import { routerReducer } from '@ngrx/router-store';
import { SessionEffects } from './session';
import { UiEffects, uiReducer } from './ui';

export const rootEffects = [
    SessionEffects,
    UiEffects,
];

export const rootReducers = {
    router: routerReducer,
    ui: uiReducer,
};
