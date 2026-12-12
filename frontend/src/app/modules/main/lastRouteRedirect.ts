import { inject } from '@angular/core';
import type { CanActivateFn} from '@angular/router';
import { Router } from '@angular/router';
import { LocalStorageService } from '@shared/services';

export const lastRouteRedirect: CanActivateFn = () => {
    const router = inject(Router);
    const localStorageService = inject(LocalStorageService);
    const url = localStorageService.get('last_url');
    if (!url || url === '/app' || url === '/app/') {
        return router.createUrlTree(['app', 'workspaces']);
    }
    return router.parseUrl(url);
};
