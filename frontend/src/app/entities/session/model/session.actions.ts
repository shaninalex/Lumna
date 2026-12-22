import { createActionGroup, emptyProps, props } from '@ngrx/store';
import type { Error } from '@shared/models';
import type { ActiveSession } from './session.model';

export const actionActiveSession = createActionGroup({
    source: 'ActiveSession',
    events: {
        load: emptyProps(),
        setList: props<{ list: ActiveSession[] }>(),
        loadFailed: props<{ errors: Error[] }>(),
        revoke: props<{ sessionId: number }>(),
        revokeSuccess: props<{ sessionId: number; isCurrent: boolean }>(),
        revokeFailed: props<{ errors: Error[] }>(),
        revokeOthers: emptyProps(),
        revokeOthersSuccess: emptyProps(),
        revokeOthersFailed: props<{ errors: Error[] }>(),
    },
});
