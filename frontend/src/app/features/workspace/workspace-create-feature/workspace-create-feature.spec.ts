import { TestBed } from '@angular/core/testing';
import { Action, provideStore, Store } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { actionUser, userReducer } from '@entities/user';
import { actionWorkspace } from '@entities/workspace';
import { WorkspaceCreateFeature } from './workspace-create-feature';

describe('WorkspaceCreateFeature', () => {
    let store: Store;
    let actions$: Subject<Action>;

    beforeEach(async () => {
        actions$ = new Subject<Action>();

        await TestBed.configureTestingModule({
            imports: [WorkspaceCreateFeature],
            providers: [
                provideStore({
                    user: userReducer,
                }),
                { provide: Actions, useValue: new Actions(actions$) },
            ],
        }).compileComponents();

        store = TestBed.inject(Store);
    });

    it('updates the form signal reactively when the current user arrives without mutating in place', async () => {
        const fixture = TestBed.createComponent(WorkspaceCreateFeature);
        await fixture.whenStable();

        const component = fixture.componentInstance;
        const initialModel = component.wspFormModel();
        component.wspForm.title().value.set('Acme');
        await fixture.whenStable();

        store.dispatch(
            actionUser.set({
                user: { id: 1, fullName: 'Alice', email: 'alice@example.com', active: true },
            }),
        );
        await fixture.whenStable();

        expect(initialModel.email).toBe('');
        expect(component.wspForm.email().value()).toBe('alice@example.com');
        expect(component.wspForm.title().value()).toBe('Acme');
        expect(component.wspForm().valid()).toBe(true);

        const dispatchSpy = vi.spyOn(store, 'dispatch');
        component.onSubmit(new Event('submit'));
        expect(dispatchSpy).toHaveBeenCalledWith(
            actionWorkspace.create({
                data: { title: 'Acme', email: 'alice@example.com' },
            }),
        );

        // Duplicate submit while loading is ignored
        component.onSubmit(new Event('submit'));
        expect(dispatchSpy).toHaveBeenCalledTimes(1);

        // Failure re-enables form submission
        actions$.next(actionWorkspace.createFailed({ errors: [{ code: 'ERR', message: 'Failed' }] }));
        await fixture.whenStable();
        expect(component.loading()).toBe(false);
    });
});
