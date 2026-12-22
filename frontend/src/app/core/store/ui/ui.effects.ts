import { Injectable, inject } from '@angular/core';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { tap } from 'rxjs';
import { NotificationService } from '@shared/ui';
import { actionUI } from './ui.actions';

@Injectable()
export class UiEffects {
    private actions$ = inject(Actions);
    private notifications = inject(NotificationService);

    notify$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(actionUI.notify),
                tap(({ message, notificationType, duration }) => {
                    this.notifications.show(message, notificationType ?? 'info', { duration });
                }),
            );
        },
        { dispatch: false },
    );

    notifyErrors$ = createEffect(
        () => {
            return this.actions$.pipe(
                ofType(actionUI.notifyErrors),
                tap(({ errors, fallback, duration }) => {
                    this.notifications.showErrors(errors, fallback, { duration });
                }),
            );
        },
        { dispatch: false },
    );
}
