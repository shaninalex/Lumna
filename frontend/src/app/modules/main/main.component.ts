import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

@Component({
    selector: 'lu-main',
    imports: [RouterOutlet],
    template: `<router-outlet />`,
})
export class MainComponent {}
