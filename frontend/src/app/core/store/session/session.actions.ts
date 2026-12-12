import { createActionGroup, emptyProps, props } from '@ngrx/store';
import { Error } from '@shared/models';

export const actionSession = createActionGroup({
    source: 'Session',
    events: {
        startAuthenticate: props<{ email: string; password: string }>(),
        authenticatedSuccessful: emptyProps(),
        authenticateFailed: props<{ errors: Error[] }>(),
        authenticated: emptyProps(),
        loggingOut: emptyProps(),
        loggedOut: emptyProps(),
    },
});
