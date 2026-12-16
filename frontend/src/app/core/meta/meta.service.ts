import { computed, inject, Injectable, signal } from '@angular/core';
import { take } from 'rxjs';
import { MetaApi } from './meta.api';
import type { BuildMeta } from './meta.model';

@Injectable({
    providedIn: 'root',
})
export class MetaService {
    private readonly api = inject(MetaApi);
    private readonly state = signal<BuildMeta | null>(null);
    private loaded = false;

    readonly meta = this.state.asReadonly();
    readonly version = computed(() => this.state()?.version ?? '');

    load(): void {
        if (this.loaded) {
            return;
        }
        this.loaded = true;
        this.api
            .get()
            .pipe(take(1))
            .subscribe({
                next: (meta) => this.state.set(meta),
                error: () => {
                    this.loaded = false;
                },
            });
    }
}
