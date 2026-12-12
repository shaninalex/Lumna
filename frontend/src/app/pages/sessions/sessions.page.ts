import { Component } from '@angular/core';
import { ManageSessionsFeature } from '@features';

@Component({
    imports: [ManageSessionsFeature],
    selector: 'lu-sessions-page',
    template: `
        <h2 class="lu-page-title mb-3">Sessions</h2>
        <lu-manage-sessions-feature />
    `,
})
export class SessionsPage {}
