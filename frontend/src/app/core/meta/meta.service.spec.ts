import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { MetaService } from './meta.service';

describe('MetaService', () => {
    let service: MetaService;
    let httpMock: HttpTestingController;

    beforeEach(() => {
        TestBed.configureTestingModule({
            providers: [provideHttpClient(), provideHttpClientTesting()],
        });

        service = TestBed.inject(MetaService);
        httpMock = TestBed.inject(HttpTestingController);
    });

    afterEach(() => {
        httpMock.verify();
    });

    it('loads build metadata once from GET /api/v1/meta and exposes version signal', () => {
        expect(service.meta()).toBeNull();
        expect(service.version()).toBe('');

        service.load();
        service.load();

        const req = httpMock.expectOne('/api/v1/meta');
        expect(req.request.method).toBe('GET');
        req.flush({
            status: true,
            data: {
                version: 'v0.42.0',
                commit: '36ffa16f',
                build_date: '2026-11-23T10:00:00Z',
            },
        });

        expect(service.meta()).toEqual({
            version: 'v0.42.0',
            commit: '36ffa16f',
            buildDate: '2026-11-23T10:00:00Z',
        });
        expect(service.version()).toBe('v0.42.0');

        service.load();
        httpMock.expectNone('/api/v1/meta');
    });

    it('allows retry after a failed request', () => {
        service.load();

        const first = httpMock.expectOne('/api/v1/meta');
        first.flush({}, { status: 500, statusText: 'Server Error' });
        expect(service.meta()).toBeNull();

        service.load();
        const second = httpMock.expectOne('/api/v1/meta');
        second.flush({
            status: true,
            data: {
                version: 'dev',
                commit: 'unknown',
                build_date: 'unknown',
            },
        });

        expect(service.version()).toBe('dev');
    });
});
