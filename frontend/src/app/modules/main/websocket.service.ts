import type { OnDestroy } from '@angular/core';
import { inject, Injectable } from '@angular/core';
import { Router } from '@angular/router';
import { Store } from '@ngrx/store';
import type { Observable, Subscription } from 'rxjs';
import { Subject } from 'rxjs';
import type { WebSocketSubject } from 'rxjs/webSocket';
import { webSocket } from 'rxjs/webSocket';
import { actionUser } from '@entities/user';

const MAX_RECONNECT_DELAY = 30_000;
const CLOSE_POLICY_VIOLATION = 1008;

function wsUrl(): string {
    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    return `${protocol}//${location.host}/ws`;
}

@Injectable()
export class WebSocketService implements OnDestroy {
    private router = inject(Router);
    private store = inject(Store);
    private messages$ = new Subject<unknown>();
    private socket$?: WebSocketSubject<unknown>;
    private socketSub?: Subscription;
    private reconnectTimer?: ReturnType<typeof setTimeout>;
    private attempt = 0;
    private stopped = false;

    constructor() {
        this.connect();
    }

    getMessages(): Observable<unknown> {
        return this.messages$.asObservable();
    }

    closeConnection(): void {
        this.stopped = true;
        clearTimeout(this.reconnectTimer);
        this.socketSub?.unsubscribe();
        this.socket$?.complete();
    }

    ngOnDestroy(): void {
        this.closeConnection();
        this.messages$.complete();
    }

    private connect(): void {
        this.socket$ = webSocket({
            url: wsUrl(),
            openObserver: { next: () => (this.attempt = 0) },
            closeObserver: {
                next: (event: CloseEvent) => {
                    if (event.code === CLOSE_POLICY_VIOLATION) {
                        this.stopped = true;
                        this.store.dispatch(actionUser.clear());
                        if (!this.router.url.startsWith('/auth/')) {
                            void this.router.navigateByUrl('/auth/login');
                        }
                    }
                },
            },
        });
        this.socketSub = this.socket$.subscribe({
            next: (message) => this.messages$.next(message),
            error: () => this.scheduleReconnect(),
            complete: () => this.scheduleReconnect(),
        });
    }

    private scheduleReconnect(): void {
        if (this.stopped) {
            return;
        }
        const delay = Math.min(MAX_RECONNECT_DELAY, 1000 * 2 ** this.attempt);
        this.attempt++;
        this.reconnectTimer = setTimeout(() => {
            if (!this.stopped) {
                this.connect();
            }
        }, delay);
    }
}
