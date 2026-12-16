import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { MetaService } from '@core/meta';
import { App } from './app';

describe('App', () => {
    it('loads meta on startup and renders the backend version', () => {
        const version = signal('');
        const load = vi.fn(() => version.set('v0.42.0'));

        TestBed.configureTestingModule({
            imports: [App],
            providers: [
                provideRouter([]),
                {
                    provide: MetaService,
                    useValue: {
                        version: version.asReadonly(),
                        load,
                    },
                },
            ],
        });

        const fixture = TestBed.createComponent(App);
        fixture.detectChanges();

        expect(load).toHaveBeenCalledTimes(1);
        const badge = fixture.nativeElement.querySelector('.app-version') as HTMLElement | null;
        expect(badge?.textContent?.trim()).toBe('v0.42.0');
    });

    it('hides the version badge until version is loaded', () => {
        const version = signal('');
        const load = vi.fn();

        TestBed.configureTestingModule({
            imports: [App],
            providers: [
                provideRouter([]),
                {
                    provide: MetaService,
                    useValue: {
                        version: version.asReadonly(),
                        load,
                    },
                },
            ],
        });

        const fixture = TestBed.createComponent(App);
        fixture.detectChanges();

        expect(load).toHaveBeenCalledTimes(1);
        expect(fixture.nativeElement.querySelector('.app-version')).toBeNull();
    });
});
