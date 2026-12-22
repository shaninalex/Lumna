import { createActionGroup, props } from '@ngrx/store';
import type { Error } from '@shared/models';
import type { NotificationType } from '@shared/ui';

export const actionUI = createActionGroup({
    source: 'UI',
    events: {
        sidebarState: props<{ state: boolean }>(),
        taskColumnForm: props<{ columnId: number; position: 'top' | 'bottom' }>(),
        notify: props<{ message: string; notificationType?: NotificationType; duration?: number }>(),
        notifyErrors: props<{ errors: Error[]; fallback?: string; duration?: number }>(),
    },
});
