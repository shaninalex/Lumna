import { Component, inject } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { MetaService } from '@core/meta';

@Component({
    selector: 'lu-root',
    imports: [RouterOutlet],

    template: `
        <router-outlet />
        @if (version(); as v) {
            <div class="app-version">{{ v }}</div>
        }
    `,
})
export class App {
    private readonly meta = inject(MetaService);
    readonly version = this.meta.version;

    constructor() {
        this.meta.load();
    }
}
