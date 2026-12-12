import { createActionGroup, emptyProps, props } from '@ngrx/store';
import type { ActiveSession } from './session.model';

export const actionActiveSession = createActionGroup({
    source: 'ActiveSession',
    events: {
        load: emptyProps(),
        setList: props<{ list: ActiveSession[] }>(),
        revoke: props<{ sessionId: number }>(),
        revokeSuccess: props<{ sessionId: number; isCurrent: boolean }>(),
        revokeOthers: emptyProps(),
        revokeOthersSuccess: emptyProps(),
    },
});
