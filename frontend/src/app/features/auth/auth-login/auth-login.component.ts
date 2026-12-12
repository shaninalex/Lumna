import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { MatButton } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIcon } from '@angular/material/icon';
import { MatInput } from '@angular/material/input';
import { actionSession } from '@core/store/session/session.actions';
import { Actions, ofType } from '@ngrx/effects';
import { Store } from '@ngrx/store';
import { form, required, email, FormField } from '@angular/forms/signals';
import { Error } from '@shared/models';
import { SpinnerComponent } from '@shared/ui';
import { tap } from 'rxjs';

interface LoginFormPayload {
    email: string;
    password: string;
}

@Component({
    selector: 'lu-auth-login-feature',
    imports: [FormField, MatButton, MatFormFieldModule, MatIcon, MatInput, SpinnerComponent],

    templateUrl: './auth-login.component.html',
})
export class AuthLoginFeature {
    private store = inject(Store);
    private readonly actions$ = inject(Actions);
    private destroyRef = inject(DestroyRef);

    loading = signal(false);
    submitted = signal(false);
    errors = signal<Error[]>([]);

    loginFormModel = signal<LoginFormPayload>({
        email: '',
        password: '',
    });

    loginForm = form(this.loginFormModel, (schemaPath) => {
        required(schemaPath.email, { message: 'Email is required' });
        required(schemaPath.password, { message: 'Password is required' });
        email(schemaPath.email, { message: 'Invalid email format' });
    });

    constructor() {
        this.actions$
            .pipe(
                ofType(actionSession.startAuthenticate),
                tap(() => {
                    this.loading.set(true);
                    this.errors.set([]);
                }),
                takeUntilDestroyed(this.destroyRef),
            )
            .subscribe();

        this.actions$
            .pipe(
                ofType(actionSession.authenticateFailed),
                tap(({ errors }) => {
                    this.loading.set(false);
                    this.errors.set(errors);
                }),
                takeUntilDestroyed(this.destroyRef),
            )
            .subscribe();

        this.actions$
            .pipe(
                ofType(actionSession.authenticatedSuccessful),
                tap(() => {
                    this.loading.set(false);
                    this.errors.set([]);
                }),
                takeUntilDestroyed(this.destroyRef),
            )
            .subscribe();
    }

    onSubmit(event: Event): void {
        event.preventDefault();
        this.submitted.set(true);

        if (!this.loginForm.email().errors().length && !this.loginForm.password().errors().length) {
            this.store.dispatch(
                actionSession.startAuthenticate({
                    email: this.loginForm.email().value(),
                    password: this.loginForm.password().value(),
                }),
            );
        }
    }
}
