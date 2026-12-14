import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import {
    ActivatedRouteSnapshot,
    convertToParamMap,
    provideRouter,
    Router,
    RouterStateSnapshot,
    UrlTree,
} from '@angular/router';
import { provideStore, Store } from '@ngrx/store';
import { firstValueFrom, isObservable, of, throwError } from 'rxjs';
import {
    actionWorkspace,
    selectWorkspaces,
    WorkspaceApi,
    WorkspaceModel,
    workspaceReducer,
} from '@entities/workspace';
import { activeWorkspaceGuard } from './workspace.guard';

function makeWorkspace(overrides: Partial<WorkspaceModel> = {}): WorkspaceModel {
    return {
        id: 1,
        title: 'Workspace 1',
        active: true,
        ownerEmail: 'owner@example.com',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

function makeRoute(workspaceId: string | null): ActivatedRouteSnapshot {
    return {
        paramMap: convertToParamMap(workspaceId === null ? {} : { workspaceId }),
    } as ActivatedRouteSnapshot;
}

describe('activeWorkspaceGuard', () => {
    let store: Store;
    let router: Router;
    let listSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        listSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                provideRouter([]),
                provideStore({ workspace: workspaceReducer }),
                { provide: WorkspaceApi, useValue: { List: listSpy } },
            ],
        });

        store = TestBed.inject(Store);
        router = TestBed.inject(Router);
    });

    async function runGuard(workspaceId: string | null) {
        const result = TestBed.runInInjectionContext(() =>
            activeWorkspaceGuard(makeRoute(workspaceId), {} as RouterStateSnapshot),
        );
        return isObservable(result) ? firstValueFrom(result) : result;
    }

    it('activates without refetching when target workspace is already in the store', async () => {
        store.dispatch(actionWorkspace.setList({ list: [makeWorkspace({ id: 1 })] }));

        const result = await runGuard('1');

        expect(result).toBe(true);
        expect(listSpy).not.toHaveBeenCalled();
        expect(store.selectSignal(selectWorkspaces.currentWorkspaceId)()).toBe(1);
    });

    it('refetches when the store is non-empty but missing the requested workspace', async () => {
        const ws1 = makeWorkspace({ id: 1, title: 'Existing' });
        const ws2 = makeWorkspace({ id: 2, title: 'New Invite' });
        store.dispatch(actionWorkspace.setList({ list: [ws1] }));
        listSpy.mockReturnValue(of([ws1, ws2]));

        const result = await runGuard('2');

        expect(result).toBe(true);
        expect(listSpy).toHaveBeenCalledTimes(1);
        expect(store.selectSignal(selectWorkspaces.currentWorkspaceId)()).toBe(2);
        expect(store.selectSignal(selectWorkspaces.all)()).toHaveLength(2);
    });

    it('redirects to /app/workspaces when target workspace is unknown after refetch', async () => {
        const ws1 = makeWorkspace({ id: 1 });
        store.dispatch(actionWorkspace.setList({ list: [ws1] }));
        listSpy.mockReturnValue(of([ws1]));

        const result = await runGuard('999');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/workspaces');
        expect(listSpy).toHaveBeenCalledTimes(1);
    });

    it('redirects to /app/workspaces/create when refetch returns no workspaces', async () => {
        listSpy.mockReturnValue(of([]));

        const result = await runGuard('1');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/workspaces/create');
    });

    it('redirects to /app/workspaces without calling API for malformed workspaceId', async () => {
        const result = await runGuard('not-a-number');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/workspaces');
        expect(listSpy).not.toHaveBeenCalled();
    });

    it('redirects to /app/workspaces on API error', async () => {
        listSpy.mockReturnValue(throwError(() => new HttpErrorResponse({ status: 500 })));

        const result = await runGuard('2');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/workspaces');
    });

    it('redirects to /auth/login on 401 API error', async () => {
        listSpy.mockReturnValue(throwError(() => new HttpErrorResponse({ status: 401 })));

        const result = await runGuard('2');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/auth/login');
    });
});
