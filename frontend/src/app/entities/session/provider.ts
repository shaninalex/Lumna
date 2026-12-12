import { createFeature } from '@ngrx/store';
import { activeSessionReducer } from './model';

export const activeSessionFeature = createFeature({
    name: 'active_session',
    reducer: activeSessionReducer,
});
