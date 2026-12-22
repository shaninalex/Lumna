import { HttpErrorResponse } from '@angular/common/http';
import { fromErrorResponse } from './api';

describe('fromErrorResponse', () => {
    it('extracts API errors array when present', () => {
        const resp = new HttpErrorResponse({
            status: 400,
            error: {
                status: false,
                errors: [{ code: 'DUPLICATE_INVITATION', message: 'Invitation already exists' }],
            },
        });

        expect(fromErrorResponse(resp)).toEqual([
            { code: 'DUPLICATE_INVITATION', message: 'Invitation already exists' },
        ]);
    });

    it('returns NETWORK_ERROR fallback for ProgressEvent network failures', () => {
        const resp = new HttpErrorResponse({
            status: 0,
            error: new ProgressEvent('error'),
        });

        expect(fromErrorResponse(resp)).toEqual([
            {
                code: 'NETWORK_ERROR',
                message: 'Unable to reach the server. Please try again.',
            },
        ]);
    });

    it('returns HTTP status fallback for HTML proxy error pages', () => {
        const resp = new HttpErrorResponse({
            status: 502,
            statusText: 'Bad Gateway',
            error: '<html><body>502 Bad Gateway</body></html>',
        });

        expect(fromErrorResponse(resp)).toEqual([
            {
                code: 'HTTP_502',
                message: resp.message,
            },
        ]);
    });

    it('returns HTTP status fallback when response body is null', () => {
        const resp = new HttpErrorResponse({
            status: 500,
            statusText: 'Internal Server Error',
            error: null,
        });

        expect(fromErrorResponse(resp)).toEqual([
            {
                code: 'HTTP_500',
                message: resp.message,
            },
        ]);
    });

    it('returns HTTP status fallback when API errors array is empty', () => {
        const resp = new HttpErrorResponse({
            status: 422,
            statusText: 'Unprocessable Entity',
            error: { errors: [] },
        });

        expect(fromErrorResponse(resp)).toEqual([
            {
                code: 'HTTP_422',
                message: resp.message,
            },
        ]);
    });

    it('never throws for non-HttpErrorResponse or nullish values', () => {
        expect(fromErrorResponse(null)).toEqual([
            { code: 'NETWORK_ERROR', message: 'An unexpected error occurred.' },
        ]);
        expect(fromErrorResponse(undefined)).toEqual([
            { code: 'NETWORK_ERROR', message: 'An unexpected error occurred.' },
        ]);
        expect(fromErrorResponse(new Error('Boom'))).toEqual([
            { code: 'NETWORK_ERROR', message: 'Boom' },
        ]);
    });
});
