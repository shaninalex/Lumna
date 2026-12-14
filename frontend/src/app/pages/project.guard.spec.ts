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
    actionProject,
    ProjectApi,
    ProjectModel,
    projectReducer,
    selectProjects,
} from '@entities/project';
import { actionWorkspace, workspaceReducer } from '@entities/workspace';
import { activeProjectGuard } from './project.guard';

function makeProject(overrides: Partial<ProjectModel> = {}): ProjectModel {
    return {
        id: 10,
        title: 'Project 10',
        workspaceId: 1,
        ownerId: 100,
        meta: '',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        updatedAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

function makeRoute(projectId: string | null): ActivatedRouteSnapshot {
    return {
        paramMap: convertToParamMap(projectId === null ? {} : { projectId }),
    } as ActivatedRouteSnapshot;
}

describe('activeProjectGuard', () => {
    let store: Store;
    let router: Router;
    let getProjectsSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        getProjectsSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                provideRouter([]),
                provideStore({
                    workspace: workspaceReducer,
                    project: projectReducer,
                }),
                { provide: ProjectApi, useValue: { GetProjects: getProjectsSpy } },
            ],
        });

        store = TestBed.inject(Store);
        router = TestBed.inject(Router);
    });

    async function runGuard(projectId: string | null) {
        const result = TestBed.runInInjectionContext(() =>
            activeProjectGuard(makeRoute(projectId), {} as RouterStateSnapshot),
        );
        return isObservable(result) ? firstValueFrom(result) : result;
    }

    it('activates without refetching when target project is already in the store', async () => {
        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));
        store.dispatch(actionProject.setList({ projects: [makeProject({ id: 10, workspaceId: 1 })] }));

        const result = await runGuard('10');

        expect(result).toBe(true);
        expect(getProjectsSpy).not.toHaveBeenCalled();
        expect(store.selectSignal(selectProjects.currentProjectId)()).toBe(10);
    });

    it('refetches when the store has projects for the workspace but is missing the target project', async () => {
        const p10 = makeProject({ id: 10, workspaceId: 1 });
        const p20 = makeProject({ id: 20, workspaceId: 1, title: 'Created in another tab' });
        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));
        store.dispatch(actionProject.setList({ projects: [p10] }));
        getProjectsSpy.mockReturnValue(of([p10, p20]));

        const result = await runGuard('20');

        expect(result).toBe(true);
        expect(getProjectsSpy).toHaveBeenCalledWith(1);
        expect(store.selectSignal(selectProjects.currentProjectId)()).toBe(20);
        expect(store.selectSignal(selectProjects.byWorkspaceId(1))()).toHaveLength(2);
    });

    it('redirects to workspace entry when target project is unknown after refetch', async () => {
        const p10 = makeProject({ id: 10, workspaceId: 1 });
        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));
        store.dispatch(actionProject.setList({ projects: [p10] }));
        getProjectsSpy.mockReturnValue(of([p10]));

        const result = await runGuard('999');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/w/1');
        expect(getProjectsSpy).toHaveBeenCalledWith(1);
    });

    it('redirects to /app/workspaces when no current workspace is set', async () => {
        const result = await runGuard('10');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/workspaces');
        expect(getProjectsSpy).not.toHaveBeenCalled();
    });

    it('redirects to workspace entry without calling API for malformed projectId', async () => {
        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));

        const result = await runGuard('abc');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/w/1');
        expect(getProjectsSpy).not.toHaveBeenCalled();
    });

    it('redirects to workspace entry on API error', async () => {
        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));
        getProjectsSpy.mockReturnValue(throwError(() => new HttpErrorResponse({ status: 500 })));

        const result = await runGuard('20');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/app/w/1');
    });

    it('redirects to /auth/login on 401 API error', async () => {
        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));
        getProjectsSpy.mockReturnValue(throwError(() => new HttpErrorResponse({ status: 401 })));

        const result = await runGuard('20');

        expect(result).toBeInstanceOf(UrlTree);
        expect(router.serializeUrl(result as UrlTree)).toBe('/auth/login');
    });
});
